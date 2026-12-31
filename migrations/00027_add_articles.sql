-- +goose Up
CREATE TABLE IF NOT EXISTS public.articles (
    id BIGSERIAL PRIMARY KEY,
    author_id BIGINT NOT NULL REFERENCES public.users (id),
    title VARCHAR(200) NOT NULL CHECK (title ~ '[^[:space:]]'),
    content JSONB NOT NULL CHECK (jsonb_typeof(content) = 'array' AND jsonb_array_length(content) > 0),
    cover_url TEXT,
    visibility TEXT NOT NULL DEFAULT 'published' CHECK (visibility IN ('published', 'hidden')),
    moderation_status TEXT CHECK (moderation_status IN ('changes_requested', 'pending_review')),
    moderation_reason TEXT CHECK (char_length(moderation_reason) BETWEEN 1 AND 1000),
    published_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    deleted_at TIMESTAMPTZ,
    CHECK (
        (visibility = 'published' AND moderation_status IS NULL AND moderation_reason IS NULL)
        OR (visibility = 'hidden' AND moderation_status IS NOT NULL AND moderation_reason IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS idx_articles_published ON public.articles (published_at DESC, id DESC)
    WHERE deleted_at IS NULL AND visibility = 'published';
CREATE INDEX IF NOT EXISTS idx_articles_author ON public.articles (author_id, published_at DESC, id DESC)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS public.article_reviews (
    id BIGSERIAL PRIMARY KEY,
    article_id BIGINT NOT NULL REFERENCES public.articles (id),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    status TEXT NOT NULL DEFAULT 'pending_review' CHECK (status IN ('pending_review', 'published', 'changes_requested')),
    reviewer_id BIGINT REFERENCES public.users (id),
    reason TEXT CHECK (char_length(reason) BETWEEN 1 AND 1000),
    decided_at TIMESTAMPTZ,
    CHECK (
        (status = 'pending_review' AND reviewer_id IS NULL AND decided_at IS NULL AND reason IS NULL)
        OR (status = 'published' AND reviewer_id IS NOT NULL AND decided_at IS NOT NULL AND reason IS NULL)
        OR (status = 'changes_requested' AND reviewer_id IS NOT NULL AND decided_at IS NOT NULL AND reason IS NOT NULL)
    )
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_article_reviews_pending ON public.article_reviews (article_id)
    WHERE status = 'pending_review';
CREATE INDEX IF NOT EXISTS idx_article_reviews_queue ON public.article_reviews (submitted_at, id)
    WHERE status = 'pending_review';

INSERT INTO public.permissions (code, description) VALUES
    ('articles.moderate', 'Moderate articles'),
    ('articles.create', 'Create articles'),
    ('articles.update_own', 'Update own articles'),
    ('articles.delete_own', 'Delete own articles')
ON CONFLICT (code) DO NOTHING;
INSERT INTO public.role_permissions (role_code, permission_code) VALUES
    ('admin', 'articles.moderate'),
    ('mentor', 'articles.create')
ON CONFLICT (role_code, permission_code) DO NOTHING;
INSERT INTO public.role_permissions (role_code, permission_code)
SELECT r.code, p.code FROM public.roles r
CROSS JOIN (VALUES ('articles.update_own'), ('articles.delete_own')) AS p(code)
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- +goose Down
DELETE FROM public.role_permissions WHERE permission_code IN ('articles.moderate', 'articles.create', 'articles.update_own', 'articles.delete_own');
DELETE FROM public.permissions WHERE code IN ('articles.moderate', 'articles.create', 'articles.update_own', 'articles.delete_own');
DROP TABLE IF EXISTS public.article_reviews;
DROP TABLE IF EXISTS public.articles;
