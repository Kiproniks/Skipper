-- +goose Up
ALTER TABLE public.chats ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'direct';
ALTER TABLE public.chats ALTER COLUMN initiator_id DROP NOT NULL;
ALTER TABLE public.chats ALTER COLUMN recipient_id DROP NOT NULL;
ALTER TABLE public.chats ADD CONSTRAINT chk_chats_kind CHECK (
    (kind = 'direct' AND initiator_id IS NOT NULL AND recipient_id IS NOT NULL)
    OR (kind = 'dispute' AND initiator_id IS NULL AND recipient_id IS NULL AND recipient_opened_at IS NULL)
);

CREATE TABLE IF NOT EXISTS public.disputes (
    id BIGSERIAL PRIMARY KEY,
    consultation_id BIGINT UNIQUE REFERENCES public.consultations (id),
    review_id BIGINT UNIQUE REFERENCES public.reviews (id),
    mentor_id BIGINT NOT NULL REFERENCES public.users (id),
    mentee_id BIGINT REFERENCES public.users (id),
    opened_by BIGINT NOT NULL REFERENCES public.users (id),
    admin_id BIGINT REFERENCES public.users (id),
    reason TEXT NOT NULL CHECK (char_length(reason) BETWEEN 1 AND 1000 AND reason ~ '[^[:space:]]'),
    comment TEXT CHECK (char_length(comment) BETWEEN 1 AND 3000 AND comment ~ '[^[:space:]]'),
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    closed_at TIMESTAMPTZ,
    decision TEXT CHECK (decision IN ('upheld', 'rejected')),
    decision_comment TEXT CHECK (char_length(decision_comment) BETWEEN 1 AND 3000 AND decision_comment ~ '[^[:space:]]'),
    CHECK ((consultation_id IS NOT NULL AND review_id IS NULL AND mentee_id IS NOT NULL AND mentor_id <> mentee_id AND opened_by IN (mentor_id, mentee_id))
        OR (review_id IS NOT NULL AND consultation_id IS NULL AND mentee_id IS NULL AND opened_by = mentor_id)),
    CHECK (admin_id IS NULL OR (admin_id <> mentor_id AND (mentee_id IS NULL OR admin_id <> mentee_id))),
    CHECK ((status = 'open' AND closed_at IS NULL AND decision IS NULL AND decision_comment IS NULL)
        OR (status = 'closed' AND admin_id IS NOT NULL AND closed_at IS NOT NULL AND decision IS NOT NULL AND decision_comment IS NOT NULL))
);
CREATE INDEX IF NOT EXISTS idx_disputes_queue ON public.disputes (status, created_at, id);
CREATE INDEX IF NOT EXISTS idx_disputes_mentor ON public.disputes (mentor_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_disputes_mentee ON public.disputes (mentee_id, created_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS public.dispute_chats (
    chat_id BIGINT PRIMARY KEY REFERENCES public.chats (id),
    dispute_id BIGINT NOT NULL REFERENCES public.disputes (id),
    party TEXT NOT NULL CHECK (party IN ('mentor', 'mentee')),
    participant_id BIGINT NOT NULL REFERENCES public.users (id),
    UNIQUE (dispute_id, party)
);

CREATE TABLE IF NOT EXISTS public.chat_message_attachments (
    message_id BIGINT PRIMARY KEY REFERENCES public.chat_messages (id),
    file_id BIGINT NOT NULL UNIQUE REFERENCES public.stored_files (id)
);

CREATE OR REPLACE VIEW public.mentor_stats AS
WITH completed AS (
    SELECT o.mentor_id, count(*) AS completed_sessions_count
    FROM public.consultations c
    JOIN public.consultation_offers o ON o.id = c.offer_id
    WHERE c.status = 'completed' OR (c.status = 'disputed' AND c.completed_at IS NOT NULL)
    GROUP BY o.mentor_id
), rated AS (
    SELECT mentor_id, count(*) AS reviews_count, round(avg(rating), 1)::double precision AS rating_average
    FROM public.reviews
    GROUP BY mentor_id
)
SELECT COALESCE(c.mentor_id, r.mentor_id) AS mentor_id,
       COALESCE(c.completed_sessions_count, 0) AS completed_sessions_count,
       COALESCE(r.reviews_count, 0) AS reviews_count, r.rating_average
FROM completed c FULL JOIN rated r ON r.mentor_id = c.mentor_id;

INSERT INTO public.permissions (code, description) VALUES
    ('disputes.create_own', 'Open disputes on own consultations and reviews'),
    ('disputes.read_own', 'Read own disputes'),
    ('disputes.read_any', 'Read dispute queue'),
    ('disputes.manage', 'Claim and close disputes')
ON CONFLICT (code) DO NOTHING;
INSERT INTO public.role_permissions (role_code, permission_code)
SELECT r.code, p.code FROM public.roles r
CROSS JOIN (VALUES ('disputes.create_own'), ('disputes.read_own')) AS p(code)
ON CONFLICT (role_code, permission_code) DO NOTHING;
INSERT INTO public.role_permissions (role_code, permission_code) VALUES
    ('admin', 'disputes.read_any'),
    ('admin', 'disputes.manage')
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.disputes) OR EXISTS (SELECT 1 FROM public.chat_message_attachments) THEN
        RAISE EXCEPTION 'Cannot remove disputes migration while disputes or message attachments exist';
    END IF;
END $$;
-- +goose StatementEnd
DELETE FROM public.role_permissions WHERE permission_code IN ('disputes.create_own', 'disputes.read_own', 'disputes.read_any', 'disputes.manage');
DELETE FROM public.permissions WHERE code IN ('disputes.create_own', 'disputes.read_own', 'disputes.read_any', 'disputes.manage');
DROP TABLE IF EXISTS public.chat_message_attachments;
DELETE FROM public.chat_read_states WHERE chat_id IN (SELECT chat_id FROM public.dispute_chats);
DELETE FROM public.chat_messages WHERE chat_id IN (SELECT chat_id FROM public.dispute_chats);
DROP TABLE IF EXISTS public.dispute_chats;
DELETE FROM public.chats WHERE kind = 'dispute';
DROP TABLE IF EXISTS public.disputes;
ALTER TABLE public.chats DROP CONSTRAINT IF EXISTS chk_chats_kind;
ALTER TABLE public.chats ALTER COLUMN initiator_id SET NOT NULL;
ALTER TABLE public.chats ALTER COLUMN recipient_id SET NOT NULL;
ALTER TABLE public.chats DROP COLUMN IF EXISTS kind;
CREATE OR REPLACE VIEW public.mentor_stats AS
WITH completed AS (
    SELECT o.mentor_id, count(*) AS completed_sessions_count
    FROM public.consultations c JOIN public.consultation_offers o ON o.id = c.offer_id
    WHERE c.status = 'completed' GROUP BY o.mentor_id
), rated AS (
    SELECT mentor_id, count(*) AS reviews_count, round(avg(rating), 1)::double precision AS rating_average
    FROM public.reviews GROUP BY mentor_id
)
SELECT COALESCE(c.mentor_id, r.mentor_id) AS mentor_id,
       COALESCE(c.completed_sessions_count, 0) AS completed_sessions_count,
       COALESCE(r.reviews_count, 0) AS reviews_count, r.rating_average
FROM completed c FULL JOIN rated r ON r.mentor_id = c.mentor_id;
