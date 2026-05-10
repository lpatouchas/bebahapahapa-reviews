import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, MapPin, Pencil, Trash2 } from "lucide-react";
import { Link, useNavigate, useParams } from "react-router-dom";

import { useAuth } from "@/auth/AuthContext";
import { ErrorBanner } from "@/components/ErrorBanner";
import { LocationView } from "@/components/LocationView";
import { MapsApiProvider } from "@/components/MapsApiProvider";
import { RatingStars } from "@/components/RatingStars";
import { ReviewCard } from "@/components/ReviewCard";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { useToast } from "@/components/ui/toast";
import { formatDate, formatRating } from "@/lib/format";
import { openLinkLabelForSubject } from "@/lib/uriLabels";
import {
  deleteReview,
  fetchReview,
  fetchReviews,
  fetchUser,
  queryKeys,
} from "@/lib/queries";
import { decodeHtmlEntities } from "@/lib/utils";
import type { ReviewResponse } from "@/types/api";

const RELATED_PER_PAGE = 10;

function coordsFromReview(review: ReviewResponse): {
  lat: number;
  lng: number;
} | null {
  const sub = review.subject;
  if (sub.type === "place" && sub.attributes && typeof sub.attributes === "object") {
    const r = sub.attributes as Record<string, unknown>;
    const la = r.latitude;
    const lo = r.longitude;
    if (typeof la === "number" && typeof lo === "number") {
      return { lat: la, lng: lo };
    }
  }
  return null;
}

function RelatedSubjectReviews({ review }: { review: ReviewResponse }) {
  const subjectKey = review.subject_id ?? "";
  const showGrouped = subjectKey.length > 0 && review.subject_reviews_total > 1;

  const relatedQuery = useQuery({
    queryKey: queryKeys.reviews({
      page: 1,
      perPage: RELATED_PER_PAGE,
      subject_id: subjectKey,
      exclude_review_id: review.id,
    }),
    queryFn: () =>
      fetchReviews({
        page: 1,
        perPage: RELATED_PER_PAGE,
        subject_id: subjectKey!,
        exclude_review_id: review.id,
      }),
    enabled: showGrouped,
  });

  if (!showGrouped) {
    return null;
  }

  const heading =
    review.subject.type === "media"
      ? "All reviews for this media"
      : "All reviews for this place";

  return (
    <section className="flex flex-col gap-4" aria-labelledby="related-subject-heading">
      <h2 id="related-subject-heading" className="text-xl font-semibold tracking-tight">
        {heading}
      </h2>
      {relatedQuery.isLoading ? (
        <div className="h-40 animate-pulse rounded-3xl border border-border/50 bg-card/40" />
      ) : relatedQuery.isError ? (
        <ErrorBanner error={relatedQuery.error} />
      ) : relatedQuery.data && relatedQuery.data.items.length > 0 ? (
        <div className="grid gap-4 sm:grid-cols-2">
          {relatedQuery.data.items.map((r) => (
            <ReviewCard key={r.id} review={r} />
          ))}
        </div>
      ) : (
        <p className="text-sm text-muted-foreground">No other reviews for this subject.</p>
      )}
    </section>
  );
}

