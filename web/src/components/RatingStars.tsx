import { Star, StarHalf } from "lucide-react";

import { cn } from "@/lib/utils";

interface RatingStarsProps {
  value: number;
  className?: string;
  size?: number;
  ariaLabel?: string;
}

export function RatingStars({ value, className, size = 18, ariaLabel }: RatingStarsProps) {
  const safe = Math.min(Math.max(value, 0), 5);
  const stars: Array<"full" | "half" | "empty"> = [];
  let remaining = safe;
  for (let i = 0; i < 5; i += 1) {
    if (remaining >= 1) {
      stars.push("full");
      remaining -= 1;
    } else if (remaining >= 0.5) {
      stars.push("half");
      remaining = 0;
    } else {
      stars.push("empty");
    }
  }

  return (
    <span
      className={cn("inline-flex items-center gap-0.5 text-amber-300", className)}
      aria-label={ariaLabel ?? `Rating ${safe} of 5`}
      role="img"
    >
      {stars.map((kind, idx) => {
        if (kind === "full") {
          return <Star key={idx} fill="currentColor" strokeWidth={1.5} size={size} />;
        }
        if (kind === "half") {
          return <StarHalf key={idx} fill="currentColor" strokeWidth={1.5} size={size} />;
        }
        return <Star key={idx} className="text-muted-foreground/40" strokeWidth={1.5} size={size} />;
      })}
    </span>
  );
}
