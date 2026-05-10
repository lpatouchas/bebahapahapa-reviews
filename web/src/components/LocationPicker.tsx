import {
  AdvancedMarker,
  APILoadingStatus,
  ColorScheme,
  Map,
  useApiLoadingStatus,
  useMap,
  useMapsLibrary,
} from "@vis.gl/react-google-maps";
import { ExternalLink } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { CustomMapPin } from "@/components/MapPin";
import { Button } from "@/components/ui/button";
import {
  googleMapsApiKey,
  googleMapsBiasOrigin,
  googleMapsBiasRegionCodes,
  googleMapsMapId,
} from "@/lib/env";
import {
  categoryFromPlaceTypes,
  googleMapsUrl,
  subjectFromGeocode,
} from "@/lib/places";
import { useTheme } from "@/theme/ThemeContext";

const DEFAULT_CENTER = { lat: 37.9838, lng: 23.7275 };
const DEFAULT_ZOOM = 12;
const FOCUSED_ZOOM = 15;
const NAME_MAX = 512;
const CATEGORY_MAX = 256;

export interface LocationPickerValue {
  latitude: number | null;
  longitude: number | null;
  placeName: string | null;
}

export interface PlaceSelection {
  lat: number;
  lng: number;
  /** Human-readable place label (Google display name when available; never the street address alone when a name exists). */
  placeName?: string;
  /** @deprecated Never sent by LocationPicker — Subject is cleared on pick in ReviewForm; kept for test mocks only. */
  subjectName?: string;
  category?: string;
  /** Google Place resource id when resolved from Autocomplete or map POI click. */
  placeId?: string;
}

export interface LocationPickerProps {
  value: LocationPickerValue;
  searchOrigin?: { lat: number; lng: number } | null;
  searchRegionCodes?: string[] | null;
  onPlacePick: (selection: PlaceSelection) => void;
  onCoordsChange: (lat: number, lng: number) => void;
  onClear: () => void;
}

function clamp(value: string, max: number): string {
  return value.length > max ? value.slice(0, max) : value;
}

/** Prefer Google's display name for Place name; fall back to formatted address only when no name exists. */
function primaryPlaceLabel(displayName: string, formattedAddress: string): string {
  const name = displayName.trim();
  if (name.length > 0) return name;
  return formattedAddress.trim();
}

/**
 * Pans and zooms the map when `pin` moves. `<Map>` only reads `defaultCenter`
 * once on mount; without this, picks from search leave the viewport on Athens
 * while the marker jumps off-screen.
 */
function MapViewportSync({ pin }: { pin: { lat: number; lng: number } | null }) {
  const map = useMap();
  useEffect(() => {
    if (!map || !pin) return;
    map.panTo(pin);
    const z = map.getZoom();
    if (typeof z === "number" && z < FOCUSED_ZOOM) {
      map.setZoom(FOCUSED_ZOOM);
    }
  }, [map, pin?.lat, pin?.lng]);
  return null;
}

/**
 * Mounts a Places Autocomplete custom element into a container ref
 * and emits selections via `onSelect`. The element is created once the
 * `places` library is available, and torn down on unmount.
 */
