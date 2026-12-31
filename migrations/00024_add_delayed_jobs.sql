-- +goose Up
-- +goose StatementBegin
CREATE TYPE public.river_job_state AS ENUM (
    'available', 'cancelled', 'completed', 'discarded', 'pending', 'retryable', 'running', 'scheduled'
);

CREATE OR REPLACE FUNCTION public.river_job_state_in_bitmask(bitmask BIT(8), state public.river_job_state)
RETURNS BOOLEAN LANGUAGE SQL IMMUTABLE AS $$
    SELECT CASE state
        WHEN 'available' THEN get_bit(bitmask, 7)
        WHEN 'cancelled' THEN get_bit(bitmask, 6)
        WHEN 'completed' THEN get_bit(bitmask, 5)
        WHEN 'discarded' THEN get_bit(bitmask, 4)
        WHEN 'pending' THEN get_bit(bitmask, 3)
        WHEN 'retryable' THEN get_bit(bitmask, 2)
        WHEN 'running' THEN get_bit(bitmask, 1)
        WHEN 'scheduled' THEN get_bit(bitmask, 0)
        ELSE 0
    END = 1;
$$;

CREATE TABLE IF NOT EXISTS public.river_job (
    id BIGSERIAL PRIMARY KEY,
    state public.river_job_state NOT NULL DEFAULT 'available',
    attempt SMALLINT NOT NULL DEFAULT 0,
    max_attempts SMALLINT NOT NULL DEFAULT 25 CHECK (max_attempts > 0),
    attempted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    finalized_at TIMESTAMPTZ,
    scheduled_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    priority SMALLINT NOT NULL DEFAULT 1 CHECK (priority BETWEEN 1 AND 4),
    args JSONB NOT NULL,
    attempted_by TEXT[],
    errors JSONB[],
    kind TEXT NOT NULL CHECK (char_length(kind) BETWEEN 1 AND 127),
    metadata JSONB NOT NULL DEFAULT '{}',
    queue TEXT NOT NULL DEFAULT 'default' CHECK (char_length(queue) BETWEEN 1 AND 127),
    tags VARCHAR(255)[] NOT NULL DEFAULT '{}',
    unique_key BYTEA,
    unique_states BIT(8),
    CHECK ((finalized_at IS NULL AND state NOT IN ('cancelled', 'completed', 'discarded'))
        OR (finalized_at IS NOT NULL AND state IN ('cancelled', 'completed', 'discarded')))
);

CREATE INDEX IF NOT EXISTS river_job_kind ON public.river_job (kind);
CREATE INDEX IF NOT EXISTS river_job_state_and_finalized_at_index ON public.river_job (state, finalized_at) WHERE finalized_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS river_job_prioritized_fetching_index ON public.river_job (state, queue, priority, scheduled_at, id);
CREATE INDEX IF NOT EXISTS river_job_args_index ON public.river_job USING GIN (args);
CREATE INDEX IF NOT EXISTS river_job_metadata_index ON public.river_job USING GIN (metadata);
CREATE UNIQUE INDEX IF NOT EXISTS river_job_unique_idx ON public.river_job (unique_key)
    WHERE unique_key IS NOT NULL AND unique_states IS NOT NULL AND public.river_job_state_in_bitmask(unique_states, state);

CREATE UNLOGGED TABLE IF NOT EXISTS public.river_leader (
    elected_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    leader_id TEXT NOT NULL CHECK (char_length(leader_id) BETWEEN 1 AND 127),
    name TEXT PRIMARY KEY DEFAULT 'default' CHECK (name = 'default')
);

CREATE TABLE IF NOT EXISTS public.river_queue (
    name TEXT PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    metadata JSONB NOT NULL DEFAULT '{}',
    paused_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS public.river_notification (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    payload TEXT NOT NULL,
    topic TEXT NOT NULL CHECK (length(topic) BETWEEN 1 AND 127)
);
CREATE INDEX IF NOT EXISTS river_notification_created_at_idx ON public.river_notification (created_at);
CREATE INDEX IF NOT EXISTS river_notification_topic_id_idx ON public.river_notification (topic, id);

CREATE TABLE IF NOT EXISTS public.river_migration (
    line TEXT NOT NULL CHECK (char_length(line) BETWEEN 1 AND 127),
    version BIGINT NOT NULL CHECK (version >= 1),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (line, version)
);
INSERT INTO public.river_migration (line, version) VALUES
    ('main', 1), ('main', 2), ('main', 3), ('main', 4),
    ('main', 5), ('main', 6), ('main', 7), ('main', 8)
ON CONFLICT (line, version) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
DROP TABLE IF EXISTS public.river_notification;
DROP TABLE IF EXISTS public.river_queue;
DROP TABLE IF EXISTS public.river_leader;
DROP TABLE IF EXISTS public.river_job;
DROP TABLE IF EXISTS public.river_migration;
DROP FUNCTION IF EXISTS public.river_job_state_in_bitmask(BIT(8), public.river_job_state);
DROP TYPE IF EXISTS public.river_job_state;
