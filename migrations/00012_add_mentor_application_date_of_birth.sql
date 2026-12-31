-- +goose Up
ALTER TABLE public.mentor_applications
    ADD COLUMN IF NOT EXISTS date_of_birth DATE;

-- +goose Down
ALTER TABLE public.mentor_applications
    DROP COLUMN IF EXISTS date_of_birth;
