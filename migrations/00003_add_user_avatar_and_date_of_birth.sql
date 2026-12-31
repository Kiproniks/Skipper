-- +goose Up
ALTER TABLE public.users
    ADD COLUMN IF NOT EXISTS avatar_key TEXT,
    ADD COLUMN IF NOT EXISTS date_of_birth DATE;

-- +goose Down
ALTER TABLE public.users
    DROP COLUMN IF EXISTS date_of_birth,
    DROP COLUMN IF EXISTS avatar_key;
