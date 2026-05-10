import { describe, expect, it } from "vitest";

import { prettyLabelForUrl, openLinkLabelForSubject } from "./uriLabels";

describe("prettyLabelForUrl", () => {
  it('returns "Open URL" for malformed input', () => {
    expect(prettyLabelForUrl("not a url")).toBe("Open URL");
    expect(prettyLabelForUrl("")).toBe("Open URL");
  });

  it("maps known media hosts to friendly labels", () => {
    expect(prettyLabelForUrl("https://www.imdb.com/title/tt0133093/")).toBe("Open on IMDB");
    expect(prettyLabelForUrl("https://imdb.com/title/tt0133093")).toBe("Open on IMDB");
    expect(prettyLabelForUrl("https://www.themoviedb.org/movie/603-the-matrix")).toBe(
      "Open on TMDB",
    );
    expect(prettyLabelForUrl("https://open.spotify.com/track/abc")).toBe("Open on Spotify");
    expect(prettyLabelForUrl("https://en.wikipedia.org/wiki/Matrix")).toBe("Open on Wikipedia");
  });

  it('falls back to "Open URL" for unknown hosts', () => {
    expect(prettyLabelForUrl("https://example.com/foo")).toBe("Open URL");
    expect(prettyLabelForUrl("https://unknown.example/path")).toBe("Open URL");
  });
});

describe("openLinkLabelForSubject", () => {
  it("uses Google Maps label for place subjects", () => {
    expect(openLinkLabelForSubject("place", "https://www.google.com/maps?q=1")).toBe(
      "Open in Google Maps",
    );
  });

  it("delegates to prettyLabelForUrl for media subjects", () => {
    expect(
      openLinkLabelForSubject("media", "https://www.imdb.com/title/tt0034583/"),
    ).toBe("Open on IMDB");
  });
});
