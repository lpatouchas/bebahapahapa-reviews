DROP INDEX IF EXISTS idx_reviews_subject_id;

ALTER TABLE reviews DROP COLUMN IF EXISTS subject_id;
