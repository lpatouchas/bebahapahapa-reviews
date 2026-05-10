import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const envMock = vi.hoisted(() => ({
  apiBaseUrl: "",
  isProduction: false,
  googleMapsApiKey: undefined as string | undefined,
  googleMapsMapId: undefined as string | undefined,
  googleMapsBiasOrigin: undefined as { lat: number; lng: number } | undefined,
  googleMapsBiasRadiusMeters: 200_000,
  googleMapsBiasRegionCodes: undefined as string[] | undefined,
}));

vi.mock("@/lib/env", () => envMock);

const mapsMock = vi.hoisted(() => {
  return {
    statusValue: "LOADED" as
      | "NOT_LOADED"
      | "LOADING"
      | "LOADED"
      | "FAILED"
      | "AUTH_FAILURE",
    placesLibrary: null as unknown,
    geocodingLibrary: null as unknown,
    lastMapClick: null as
      | ((lat: number, lng: number, placeId?: string) => void)
      | null,
    lastMarkerDragEnd: null as ((lat: number, lng: number) => void) | null,
    lastStopCallCount: 0,
  };
});

vi.mock("@vis.gl/react-google-maps", async () => {
  const React = await import("react");
  return {
    APILoadingStatus: {
      NOT_LOADED: "NOT_LOADED",
      LOADING: "LOADING",
      LOADED: "LOADED",
      FAILED: "FAILED",
      AUTH_FAILURE: "AUTH_FAILURE",
    },
    ColorScheme: { LIGHT: "LIGHT", DARK: "DARK", FOLLOW_SYSTEM: "FOLLOW_SYSTEM" },
    APIProvider: ({ children }: { children: React.ReactNode }) =>
      React.createElement("div", { "data-testid": "api-provider" }, children),
    Map: ({
      children,
      onClick,
    }: {
      children?: React.ReactNode;
      onClick?: (e: {
        detail: {
          latLng: { lat: number; lng: number } | null;
          placeId?: string;
        };
        stop?: () => void;
      }) => void;
    }) => {
      mapsMock.lastMapClick = (lat: number, lng: number, placeId?: string) =>
        onClick?.({
          detail: { latLng: { lat, lng }, placeId },
          stop: () => {
            mapsMock.lastStopCallCount += 1;
          },
        });
      return React.createElement(
        "div",
        {
          "data-testid": "map",
          onClick: () =>
            onClick?.({
              detail: { latLng: { lat: 10, lng: 20 } },
              stop: () => {
                mapsMock.lastStopCallCount += 1;
              },
            }),
        },
        children,
      );
    },
    AdvancedMarker: ({
      onDragEnd,
      title,
    }: {
      onDragEnd?: (e: { latLng: { lat: () => number; lng: () => number } }) => void;
      title?: string;
    }) => {
      mapsMock.lastMarkerDragEnd = (lat: number, lng: number) =>
        onDragEnd?.({ latLng: { lat: () => lat, lng: () => lng } });
      return React.createElement("div", {
        "data-testid": "marker",
        "data-title": title,
      });
    },
    useApiLoadingStatus: () => mapsMock.statusValue,
    useMap: () => null,
    useMapsLibrary: (name: string) => {
      if (name === "places") return mapsMock.placesLibrary;
      if (name === "geocoding") return mapsMock.geocodingLibrary;
      return null;
    },
  };
});

import { LocationPicker } from "@/components/LocationPicker";
import { ThemeProvider } from "@/theme/ThemeContext";
import { render } from "@testing-library/react";

function renderPicker(props: Partial<Parameters<typeof LocationPicker>[0]> = {}) {
  const defaultProps = {
    value: { latitude: null, longitude: null, placeName: null },
    onPlacePick: vi.fn(),
    onCoordsChange: vi.fn(),
    onClear: vi.fn(),
    ...props,
  };
  return {
    ...render(
      <ThemeProvider>
        <LocationPicker {...defaultProps} />
      </ThemeProvider>,
    ),
    props: defaultProps,
  };
}

