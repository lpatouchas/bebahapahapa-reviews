import { useQuery } from "@tanstack/react-query";
import { ArrowLeft, Mail, User as UserIcon } from "lucide-react";
import { Link, useParams, useSearchParams } from "react-router-dom";

import { EmptyState } from "@/components/EmptyState";
import { ErrorBanner } from "@/components/ErrorBanner";
import { PaginationControls } from "@/components/PaginationControls";
import { ReviewCard } from "@/components/ReviewCard";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { fetchReviewsByUser, fetchUser, queryKeys } from "@/lib/queries";

const PER_PAGE = 10;

export function UserProfilePage() {
  const { id = "" } = useParams<{ id: string }>();
  const [params, setParams] = useSearchParams();
  const page = Math.max(1, Number(params.get("page") ?? "1") || 1);

  const userQuery = useQuery({
    queryKey: queryKeys.user(id),
    queryFn: () => fetchUser(id),
    enabled: Boolean(id),
  });

  const reviewsQuery = useQuery({
    queryKey: queryKeys.reviewsByUser(id, { page, perPage: PER_PAGE }),
    queryFn: () => fetchReviewsByUser(id, { page, perPage: PER_PAGE }),
    enabled: Boolean(id),
  });

  return (
    <div className="flex flex-col gap-6">
      <Link
        to="/users"
        className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-primary"
      >
        <ArrowLeft size={14} /> Back to users
      </Link>

      {userQuery.isError ? <ErrorBanner error={userQuery.error} /> : null}

      <Card>
        <CardHeader className="flex flex-row items-center gap-4">
          <div className="flex h-14 w-14 items-center justify-center rounded-full bg-primary/15 text-primary">
            <UserIcon size={26} />
          </div>
          <div className="flex flex-col">
            <CardTitle>
              {userQuery.data?.display_name ?? (userQuery.isLoading ? "Loading..." : "Unknown user")}
            </CardTitle>
            <CardDescription className="flex flex-wrap items-center gap-3">
              {userQuery.data ? (
                <>
                  <span>@{userQuery.data.username}</span>
                  <span className="inline-flex items-center gap-1">
                    <Mail size={12} /> {userQuery.data.email}
                  </span>
                </>
              ) : null}
            </CardDescription>
          </div>
        </CardHeader>
        <CardContent>
          <h2 className="text-lg font-semibold">Reviews</h2>
          <p className="text-xs text-muted-foreground">
            All reviews authored by this user.
          </p>
        </CardContent>
      </Card>

      {reviewsQuery.isError ? <ErrorBanner error={reviewsQuery.error} /> : null}

      {reviewsQuery.isLoading ? (
        <div className="grid gap-3 sm:grid-cols-2">
          {Array.from({ length: 2 }).map((_, idx) => (
            <div
              key={idx}
              className="h-40 animate-pulse rounded-3xl border border-border/50 bg-card/40"
            />
          ))}
        </div>
      ) : reviewsQuery.data && reviewsQuery.data.items.length > 0 ? (
        <div className="grid gap-4 sm:grid-cols-2">
          {reviewsQuery.data.items.map((review) => (
            <ReviewCard
              key={review.id}
              review={review}
              authorDisplayName={userQuery.data?.display_name}
            />
          ))}
        </div>
      ) : (
        <EmptyState
          title="No reviews from this user"
          description="They haven't shared any reviews yet."
        />
      )}

      {reviewsQuery.data ? (
        <PaginationControls
          page={reviewsQuery.data.page}
          totalPages={reviewsQuery.data.total_pages}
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
