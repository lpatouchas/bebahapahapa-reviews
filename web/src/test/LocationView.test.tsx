import { render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const envMock = vi.hoisted(() => ({
  apiBaseUrl: "",
  isProduction: false,
  googleMapsApiKey: undefined as string | undefined,
  googleMapsMapId: undefined as string | undefined,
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
      defaultCenter,
    }: {
      children?: React.ReactNode;
      defaultCenter?: { lat: number; lng: number };
    }) =>
      React.createElement(
        "div",
        {
          "data-testid": "map",
          "data-center": defaultCenter
            ? `${defaultCenter.lat},${defaultCenter.lng}`
            : "",
        },
        children,
      ),
    AdvancedMarker: ({ title }: { title?: string }) =>
      React.createElement("div", {
        "data-testid": "marker",
        "data-title": title,
      }),
    useApiLoadingStatus: () => mapsMock.statusValue,
  };
});

import { LocationView } from "@/components/LocationView";
import { ThemeProvider } from "@/theme/ThemeContext";

function renderView(
  props: Partial<Parameters<typeof LocationView>[0]> = {},
) {
  const defaultProps = {
    latitude: 37.9838,
    longitude: 23.7275,
    placeName: "Acropolis",
    ...props,
  };
  return render(
    <ThemeProvider>
      <LocationView {...defaultProps} />
    </ThemeProvider>,
  );
}

describe("LocationView", () => {
  beforeEach(() => {
    envMock.googleMapsApiKey = undefined;
    envMock.googleMapsMapId = undefined;
    mapsMock.statusValue = "LOADED";
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  it("renders nothing when no API key is configured", () => {
    envMock.googleMapsApiKey = undefined;
    const { container } = renderView();
    expect(container).toBeEmptyDOMElement();
  });

  it("renders a loading skeleton while the SDK is loading", () => {
    envMock.googleMapsApiKey = "test-key";
    mapsMock.statusValue = "LOADING";
    renderView();
    expect(screen.queryByTestId("map")).not.toBeInTheDocument();
  });

  it("renders the failure state when the SDK auth fails", () => {
    envMock.googleMapsApiKey = "test-key";
    mapsMock.statusValue = "AUTH_FAILURE";
    const errorSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    renderView();
    expect(screen.getByText(/map unavailable/i)).toBeInTheDocument();
    expect(errorSpy).toHaveBeenCalled();
    errorSpy.mockRestore();
  });

  it("renders the map and marker centered on the supplied coords", () => {
    envMock.googleMapsApiKey = "test-key";
    renderView({ latitude: 37.5, longitude: 23.7, placeName: "Mama Roux" });
    const map = screen.getByTestId("map");
    expect(map).toHaveAttribute("data-center", "37.5,23.7");
    const marker = screen.getByTestId("marker");
    expect(marker).toHaveAttribute("data-title", "Mama Roux");
  });

  it("renders an Open in Google Maps link pointing at the coords", () => {
    envMock.googleMapsApiKey = "test-key";
    renderView({ latitude: 37.5, longitude: 23.7 });
    const link = screen.getByRole("link", { name: /open in google maps/i });
    expect(link).toHaveAttribute(
      "href",
      "https://www.google.com/maps/search/?api=1&query=37.5%2C23.7",
    );
    expect(link).toHaveAttribute("target", "_blank");
    expect(link).toHaveAttribute("rel", expect.stringContaining("noopener"));
  });

  it("falls back to a generic marker title when placeName is null", () => {
    envMock.googleMapsApiKey = "test-key";
    renderView({ placeName: null });
    expect(screen.getByTestId("marker")).toHaveAttribute(
      "data-title",
      "Review location",
    );
  });
});
