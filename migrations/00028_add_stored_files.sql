-- +goose Up
CREATE TABLE IF NOT EXISTS public.file_uploads (
    id UUID PRIMARY KEY,
    owner_user_id BIGINT REFERENCES public.users(id) ON DELETE SET NULL,
    purpose TEXT NOT NULL CHECK (purpose IN ('application_attachment', 'chat_attachment', 'article_attachment', 'avatar')),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'committed', 'aborted')),
    expected_files_count INTEGER NOT NULL CHECK (expected_files_count BETWEEN 1 AND 5),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    completed_at TIMESTAMPTZ,
    CHECK ((status = 'pending') = (completed_at IS NULL))
);
CREATE INDEX IF NOT EXISTS idx_file_uploads_expiry ON public.file_uploads(expires_at) WHERE status = 'pending';

CREATE TABLE IF NOT EXISTS public.stored_files (
    id BIGSERIAL PRIMARY KEY,
    upload_id UUID REFERENCES public.file_uploads(id),
    owner_user_id BIGINT REFERENCES public.users(id) ON DELETE SET NULL,
    purpose TEXT NOT NULL CHECK (purpose IN ('application_attachment', 'chat_attachment', 'article_attachment', 'avatar')),
    storage_kind TEXT NOT NULL CHECK (storage_kind IN ('public', 'private')),
    bucket TEXT NOT NULL CHECK (bucket <> ''),
    object_key TEXT NOT NULL CHECK (object_key <> ''),
    filename TEXT NOT NULL CHECK (char_length(filename) BETWEEN 1 AND 255),
    content_type TEXT,
    size_bytes BIGINT CHECK (size_bytes BETWEEN 1 AND 5242880),
    checksum_sha256 BYTEA CHECK (octet_length(checksum_sha256) = 32),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'uploaded', 'active', 'delete_pending', 'deleted')),
    state_version BIGINT NOT NULL DEFAULT 1 CHECK (state_version > 0),
    upload_order INTEGER CHECK (upload_order BETWEEN 0 AND 4),
    reconcile_required BOOLEAN NOT NULL DEFAULT FALSE,
    reconcile_after TIMESTAMPTZ,
    uploaded_at TIMESTAMPTZ,
    delete_requested_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    last_error TEXT CHECK (char_length(last_error) <= 2000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    UNIQUE(bucket, object_key),
    UNIQUE(upload_id, upload_order),
    CHECK ((purpose IN ('article_attachment', 'avatar') AND storage_kind = 'public') OR (purpose IN ('application_attachment', 'chat_attachment') AND storage_kind = 'private')),
    CHECK (upload_id IS NULL OR status NOT IN ('uploaded', 'active') OR uploaded_at IS NOT NULL),
    CHECK (
        (upload_id IS NOT NULL AND content_type IS NOT NULL AND size_bytes IS NOT NULL AND checksum_sha256 IS NOT NULL AND upload_order IS NOT NULL)
        OR (upload_id IS NULL AND purpose = 'avatar' AND status IN ('active', 'delete_pending', 'deleted')
            AND content_type IS NULL AND size_bytes IS NULL AND checksum_sha256 IS NULL AND upload_order IS NULL)
    ),
    CHECK ((status IN ('delete_pending', 'deleted')) = (delete_requested_at IS NOT NULL)),
    CHECK ((status = 'deleted') = (deleted_at IS NOT NULL))
);
CREATE INDEX IF NOT EXISTS idx_stored_files_upload ON public.stored_files(upload_id, id);
CREATE INDEX IF NOT EXISTS idx_stored_files_owner ON public.stored_files(owner_user_id);
CREATE INDEX IF NOT EXISTS idx_stored_files_cleanup ON public.stored_files(id) WHERE status = 'delete_pending';
CREATE INDEX IF NOT EXISTS idx_stored_files_reconcile ON public.stored_files(reconcile_after) WHERE reconcile_required;

CREATE TABLE IF NOT EXISTS public.mentor_application_attachments (
    application_id BIGINT NOT NULL REFERENCES public.mentor_applications(id) ON DELETE CASCADE,
    file_id BIGINT PRIMARY KEY REFERENCES public.stored_files(id),
    sort_order INTEGER NOT NULL CHECK (sort_order >= 0),
    UNIQUE(application_id, sort_order)
);

ALTER TABLE public.users ADD COLUMN IF NOT EXISTS avatar_file_id BIGINT UNIQUE REFERENCES public.stored_files(id);

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN
    IF to_regclass('public.stored_files') IS NOT NULL THEN
        LOCK TABLE public.stored_files IN ACCESS EXCLUSIVE MODE;
        IF EXISTS(SELECT 1 FROM public.stored_files) THEN
            RAISE EXCEPTION 'Cannot drop a nonempty file registry';
        END IF;
    END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE public.users DROP COLUMN IF EXISTS avatar_file_id;
DROP TABLE IF EXISTS public.mentor_application_attachments;
DROP TABLE IF EXISTS public.stored_files;
DROP TABLE IF EXISTS public.file_uploads;