function PlaceAutocomplete({
  includedRegionCodes,
  onSelect,
}: {
  includedRegionCodes: string[] | null;
  onSelect: (selection: PlaceSelection) => void;
}) {
  const places = useMapsLibrary("places");
  const containerRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (!places || !containerRef.current) return;
    const container = containerRef.current;

    const ElementCtor = (
      places as unknown as {
        PlaceAutocompleteElement?: new (
          options?: Record<string, unknown>,
        ) => HTMLElement;
      }
    ).PlaceAutocompleteElement;

    if (!ElementCtor) {
      console.error(
        "[LocationPicker] PlaceAutocompleteElement is unavailable. Enable Places API (New) on the Google Cloud project.",
      );
      return;
    }

    const element = new ElementCtor();
    if (includedRegionCodes && includedRegionCodes.length > 0) {
      try {
        (
          element as unknown as {
            includedRegionCodes?: string[];
          }
        ).includedRegionCodes = includedRegionCodes;
      } catch (err) {
        console.warn("[LocationPicker] Failed to apply includedRegionCodes", err);
      }
    }
    element.classList.add("location-picker-autocomplete");
    element.setAttribute("placeholder", "Search a place, shop, or address…");
    container.appendChild(element);

    const handleSelect = async (event: Event) => {
      const evAny = event as unknown as Record<string, unknown>;
      const detail = (event as CustomEvent<unknown>).detail as
        | Record<string, unknown>
        | undefined;

      type RawPlace = {
        fetchFields?: (req: { fields: string[] }) => Promise<unknown>;
        displayName?: string | null;
        formattedAddress?: string | null;
        location?: { lat: () => number; lng: () => number } | null;
        types?: string[] | null;
      };
      type RawPrediction = {
        toPlace?: () => RawPlace;
      };

      let place: RawPlace | undefined;
      const fromDetailPlace = detail?.place as RawPlace | undefined;
      const fromEventPlace = evAny.place as RawPlace | undefined;
      const fromEventPrediction = evAny.placePrediction as
        | RawPrediction
        | undefined;
      const fromDetailPrediction = detail?.placePrediction as
        | RawPrediction
        | undefined;
      if (fromDetailPlace && typeof fromDetailPlace.fetchFields === "function") {
        place = fromDetailPlace;
      } else if (fromEventPlace && typeof fromEventPlace.fetchFields === "function") {
        place = fromEventPlace;
      } else if (fromEventPrediction && typeof fromEventPrediction.toPlace === "function") {
        place = fromEventPrediction.toPlace?.();
      } else if (fromDetailPrediction && typeof fromDetailPrediction.toPlace === "function") {
        place = fromDetailPrediction.toPlace?.();
      }

      if (!place || typeof place.fetchFields !== "function") {
        console.warn(
          "[LocationPicker] gmp-select: no place with fetchFields (PlaceAutocompleteElement API shape mismatch).",
        );
        return;
      }
      try {
        await place.fetchFields({
          fields: ["displayName", "formattedAddress", "location", "types", "id"],
        });
      } catch (err) {
        console.error("[LocationPicker] fetchFields failed", err);
        return;
      }
      const loc = place.location;
      if (!loc) return;
      const lat = loc.lat();
      const lng = loc.lng();
      const displayName = (place.displayName ?? "").toString();
      const formatted = (place.formattedAddress ?? "").toString();
      const placeName = primaryPlaceLabel(displayName, formatted);
      const category = categoryFromPlaceTypes(place.types ?? undefined);
      const placeIdRaw = (place as { id?: string }).id;
      const placeId =
        typeof placeIdRaw === "string" && placeIdRaw.trim().length > 0
          ? placeIdRaw.trim()
          : undefined;
      onSelect({
        lat,
        lng,
        placeName: placeName ? clamp(placeName, NAME_MAX) : undefined,
        category: category ? clamp(category, CATEGORY_MAX) : undefined,
        placeId,
      });
    };

    element.addEventListener("gmp-select", handleSelect as EventListener);

    return () => {
      element.removeEventListener("gmp-select", handleSelect as EventListener);
      if (element.parentNode === container) {
        container.removeChild(element);
      }
    };
  }, [includedRegionCodes, onSelect, places]);

  return (
    <div
      ref={containerRef}
      className="location-picker-autocomplete-host w-full"
      aria-label="Search for a place"
    />
  );
}

export function LocationPicker({
  value,
  searchOrigin,
  searchRegionCodes,
  onPlacePick,
  onCoordsChange,
  onClear,
}: LocationPickerProps) {
  if (!googleMapsApiKey) {
    return (
      <p className="text-xs text-muted-foreground">
        Map picker disabled — set{" "}
        <code className="rounded bg-muted px-1 py-0.5">
          VITE_GOOGLE_MAPS_API_KEY
        </code>{" "}
        in <code className="rounded bg-muted px-1 py-0.5">web/.env.local</code>{" "}
        to enable place search.
      </p>
    );
  }
  return (
    <LocationPickerInner
      {...{
        value,
        searchOrigin,
        searchRegionCodes,
        onPlacePick,
        onCoordsChange,
        onClear,
      }}
    />
  );
}

