-- +goose Up
DROP INDEX IF EXISTS public.idx_consultations_active_chat;

CREATE INDEX IF NOT EXISTS idx_consultations_active_chat
    ON public.consultations (chat_id)
    WHERE status IN ('scheduled', 'awaiting_confirmation', 'disputed');

-- +goose Down
DROP INDEX IF EXISTS public.idx_consultations_active_chat;

CREATE UNIQUE INDEX IF NOT EXISTS idx_consultations_active_chat
    ON public.consultations (chat_id)
    WHERE status IN ('scheduled', 'awaiting_confirmation', 'disputed');
