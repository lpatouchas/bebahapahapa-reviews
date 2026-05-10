import { Star, StarHalf } from "lucide-react";

import { Label } from "@/components/ui/label";
import { formatRating } from "@/lib/format";
import { cn } from "@/lib/utils";

interface RatingInputProps {
  value: number;
  onChange: (value: number) => void;
  disabled?: boolean;
  error?: string;
}

const STARS = [0, 1, 2, 3, 4];

export function RatingInput({ value, onChange, disabled, error }: RatingInputProps) {
  const safe = Math.min(Math.max(value, 0), 5);

  return (
    <div className="flex flex-col gap-2">
      <Label>Rating</Label>
      <div
        className="flex items-center gap-3"
        role="group"
        aria-label="Rating"
        aria-invalid={error ? true : undefined}
      >
        <div className="flex items-center gap-1">
          {STARS.map((step) => {
            const filled = safe >= step + 1;
            const half = !filled && safe >= step + 0.5;
            return (
              <button
                key={step}
                type="button"
                disabled={disabled}
                onClick={(event) => {
                  if (disabled) return;
                  const rect = event.currentTarget.getBoundingClientRect();
                  const isLeftHalf =
                    event.clientX - rect.left < rect.width / 2;
                  const next = step + (isLeftHalf ? 0.5 : 1);
                  onChange(Math.min(5, Math.max(0, next)));
                }}
                className={cn(
                  "transition-transform hover:scale-110 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-full p-0.5",
                  disabled && "opacity-60 cursor-not-allowed",
                )}
                aria-label={`Set rating to ${step + 1}`}
              >
                {filled ? (
                  <Star size={28} className="text-amber-300" fill="currentColor" />
                ) : half ? (
                  <StarHalf size={28} className="text-amber-300" fill="currentColor" />
                ) : (
                  <Star size={28} className="text-muted-foreground/40" />
                )}
              </button>
            );
          })}
        </div>
        <span
          className="text-sm font-medium text-muted-foreground tabular-nums"
          aria-live="polite"
        >
          {formatRating(safe)} / 5
        </span>
      </div>
      <p className="text-xs text-muted-foreground">
        Tip: click the left half of a star for a half rating.
      </p>
      {error ? <p className="text-xs text-destructive">{error}</p> : null}
    </div>
  );
}
