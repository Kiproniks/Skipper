-- +goose Up
CREATE TABLE IF NOT EXISTS public.consultation_offers (
    id BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL REFERENCES public.chats (id),
    mentor_id BIGINT NOT NULL REFERENCES public.users (id),
    mentee_id BIGINT NOT NULL REFERENCES public.users (id),
    title VARCHAR(200) NOT NULL CHECK (title ~ '[^[:space:]]'),
    description TEXT NOT NULL CHECK (char_length(description) BETWEEN 1 AND 5500 AND description ~ '[^[:space:]]'),
    starts_at TIMESTAMPTZ,
    duration_minutes INTEGER CHECK (duration_minutes BETWEEN 1 AND 1440),
    price INTEGER CHECK (price >= 0),
    consultation_type TEXT NOT NULL DEFAULT 'single' CHECK (consultation_type IN ('single', 'series', 'goal')),
    sessions_count INTEGER CHECK (sessions_count BETWEEN 2 AND 100),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'rejected')),
    created_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    decided_at TIMESTAMPTZ,
    UNIQUE (chat_id, id),
    CHECK (mentor_id <> mentee_id),
    CHECK ((consultation_type = 'series' AND sessions_count IS NOT NULL) OR (consultation_type IN ('single', 'goal') AND sessions_count IS NULL)),
    CHECK (starts_at > created_at),
    CHECK (expires_at = LEAST(created_at + INTERVAL '24 hours', starts_at)),
    CHECK ((status = 'pending' AND decided_at IS NULL) OR (status <> 'pending' AND decided_at IS NOT NULL)),
    CHECK (status <> 'accepted' OR decided_at < expires_at)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_consultation_offers_pending_chat ON public.consultation_offers (chat_id) WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS idx_consultation_offers_expiration ON public.consultation_offers (expires_at, id) WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS idx_consultation_offers_mentor ON public.consultation_offers (mentor_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_consultation_offers_mentee ON public.consultation_offers (mentee_id, created_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS public.consultations (
    id BIGSERIAL PRIMARY KEY,
    offer_id BIGINT NOT NULL UNIQUE,
    chat_id BIGINT NOT NULL REFERENCES public.chats (id),
    status TEXT NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'awaiting_confirmation', 'disputed', 'completed', 'cancelled')),
    completed_sessions_count INTEGER NOT NULL DEFAULT 0 CHECK (completed_sessions_count BETWEEN 0 AND 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    awaiting_since TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    cancellation_reason TEXT,
    dispute_reason TEXT,
    FOREIGN KEY (chat_id, offer_id) REFERENCES public.consultation_offers (chat_id, id)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_consultations_active_chat ON public.consultations (chat_id) WHERE status IN ('scheduled', 'awaiting_confirmation', 'disputed');

ALTER TABLE public.chat_messages ADD COLUMN IF NOT EXISTS consultation_offer_id BIGINT;
ALTER TABLE public.chat_messages ALTER COLUMN text DROP NOT NULL;
ALTER TABLE public.chat_messages DROP CONSTRAINT IF EXISTS chk_chat_messages_type;
ALTER TABLE public.chat_messages DROP CONSTRAINT IF EXISTS chk_chat_messages_text;
ALTER TABLE public.chat_messages ADD CONSTRAINT fk_chat_message_offer FOREIGN KEY (chat_id, consultation_offer_id) REFERENCES public.consultation_offers (chat_id, id);
ALTER TABLE public.chat_messages ADD CONSTRAINT chk_chat_messages_content CHECK (
    (type = 'text' AND consultation_offer_id IS NULL AND text IS NOT NULL AND char_length(text) BETWEEN 1 AND 3000 AND text ~ '[^[:space:]]')
    OR (type = 'consultation_proposal' AND consultation_offer_id IS NOT NULL AND text IS NULL AND client_message_id IS NULL)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_chat_messages_offer ON public.chat_messages (consultation_offer_id) WHERE consultation_offer_id IS NOT NULL;

INSERT INTO public.permissions (code, description) VALUES
    ('consultation_offers.create', 'Создать предложение консультации'),
    ('consultation_offers.read_own', 'Прочитать свои предложения консультаций'),
    ('consultation_offers.accept_own', 'Принять полученное предложение'),
    ('consultation_offers.reject_own', 'Отклонить полученное предложение')
ON CONFLICT (code) DO NOTHING;
INSERT INTO public.role_permissions (role_code, permission_code) VALUES
    ('mentor', 'consultation_offers.create'),
    ('mentor', 'consultation_offers.read_own'),
    ('mentee', 'consultation_offers.read_own'),
    ('mentee', 'consultation_offers.accept_own'),
    ('mentee', 'consultation_offers.reject_own')
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- +goose Down
DELETE FROM public.role_permissions WHERE permission_code LIKE 'consultation_offers.%';
DELETE FROM public.permissions WHERE code LIKE 'consultation_offers.%';
DELETE FROM public.chat_read_states WHERE last_read_message_id IN (SELECT id FROM public.chat_messages WHERE type = 'consultation_proposal');
DELETE FROM public.chat_messages WHERE type = 'consultation_proposal';
ALTER TABLE public.chat_messages DROP CONSTRAINT IF EXISTS chk_chat_messages_content;
ALTER TABLE public.chat_messages DROP CONSTRAINT IF EXISTS fk_chat_message_offer;
DROP INDEX IF EXISTS public.idx_chat_messages_offer;
ALTER TABLE public.chat_messages DROP COLUMN IF EXISTS consultation_offer_id;
ALTER TABLE public.chat_messages ALTER COLUMN text SET NOT NULL;
ALTER TABLE public.chat_messages ADD CONSTRAINT chk_chat_messages_type CHECK (type = 'text');
ALTER TABLE public.chat_messages ADD CONSTRAINT chk_chat_messages_text CHECK (char_length(text) BETWEEN 1 AND 3000 AND text ~ '[^[:space:]]');
DROP TABLE IF EXISTS public.consultations;
DROP TABLE IF EXISTS public.consultation_offers;
