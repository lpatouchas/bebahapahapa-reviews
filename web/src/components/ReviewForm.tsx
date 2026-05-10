import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import { ErrorBanner } from "@/components/ErrorBanner";
import { RatingInput } from "@/components/RatingInput";
import { SubjectPicker } from "@/components/SubjectPicker";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { decodeHtmlEntities } from "@/lib/utils";
import type { CreateReviewRequest, SubjectInput } from "@/types/api";

const placeSubjectSchema = z
  .object({
    type: z.literal("place"),
    display_name: z.string().max(512),
    category: z.string().max(256),
    external_ref: z
      .object({
        provider: z.string(),
        external_id: z.string(),
      })
      .optional(),
    place: z
      .object({
        latitude: z.number().min(-90).max(90).nullable().optional(),
        longitude: z.number().min(-180).max(180).nullable().optional(),
        address: z.string().max(512).optional(),
      })
      .optional(),
  })
  .superRefine((sub, ctx) => {
    const d = sub.display_name.trim();
    const c = (sub.category ?? "").trim();
    if (!d) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["display_name"],
        message: "Enter what you are reviewing or pick a place on the map",
      });
    }
    if (!c) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["category"],
        message: "Category is required",
      });
    }
    const lat = sub.place?.latitude;
    const lng = sub.place?.longitude;
    const latPresent = lat !== undefined && lat !== null;
    const lonPresent = lng !== undefined && lng !== null;
    if (latPresent !== lonPresent) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: latPresent ? ["place", "longitude"] : ["place", "latitude"],
        message: "Latitude and longitude must be provided together",
      });
    }
  });

const mediaSubjectSchema = z
  .object({
    type: z.literal("media"),
    display_name: z.string().max(512),
    category: z.string().max(256).optional(),
    external_ref: z
      .object({
        provider: z.string(),
        external_id: z.string(),
      })
      .optional(),
    media: z
      .object({
        year: z.number().int().min(0).optional().nullable(),
      })
      .optional(),
  })
  .superRefine((sub, ctx) => {
    if (!sub.display_name.trim()) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["display_name"],
        message: "Enter a title",
      });
    }
  });

const subjectSchema = z.union([placeSubjectSchema, mediaSubjectSchema]);

const reviewSchema = z.object({
  rating: z
    .number({ invalid_type_error: "Rating is required" })
    .min(0, "Rating must be between 0 and 5")
    .max(5, "Rating must be between 0 and 5")
    .refine((value) => Number.isInteger(value * 2), {
      message: "Use half-star increments (e.g. 3.5)",
    }),
  comment: z
    .string()
    .min(1, "Comment is required")
    .max(10000, "Keep the comment under 10,000 characters"),
  subject: subjectSchema,
});

function defaultSubject(): SubjectInput {
  return { type: "place", display_name: "", category: "" };
}

type ReviewFormValues = z.infer<typeof reviewSchema>;

function normalizeSubjectForApi(s: SubjectInput): SubjectInput {
  if (s.type === "media") {
    const out: SubjectInput = {
      type: "media",
      display_name: decodeHtmlEntities(s.display_name.trim()),
      category: decodeHtmlEntities((s.category ?? "").trim()),
    };
    if (s.external_ref) {
      out.external_ref = s.external_ref;
    }
    if (s.media?.year !== undefined && s.media?.year !== null) {
      out.media = { year: s.media.year };
    }
    return out;
  }

  const lat = s.place?.latitude;
  const lng = s.place?.longitude;
  const hasCoords = lat != null && lng != null;
  const out: SubjectInput = {
    type: "place",
    display_name: decodeHtmlEntities(s.display_name.trim()),
    category: decodeHtmlEntities((s.category ?? "").trim()),
    place: hasCoords
      ? {
          latitude: lat,
          longitude: lng,
          ...(s.place?.address ? { address: s.place.address } : {}),
        }
      : undefined,
  };
  if (s.external_ref) {
    out.external_ref = s.external_ref;
  }
  return out;
}

