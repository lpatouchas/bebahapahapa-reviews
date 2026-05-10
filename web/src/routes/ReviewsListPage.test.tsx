import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi, type Mock } from "vitest";
import { Route, Routes } from "react-router-dom";

import { ReviewsListPage } from "@/routes/ReviewsListPage";
import { renderWithProviders } from "@/test/test-utils";
import type { PaginatedResponse, ReviewResponse } from "@/types/api";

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

describe("ReviewsListPage", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  const emptyPage: PaginatedResponse<ReviewResponse> = {
    items: [],
    total: 0,
    page: 1,
    per_page: 10,
    total_pages: 0,
  };

  it("passes subject_id from the URL to the reviews API", async () => {
    const sid = "550e8400-e29b-41d4-a716-446655440000";
    const fetchMock = createApiFetchMock((url) => {
      const u = new URL(url, "http://localhost");
      if (u.pathname === "/api/v1/reviews" && u.searchParams.get("subject_id") === sid) {
        return jsonResponse(emptyPage);
      }
      return undefined;
    });
    vi.stubGlobal("fetch", fetchMock);

    renderWithProviders(
      <Routes>
        <Route path="/reviews" element={<ReviewsListPage />} />
      </Routes>,
      { router: { initialEntries: [`/reviews?subject_id=${sid}`] } },
    );

    await waitFor(() => expect(fetchMock).toHaveBeenCalled());
    const matched = fetchMock.mock.calls.some(([input]) => {
      const url = typeof input === "string" ? input : (input as Request).url;
      return url.includes("subject_id=") && url.includes(sid);
    });
    expect(matched).toBe(true);
  });

  it("clears subject_id from the URL when leaving subject-scoped view", async () => {
    const sid = "550e8400-e29b-41d4-a716-446655440000";
    const fetchMock = createApiFetchMock((url) => {
      const u = new URL(url, "http://localhost");
      if (u.pathname !== "/api/v1/reviews") return undefined;
      return jsonResponse(emptyPage);
    });
    vi.stubGlobal("fetch", fetchMock);

    renderWithProviders(
      <Routes>
        <Route path="/reviews" element={<ReviewsListPage />} />
      </Routes>,
      { router: { initialEntries: [`/reviews?subject_id=${sid}`] } },
    );

    await screen.findByText(/filtered to one subject/i);

    const clear = screen.getByRole("button", { name: /leave subject filter/i });
    await userEvent.click(clear);

    await waitFor(() => {
      expect(screen.queryByText(/filtered to one subject/i)).not.toBeInTheDocument();
    });
  });
});
