const CATEGORY_LABELS: Record<string, string> = {
  restaurant: "Restaurant",
  cafe: "Cafe",
  bar: "Bar",
  bakery: "Bakery",
  meal_takeaway: "Takeaway",
  meal_delivery: "Delivery",
  lodging: "Hotel",
  store: "Store",
  clothing_store: "Store",
  book_store: "Store",
  shopping_mall: "Store",
  supermarket: "Supermarket",
  convenience_store: "Store",
  tourist_attraction: "Attraction",
  museum: "Museum",
  art_gallery: "Gallery",
  park: "Park",
  gym: "Gym",
  spa: "Spa",
  hair_care: "Salon",
  beauty_salon: "Salon",
  movie_theater: "Cinema",
  night_club: "Nightclub",
  pharmacy: "Pharmacy",
  hospital: "Hospital",
  university: "University",
  school: "School",
};

const GENERIC_TYPES = new Set([
  "point_of_interest",
  "establishment",
  "food",
  "premise",
  "subpremise",
  "geocode",
  "political",
  "natural_feature",
]);

function titleCase(token: string): string {
  if (token.length === 0) return token;
  return token
    .split("_")
    .map((part) => (part.length > 0 ? part[0]!.toUpperCase() + part.slice(1) : ""))
    .join(" ");
}

/**
 * Map a Google Maps place's `types` array to a single user-friendly category
 * label suitable for the review form's `category` field. Returns an empty
 * string when no usable type is present so callers can decide whether to
 * leave the field as the user already typed it.
 */
export function categoryFromPlaceTypes(types: readonly string[] | undefined): string {
  if (!types || types.length === 0) return "";
  for (const type of types) {
    const mapped = CATEGORY_LABELS[type];
    if (mapped) return mapped;
  }
  for (const type of types) {
    if (!GENERIC_TYPES.has(type)) return titleCase(type);
  }
  return "";
}

export interface GeocodeAddressComponentLike {
  long_name: string;
  types: readonly string[];
}

/**
 * Derive a display subject from a Geocoder result: prefer establishment / POI /
 * route names from address_components, otherwise the first comma-separated
 * segment of formatted_address.
 */
export function subjectFromGeocode(
  formattedAddress: string,
  components: readonly GeocodeAddressComponentLike[] | undefined,
): string {
  const fallback =
    formattedAddress.split(",")[0]?.trim() ?? formattedAddress;
  if (!components || components.length === 0) return fallback;
  const priority = [
    "establishment",
    "point_of_interest",
    "premise",
    "subpremise",
    "route",
    "locality",
  ] as const;
  for (const t of priority) {
    const c = components.find((co) => co.types.includes(t));
    const name = c?.long_name?.trim();
    if (name) return name;
  }
  return fallback;
}

/**
 * Build a Google Maps URL pointing at the given coordinates that opens in the
 * Maps web client on desktop and the native Google Maps app on Android / iOS
 * via universal links. Users can then save the pin to their personal lists
 * directly. Uses the documented `api=1` URL parameters.
 *
 * Reference: https://developers.google.com/maps/documentation/urls/get-started#search-action
 */
export function googleMapsUrl(latitude: number, longitude: number): string {
  if (!Number.isFinite(latitude) || !Number.isFinite(longitude)) {
    return "https://www.google.com/maps";
  }
  const lat = Number(latitude.toFixed(6));
  const lng = Number(longitude.toFixed(6));
  const query = encodeURIComponent(`${lat},${lng}`);
  return `https://www.google.com/maps/search/?api=1&query=${query}`;
}