function LocationPickerInner({
  value,
  searchOrigin,
  searchRegionCodes,
  onPlacePick,
  onCoordsChange,
  onClear,
}: LocationPickerProps) {
  const status = useApiLoadingStatus();
  const placesLib = useMapsLibrary("places");
  const geocodingLib = useMapsLibrary("geocoding");
  const { theme } = useTheme();
  const colorScheme = theme === "dark" ? ColorScheme.DARK : ColorScheme.LIGHT;

  const geocoder = useMemo(() => {
    if (!geocodingLib) return null;
    if (typeof google === "undefined" || !google.maps?.Geocoder) return null;
    return new google.maps.Geocoder();
  }, [geocodingLib]);

  const resolvedSearchOrigin = useMemo(() => {
    if (value.latitude !== null && value.longitude !== null) {
      return { lat: value.latitude, lng: value.longitude };
    }
    if (searchOrigin) {
      return searchOrigin;
    }
    if (googleMapsBiasOrigin) {
      return googleMapsBiasOrigin;
    }
    return DEFAULT_CENTER;
  }, [searchOrigin, value.latitude, value.longitude]);

  const initialCenter = useMemo(() => {
    if (value.latitude !== null && value.longitude !== null) {
      return { lat: value.latitude, lng: value.longitude };
    }
    return resolvedSearchOrigin;
  }, [resolvedSearchOrigin, value.latitude, value.longitude]);

  const resolvedRegionCodes = useMemo(() => {
    if (searchRegionCodes && searchRegionCodes.length > 0) {
      return searchRegionCodes;
    }
    if (googleMapsBiasRegionCodes && googleMapsBiasRegionCodes.length > 0) {
      return googleMapsBiasRegionCodes;
    }
    return null;
  }, [searchRegionCodes]);

  const initialZoom = useMemo(() => {
    return value.latitude !== null && value.longitude !== null
      ? FOCUSED_ZOOM
      : DEFAULT_ZOOM;
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  const [pin, setPin] = useState<{ lat: number; lng: number } | null>(() =>
    value.latitude !== null && value.longitude !== null
      ? { lat: value.latitude, lng: value.longitude }
      : null,
  );

  useEffect(() => {
    if (value.latitude !== null && value.longitude !== null) {
      setPin({ lat: value.latitude, lng: value.longitude });
    } else {
      setPin(null);
    }
  }, [value.latitude, value.longitude]);

  const fetchPlaceById = useCallback(
    async (placeId: string, fallbackLat: number, fallbackLng: number) => {
      type FetchablePlace = {
        fetchFields: (req: { fields: string[] }) => Promise<unknown>;
        displayName?: string | null;
        formattedAddress?: string | null;
        location?: { lat: () => number; lng: () => number } | null;
        types?: string[] | null;
      };
      const lib = placesLib as
        | { Place?: new (opts: { id: string }) => FetchablePlace }
        | null;
      if (!lib?.Place) {
        onCoordsChange(fallbackLat, fallbackLng);
        return;
      }
      let place: FetchablePlace;
      try {
        place = new lib.Place({ id: placeId });
        await place.fetchFields({
          fields: ["displayName", "formattedAddress", "location", "types", "id"],
        });
      } catch (err) {
        console.error("[LocationPicker] Place.fetchFields failed", err);
        onCoordsChange(fallbackLat, fallbackLng);
        return;
      }
      const loc = place.location;
      const lat = loc ? loc.lat() : fallbackLat;
      const lng = loc ? loc.lng() : fallbackLng;
      const displayName = (place.displayName ?? "").toString();
      const formatted = (place.formattedAddress ?? "").toString();
      const placeName = primaryPlaceLabel(displayName, formatted);
      const category = categoryFromPlaceTypes(place.types ?? undefined);
      const placeIdRaw = (place as { id?: string }).id;
      const resolvedPlaceId =
        typeof placeIdRaw === "string" && placeIdRaw.trim().length > 0
          ? placeIdRaw.trim()
          : placeId;
      setPin({ lat, lng });
      onPlacePick({
        lat,
        lng,
        placeName: placeName ? clamp(placeName, NAME_MAX) : undefined,
        category: category ? clamp(category, CATEGORY_MAX) : undefined,
        placeId: resolvedPlaceId,
      });
    },
    [placesLib, onCoordsChange, onPlacePick],
  );

  const reverseGeocodePick = useCallback(
    (lat: number, lng: number) => {
      if (!geocoder) {
        onCoordsChange(lat, lng);
        return;
      }
      geocoder.geocode({ location: { lat, lng } }, (results, status) => {
        if (status !== google.maps.GeocoderStatus.OK || !results?.length) {
          onCoordsChange(lat, lng);
          return;
        }
        const r = results[0]!;
        const formatted = (r.formatted_address ?? "").trim();
        const types = r.types ?? [];
        const category = categoryFromPlaceTypes(types);
        const label = subjectFromGeocode(formatted, r.address_components ?? []);
        const placeName = label || formatted;
        onPlacePick({
          lat,
          lng,
          placeName: placeName ? clamp(placeName, NAME_MAX) : undefined,
          category: category ? clamp(category, CATEGORY_MAX) : undefined,
        });
      });
    },
    [geocoder, onCoordsChange, onPlacePick],
  );

  const handleSelect = useCallback(
    (selection: PlaceSelection) => {
      setPin({ lat: selection.lat, lng: selection.lng });
      onPlacePick(selection);
    },
    [onPlacePick],
  );

  const handleMapClick = useCallback(
    (event: {
      detail: {
        latLng: { lat: number; lng: number } | null;
        placeId?: string | null;
      };
      stop?: () => void;
    }) => {
      const ll = event.detail.latLng;
      if (!ll) return;
      const placeId = event.detail.placeId;
      setPin({ lat: ll.lat, lng: ll.lng });
      if (placeId) {
        // Suppress Google's default info window so the form's pick is the canonical UI.
        event.stop?.();
        void fetchPlaceById(placeId, ll.lat, ll.lng);
        return;
      }
      reverseGeocodePick(ll.lat, ll.lng);
    },
    [fetchPlaceById, reverseGeocodePick],
  );

  const handleMarkerDragEnd = useCallback(
    (event: google.maps.MapMouseEvent) => {
      const ll = event.latLng;
      if (!ll) return;
      const lat = ll.lat();
      const lng = ll.lng();
      setPin({ lat, lng });
      reverseGeocodePick(lat, lng);
    },
    [reverseGeocodePick],
  );

  const handleClear = useCallback(() => {
    setPin(null);
    onClear();
  }, [onClear]);

  if (status === APILoadingStatus.FAILED || status === APILoadingStatus.AUTH_FAILURE) {
    console.error("[LocationPicker] Maps SDK failed to load", status);
    return (
      <div className="flex flex-col gap-2 rounded-2xl border border-destructive/40 bg-destructive/5 p-4">
        <p className="text-sm font-medium text-destructive">Map unavailable</p>
        <p className="text-xs text-muted-foreground">
          Check the Google Maps API key, billing, and that Maps JavaScript API,
          Places API (New), and Geocoding API are enabled. The form still submits
          without a location.
        </p>
      </div>
    );
  }

  if (status === APILoadingStatus.NOT_LOADED || status === APILoadingStatus.LOADING) {
    return (
      <div className="h-72 animate-pulse rounded-2xl bg-muted sm:h-80" aria-hidden />
    );
  }

  return (
    <div className="flex flex-col gap-3">
      <PlaceAutocomplete includedRegionCodes={resolvedRegionCodes} onSelect={handleSelect} />
      <div className="overflow-hidden rounded-2xl border border-border">
        <Map
          mapId={googleMapsMapId}
          defaultCenter={initialCenter}
          defaultZoom={initialZoom}
          colorScheme={colorScheme}
          gestureHandling="greedy"
          disableDefaultUI={false}
          clickableIcons
          onClick={handleMapClick}
          style={{ width: "100%", height: "20rem" }}
        >
          <MapViewportSync pin={pin} />
          {pin ? (
            <AdvancedMarker
              position={pin}
              draggable
              onDragEnd={handleMarkerDragEnd}
              title={value.placeName ?? "Selected location"}
            >
              <CustomMapPin label={value.placeName ?? "Selected location"} />
            </AdvancedMarker>
          ) : null}
        </Map>
      </div>
      {pin ? (
        <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-dashed border-border/70 bg-muted/30 px-3 py-2 text-xs text-muted-foreground">
          <span className="truncate">
            <span className="font-medium text-foreground">Selected:</span>{" "}
            {value.placeName ? value.placeName : "—"}{" "}
            <span className="opacity-60">
              · {pin.lat.toFixed(6)}, {pin.lng.toFixed(6)}
            </span>
          </span>
          <div className="flex items-center gap-1">
            <a
              href={googleMapsUrl(pin.lat, pin.lng)}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-primary hover:underline"
            >
              <ExternalLink size={12} aria-hidden /> Open in Google Maps
            </a>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={handleClear}
              className="h-7 px-2 text-xs"
            >
              Clear location
            </Button>
          </div>
        </div>
      ) : null}
      <p className="text-[10px] uppercase tracking-wider text-muted-foreground/70">
        Powered by Google
      </p>
    </div>
  );
}
