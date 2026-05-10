import { screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi, type Mock } from "vitest";
import { Route, Routes } from "react-router-dom";

import { ReviewDetailPage } from "@/routes/ReviewDetailPage";
import { renderWithProviders } from "@/test/test-utils";
import type { PaginatedResponse, ReviewResponse, UserResponse } from "@/types/api";

vi.mock("@/components/MapsApiProvider", () => ({
  MapsApiProvider: ({ children }: { children: React.ReactNode }) => <>{children}</>,
}));

vi.mock("@/components/LocationView", () => ({
  LocationView: () => <div data-testid="location-view-stub" />,
}));

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function createApiFetchMock(handler: (url: string) => Response | undefined): Mock {
  return vi.fn((input: RequestInfo) => {
    const url = typeof input === "string" ? input : input.url;
    const res = handler(url);
    if (!res) {
      return Promise.resolve(new Response(`unmocked: ${url}`, { status: 599 }));
    }
    return Promise.resolve(res);
  });
}

describe("ReviewDetailPage", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  const author: UserResponse = {
    id: "user-1",
    username: "alice",
    email: "a@example.com",
    display_name: "Alice",
  };

  it("shows Open in Google Maps when subject has provider_url (place)", async () => {
    const review: ReviewResponse = {
      id: "rev-1",
      user_id: "user-1",
      rating: 4,
      comment: "Nice",
      subject_id: "sub-1",
      subject_reviews_total: 2,
      subject: {
        id: "sub-1",
        type: "place",
        display_name: "Mama Roux",
        category: "Restaurant",
        attributes: { latitude: 37.9, longitude: 23.7 },
        provider_url: "https://www.google.com/maps/search/?api=1&query=37.9%2C23.7",
        created_at: "2026-05-06T08:00:00Z",
        updated_at: "2026-05-06T08:00:00Z",
      },
      created_at: "2026-05-06T08:00:00Z",
      updated_at: "2026-05-06T08:00:00Z",
    };

    const other: ReviewResponse = {
      ...review,
      id: "rev-2",
      comment: "Also good",
      subject_reviews_total: 2,
    };

    const listPayload: PaginatedResponse<ReviewResponse> = {
      items: [other],
      total: 1,
      page: 1,
      per_page: 10,
      total_pages: 1,
    };

    const fetchMock = createApiFetchMock((url) => {
      const u = new URL(url, "http://localhost");
      if (u.pathname === "/api/v1/reviews/rev-1") return jsonResponse(review);
      if (u.pathname === "/api/v1/users/user-1") return jsonResponse(author);
      if (
        u.pathname === "/api/v1/reviews" &&
        u.searchParams.get("subject_id") === "sub-1" &&
        u.searchParams.get("exclude_review_id") === "rev-1"
      ) {
        return jsonResponse(listPayload);
      }
      return undefined;
    });
    vi.stubGlobal("fetch", fetchMock);

    renderWithProviders(
      <Routes>
        <Route path="/reviews/:id" element={<ReviewDetailPage />} />
      </Routes>,
      { router: { initialEntries: ["/reviews/rev-1"] } },
    );

    const mapsLink = await screen.findByRole("link", { name: /open in google maps/i });
    expect(mapsLink).toHaveAttribute("href", review.subject!.provider_url!);
    expect(mapsLink).toHaveAttribute("target", "_blank");
    expect(mapsLink).toHaveAttribute("rel", "noopener noreferrer");

    expect(await screen.findByText(/all reviews for this place/i)).toBeInTheDocument();
    const sibling = await screen.findByRole("link", { name: "Mama Roux" });
    expect(sibling).toHaveAttribute("href", "/reviews/rev-2");
  });

  it("uses pretty label for media-style provider_url and skips grouped list when only one review", async () => {
    const review: ReviewResponse = {
      id: "rev-m",
      user_id: "user-1",
      rating: 5,
      comment: "Classic",
      subject_id: "sub-m",
      subject_reviews_total: 1,
      subject: {
        id: "sub-m",
        type: "media",
        display_name: "Casablanca",
        category: "Movie",
        attributes: {},
        provider_url: "https://www.imdb.com/title/tt0034583/",
        created_at: "2026-05-06T08:00:00Z",
        updated_at: "2026-05-06T08:00:00Z",
      },
      created_at: "2026-05-06T08:00:00Z",
      updated_at: "2026-05-06T08:00:00Z",
    };

    const fetchMock = createApiFetchMock((url) => {
      const u = new URL(url, "http://localhost");
      if (u.pathname === "/api/v1/reviews/rev-m") return jsonResponse(review);
      if (u.pathname === "/api/v1/users/user-1") return jsonResponse(author);
      return undefined;
    });
    vi.stubGlobal("fetch", fetchMock);

    renderWithProviders(
      <Routes>
        <Route path="/reviews/:id" element={<ReviewDetailPage />} />
      </Routes>,
      { router: { initialEntries: ["/reviews/rev-m"] } },
    );

    expect(await screen.findByRole("link", { name: /open on imdb/i })).toHaveAttribute(
      "href",
      review.subject.provider_url!,
    );
    expect(screen.getByTestId("subject-provider-link")).toHaveAttribute(
      "href",
      review.subject.provider_url!,
    );
    expect(screen.queryByTestId("location-view-stub")).not.toBeInTheDocument();
    expect(screen.queryByText(/all reviews for this place/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/all reviews for this media/i)).not.toBeInTheDocument();
  });
});
