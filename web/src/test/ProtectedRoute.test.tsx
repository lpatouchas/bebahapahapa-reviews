import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Route, Routes } from "react-router-dom";

import { ProtectedRoute } from "@/auth/ProtectedRoute";
import { renderWithProviders } from "@/test/test-utils";
import { writeSession } from "@/lib/token";

interface Case {
  name: string;
  initialEntry: string;
  setup?: () => void;
  expected: { found: string; missing?: string };
}

const cases: Case[] = [
  {
    name: "redirects unauthenticated users to login",
    initialEntry: "/reviews",
    expected: { found: "Login page", missing: "Reviews page" },
  },
  {
    name: "renders protected children when a session exists",
    initialEntry: "/reviews",
    setup: () => {
      writeSession({
        accessToken: "test-token",
        expiresAt: new Date(Date.now() + 60_000).toISOString(),
        user: { id: "u-1", username: "alice", display_name: "Alice" },
      });
    },
    expected: { found: "Reviews page", missing: "Login page" },
  },
];

describe("ProtectedRoute", () => {
  it.each(cases)("$name", ({ initialEntry, setup, expected }) => {
    setup?.();
    renderWithProviders(
      <Routes>
        <Route path="/login" element={<div>Login page</div>} />
        <Route
          path="/reviews"
          element={
            <ProtectedRoute>
              <div>Reviews page</div>
            </ProtectedRoute>
          }
        />
      </Routes>,
      { router: { initialEntries: [initialEntry] } },
    );

    expect(screen.getByText(expected.found)).toBeInTheDocument();
    if (expected.missing) {
      expect(screen.queryByText(expected.missing)).not.toBeInTheDocument();
    }
  });
});
