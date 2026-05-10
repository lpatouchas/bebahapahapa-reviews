const HOST_LABELS: Record<string, string> = {
  "imdb.com": "Open on IMDB",
  "themoviedb.org": "Open on TMDB",
  "open.spotify.com": "Open on Spotify",
};

function normalizedHost(hostname: string): string {
  const h = hostname.trim().toLowerCase();
  return h.startsWith("www.") ? h.slice(4) : h;
}

/** Human-friendly CTA label for opening a `uri` subject URL in a new tab. */
export function prettyLabelForUrl(url: string): string {
  let host: string;
  try {
    host = normalizedHost(new URL(url.trim()).hostname);
  } catch {
    return "Open URL";
  }
  const direct = HOST_LABELS[host];
  if (direct) return direct;
  if (host === "wikipedia.org" || host.endsWith(".wikipedia.org")) {
    return "Open on Wikipedia";
  }
  return "Open URL";
}

/** CTA for `subject.provider_url` on review detail (place vs URI-backed media). */
export function openLinkLabelForSubject(
  subjectType: string,
  providerUrl: string | null | undefined,
): string {
  if (!providerUrl?.trim()) return "Open URL";
  if (subjectType === "place") {
    return "Open in Google Maps";
  }
  return prettyLabelForUrl(providerUrl);
}
