-- +goose Up
ALTER TABLE public.users ADD COLUMN IF NOT EXISTS disabled_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE public.users DROP COLUMN IF EXISTS disabled_at;
