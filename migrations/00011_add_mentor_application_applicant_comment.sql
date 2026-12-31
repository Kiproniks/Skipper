-- +goose Up
ALTER TABLE public.mentor_applications
    ADD COLUMN IF NOT EXISTS applicant_comment TEXT
    CONSTRAINT chk_mentor_applications_applicant_comment_length
    CHECK (char_length(applicant_comment) <= 3000);

-- +goose Down
ALTER TABLE public.mentor_applications
    DROP COLUMN IF EXISTS applicant_comment;
