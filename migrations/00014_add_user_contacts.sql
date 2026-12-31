-- +goose Up
ALTER TABLE public.users
    ADD COLUMN IF NOT EXISTS contacts JSONB NOT NULL DEFAULT '[]'::jsonb
    CONSTRAINT chk_users_contacts_array CHECK (jsonb_typeof(contacts) = 'array');

-- +goose Down
ALTER TABLE public.users
    DROP COLUMN IF EXISTS contacts;
