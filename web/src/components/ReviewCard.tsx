import { useQuery } from "@tanstack/react-query";
import { Film, MapPin } from "lucide-react";
import { Link } from "react-router-dom";

import { useAuth } from "@/auth/AuthContext";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { RatingStars } from "@/components/RatingStars";
import { formatDate, formatRating } from "@/lib/format";
import { fetchUser, queryKeys } from "@/lib/queries";
import { decodeHtmlEntities } from "@/lib/utils";
import type { ReviewResponse } from "@/types/api";

interface ReviewCardProps {
  review: ReviewResponse;
  authorDisplayName?: string;
}

export function ReviewCard({ review, authorDisplayName }: ReviewCardProps) {
  const { session } = useAuth();
  const isOwner = session?.user.id === review.user_id;
  const authorQuery = useQuery({
    queryKey: queryKeys.user(review.user_id),
    queryFn: () => fetchUser(review.user_id),
    enabled: !authorDisplayName,
  });
  const authorName = authorDisplayName ?? authorQuery.data?.display_name ?? "Author";
  const subjectName = decodeHtmlEntities(review.subject.display_name);
  const category = decodeHtmlEntities(review.subject.category ?? "");
  const attrs = review.subject.attributes as Record<string, unknown> | undefined;
  const addrRaw = attrs && typeof attrs.address === "string" ? attrs.address : "";
  const placeName = addrRaw ? decodeHtmlEntities(addrRaw) : null;
  const comment = decodeHtmlEntities(review.comment);
  const subjectType = review.subject.type;
  const subjectKey = review.subject_id;
  const totalForSubject = review.subject_reviews_total;
  const moreCount = totalForSubject > 1 ? totalForSubject - 1 : 0;

  return (
    <Card className="transition-transform hover:-translate-y-0.5">
      <CardHeader className="gap-3 pb-3">
        <div className="flex items-start justify-between gap-3">
          <div className="flex flex-col gap-1">
            <div className="flex flex-wrap items-center gap-2">
              <span
                className="text-muted-foreground"
                data-testid="subject-type-icon"
                data-icon={subjectType === "media" ? "media" : "place"}
                aria-hidden
              >
                {subjectType === "media" ? (
                  <Film size={18} className="inline-block align-middle" />
                ) : (
                  <MapPin size={18} className="inline-block align-middle" />
                )}
              </span>
              <Link
                to={`/reviews/${review.id}`}
                className="text-lg font-semibold leading-tight hover:text-primary"
              >
                {subjectName}
              </Link>
              {isOwner ? <Badge variant="default">Your review</Badge> : null}
            </div>
            <div className="flex flex-wrap items-center gap-2">
              {category.trim().length > 0 ? (
                <Badge variant="muted">{category}</Badge>
              ) : null}
              {placeName ? (
                <Badge variant="accent">
                  <MapPin size={12} /> {placeName}
                </Badge>
              ) : null}
              {moreCount > 0 && subjectKey ? (
                <Link
                  to={`/reviews?subject_id=${encodeURIComponent(subjectKey)}`}
                  className="inline-flex items-center rounded-full border-2 border-primary/45 bg-primary/12 px-3.5 py-1.5 text-sm font-semibold text-primary shadow-sm transition-colors hover:border-primary hover:bg-primary/20 hover:text-primary"
                >
                  +{moreCount} more
                </Link>
              ) : null}
            </div>
          </div>
          <div className="flex flex-col items-end gap-1">
            <RatingStars value={review.rating} />
            <span className="text-xs text-muted-foreground">
              {formatRating(review.rating)} / 5
            </span>
          </div>
        </div>
      </CardHeader>
      <CardContent className="flex flex-col gap-3">
        <p className="line-clamp-3 whitespace-pre-wrap text-sm text-foreground/90">
          {comment}
        </p>
        <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
          <Link to={`/users/${review.user_id}`} className="hover:text-primary">
            {authorName}
          </Link>
          <span>{formatDate(review.created_at)}</span>
        </div>
      </CardContent>
    </Card>
  );
}
