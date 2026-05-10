const RAW_BASE = import.meta.env.VITE_API_BASE_URL ?? "";

export const apiBaseUrl: string = RAW_BASE.replace(/\/+$/, "");

export const isProduction = import.meta.env.PROD;

function nonEmpty(value: string | undefined): string | undefined {
  if (typeof value !== "string") return undefined;
  const trimmed = value.trim();
  return trimmed.length > 0 ? trimmed : undefined;
}

function numberEnv(value: string | undefined): number | undefined {
  const cleaned = nonEmpty(value);
  if (!cleaned) return undefined;
  const parsed = Number(cleaned);
  return Number.isFinite(parsed) ? parsed : undefined;
}

function regionCodesEnv(value: string | undefined): string[] | undefined {
  const cleaned = nonEmpty(value);
  if (!cleaned) return undefined;
  const codes = cleaned
    .split(",")
    .map((part) => part.trim().toLowerCase())
    .filter((part) => /^[a-z]{2}$/.test(part));
  return codes.length > 0 ? Array.from(new Set(codes)) : undefined;
}

export const googleMapsApiKey: string | undefined = nonEmpty(
  import.meta.env.VITE_GOOGLE_MAPS_API_KEY,
);

export const googleMapsMapId: string | undefined = nonEmpty(
  import.meta.env.VITE_GOOGLE_MAPS_MAP_ID,
);

const mapsBiasLat = numberEnv(import.meta.env.VITE_GOOGLE_MAPS_BIAS_LAT);
const mapsBiasLng = numberEnv(import.meta.env.VITE_GOOGLE_MAPS_BIAS_LNG);

export const googleMapsBiasOrigin:
  | { lat: number; lng: number }
  | undefined =
  mapsBiasLat !== undefined && mapsBiasLng !== undefined
    ? { lat: mapsBiasLat, lng: mapsBiasLng }
    : undefined;

export const googleMapsBiasRadiusMeters: number = Math.max(
  1_000,
  Math.round(numberEnv(import.meta.env.VITE_GOOGLE_MAPS_BIAS_RADIUS_METERS) ?? 200_000),
);

export const googleMapsBiasRegionCodes: string[] | undefined = regionCodesEnv(
  import.meta.env.VITE_GOOGLE_MAPS_BIAS_REGION_CODES,
);
