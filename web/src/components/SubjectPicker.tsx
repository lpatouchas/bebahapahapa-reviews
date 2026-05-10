import { LocationPicker, type PlaceSelection } from "@/components/LocationPicker";
import { MediaEditor } from "@/components/MediaEditor";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { cn, decodeHtmlEntities } from "@/lib/utils";
import type { SubjectInput } from "@/types/api";

export interface SubjectPickerProps {
  value: SubjectInput;
  onChange: (next: SubjectInput) => void;
  searchOrigin?: { lat: number; lng: number } | null;
  searchRegionCodes?: string[] | null;
}

export function SubjectPicker({
  value,
  onChange,
  searchOrigin,
  searchRegionCodes,
}: SubjectPickerProps) {
  const isPlace = value.type !== "media";

  const lat = value.place?.latitude ?? null;
  const lng = value.place?.longitude ?? null;

  const switchToPlace = () => {
    onChange({
      type: "place",
      display_name: "",
      category: "",
    });
  };

  const switchToMedia = () => {
    onChange({
      type: "media",
      display_name: "",
      category: "",
      media: {},
    });
  };

  const handlePlacePick = (sel: PlaceSelection) => {
    const fromPickName =
      sel.placeName !== undefined ? decodeHtmlEntities(sel.placeName.trim()) : null;
    const display = (
      fromPickName && fromPickName.length > 0 ? fromPickName : value.display_name.trim()
    ).slice(0, 512);
    const cat = (sel.category ?? value.category ?? "").trim().slice(0, 256);
    onChange({
      type: "place",
      display_name: display,
      category: cat,
      external_ref: sel.placeId
        ? { provider: "google_maps", external_id: sel.placeId }
        : undefined,
      place: { latitude: sel.lat, longitude: sel.lng },
    });
  };

  const handleCoordsChange = (nextLat: number, nextLng: number) => {
    onChange({
      ...value,
      type: "place",
      place: { latitude: nextLat, longitude: nextLng },
      external_ref: undefined,
    });
  };

  const handleClear = () => {
    onChange({
      ...value,
      type: "place",
      place: undefined,
      external_ref: undefined,
    });
  };

  return (
    <div className="flex flex-col gap-4">
      <div role="tablist" aria-label="Subject type" className="flex flex-wrap items-center gap-2">
        <button
          type="button"
          role="tab"
          aria-selected={isPlace}
          className={cn(
            "rounded-full border px-3 py-1 text-sm font-medium",
            isPlace
              ? "border-primary bg-primary/10 text-primary"
              : "border-border text-muted-foreground hover:bg-muted/60",
          )}
          onClick={switchToPlace}
        >
          Place
        </button>
        <button
          type="button"
          role="tab"
          data-testid="subject-tab-media"
          aria-selected={!isPlace}
          className={cn(
            "rounded-full border px-3 py-1 text-sm font-medium",
            !isPlace
              ? "border-primary bg-primary/10 text-primary"
              : "border-border text-muted-foreground hover:bg-muted/60",
          )}
          onClick={switchToMedia}
        >
          Media
        </button>
      </div>

      {isPlace ? (
        <>
          <fieldset className="flex flex-col gap-3 rounded-2xl border border-dashed border-border/70 p-4">
            <legend className="px-2 text-xs uppercase tracking-wide text-muted-foreground">
              Optional location
            </legend>
            <LocationPicker
              value={{
                latitude: lat,
                longitude: lng,
                placeName: value.display_name?.trim() ? value.display_name : null,
              }}
              searchOrigin={searchOrigin}
              searchRegionCodes={searchRegionCodes}
              onPlacePick={handlePlacePick}
              onCoordsChange={handleCoordsChange}
              onClear={handleClear}
            />
          </fieldset>

          <div className="flex flex-col gap-2">
            <Label htmlFor="subject_display_name">What you&apos;re reviewing</Label>
            <Input
              id="subject_display_name"
              autoComplete="off"
              placeholder="Shown on cards and detail"
              value={value.display_name}
              onChange={(e) =>
                onChange({
                  ...value,
                  type: "place",
                  display_name: e.target.value.slice(0, 512),
                })
              }
            />
          </div>

          <div className="flex flex-col gap-2">
            <Label htmlFor="subject_category">Category</Label>
            <Input
              id="subject_category"
              autoComplete="off"
              placeholder="e.g. Restaurant"
              value={value.category ?? ""}
              onChange={(e) =>
                onChange({
                  ...value,
                  type: "place",
                  category: e.target.value.slice(0, 256),
                })
              }
            />
          </div>
        </>
      ) : (
        <MediaEditor value={value} onChange={onChange} />
      )}
    </div>
  );
}
