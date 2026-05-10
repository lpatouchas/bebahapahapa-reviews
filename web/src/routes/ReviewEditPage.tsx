import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Link, Navigate, useNavigate, useParams } from "react-router-dom";
import { ArrowLeft } from "lucide-react";

import { useAuth } from "@/auth/AuthContext";
import { ErrorBanner } from "@/components/ErrorBanner";
import { MapsApiProvider } from "@/components/MapsApiProvider";
import { ReviewForm } from "@/components/ReviewForm";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { useToast } from "@/components/ui/toast";
import { fetchReview, queryKeys, updateReview } from "@/lib/queries";
import { reviewToDefaultSubjectInput } from "@/lib/reviewSubjectDefaults";
import type { UpdateReviewRequest } from "@/types/api";

export function ReviewEditPage() {
  const { id = "" } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const { session } = useAuth();
  const { toast } = useToast();
  const [serverError, setServerError] = useState<unknown>(null);

  const query = useQuery({
    queryKey: queryKeys.review(id),
    queryFn: () => fetchReview(id),
    enabled: Boolean(id),
  });

  const mutation = useMutation({
    mutationFn: (input: UpdateReviewRequest) => updateReview(id, input),
    onSuccess: async (review) => {
      await qc.invalidateQueries({ queryKey: queryKeys.review(id) });
      await qc.invalidateQueries({ queryKey: ["reviews"] });
      toast({
        title: "Review updated",
        description: `${review.subject.display_name} saved.`,
        variant: "success",
      });
      navigate(`/reviews/${review.id}`, { replace: true });
    },
  });

  if (query.isError) {
    return (
      <div className="flex flex-col gap-4">
        <BackLink id={id} />
        <ErrorBanner error={query.error} />
      </div>
    );
  }

  if (query.isLoading || !query.data) {
    return (
      <div className="flex flex-col gap-4">
        <BackLink id={id} />
        <div className="h-72 animate-pulse rounded-3xl border border-border/50 bg-card/40" />
      </div>
    );
  }

  if (session && query.data.user_id !== session.user.id) {
    return <Navigate to={`/reviews/${id}`} replace />;
  }

  return (
    <MapsApiProvider>
      <div className="flex flex-col gap-4">
        <BackLink id={id} />
        <Card>
          <CardHeader>
            <CardTitle>Edit review</CardTitle>
            <CardDescription>Tweak the details and save.</CardDescription>
          </CardHeader>
          <CardContent>
            <ReviewForm
              defaultValues={{
                subject: reviewToDefaultSubjectInput(query.data),
                rating: query.data.rating,
                comment: query.data.comment,
              }}
              submitLabel="Save changes"
              onSubmit={async (values) => {
                setServerError(null);
                try {
                  await mutation.mutateAsync(values);
                } catch (err) {
                  setServerError(err);
                  throw err;
                }
              }}
              onCancel={() => navigate(`/reviews/${id}`)}
              serverError={serverError}
            />
          </CardContent>
        </Card>
      </div>
    </MapsApiProvider>
  );
}

function BackLink({ id }: { id: string }) {
  return (
    <Link
      to={`/reviews/${id}`}
      className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-primary"
    >
      <ArrowLeft size={14} /> Back to review
    </Link>
  );
}
