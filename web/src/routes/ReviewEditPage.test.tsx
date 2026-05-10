import { waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi, type Mock } from "vitest";
import { Route, Routes } from "react-router-dom";

import { ReviewEditPage } from "@/routes/ReviewEditPage";
import { writeSession } from "@/lib/token";
import { renderWithProviders } from "@/test/test-utils";
import type { ReviewResponse } from "@/types/api";

vi.mock("@/components/MapsApiProvider", () => ({
  MapsApiProvider: ({ children }: { children: React.ReactNode }) => <>{children}</>,
}));

const reviewFormPropsSpy = vi.fn();

vi.mock("@/components/ReviewForm", () => ({
  ReviewForm: (props: Record<string, unknown>) => {
    reviewFormPropsSpy(props);
    return <div data-testid="review-form-stub" />;
  },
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

describe("ReviewEditPage", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    reviewFormPropsSpy.mockClear();
  });

  it("passes defaultValues from hydrated review.subject into ReviewForm", async () => {
    writeSession({
      accessToken: "t",
      expiresAt: "2099-01-01T00:00:00Z",
      user: { id: "user-1", username: "alice", display_name: "Alice" },
    });

    const review: ReviewResponse = {
      id: "rev-e",
      user_id: "user-1",
      rating: 4.5,
      comment: "Great",
      subject_id: "sub-e",
      subject_reviews_total: 1,
      subject: {
        id: "sub-e",
        type: "place",
        display_name: "Subject &amp; Name",
        category: "Café",
        attributes: { latitude: 40.1, longitude: -74.2 },
        created_at: "2026-05-06T08:00:00Z",
        updated_at: "2026-05-06T08:00:00Z",
      },
      created_at: "2026-05-06T08:00:00Z",
      updated_at: "2026-05-06T08:00:00Z",
    };

    const fetchMock = createApiFetchMock((url) => {
      const u = new URL(url, "http://localhost");
      if (u.pathname === "/api/v1/reviews/rev-e") return jsonResponse(review);
      return undefined;
    });
    vi.stubGlobal("fetch", fetchMock);

    renderWithProviders(
      <Routes>
        <Route path="/reviews/:id/edit" element={<ReviewEditPage />} />
      </Routes>,
      { router: { initialEntries: ["/reviews/rev-e/edit"] } },
    );

    await waitFor(() => expect(reviewFormPropsSpy).toHaveBeenCalled());
    const props = reviewFormPropsSpy.mock.calls[0][0] as {
      defaultValues: { subject: { display_name: string; category: string } };
    };
    expect(props.defaultValues.subject.display_name).toBe("Subject & Name");
    expect(props.defaultValues.subject.category).toBe("Café");
  });
});