function subjectFormDefaults(initial: SubjectInput): ReviewFormValues["subject"] {
  if (initial.type === "media") {
    return {
      type: "media",
      display_name: decodeHtmlEntities(initial.display_name ?? ""),
      category: decodeHtmlEntities((initial.category ?? "").trim()),
      external_ref: initial.external_ref,
      media: initial.media,
    };
  }
  return {
    type: "place",
    display_name: decodeHtmlEntities(initial.display_name ?? ""),
    category: decodeHtmlEntities(initial.category ?? ""),
    external_ref: initial.external_ref,
    place: initial.place,
  };
}

export interface ReviewFormDefaults {
  subject?: SubjectInput;
  rating?: number;
  comment?: string;
}

export interface ReviewFormProps {
  defaultValues?: ReviewFormDefaults;
  searchOrigin?: { lat: number; lng: number } | null;
  searchRegionCodes?: string[] | null;
  locationFirst?: boolean;
  submitLabel: string;
  onSubmit: (values: CreateReviewRequest) => Promise<void>;
  serverError?: unknown;
  onCancel?: () => void;
}

export function ReviewForm({
  defaultValues,
  searchOrigin,
  searchRegionCodes,
  locationFirst: _locationFirst = false,
  submitLabel,
  onSubmit,
  serverError,
  onCancel,
}: ReviewFormProps) {
  const initialSubject = defaultValues?.subject ?? defaultSubject();
  const {
    register,
    control,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<ReviewFormValues>({
    resolver: zodResolver(reviewSchema),
    defaultValues: {
      rating: defaultValues?.rating ?? 4,
      comment: decodeHtmlEntities(defaultValues?.comment ?? ""),
      subject: subjectFormDefaults(initialSubject),
    },
  });

  const submit = handleSubmit(async (values) => {
    await onSubmit({
      rating: values.rating,
      comment: values.comment.trim(),
      subject: normalizeSubjectForApi(values.subject),
    });
  });

  const subjectSection = (
    <Controller
      control={control}
      name="subject"
      render={({ field }) => {
        const subErr = errors.subject as
          | {
              display_name?: { message?: string };
              category?: { message?: string };
              place?: { latitude?: { message?: string }; longitude?: { message?: string } };
              media?: { year?: { message?: string } };
            }
          | undefined;
        return (
          <div className="flex flex-col gap-1">
            <SubjectPicker
              value={field.value}
              onChange={field.onChange}
              searchOrigin={searchOrigin}
              searchRegionCodes={searchRegionCodes}
            />
            {subErr?.display_name ? (
              <p className="text-xs text-destructive">{subErr.display_name.message}</p>
            ) : null}
            {subErr?.category ? (
              <p className="text-xs text-destructive">{subErr.category.message}</p>
            ) : null}
            {subErr?.place?.latitude || subErr?.place?.longitude ? (
              <p className="text-xs text-destructive">
                {subErr.place?.latitude?.message ?? subErr.place?.longitude?.message}
              </p>
            ) : null}
            {subErr?.media?.year ? (
              <p className="text-xs text-destructive">{subErr.media.year.message}</p>
            ) : null}
          </div>
        );
      }}
    />
  );

  return (
    <form onSubmit={submit} className="flex flex-col gap-5" noValidate>
      <ErrorBanner error={serverError} />
      {subjectSection}

      <Controller
        control={control}
        name="rating"
        render={({ field }) => (
          <RatingInput
            value={field.value ?? 0}
            onChange={field.onChange}
            disabled={isSubmitting}
            error={errors.rating?.message}
          />
        )}
      />

      <div className="flex flex-col gap-2">
        <Label htmlFor="comment">Comment</Label>
        <Textarea
          id="comment"
          aria-invalid={errors.comment ? true : undefined}
          {...register("comment")}
        />
        {errors.comment ? (
          <p className="text-xs text-destructive">{errors.comment.message}</p>
        ) : null}
      </div>

      <div className="flex flex-wrap items-center justify-end gap-3">
        {onCancel ? (
          <Button type="button" variant="ghost" onClick={onCancel}>
            Cancel
          </Button>
        ) : null}
        <Button type="submit" disabled={isSubmitting}>
          {isSubmitting ? "Saving..." : submitLabel}
        </Button>
      </div>
    </form>
  );
}
