import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";

import type { LocationPickerProps, PlaceSelection } from "@/components/LocationPicker";

const pickerHandle = vi.hoisted(() => ({
  current: null as (LocationPickerProps & { _present: true }) | null,
}));

vi.mock("@/components/LocationPicker", async () => {
  const React = await import("react");
  function MockLocationPicker(props: LocationPickerProps) {
    pickerHandle.current = { ...props, _present: true };
    return React.createElement("div", { "data-testid": "location-picker-mock" });
  }
  return { LocationPicker: MockLocationPicker };
});

import { SubjectPicker } from "@/components/SubjectPicker";
import type { SubjectInput } from "@/types/api";
import { renderWithProviders } from "@/test/test-utils";

const bias = {
  searchOrigin: { lat: 37.9, lng: 23.7 } as const,
  searchRegionCodes: ["gr"],
};

function StatefulSubjectPicker({ initial }: { initial: SubjectInput }) {
  const [value, setValue] = useState<SubjectInput>(initial);
  return (
    <>
      <SubjectPicker {...bias} value={value} onChange={setValue} />
      <span data-testid="subject-type-dump">{value.type}</span>
    </>
  );
}

describe("SubjectPicker", () => {
  it("shows Place as the active tab by default", () => {
    const onChange = vi.fn();
    const value: SubjectInput = {
      type: "place",
      display_name: "",
      category: "",
    };
    renderWithProviders(<SubjectPicker {...bias} value={value} onChange={onChange} />);
    expect(screen.getByRole("tab", { name: /^place$/i })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    expect(screen.getByRole("tab", { name: /^media$/i })).toHaveAttribute(
      "aria-selected",
      "false",
    );
  });

  it("activates Media tab when value.type is media", () => {
    const onChange = vi.fn();
    const value: SubjectInput = {
      type: "media",
      display_name: "Casablanca",
      category: "",
      external_ref: { provider: "uri", external_id: "https://www.imdb.com/title/tt0034583/" },
    };
    renderWithProviders(<SubjectPicker {...bias} value={value} onChange={onChange} />);
    expect(screen.getByRole("tab", { name: /^media$/i })).toHaveAttribute(
      "aria-selected",
      "true",
    );
  });

  it("switches to Media tab and clears to a media-shaped SubjectInput", async () => {
    renderWithProviders(
      <StatefulSubjectPicker initial={{ type: "place", display_name: "", category: "" }} />,
    );

    await userEvent.click(screen.getByRole("tab", { name: /^media$/i }));

    expect(screen.getByTestId("subject-type-dump")).toHaveTextContent("media");
    expect(screen.getByLabelText(/^link url$/i)).toHaveValue("");
    expect(screen.getByLabelText(/^title$/i)).toHaveValue("");
  });

  it("types uri external_ref and title on Media tab", async () => {
    renderWithProviders(
      <StatefulSubjectPicker
        initial={{ type: "media", display_name: "", category: "", media: {} }}
      />,
    );

    await userEvent.type(
      screen.getByLabelText(/^link url$/i),
      "https://www.imdb.com/title/tt0133093/",
    );
    await userEvent.type(screen.getByLabelText(/^title$/i), "The Matrix");

    expect(screen.getByLabelText(/^link url$/i)).toHaveValue(
      "https://www.imdb.com/title/tt0133093/",
    );
    expect(screen.getByLabelText(/^title$/i)).toHaveValue("The Matrix");
  });

  it("supports free-form media title without URL", async () => {
    renderWithProviders(
      <StatefulSubjectPicker
        initial={{ type: "media", display_name: "", category: "", media: {} }}
      />,
    );

    await userEvent.type(screen.getByLabelText(/^title$/i), "Untitled podcast episode");

    expect(screen.getByLabelText(/^link url$/i)).toHaveValue("");
    expect(screen.getByLabelText(/^title$/i)).toHaveValue("Untitled podcast episode");
  });

  it("emits SubjectInput with google_maps external_ref when pick includes placeId", () => {
    const onChange = vi.fn();
    const value: SubjectInput = {
      type: "place",
      display_name: "",
      category: "",
    };
    renderWithProviders(<SubjectPicker {...bias} value={value} onChange={onChange} />);
    const selection: PlaceSelection = {
      lat: 37.98,
      lng: 23.72,
      placeName: "Museum",
      category: "Museum",
      placeId: "ChIJmuseum",
    };
    act(() => pickerHandle.current!.onPlacePick(selection));
    expect(onChange).toHaveBeenCalledWith(
      expect.objectContaining({
        type: "place",
        display_name: "Museum",
        category: "Museum",
        external_ref: { provider: "google_maps", external_id: "ChIJmuseum" },
        place: { latitude: 37.98, longitude: 23.72 },
      }),
    );
  });

  it("emits SubjectInput without external_ref when pick has coordinates but no placeId", () => {
    const onChange = vi.fn();
    const value: SubjectInput = {
      type: "place",
      display_name: "",
      category: "",
    };
    renderWithProviders(<SubjectPicker {...bias} value={value} onChange={onChange} />);
    const selection: PlaceSelection = {
      lat: 10,
      lng: 20,
      placeName: "Somewhere",
      category: "Restaurant",
    };
    act(() => pickerHandle.current!.onPlacePick(selection));
    expect(onChange).toHaveBeenCalledWith(
      expect.objectContaining({
        type: "place",
        external_ref: undefined,
        place: { latitude: 10, longitude: 20 },
      }),
    );
    const payload = onChange.mock.calls[0]![0] as SubjectInput;
    expect(payload.external_ref).toBeUndefined();
  });

  it("passes search bias props through to LocationPicker", () => {
    const onChange = vi.fn();
    const value: SubjectInput = { type: "place", display_name: "", category: "" };
    renderWithProviders(<SubjectPicker {...bias} value={value} onChange={onChange} />);
    expect(pickerHandle.current?.searchOrigin).toEqual({ lat: 37.9, lng: 23.7 });
    expect(pickerHandle.current?.searchRegionCodes).toEqual(["gr"]);
  });
});
