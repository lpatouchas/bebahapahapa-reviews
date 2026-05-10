import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { ArrowLeft } from "lucide-react";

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
import { createReview } from "@/lib/queries";
import type { CreateReviewRequest } from "@/types/api";

export function ReviewCreatePage() {
  const navigate = useNavigate();
  const qc = useQueryClient();
  const { toast } = useToast();
  const [serverError, setServerError] = useState<unknown>(null);

  const mutation = useMutation({
    mutationFn: (input: CreateReviewRequest) => createReview(input),
    onSuccess: async (review) => {
      await qc.invalidateQueries({ queryKey: ["reviews"] });
      toast({
        title: "Review posted",
        description: `${review.subject.display_name} is live.`,
        variant: "success",
      });
      navigate(`/reviews/${review.id}`, { replace: true });
    },
  });

  return (
    <MapsApiProvider>
      <div className="flex flex-col gap-4">
        <Link
          to="/reviews"
          className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-primary"
        >
          <ArrowLeft size={14} /> Back to reviews
        </Link>
        <Card>
          <CardHeader>
            <CardTitle>New review</CardTitle>
            <CardDescription>
              Share your impression. Half-star ratings allowed; geo is optional.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <ReviewForm
              locationFirst
              submitLabel="Post review"
              onSubmit={async (values) => {
                setServerError(null);
                try {
                  await mutation.mutateAsync(values);
                } catch (err) {
                  setServerError(err);
                  throw err;
                }
              }}
              onCancel={() => navigate(-1)}
              serverError={serverError}
            />
          </CardContent>
        </Card>
      </div>
    </MapsApiProvider>
  );
}
