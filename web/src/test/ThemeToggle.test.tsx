import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { ThemeToggle } from "@/components/ThemeToggle";
import { renderWithProviders } from "@/test/test-utils";

describe("ThemeToggle", () => {
  it("defaults to light mode and flips to dark on click", async () => {
    renderWithProviders(<ThemeToggle />);

    expect(document.documentElement.classList.contains("dark")).toBe(false);
    expect(
      screen.getByRole("button", { name: /switch to dark mode/i }),
    ).toBeInTheDocument();

    await userEvent.click(
      screen.getByRole("button", { name: /switch to dark mode/i }),
    );

    expect(document.documentElement.classList.contains("dark")).toBe(true);
    expect(window.localStorage.getItem("bebahapahapa.theme")).toBe("dark");
    expect(
      screen.getByRole("button", { name: /switch to light mode/i }),
    ).toBeInTheDocument();
  });

  it("hydrates from localStorage when dark is stored", async () => {
    window.localStorage.setItem("bebahapahapa.theme", "dark");
    renderWithProviders(<ThemeToggle />);

    expect(document.documentElement.classList.contains("dark")).toBe(true);

    await userEvent.click(
      screen.getByRole("button", { name: /switch to light mode/i }),
    );

    expect(document.documentElement.classList.contains("dark")).toBe(false);
    expect(window.localStorage.getItem("bebahapahapa.theme")).toBe("light");
  });
});
