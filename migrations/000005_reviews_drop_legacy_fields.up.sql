-- Backfill subjects for reviews that still lack subject_id, then drop legacy review columns.

WITH expanded AS (
    SELECT
        r.id AS review_id,
        gen_random_uuid() AS new_subject_id,
        r.subject_name,
        r.category,
        r.latitude,
        r.longitude,
        r.place_name,
        r.created_at,
        r.updated_at
    FROM reviews r
    WHERE r.subject_id IS NULL
),
_ins AS (
    INSERT INTO subjects (id, type, provider, external_id, display_name, category, attributes, created_at, updated_at)
    SELECT
        e.new_subject_id,
        'place',
        NULL,
        NULL,
        e.subject_name,
        NULLIF(TRIM(e.category), ''),
        CASE
            WHEN e.latitude IS NOT NULL AND e.longitude IS NOT NULL THEN
                jsonb_strip_nulls(
                    jsonb_build_object(
                        'latitude', e.latitude,
                        'longitude', e.longitude,
                        'address', NULLIF(TRIM(COALESCE(e.place_name, '')), '')
                    )
                )
            ELSE '{}'::jsonb
        END,
        e.created_at,
        e.updated_at
    FROM expanded e
)
UPDATE reviews r
SET subject_id = e.new_subject_id
FROM expanded e
WHERE r.id = e.review_id;

ALTER TABLE reviews DROP CONSTRAINT IF EXISTS reviews_subject_id_fkey;

ALTER TABLE reviews
    ALTER COLUMN subject_id SET NOT NULL;

ALTER TABLE reviews
    ADD CONSTRAINT reviews_subject_id_fkey
        FOREIGN KEY (subject_id) REFERENCES subjects (id) ON DELETE RESTRICT;

DROP INDEX IF EXISTS idx_reviews_subject_id;
CREATE INDEX idx_reviews_subject_id ON reviews (subject_id);

DROP INDEX IF EXISTS idx_reviews_category;
DROP INDEX IF EXISTS idx_reviews_lat_lng;

ALTER TABLE reviews
    DROP COLUMN subject_name,
    DROP COLUMN category,
    DROP COLUMN latitude,
    DROP COLUMN longitude,
    DROP COLUMN place_name;
