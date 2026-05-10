import { MapPin } from "lucide-react";

interface CustomMapPinProps {
  label?: string | null;
}

/**
 * Styled marker content rendered inside Google AdvancedMarker.
 * The bottom nub anchors the visual to the exact lat/lng.
 */
export function CustomMapPin({ label }: CustomMapPinProps) {
  return (
    <div className="relative flex -translate-y-2 flex-col items-center select-none">
      {label ? (
        <span className="mb-1 max-w-48 truncate rounded-full border border-border/60 bg-background/95 px-2 py-0.5 text-[10px] font-medium text-foreground shadow-sm">
          {label}
        </span>
      ) : null}
      <div className="relative flex h-10 w-10 items-center justify-center rounded-full border-2 border-primary/20 bg-primary text-primary-foreground shadow-lg ring-2 ring-background">
        <MapPin className="h-5 w-5" aria-hidden />
      </div>
      <span className="-mt-1 h-2.5 w-2.5 rotate-45 rounded-[2px] bg-primary shadow-sm" />
    </div>
  );
}
