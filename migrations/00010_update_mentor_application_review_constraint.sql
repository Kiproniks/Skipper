-- +goose Up
ALTER TABLE public.mentor_applications
    DROP CONSTRAINT chk_mentor_applications_review;

UPDATE public.mentor_applications
SET status = 'new'
WHERE status = 'pending' AND reviewer_id IS NULL;

ALTER TABLE public.mentor_applications
    ADD CONSTRAINT chk_mentor_applications_review
    CHECK (
        (status = 'new' AND reviewer_id IS NULL AND reviewed_at IS NULL)
        OR (status = 'pending' AND reviewer_id IS NOT NULL AND reviewed_at IS NULL)
        OR (status IN ('approved', 'rejected') AND reviewer_id IS NOT NULL AND reviewed_at IS NOT NULL)
    );

-- +goose Down
ALTER TABLE public.mentor_applications
    DROP CONSTRAINT chk_mentor_applications_review,
    ADD CONSTRAINT chk_mentor_applications_review
    CHECK (
        (status IN ('new', 'pending') AND reviewer_id IS NULL AND reviewed_at IS NULL)
        OR (status IN ('approved', 'rejected') AND reviewer_id IS NOT NULL AND reviewed_at IS NOT NULL)
    );
