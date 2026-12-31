-- +goose Up
CREATE TABLE IF NOT EXISTS public.users (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone_number VARCHAR(16),
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(15) NOT NULL,
    created_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON public.users (email);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone_number ON public.users (phone_number);

CREATE TABLE IF NOT EXISTS public.refresh_sessions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    token_hash BYTEA NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT uni_refresh_sessions_token_hash UNIQUE (token_hash)
);

CREATE INDEX IF NOT EXISTS idx_refresh_sessions_expires_at ON public.refresh_sessions (expires_at);
CREATE INDEX IF NOT EXISTS idx_refresh_sessions_user_id ON public.refresh_sessions (user_id);

-- +goose Down
DROP TABLE IF EXISTS public.refresh_sessions;
DROP TABLE IF EXISTS public.users;