describe("LocationPicker", () => {
  beforeEach(() => {
    envMock.googleMapsApiKey = undefined;
    envMock.googleMapsMapId = undefined;
    envMock.googleMapsBiasOrigin = undefined;
    envMock.googleMapsBiasRadiusMeters = 200_000;
    envMock.googleMapsBiasRegionCodes = undefined;
    mapsMock.statusValue = "LOADED";
    mapsMock.placesLibrary = null;
    mapsMock.geocodingLibrary = null;
    mapsMock.lastMapClick = null;
    mapsMock.lastMarkerDragEnd = null;
    mapsMock.lastStopCallCount = 0;
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  it("renders the disabled-state hint when no API key is configured", () => {
    envMock.googleMapsApiKey = undefined;
    renderPicker();
    expect(
      screen.getByText(/VITE_GOOGLE_MAPS_API_KEY/i),
    ).toBeInTheDocument();
    expect(screen.queryByTestId("map")).not.toBeInTheDocument();
  });

  it("renders the loading skeleton while the SDK is loading", () => {
    envMock.googleMapsApiKey = "test-key";
    mapsMock.statusValue = "LOADING";
    renderPicker();
    expect(screen.queryByTestId("map")).not.toBeInTheDocument();
  });

  it("renders the failure state when the SDK auth fails", () => {
    envMock.googleMapsApiKey = "test-key";
    mapsMock.statusValue = "AUTH_FAILURE";
    const errorSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    renderPicker();
    expect(screen.getByText(/map unavailable/i)).toBeInTheDocument();
    expect(errorSpy).toHaveBeenCalled();
    errorSpy.mockRestore();
  });

  it("emits coordinates on map click when reverse geocode is unavailable", () => {
    envMock.googleMapsApiKey = "test-key";
    const onCoordsChange = vi.fn();
    renderPicker({ onCoordsChange });
    fireEvent.click(screen.getByTestId("map"));
    expect(onCoordsChange).toHaveBeenCalledWith(10, 20);
  });

  it("calls onPlacePick when reverse geocode succeeds on map click", async () => {
    envMock.googleMapsApiKey = "test-key";
    mapsMock.geocodingLibrary = {};
    const Geocoder = vi.fn().mockImplementation(() => ({
      geocode: vi.fn(
        (_req: unknown, cb: (r: unknown[], status: string) => void) => {
          cb(
            [
              {
                formatted_address: "Test St 1, Athens, Greece",
                types: ["restaurant", "food", "point_of_interest", "establishment"],
                address_components: [
                  { long_name: "Test Taverna", types: ["establishment"] },
                ],
              },
            ],
            "OK",
          );
        },
      ),
    }));
    vi.stubGlobal("google", {
      maps: {
        Geocoder,
        GeocoderStatus: { OK: "OK" },
      },
    });
    const onPlacePick = vi.fn();
    const onCoordsChange = vi.fn();
    renderPicker({ onPlacePick, onCoordsChange });
    fireEvent.click(screen.getByTestId("map"));
    await waitFor(() => expect(onPlacePick).toHaveBeenCalledTimes(1));
    expect(onCoordsChange).not.toHaveBeenCalled();
    expect(onPlacePick).toHaveBeenCalledWith(
      expect.objectContaining({
        lat: 10,
        lng: 20,
        placeName: "Test Taverna",
        category: "Restaurant",
      }),
    );
    expect(onPlacePick.mock.calls[0]![0]).not.toHaveProperty("subjectName");
    vi.unstubAllGlobals();
  });

  it("renders the marker, summary, Open-in-Maps link, and Clear button when a pin is set", async () => {
    envMock.googleMapsApiKey = "test-key";
    const onClear = vi.fn();
    renderPicker({
      value: { latitude: 37.5, longitude: 23.7, placeName: "Mama Roux" },
      onClear,
    });
    expect(screen.getByTestId("marker")).toBeInTheDocument();
    expect(screen.getByText(/mama roux/i)).toBeInTheDocument();
    expect(screen.getByText(/37\.500000, 23\.700000/)).toBeInTheDocument();
    const link = screen.getByRole("link", { name: /open in google maps/i });
    expect(link).toHaveAttribute(
      "href",
      "https://www.google.com/maps/search/?api=1&query=37.5%2C23.7",
    );
    expect(link).toHaveAttribute("target", "_blank");
    expect(link).toHaveAttribute("rel", expect.stringContaining("noopener"));
    await userEvent.click(screen.getByRole("button", { name: /clear location/i }));
    expect(onClear).toHaveBeenCalledTimes(1);
  });

  it("fetches the POI via Places API and calls onPlacePick when a placeId is on the click", async () => {
    envMock.googleMapsApiKey = "test-key";
    const fetchFields = vi.fn().mockResolvedValue({});
    const PlaceMock = vi
      .fn()
      .mockImplementation((opts: { id: string }) => ({
        id: opts.id,
        fetchFields,
        displayName: "National Archaeological Museum",
        formattedAddress: "28is Oktovriou 44, Athens, Greece",
        location: { lat: () => 37.989, lng: () => 23.732 },
        types: ["museum", "tourist_attraction", "point_of_interest"],
      }));
    mapsMock.placesLibrary = { Place: PlaceMock };
    const onPlacePick = vi.fn();
    const onCoordsChange = vi.fn();
    renderPicker({ onPlacePick, onCoordsChange });
    expect(mapsMock.lastMapClick).toBeTypeOf("function");
    mapsMock.lastMapClick!(37.99, 23.73, "place-abc");
    await waitFor(() => expect(onPlacePick).toHaveBeenCalledTimes(1));
    expect(PlaceMock).toHaveBeenCalledWith({ id: "place-abc" });
    expect(fetchFields).toHaveBeenCalledWith({
      fields: ["displayName", "formattedAddress", "location", "types", "id"],
    });
    expect(onCoordsChange).not.toHaveBeenCalled();
    expect(mapsMock.lastStopCallCount).toBe(1);
    expect(onPlacePick).toHaveBeenCalledWith(
      expect.objectContaining({
        lat: 37.989,
        lng: 23.732,
        placeName: "National Archaeological Museum",
        category: "Museum",
        placeId: "place-abc",
      }),
    );
    expect(onPlacePick.mock.calls[0]![0]).not.toHaveProperty("subjectName");
  });

  it("falls back to onCoordsChange when POI fetch fails", async () => {
    envMock.googleMapsApiKey = "test-key";
    const errSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    const PlaceMock = vi
      .fn()
      .mockImplementation((opts: { id: string }) => ({
        id: opts.id,
        fetchFields: vi.fn().mockRejectedValue(new Error("nope")),
      }));
    mapsMock.placesLibrary = { Place: PlaceMock };
    const onPlacePick = vi.fn();
    const onCoordsChange = vi.fn();
    renderPicker({ onPlacePick, onCoordsChange });
    mapsMock.lastMapClick!(37.99, 23.73, "place-broken");
    await waitFor(() => expect(onCoordsChange).toHaveBeenCalledWith(37.99, 23.73));
    expect(onPlacePick).not.toHaveBeenCalled();
    errSpy.mockRestore();
  });

  it("emits coordinates on marker drag end", () => {
    envMock.googleMapsApiKey = "test-key";
    const onCoordsChange = vi.fn();
    renderPicker({
      value: { latitude: 37.5, longitude: 23.7, placeName: null },
      onCoordsChange,
    });
    expect(mapsMock.lastMarkerDragEnd).toBeTypeOf("function");
    mapsMock.lastMarkerDragEnd!(38.1, 24.4);
    expect(onCoordsChange).toHaveBeenCalledWith(38.1, 24.4);
  });

  it("applies includedRegionCodes from env on autocomplete element", async () => {
    envMock.googleMapsApiKey = "test-key";
    envMock.googleMapsBiasRegionCodes = ["gr"];
    let appliedRegionCodes: string[] | undefined;
    const FakePlaceAutocompleteElement = vi.fn().mockImplementation(() => {
      const node = document.createElement("div") as HTMLDivElement & {
        includedRegionCodes?: string[];
      };
      Object.defineProperty(node, "includedRegionCodes", {
        configurable: true,
        set(value) {
          appliedRegionCodes = value;
        },
      });
      return node;
    });
    mapsMock.placesLibrary = { PlaceAutocompleteElement: FakePlaceAutocompleteElement };

    renderPicker();

    await waitFor(() => expect(appliedRegionCodes).toEqual(["gr"]));
  });

  it("uses explicit region codes prop over env defaults", async () => {
    envMock.googleMapsApiKey = "test-key";
    envMock.googleMapsBiasRegionCodes = ["gr"];
    let appliedRegionCodes: string[] | undefined;
    const FakePlaceAutocompleteElement = vi.fn().mockImplementation(() => {
      const node = document.createElement("div") as HTMLDivElement & {
        includedRegionCodes?: string[];
      };
      Object.defineProperty(node, "includedRegionCodes", {
        configurable: true,
        set(value) {
          appliedRegionCodes = value;
        },
      });
      return node;
    });
    mapsMock.placesLibrary = { PlaceAutocompleteElement: FakePlaceAutocompleteElement };

    renderPicker({ searchRegionCodes: ["cy"] });

    await waitFor(() => expect(appliedRegionCodes).toEqual(["cy"]));
  });

});
