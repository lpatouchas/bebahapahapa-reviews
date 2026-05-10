CREATE TABLE reviews (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    subject_name VARCHAR(512) NOT NULL,
    category VARCHAR(256) NOT NULL,
    rating NUMERIC(3, 1) NOT NULL,
    comment TEXT NOT NULL,
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    place_name VARCHAR(512),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_reviews_user_id ON reviews (user_id);
CREATE INDEX idx_reviews_category ON reviews (category);
CREATE INDEX idx_reviews_lat_lng ON reviews (latitude, longitude)
    WHERE latitude IS NOT NULL AND longitude IS NOT NULL;