export function ReviewDetailPage() {
  const { id = "" } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const { session } = useAuth();
  const { toast } = useToast();

  const query = useQuery({
    queryKey: queryKeys.review(id),
    queryFn: () => fetchReview(id),
    enabled: Boolean(id),
  });

  const removeMutation = useMutation({
    mutationFn: () => deleteReview(id),
    onSuccess: async () => {
      toast({
        title: "Review deleted",
        description: "It is gone forever.",
        variant: "success",
      });
      await qc.invalidateQueries({ queryKey: ["reviews"] });
      navigate("/reviews", { replace: true });
    },
    onError: (err) => {
      toast({
        title: "Could not delete",
        description: err instanceof Error ? err.message : "Try again.",
        variant: "destructive",
      });
    },
  });

  const authorUserId = query.data?.user_id ?? "";
  const authorQuery = useQuery({
    queryKey: queryKeys.user(authorUserId),
    queryFn: () => fetchUser(authorUserId),
    enabled: Boolean(authorUserId),
  });

  if (query.isError) {
    return (
      <div className="flex flex-col gap-4">
        <BackLink />
        <ErrorBanner error={query.error} />
      </div>
    );
  }

  if (query.isLoading || !query.data) {
    return (
      <div className="flex flex-col gap-4">
        <BackLink />
        <div className="h-64 animate-pulse rounded-3xl border border-border/50 bg-card/40" />
      </div>
    );
  }

  const review = query.data;
  const subjectName = decodeHtmlEntities(review.subject.display_name);
  const category = decodeHtmlEntities(review.subject.category ?? "");
  const comment = decodeHtmlEntities(review.comment);
  const attrs = review.subject.attributes as Record<string, unknown> | undefined;
  const addrRaw = attrs && typeof attrs.address === "string" ? attrs.address : "";
  const placeName = addrRaw ? decodeHtmlEntities(addrRaw) : null;
  const isOwner = session?.user.id === review.user_id;
  const authorName = authorQuery.data?.display_name ?? "Author";
  const coords = coordsFromReview(review);
  const hasCoords = coords !== null;
  const providerUrl = review.subject.provider_url?.trim();
  const openLink =
    providerUrl
      ? {
          href: providerUrl,
          label: openLinkLabelForSubject(review.subject.type, providerUrl),
        }
      : null;

  return (
    <MapsApiProvider>
      <div className="flex flex-col gap-6">
        <BackLink />
        <Card>
          <CardHeader className="gap-3">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="muted">{category}</Badge>
              {placeName ? (
                <Badge variant="accent">
                  <MapPin size={12} /> {placeName}
                </Badge>
              ) : null}
            </div>
            <CardTitle className="text-3xl">{subjectName}</CardTitle>
            <CardDescription className="flex flex-wrap items-center gap-3">
              <RatingStars value={review.rating} size={20} />
              <span>{formatRating(review.rating)} / 5</span>
              <span>•</span>
              <Link to={`/users/${review.user_id}`} className="hover:text-primary">
                {authorName}
              </Link>
              <span>•</span>
              <span>Posted {formatDate(review.created_at)}</span>
              {review.updated_at !== review.created_at ? (
                <>
                  <span>•</span>
                  <span>Updated {formatDate(review.updated_at)}</span>
                </>
              ) : null}
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-6">
            <p className="whitespace-pre-wrap text-base leading-relaxed text-foreground/90">
              {comment}
            </p>
            {openLink && review.subject.type === "media" ? (
              <Card className="border-border/80 bg-muted/20">
                <CardHeader className="gap-1 pb-2">
                  <CardTitle className="text-lg">External link</CardTitle>
                  <CardDescription>Opens the canonical page for this media.</CardDescription>
                </CardHeader>
                <CardContent className="pt-0">
                  <a
                    href={openLink.href}
                    target="_blank"
                    rel="noopener noreferrer"
                    data-testid="subject-provider-link"
                    className="text-sm font-medium text-primary underline-offset-4 hover:underline"
                  >
                    {openLink.label}
                  </a>
                </CardContent>
              </Card>
            ) : openLink ? (
              <p>
                <a
                  href={openLink.href}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-sm font-medium text-primary underline-offset-4 hover:underline"
                >
                  {openLink.label}
                </a>
              </p>
            ) : null}
            {hasCoords ? (
              <div className="flex flex-col gap-2">
                <LocationView
                  latitude={coords.lat}
                  longitude={coords.lng}
                  placeName={placeName}
                />
                <p className="text-xs text-muted-foreground">
                  Geo: {coords.lat.toFixed(4)}, {coords.lng.toFixed(4)}
                </p>
              </div>
            ) : null}
            {isOwner ? (
              <div className="flex flex-wrap gap-3">
                <Button asChild variant="secondary">
                  <Link to={`/reviews/${review.id}/edit`}>
                    <Pencil size={16} /> Edit
                  </Link>
                </Button>
                <Button
                  variant="destructive"
                  onClick={() => {
                    if (window.confirm("Delete this review?")) {
                      removeMutation.mutate();
                    }
                  }}
                  disabled={removeMutation.isPending}
                >
                  <Trash2 size={16} />{" "}
                  {removeMutation.isPending ? "Deleting..." : "Delete"}
                </Button>
              </div>
            ) : null}
          </CardContent>
        </Card>
        <RelatedSubjectReviews review={review} />
      </div>
    </MapsApiProvider>
  );
}

function BackLink() {
  return (
    <Link
      to="/reviews"
      className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-primary"
    >
      <ArrowLeft size={14} /> Back to reviews
    </Link>
  );
}
