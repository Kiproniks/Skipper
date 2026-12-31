-- +goose Up
CREATE TABLE IF NOT EXISTS public.reviews (
    id BIGSERIAL PRIMARY KEY,
    consultation_id BIGINT NOT NULL UNIQUE REFERENCES public.consultations (id),
    author_id BIGINT NOT NULL REFERENCES public.users (id),
    mentor_id BIGINT NOT NULL REFERENCES public.users (id),
    rating INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 5),
    text TEXT CHECK (char_length(text) BETWEEN 1 AND 3000 AND text ~ '[^[:space:]]'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    CHECK (author_id <> mentor_id)
);
CREATE INDEX IF NOT EXISTS idx_reviews_mentor_created ON public.reviews (mentor_id, created_at DESC, id DESC);

CREATE OR REPLACE VIEW public.mentor_stats AS
WITH completed AS (
    SELECT o.mentor_id, count(*) AS completed_sessions_count
    FROM public.consultations c
    JOIN public.consultation_offers o ON o.id = c.offer_id
    WHERE c.status = 'completed'
    GROUP BY o.mentor_id
), rated AS (
    SELECT mentor_id, count(*) AS reviews_count, round(avg(rating), 1)::double precision AS rating_average
    FROM public.reviews
    GROUP BY mentor_id
)
SELECT COALESCE(c.mentor_id, r.mentor_id) AS mentor_id,
       COALESCE(c.completed_sessions_count, 0) AS completed_sessions_count,
       COALESCE(r.reviews_count, 0) AS reviews_count, r.rating_average
FROM completed c FULL JOIN rated r ON r.mentor_id = c.mentor_id;

INSERT INTO public.permissions (code, description) VALUES ('reviews.create', 'Оставить отзыв о своей консультации')
ON CONFLICT (code) DO NOTHING;
INSERT INTO public.role_permissions (role_code, permission_code)
SELECT code, 'reviews.create' FROM public.roles
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- +goose Down
DELETE FROM public.role_permissions WHERE permission_code = 'reviews.create';
DELETE FROM public.permissions WHERE code = 'reviews.create';
DROP VIEW IF EXISTS public.mentor_stats;
DROP TABLE IF EXISTS public.reviews;
