-- +goose Up
ALTER TABLE public.chat_messages
    ADD COLUMN IF NOT EXISTS client_message_id UUID;

CREATE UNIQUE INDEX IF NOT EXISTS idx_chat_messages_client_message_id
    ON public.chat_messages (chat_id, sender_id, client_message_id);

-- +goose Down
DROP INDEX IF EXISTS public.idx_chat_messages_client_message_id;
ALTER TABLE public.chat_messages
    DROP COLUMN IF EXISTS client_message_id;
