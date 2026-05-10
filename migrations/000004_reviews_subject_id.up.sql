ALTER TABLE reviews
    ADD COLUMN subject_id UUID REFERENCES subjects (id) ON DELETE SET NULL;

CREATE INDEX idx_reviews_subject_id ON reviews (subject_id) WHERE subject_id IS NOT NULL;
