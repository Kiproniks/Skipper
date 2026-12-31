-- +goose Up
CREATE TABLE IF NOT EXISTS public.mentor_profiles (
    user_id BIGINT PRIMARY KEY,
    headline VARCHAR(150) NOT NULL,
    about TEXT NOT NULL DEFAULT '',
    help_description TEXT NOT NULL DEFAULT '',
    help_topics TEXT[] NOT NULL DEFAULT '{}'::TEXT[],
    accepting_new_clients BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_mentor_profiles_user
        FOREIGN KEY (user_id) REFERENCES public.users (id),
    CONSTRAINT chk_mentor_profiles_headline_not_blank
        CHECK (headline ~ '[^[:space:]]'),
    CONSTRAINT chk_mentor_profiles_about_length
        CHECK (char_length(about) <= 5500),
    CONSTRAINT chk_mentor_profiles_help_description_length
        CHECK (char_length(help_description) <= 5500),
    CONSTRAINT chk_mentor_profiles_help_topics_count
        CHECK (cardinality(help_topics) <= 20)
);

-- +goose Down
DROP TABLE IF EXISTS public.mentor_profiles;
