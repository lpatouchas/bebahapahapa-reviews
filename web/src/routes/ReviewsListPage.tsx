import { useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { useState } from "react";
import { Link, useSearchParams } from "react-router-dom";

import { EmptyState } from "@/components/EmptyState";
import { ErrorBanner } from "@/components/ErrorBanner";
import { PaginationControls } from "@/components/PaginationControls";
import { ReviewCard } from "@/components/ReviewCard";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { fetchReviews, queryKeys } from "@/lib/queries";

const PER_PAGE = 10;

export function ReviewsListPage() {
  const [params, setParams] = useSearchParams();
  const page = Math.max(1, Number(params.get("page") ?? "1") || 1);
  const category = params.get("category") ?? "";
  const subjectId = params.get("subject_id") ?? "";
  const [draftCategory, setDraftCategory] = useState(category);

  const query = useQuery({
    queryKey: queryKeys.reviews({
      page,
      perPage: PER_PAGE,
      category,
      subject_id: subjectId || undefined,
    }),
    queryFn: () =>
      fetchReviews({
        page,
        perPage: PER_PAGE,
        category: category || undefined,
        subject_id: subjectId || undefined,
      }),
  });

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">All reviews</h1>
          <p className="text-sm text-muted-foreground">
            Browse the latest reviews from the community.
          </p>
        </div>
        <Button asChild>
          <Link to="/reviews/new">
            <Plus size={16} /> New review
          </Link>
        </Button>
      </header>

      {subjectId ? (
        <div
          className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-border/80 bg-muted/30 px-4 py-3"
          role="status"
        >
          <p className="text-sm text-muted-foreground">
            Filtered to one subject — showing every review linked to it.
          </p>
          <Button
            type="button"
            variant="secondary"
            size="sm"
            onClick={() => {
              const next = new URLSearchParams(params);
              next.delete("subject_id");
              next.set("page", "1");
              setParams(next, { replace: true });
            }}
          >
            Leave subject filter
          </Button>
        </div>
      ) : null}

      <form
        className="flex flex-wrap items-end gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          const next = new URLSearchParams(params);
          if (draftCategory.trim()) {
            next.set("category", draftCategory.trim());
          } else {
            next.delete("category");
          }
          next.set("page", "1");
          setParams(next, { replace: true });
        }}
      >
        <div className="flex min-w-64 flex-col gap-1">
          <Label htmlFor="category-filter">Filter by category</Label>
          <Input
            id="category-filter"
            value={draftCategory}
            placeholder="e.g. Coffee, Books"
            onChange={(e) => setDraftCategory(e.target.value)}
          />
        </div>
        <Button type="submit" variant="secondary">
          Apply
        </Button>
        {category ? (
          <Button
            type="button"
            variant="ghost"
            onClick={() => {
              setDraftCategory("");
              const next = new URLSearchParams(params);
              next.delete("category");
              next.set("page", "1");
              setParams(next, { replace: true });
            }}
          >
            Clear
          </Button>
        ) : null}
      </form>

      {query.isError ? <ErrorBanner error={query.error} /> : null}

      {query.isLoading ? (
        <div className="grid gap-3 sm:grid-cols-2">
          {Array.from({ length: 4 }).map((_, idx) => (
            <div
              key={idx}
              className="h-40 animate-pulse rounded-3xl border border-border/50 bg-card/40"
            />
          ))}
        </div>
      ) : query.data && query.data.items.length > 0 ? (
        <div className="grid gap-4 sm:grid-cols-2">
          {query.data.items.map((review) => (
            <ReviewCard key={review.id} review={review} />
          ))}
        </div>
      ) : (
        <EmptyState
          title="No reviews yet"
          description="Be the first to share your thoughts on something you love (or hate)."
          action={
            <Button asChild>
              <Link to="/reviews/new">
                <Plus size={16} /> Write a review
              </Link>
            </Button>
          }
        />
      )}

      {query.data ? (
        <PaginationControls
          page={query.data.page}
          totalPages={query.data.total_pages}
          onPageChange={(next) => {
            const search = new URLSearchParams(params);
            search.set("page", String(next));
            setParams(search, { replace: true });
          }}
        />
      ) : null}
    </div>
  );
}
