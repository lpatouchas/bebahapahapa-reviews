import { APIProvider } from "@vis.gl/react-google-maps";
import type { ReactNode } from "react";

import { googleMapsApiKey } from "@/lib/env";

interface MapsApiProviderProps {
  children: ReactNode;
}

/**
 * Conditionally wraps children in `<APIProvider>`. When the API key is
 * absent, children render as-is; downstream components (e.g. LocationPicker)
 * detect the missing key via the same env helper and degrade gracefully.
 *
 * Mounted around routes that need maps (review create / edit) so the Maps JS
 * SDK loads at most once per session, regardless of how many forms render.
 */
export function MapsApiProvider({ children }: MapsApiProviderProps) {
  if (!googleMapsApiKey) return <>{children}</>;
  return (
    <APIProvider
      apiKey={googleMapsApiKey}
      libraries={["places", "marker", "geocoding"]}
    >
      {children}
    </APIProvider>
  );
}
