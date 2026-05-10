import { AlertTriangle } from "lucide-react";

import { ApiError } from "@/lib/api";
import { cn } from "@/lib/utils";

interface ErrorBannerProps {
  error: unknown;
  className?: string;
}

export function ErrorBanner({ error, className }: ErrorBannerProps) {
  if (!error) return null;

  let title = "Something went wrong";
  let detail = "Please try again.";

  if (error instanceof ApiError) {
    title = error.message || title;
    if (error.details.length > 0) {
      detail = error.details.map((d) => `${d.field}: ${d.message}`).join("; ");
    } else {
      detail = `Code: ${error.code}`;
    }
  } else if (error instanceof Error) {
    detail = error.message;
  }

  return (
    <div
      role="alert"
      className={cn(
        "flex items-start gap-3 rounded-2xl border border-destructive/40 bg-destructive/10 p-4 text-sm text-destructive",
        className,
      )}
    >
      <AlertTriangle size={18} className="mt-0.5" />
      <div className="flex flex-col gap-0.5">
        <span className="font-medium">{title}</span>
        <span className="text-xs text-destructive/80">{detail}</span>
      </div>
    </div>
  );
}
