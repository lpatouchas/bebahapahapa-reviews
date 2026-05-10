-- Best-effort rollback: restore legacy columns and nullable subject_id (pre-1.13 shape).

ALTER TABLE reviews DROP CONSTRAINT IF EXISTS reviews_subject_id_fkey;

ALTER TABLE reviews
    ADD COLUMN subject_name VARCHAR(512) NOT NULL DEFAULT '',
    ADD COLUMN category VARCHAR(256) NOT NULL DEFAULT 'general',
    ADD COLUMN latitude DOUBLE PRECISION,
    ADD COLUMN longitude DOUBLE PRECISION,
    ADD COLUMN place_name VARCHAR(512);

UPDATE reviews r
SET
    subject_name = COALESCE(NULLIF(TRIM(s.display_name), ''), 'unknown'),
    category = COALESCE(NULLIF(TRIM(s.category), ''), 'general'),
    latitude = (NULLIF(s.attributes ->> 'latitude', ''))::double precision,
    longitude = (NULLIF(s.attributes ->> 'longitude', ''))::double precision,
    place_name = NULLIF(TRIM(s.attributes ->> 'address'), '')
FROM subjects s
WHERE r.subject_id = s.id;

ALTER TABLE reviews ALTER COLUMN subject_id DROP NOT NULL;

ALTER TABLE reviews
    ADD CONSTRAINT reviews_subject_id_fkey
        FOREIGN KEY (subject_id) REFERENCES subjects (id) ON DELETE SET NULL;

DROP INDEX IF EXISTS idx_reviews_subject_id;
CREATE INDEX idx_reviews_subject_id ON reviews (subject_id) WHERE subject_id IS NOT NULL;

CREATE INDEX idx_reviews_category ON reviews (category);
CREATE INDEX idx_reviews_lat_lng ON reviews (latitude, longitude)
    WHERE latitude IS NOT NULL AND longitude IS NOT NULL;

ALTER TABLE reviews ALTER COLUMN subject_name DROP DEFAULT;
ALTER TABLE reviews ALTER COLUMN category DROP DEFAULT;
