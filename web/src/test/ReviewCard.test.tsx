import { screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";

import { ReviewCard } from "@/components/ReviewCard";
import { writeSession } from "@/lib/token";
import { renderWithProviders } from "@/test/test-utils";
import type { ReviewResponse, Subject } from "@/types/api";

function mkSubject(over: Partial<Subject> & Pick<Subject, "id" | "display_name" | "category">): Subject {
  return {
    type: "place",
    attributes: {},
    created_at: "2026-05-06T08:00:00Z",
    updated_at: "2026-05-06T08:00:00Z",
    ...over,
  };
}

const baseReview: ReviewResponse = {
  id: "r-1",
  user_id: "user-1",
  subject_id: "sub-base",
  rating: 4.5,
  comment: "Great espresso and cozy space.",
  metadata: null,
  created_at: "2026-05-06T08:00:00Z",
  updated_at: "2026-05-06T08:00:00Z",
  subject_reviews_total: 1,
  subject: mkSubject({
    id: "sub-base",
    display_name: "Best Coffee Spot",
    category: "Coffee",
  }),
};

describe("ReviewCard", () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  it("shows owner badge for reviews authored by current user", async () => {
    writeSession({
      accessToken: "token",
      expiresAt: "2099-01-01T00:00:00Z",
      user: { id: "user-1", username: "alice", display_name: "Alice" },
    });

    renderWithProviders(<ReviewCard review={baseReview} authorDisplayName="Alice" />);

    expect(await screen.findByText("Your review")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Alice" })).toBeInTheDocument();
  });

  it("hides owner badge for reviews from other users", () => {
    writeSession({
      accessToken: "token",
      expiresAt: "2099-01-01T00:00:00Z",
      user: { id: "user-2", username: "bob", display_name: "Bob" },
    });

    renderWithProviders(<ReviewCard review={baseReview} authorDisplayName="Alice" />);

    expect(screen.queryByText("Your review")).not.toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Alice" })).toBeInTheDocument();
  });

  it("decodes html entities in rendered review fields", () => {
    renderWithProviders(
      <ReviewCard
        review={{
          ...baseReview,
          subject: mkSubject({
            id: "sub-base",
            display_name: "Tzitzikas &amp; Mermigas",
            category: "Food &amp; Drink",
            attributes: { address: "Athens &amp; Center" },
          }),
          comment: "there&#39;s always a table",
        }}
        authorDisplayName="Alice"
      />,
    );

    expect(
      screen.getByRole("link", { name: "Tzitzikas & Mermigas" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Food & Drink")).toBeInTheDocument();
    expect(screen.getByText("there's always a table")).toBeInTheDocument();
    expect(screen.getByText("Athens & Center")).toBeInTheDocument();
  });

  it("shows MapPin for place subjects and Film for media subjects", () => {
    const { container: placeContainer, unmount: u1 } = renderWithProviders(
      <ReviewCard
        review={{
          ...baseReview,
          subject_id: "sub-p",
          subject: mkSubject({
            id: "sub-p",
            display_name: "Cafe",
            category: "Coffee",
          }),
        }}
        authorDisplayName="Alice"
      />,
    );
    expect(placeContainer.querySelector('[data-testid="subject-type-icon"]')).toHaveAttribute(
      "data-icon",
      "place",
    );
    u1();

    const { container: mediaContainer } = renderWithProviders(
      <ReviewCard
        review={{
          ...baseReview,
          subject_id: "sub-m",
          subject: {
            id: "sub-m",
            type: "media",
            display_name: "A Film",
            category: "Movie",
            attributes: {},
            created_at: "2026-05-06T08:00:00Z",
            updated_at: "2026-05-06T08:00:00Z",
          },
        }}
        authorDisplayName="Alice"
      />,
    );
    expect(mediaContainer.querySelector('[data-testid="subject-type-icon"]')).toHaveAttribute(
      "data-icon",
      "media",
    );
  });

  it("shows +N more link when multiple reviews share the subject", () => {
    renderWithProviders(
      <ReviewCard
        review={{
          ...baseReview,
          subject_id: "550e8400-e29b-41d4-a716-446655440000",
          subject_reviews_total: 3,
          subject: mkSubject({
            id: "550e8400-e29b-41d4-a716-446655440000",
            display_name: "Shared Spot",
            category: "Food",
          }),
        }}
        authorDisplayName="Alice"
      />,
    );

    const more = screen.getByRole("link", { name: "+2 more" });
    expect(more).toHaveAttribute(
      "href",
      "/reviews?subject_id=550e8400-e29b-41d4-a716-446655440000",
    );
  });
});
