-- +goose Up
CREATE TABLE IF NOT EXISTS public.websocket_tickets (
    token_hash BYTEA PRIMARY KEY,
    session_id BIGINT NOT NULL REFERENCES public.refresh_sessions (id) ON DELETE CASCADE,
    access_expires_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_websocket_tickets_session_id ON public.websocket_tickets (session_id);
CREATE INDEX IF NOT EXISTS idx_websocket_tickets_expires_at ON public.websocket_tickets (expires_at);

-- +goose Down
DROP TABLE IF EXISTS public.websocket_tickets;
