import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import type { SubjectInput } from "@/types/api";

export interface MediaEditorProps {
  value: SubjectInput;
  onChange: (next: SubjectInput) => void;
}

/** Media tab: paste URL for dedup; title + optional year + optional category. */
export function MediaEditor({ value, onChange }: MediaEditorProps) {
  const uri =
    value.external_ref?.provider === "uri" ? value.external_ref.external_id : "";
  const yearStr =
    value.media?.year !== undefined && value.media?.year !== null
      ? String(value.media.year)
      : "";

  const patch = (partial: Partial<SubjectInput>) => {
    onChange({ ...value, ...partial, type: "media" });
  };

  return (
    <fieldset className="flex flex-col gap-3 rounded-2xl border border-dashed border-border/70 p-4">
      <legend className="px-2 text-xs uppercase tracking-wide text-muted-foreground">
        Media
      </legend>
      <div className="flex flex-col gap-2">
        <Label htmlFor="media_url">Link URL</Label>
        <Input
          id="media_url"
          autoComplete="off"
          placeholder="https://…"
          value={uri}
          onChange={(e) => {
            const raw = e.target.value.trim();
            patch({
              external_ref: raw
                ? { provider: "uri", external_id: raw.slice(0, 256) }
                : undefined,
            });
          }}
        />
        <p className="text-xs text-muted-foreground">
          Paste an IMDB, TMDB, Spotify, or other link to dedupe reviews. Leave blank for a
          free-form title only.
        </p>
      </div>

      <div className="flex flex-col gap-2">
        <Label htmlFor="media_title">Title</Label>
        <Input
          id="media_title"
          autoComplete="off"
          placeholder="Shown on cards and detail"
          value={value.display_name}
          onChange={(e) =>
            patch({ display_name: e.target.value.slice(0, 512) })
          }
        />
      </div>

      <div className="flex flex-col gap-2">
        <Label htmlFor="media_year">Year (optional)</Label>
        <Input
          id="media_year"
          type="number"
          inputMode="numeric"
          autoComplete="off"
          placeholder="e.g. 1999"
          value={yearStr}
          onChange={(e) => {
            const raw = e.target.value.trim();
            if (raw === "") {
              patch({ media: {} });
              return;
            }
            const y = Number.parseInt(raw, 10);
            if (!Number.isNaN(y)) {
              patch({ media: { year: y } });
            }
          }}
        />
      </div>

      <div className="flex flex-col gap-2">
        <Label htmlFor="media_category">Category (optional)</Label>
        <Input
          id="media_category"
          autoComplete="off"
          placeholder="e.g. Movie"
          value={value.category ?? ""}
          onChange={(e) =>
            patch({ category: e.target.value.slice(0, 256) })
          }
        />
      </div>
    </fieldset>
  );
}
