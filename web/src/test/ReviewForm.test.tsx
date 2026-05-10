import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import type {
  LocationPickerProps,
  PlaceSelection,
} from "@/components/LocationPicker";

const pickerHandle = vi.hoisted(() => ({
  current: null as (LocationPickerProps & { _present: true }) | null,
}));

vi.mock("@/components/LocationPicker", async () => {
  const React = await import("react");
  function MockLocationPicker(props: LocationPickerProps) {
    pickerHandle.current = { ...props, _present: true };
    return React.createElement(
      "div",
      { "data-testid": "location-picker" },
      `pin: ${props.value.latitude ?? "null"}, ${props.value.longitude ?? "null"}`,
    );
  }
  return { LocationPicker: MockLocationPicker };
});

import { ReviewForm } from "@/components/ReviewForm";
import { renderWithProviders } from "@/test/test-utils";
import type { CreateReviewRequest } from "@/types/api";

async function fillRequiredFields() {
  await userEvent.clear(screen.getByLabelText(/what you're reviewing/i));
  await userEvent.type(screen.getByLabelText(/what you're reviewing/i), "Mama Roux");
  await userEvent.clear(screen.getByLabelText(/^category$/i));
  await userEvent.type(screen.getByLabelText(/^category$/i), "Restaurant");
  await userEvent.clear(screen.getByLabelText(/^comment$/i));
  await userEvent.type(screen.getByLabelText(/^comment$/i), "Great food.");
}

describe("ReviewForm", () => {
  it("submits subject without coordinates when no location is picked", async () => {
    const onSubmit = vi.fn<(values: CreateReviewRequest) => Promise<void>>(
      async () => {},
    );
    renderWithProviders(<ReviewForm submitLabel="Post" onSubmit={onSubmit} />);
    expect(screen.getByTestId("location-picker")).toBeInTheDocument();

    await fillRequiredFields();
    await userEvent.click(screen.getByRole("button", { name: /post/i }));

    expect(onSubmit).toHaveBeenCalledTimes(1);
    expect(onSubmit).toHaveBeenCalledWith({
      rating: 4,
      comment: "Great food.",
      subject: {
        type: "place",
        display_name: "Mama Roux",
        category: "Restaurant",
      },
    });
  });

  it("maps place pick into subject; display name comes from the map when Subject text is empty", async () => {
    const onSubmit = vi.fn<(values: CreateReviewRequest) => Promise<void>>(
      async () => {},
    );
    renderWithProviders(<ReviewForm submitLabel="Post" onSubmit={onSubmit} />);

    await fillRequiredFields();

    expect(pickerHandle.current).not.toBeNull();
    const selection: PlaceSelection = {
      lat: 37.9838,
      lng: 23.7275,
      placeName: "Mama Roux",
      category: "Restaurant",
    };
    act(() => pickerHandle.current!.onPlacePick(selection));

    expect(screen.getByLabelText(/what you're reviewing/i)).toHaveValue("Mama Roux");

    await userEvent.click(screen.getByRole("button", { name: /post/i }));

    expect(onSubmit).toHaveBeenCalledTimes(1);
    expect(onSubmit).toHaveBeenCalledWith({
      rating: 4,
      comment: "Great food.",
      subject: {
        type: "place",
        display_name: "Mama Roux",
        category: "Restaurant",
        place: { latitude: 37.9838, longitude: 23.7275 },
      },
    });
  });

  it("clears coordinates on clear but keeps display name from the last pick", async () => {
    const onSubmit = vi.fn<(values: CreateReviewRequest) => Promise<void>>(
      async () => {},
    );
    renderWithProviders(<ReviewForm submitLabel="Post" onSubmit={onSubmit} />);

    expect(pickerHandle.current).not.toBeNull();
    act(() =>
      pickerHandle.current!.onPlacePick({
        lat: 1.5,
        lng: 2.5,
        placeName: "Somewhere",
        category: "Restaurant",
      }),
    );
    await waitFor(() =>
      expect(screen.getByLabelText(/what you're reviewing/i)).toHaveValue("Somewhere"),
    );

    await userEvent.clear(screen.getByLabelText(/^comment$/i));
    await userEvent.type(screen.getByLabelText(/^comment$/i), "Great food.");

    act(() => pickerHandle.current!.onClear());

    await userEvent.click(screen.getByRole("button", { name: /post/i }));

    expect(onSubmit).toHaveBeenCalledTimes(1);
    const payload = onSubmit.mock.calls[0]![0];
    expect(payload.subject.place).toBeUndefined();
    expect(payload.subject.display_name).toBe("Somewhere");
  });

  it("emits coordinate-only map updates without external_ref", async () => {
    const onSubmit = vi.fn<(values: CreateReviewRequest) => Promise<void>>(
      async () => {},
    );
    renderWithProviders(<ReviewForm submitLabel="Post" onSubmit={onSubmit} />);
    await fillRequiredFields();

    expect(pickerHandle.current).not.toBeNull();
    act(() => pickerHandle.current!.onCoordsChange(10.25, -20.5));

    await userEvent.click(screen.getByRole("button", { name: /post/i }));
    expect(onSubmit).toHaveBeenCalledWith({
      rating: 4,
      comment: "Great food.",
      subject: {
        type: "place",
        display_name: "Mama Roux",
        category: "Restaurant",
        place: { latitude: 10.25, longitude: -20.5 },
      },
    });
    expect(onSubmit.mock.calls[0]![0].subject.external_ref).toBeUndefined();
  });

  it("decodes html entities in defaults and map place selection", async () => {
    const onSubmit = vi.fn<(values: CreateReviewRequest) => Promise<void>>(
      async () => {},
    );
    renderWithProviders(
      <ReviewForm
        submitLabel="Save"
        onSubmit={onSubmit}
        defaultValues={{
          subject: {
            type: "place",
            display_name: "Tzitzikas &amp; Mermigas",
            category: "Food &amp; Drink",
            place: undefined,
          },
          rating: 4,
          comment: "there&#39;s good food",
        }}
      />,
    );

    expect(screen.getByLabelText(/what you're reviewing/i)).toHaveValue("Tzitzikas & Mermigas");
    expect(screen.getByLabelText(/^category$/i)).toHaveValue("Food & Drink");
    expect(screen.getByLabelText(/^comment$/i)).toHaveValue("there's good food");

    expect(pickerHandle.current).not.toBeNull();
    act(() =>
      pickerHandle.current!.onPlacePick({
        lat: 37.98,
        lng: 23.72,
        placeName: "Foo &amp; Bar",
      }),
    );

    await userEvent.click(screen.getByRole("button", { name: /save/i }));
    expect(onSubmit).toHaveBeenCalledWith({
      rating: 4,
      comment: "there's good food",
      subject: {
        type: "place",
        display_name: "Foo & Bar",
        category: "Food & Drink",
        place: { latitude: 37.98, longitude: 23.72 },
      },
    });
  });

  it("round-trips edit defaults from hydrated review.subject", async () => {
    const onSubmit = vi.fn<(values: CreateReviewRequest) => Promise<void>>(
      async () => {},
    );
    renderWithProviders(
      <ReviewForm
        submitLabel="Save"
        onSubmit={onSubmit}
        defaultValues={{
          subject: {
            type: "place",
            display_name: "Musée",
            category: "Museum",
            external_ref: { provider: "google_maps", external_id: "ChIabc" },
            place: { latitude: 48.86, longitude: 2.35 },
          },
          rating: 4.5,
          comment: "Worth it",
        }}
      />,
    );
    expect(screen.getByLabelText(/what you're reviewing/i)).toHaveValue("Musée");
    await userEvent.clear(screen.getByLabelText(/what you're reviewing/i));
    await userEvent.type(screen.getByLabelText(/what you're reviewing/i), "Louvre");
    await userEvent.click(screen.getByRole("button", { name: /save/i }));
    expect(onSubmit).toHaveBeenCalledWith({
      rating: 4.5,
      comment: "Worth it",
      subject: {
        type: "place",
        display_name: "Louvre",
        category: "Museum",
        external_ref: { provider: "google_maps", external_id: "ChIabc" },
        place: { latitude: 48.86, longitude: 2.35 },
      },
    });
  });

  it("submits a media subject with uri external_ref and title", async () => {
    const onSubmit = vi.fn<(values: CreateReviewRequest) => Promise<void>>(
      async () => {},
    );
    renderWithProviders(<ReviewForm submitLabel="Post" onSubmit={onSubmit} />);

    await userEvent.click(screen.getByRole("tab", { name: /^media$/i }));
    await userEvent.type(
      screen.getByLabelText(/^link url$/i),
      "https://www.imdb.com/title/tt0133093/",
    );
    await userEvent.type(screen.getByLabelText(/^title$/i), "The Matrix");
    await userEvent.clear(screen.getByLabelText(/^comment$/i));
    await userEvent.type(screen.getByLabelText(/^comment$/i), "Mind blowing.");

    await userEvent.click(screen.getByRole("button", { name: /post/i }));

    expect(onSubmit).toHaveBeenCalledWith({
      rating: 4,
      comment: "Mind blowing.",
      subject: {
        type: "media",
        display_name: "The Matrix",
        category: "",
        external_ref: {
          provider: "uri",
          external_id: "https://www.imdb.com/title/tt0133093/",
        },
      },
    });
  });
});
