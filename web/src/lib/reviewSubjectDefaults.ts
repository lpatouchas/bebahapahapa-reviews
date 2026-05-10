import { decodeHtmlEntities } from "@/lib/utils";
import type {
  MediaAttributes,
  PlaceAttributes,
  ReviewResponse,
  SubjectInput,
} from "@/types/api";

function placeFromSubjectAttributes(subject: ReviewResponse["subject"]): PlaceAttributes | undefined {
  const raw = subject.attributes;
  if (!raw || typeof raw !== "object") return undefined;
  const rec = raw as Record<string, unknown>;
  const lat = rec.latitude;
  const lng = rec.longitude;
  if (typeof lat === "number" && typeof lng === "number") {
    const addr = rec.address;
    return {
      latitude: lat,
      longitude: lng,
      ...(typeof addr === "string" && addr.length > 0 ? { address: addr } : {}),
    };
  }
  return undefined;
}

function mediaFromSubjectAttributes(subject: ReviewResponse["subject"]): MediaAttributes | undefined {
  if (subject.type !== "media") return undefined;
  const raw = subject.attributes;
  if (!raw || typeof raw !== "object") return undefined;
  const y = (raw as Record<string, unknown>).year;
  if (typeof y === "number") {
    return { year: y };
  }
  return undefined;
}

/** Hydrates the review form's embedded subject from an API row. */
export function reviewToDefaultSubjectInput(r: ReviewResponse): SubjectInput {
  const s = r.subject;
  if (s.type === "media") {
    return {
      type: "media",
      display_name: decodeHtmlEntities(s.display_name),
      category: decodeHtmlEntities((s.category ?? "").trim()),
      external_ref: s.external_ref ?? undefined,
      media: mediaFromSubjectAttributes(s),
    };
  }
  return {
    type: "place",
    display_name: decodeHtmlEntities(s.display_name),
    category: decodeHtmlEntities((s.category ?? "").trim()),
    external_ref: s.external_ref ?? undefined,
    place: placeFromSubjectAttributes(s),
  };
}
