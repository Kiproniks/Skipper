-- +goose Up
ALTER TABLE public.chats
    ADD COLUMN IF NOT EXISTS initiator_hidden_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS recipient_hidden_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE public.chats
    DROP COLUMN IF EXISTS initiator_hidden_at,
    DROP COLUMN IF EXISTS recipient_hidden_at;
