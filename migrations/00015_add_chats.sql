-- +goose Up
CREATE TABLE IF NOT EXISTS public.chats (
    id BIGSERIAL PRIMARY KEY,
    initiator_id BIGINT NOT NULL REFERENCES public.users (id),
    recipient_id BIGINT NOT NULL REFERENCES public.users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    recipient_opened_at TIMESTAMPTZ,
    CONSTRAINT chk_chats_distinct_participants CHECK (initiator_id <> recipient_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_chats_participant_pair
    ON public.chats ((LEAST(initiator_id, recipient_id)), (GREATEST(initiator_id, recipient_id)));
CREATE INDEX IF NOT EXISTS idx_chats_initiator_id ON public.chats (initiator_id);
CREATE INDEX IF NOT EXISTS idx_chats_recipient_id ON public.chats (recipient_id);

CREATE TABLE IF NOT EXISTS public.chat_messages (
    id BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL REFERENCES public.chats (id),
    sender_id BIGINT NOT NULL REFERENCES public.users (id),
    type TEXT NOT NULL,
    text TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uni_chat_messages_chat_id_id UNIQUE (chat_id, id),
    CONSTRAINT chk_chat_messages_type CHECK (type = 'text'),
    CONSTRAINT chk_chat_messages_text CHECK (char_length(text) BETWEEN 1 AND 3000 AND text ~ '[^[:space:]]')
);

CREATE INDEX IF NOT EXISTS idx_chat_messages_chat_id_created_at_id
    ON public.chat_messages (chat_id, created_at, id);

CREATE TABLE IF NOT EXISTS public.chat_read_states (
    chat_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES public.users (id),
    last_read_message_id BIGINT NOT NULL,
    PRIMARY KEY (chat_id, user_id),
    CONSTRAINT fk_chat_read_states_message FOREIGN KEY (chat_id, last_read_message_id)
        REFERENCES public.chat_messages (chat_id, id)
);

-- +goose Down
DROP TABLE IF EXISTS public.chat_read_states;
DROP TABLE IF EXISTS public.chat_messages;
DROP TABLE IF EXISTS public.chats;
