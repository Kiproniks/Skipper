-- +goose Up
ALTER TABLE public.users ADD COLUMN IF NOT EXISTS last_seen_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE public.users DROP COLUMN IF EXISTS last_seen_at;
