-- +goose Up
CREATE TABLE IF NOT EXISTS public.mentor_services (
    id SERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    sessions_count INTEGER NOT NULL DEFAULT 0,
    session_duration_minutes INTEGER NOT NULL DEFAULT 0,
    price_amount BIGINT NOT NULL,
    currency VARCHAR(3) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_mentor_services_profile
        FOREIGN KEY (user_id) REFERENCES public.mentor_profiles (user_id)
        ON DELETE RESTRICT,
    CONSTRAINT chk_mentor_services_title_not_blank
        CHECK (title ~ '[^[:space:]]'),
    CONSTRAINT chk_mentor_services_description_not_blank
        CHECK (description ~ '[^[:space:]]'),
    CONSTRAINT chk_mentor_services_description_length
        CHECK (char_length(description) <= 5500),
    CONSTRAINT chk_mentor_services_sessions_count
        CHECK (sessions_count >= 0),
    CONSTRAINT chk_mentor_services_session_duration
        CHECK (session_duration_minutes >= 0),
    CONSTRAINT chk_mentor_services_price_amount
        CHECK (price_amount >= 0),
    CONSTRAINT chk_mentor_services_currency
        CHECK (currency = 'RUB')
);

CREATE INDEX IF NOT EXISTS idx_mentor_services_user_id
    ON public.mentor_services (user_id);

-- +goose Down
DROP TABLE IF EXISTS public.mentor_services;
