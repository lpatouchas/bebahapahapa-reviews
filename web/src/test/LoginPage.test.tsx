import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi, type Mock } from "vitest";
import { Route, Routes } from "react-router-dom";

import { LoginPage } from "@/routes/LoginPage";
import { renderWithProviders } from "@/test/test-utils";
import { readSession } from "@/lib/token";
import type { LoginResponse } from "@/types/api";

interface ApiCall {
  status: number;
  body: unknown;
}

function mockFetchOnce(call: ApiCall): Mock {
  const fetchMock = vi.fn().mockResolvedValueOnce(
    new Response(JSON.stringify(call.body), {
      status: call.status,
      headers: { "Content-Type": "application/json" },
    }),
  );
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

describe("LoginPage", () => {
  const successResponse: LoginResponse = {
    access_token: "jwt-token",
    expires_at: new Date(Date.now() + 60_000).toISOString(),
    user: { id: "u-1", username: "alice", display_name: "Alice" },
  };

  it("logs in and stores the session on success", async () => {
    const fetchMock = mockFetchOnce({ status: 200, body: successResponse });

    renderWithProviders(
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/reviews" element={<div>Reviews page</div>} />
      </Routes>,
      { router: { initialEntries: ["/login"] } },
    );

    await userEvent.type(screen.getByLabelText(/email/i), "alice@example.com");
    await userEvent.type(screen.getByLabelText(/password/i), "secret123");
    await userEvent.click(screen.getByRole("button", { name: /sign in/i }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(await screen.findByText("Reviews page")).toBeInTheDocument();
    expect(readSession()?.accessToken).toBe("jwt-token");
  });

  it("shows the API error message on failure", async () => {
    mockFetchOnce({
      status: 401,
      body: { code: "UNAUTHORIZED", message: "invalid email or password" },
    });

    renderWithProviders(
      <Routes>
        <Route path="/login" element={<LoginPage />} />
      </Routes>,
      { router: { initialEntries: ["/login"] } },
    );

    await userEvent.type(screen.getByLabelText(/email/i), "alice@example.com");
    await userEvent.type(screen.getByLabelText(/password/i), "wrong");
    await userEvent.click(screen.getByRole("button", { name: /sign in/i }));

    expect(
      await screen.findByText(/invalid email or password/i),
    ).toBeInTheDocument();
    expect(readSession()).toBeNull();
  });

  it("rejects empty submissions client-side", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);

    renderWithProviders(
      <Routes>
        <Route path="/login" element={<LoginPage />} />
      </Routes>,
      { router: { initialEntries: ["/login"] } },
    );

    await userEvent.click(screen.getByRole("button", { name: /sign in/i }));

    expect(await screen.findByText(/enter a valid email/i)).toBeInTheDocument();
    expect(await screen.findByText(/password is required/i)).toBeInTheDocument();
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
