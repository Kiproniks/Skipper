-- +goose Up
ALTER TABLE public.refresh_sessions
    ADD COLUMN IF NOT EXISTS device TEXT,
    ADD COLUMN IF NOT EXISTS last_used_at TIMESTAMPTZ;

UPDATE public.refresh_sessions
SET device = COALESCE(device, 'Unknown device'),
    last_used_at = COALESCE(last_used_at, created_at)
WHERE device IS NULL OR last_used_at IS NULL;

ALTER TABLE public.refresh_sessions
    ALTER COLUMN device SET NOT NULL,
    ALTER COLUMN last_used_at SET NOT NULL;

-- +goose Down
ALTER TABLE public.refresh_sessions
    DROP COLUMN IF EXISTS last_used_at,
    DROP COLUMN IF EXISTS device;
