-- +goose Up
CREATE TABLE IF NOT EXISTS public.mentor_applications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    industry_id BIGINT NOT NULL,
    status TEXT NOT NULL DEFAULT 'new',
    work_experience JSONB NOT NULL DEFAULT '[]'::jsonb,
    reviewer_id BIGINT,
    reviewed_at TIMESTAMPTZ,
    comment TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    archived_at TIMESTAMPTZ,

    CONSTRAINT fk_mentor_applications_user
        FOREIGN KEY (user_id) REFERENCES public.users (id),
    CONSTRAINT fk_mentor_applications_industry
        FOREIGN KEY (industry_id) REFERENCES public.industries (id),
    CONSTRAINT fk_mentor_applications_reviewer
        FOREIGN KEY (reviewer_id) REFERENCES public.users (id),
    CONSTRAINT chk_mentor_applications_status
        CHECK (status IN ('new', 'pending', 'approved', 'rejected')),
    CONSTRAINT chk_mentor_applications_review
        CHECK (
            (status IN ('new', 'pending') AND reviewer_id IS NULL AND reviewed_at IS NULL)
            OR (status IN ('approved', 'rejected') AND reviewer_id IS NOT NULL AND reviewed_at IS NOT NULL)
        ),
    CONSTRAINT chk_mentor_applications_archive
        CHECK (archived_at IS NULL OR status IN ('approved', 'rejected')),
    CONSTRAINT chk_mentor_applications_comment_length
        CHECK (char_length(comment) <= 3000),
    CONSTRAINT chk_mentor_applications_work_experience
        CHECK (CASE jsonb_typeof(work_experience)
            WHEN 'array' THEN jsonb_array_length(work_experience) <= 20
            ELSE FALSE
        END)
);

CREATE UNIQUE INDEX IF NOT EXISTS uni_mentor_applications_user_industry
    ON public.mentor_applications (user_id, industry_id)
    WHERE archived_at IS NULL AND status IN ('new', 'pending', 'approved');

CREATE INDEX IF NOT EXISTS idx_mentor_applications_user_id
    ON public.mentor_applications (user_id);

CREATE TABLE IF NOT EXISTS public.mentor_application_skills (
    application_id BIGINT NOT NULL,
    skill_id BIGINT NOT NULL,
    PRIMARY KEY (application_id, skill_id),

    CONSTRAINT fk_mentor_application_skills_application
        FOREIGN KEY (application_id) REFERENCES public.mentor_applications (id)
        ON DELETE CASCADE,
    CONSTRAINT fk_mentor_application_skills_skill
        FOREIGN KEY (skill_id) REFERENCES public.skills (id)
);

-- +goose Down
DROP TABLE IF EXISTS public.mentor_application_skills;
DROP TABLE IF EXISTS public.mentor_applications;
