-- +goose Up
ALTER TABLE public.mentor_applications
    ADD COLUMN IF NOT EXISTS is_repeat BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE public.mentor_application_skills
    ADD COLUMN IF NOT EXISTS action TEXT NOT NULL DEFAULT 'add'
    CHECK (action IN ('add', 'remove'));

DROP INDEX IF EXISTS public.uni_mentor_applications_user_industry;
CREATE UNIQUE INDEX IF NOT EXISTS uni_mentor_applications_user_industry
    ON public.mentor_applications (user_id, industry_id)
    WHERE archived_at IS NULL AND status IN ('new', 'pending');

CREATE INDEX IF NOT EXISTS idx_mentor_applications_approved
    ON public.mentor_applications (user_id, industry_id)
    WHERE archived_at IS NULL AND status = 'approved';

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.mentor_applications WHERE is_repeat)
        OR EXISTS (SELECT 1 FROM public.mentor_application_skills WHERE action = 'remove') THEN
        RAISE EXCEPTION 'Cannot revert while repeat applications or skill removals exist';
    END IF;
END $$;
-- +goose StatementEnd

DROP INDEX IF EXISTS public.idx_mentor_applications_approved;
DROP INDEX IF EXISTS public.uni_mentor_applications_user_industry;
CREATE UNIQUE INDEX IF NOT EXISTS uni_mentor_applications_user_industry
    ON public.mentor_applications (user_id, industry_id)
    WHERE archived_at IS NULL AND status IN ('new', 'pending', 'approved');

ALTER TABLE public.mentor_application_skills DROP COLUMN IF EXISTS action;
ALTER TABLE public.mentor_applications DROP COLUMN IF EXISTS is_repeat;
