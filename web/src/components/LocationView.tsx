import {
  AdvancedMarker,
  APILoadingStatus,
  ColorScheme,
  Map,
  useApiLoadingStatus,
} from "@vis.gl/react-google-maps";
import { ExternalLink } from "lucide-react";

import { CustomMapPin } from "@/components/MapPin";
import { googleMapsApiKey, googleMapsMapId } from "@/lib/env";
import { googleMapsUrl } from "@/lib/places";
import { useTheme } from "@/theme/ThemeContext";

const FOCUSED_ZOOM = 15;

export interface LocationViewProps {
  latitude: number;
  longitude: number;
  placeName?: string | null;
}

/**
 * Read-only counterpart to `LocationPicker`: renders a static map centered on
 * the provided coordinates with a single non-draggable marker. Used on the
 * review detail page to visualize where a review was posted from.
 *
 * Degrades gracefully: when `VITE_GOOGLE_MAPS_API_KEY` is unset the component
 * returns `null` (the parent retains a textual coords fallback).
 */
export function LocationView({ latitude, longitude, placeName }: LocationViewProps) {
  if (!googleMapsApiKey) return null;
  return <LocationViewInner {...{ latitude, longitude, placeName }} />;
}

function LocationViewInner({ latitude, longitude, placeName }: LocationViewProps) {
  const status = useApiLoadingStatus();
  const { theme } = useTheme();
  const colorScheme = theme === "dark" ? ColorScheme.DARK : ColorScheme.LIGHT;

  if (
    status === APILoadingStatus.FAILED ||
    status === APILoadingStatus.AUTH_FAILURE
  ) {
    console.error("[LocationView] Maps SDK failed to load", status);
    return (
      <div className="flex flex-col gap-1 rounded-2xl border border-destructive/40 bg-destructive/5 p-3">
        <p className="text-sm font-medium text-destructive">Map unavailable</p>
        <p className="text-xs text-muted-foreground">
          Check the Google Maps API key, billing, and that Maps JavaScript API
          is enabled.
        </p>
      </div>
    );
  }

  if (
    status === APILoadingStatus.NOT_LOADED ||
    status === APILoadingStatus.LOADING
  ) {
    return (
      <div
        className="h-64 animate-pulse rounded-2xl bg-muted sm:h-72"
        aria-hidden
      />
    );
  }

  const center = { lat: latitude, lng: longitude };
  // `defaultCenter` is read once on mount; remount the Map when coords change
  // so navigating between reviews recenters the viewport.
  const mapKey = `${latitude},${longitude}`;
  return (
    <div className="flex flex-col gap-1.5">
      <div className="overflow-hidden rounded-2xl border border-border">
        <Map
          key={mapKey}
          mapId={googleMapsMapId}
          defaultCenter={center}
          defaultZoom={FOCUSED_ZOOM}
          colorScheme={colorScheme}
          gestureHandling="cooperative"
          disableDefaultUI={false}
          clickableIcons={false}
          style={{ width: "100%", height: "18rem" }}
        >
          <AdvancedMarker
            position={center}
            title={placeName ?? "Review location"}
          >
            <CustomMapPin label={placeName ?? "Review location"} />
          </AdvancedMarker>
        </Map>
      </div>
      <a
        href={googleMapsUrl(latitude, longitude)}
        target="_blank"
        rel="noopener noreferrer"
        className="inline-flex w-fit items-center gap-1 text-xs font-medium text-primary hover:underline"
      >
        <ExternalLink size={12} aria-hidden /> Open in Google Maps
      </a>
    </div>
  );
}
