-- +goose Up
CREATE TABLE IF NOT EXISTS public.help_requests (
    id BIGSERIAL PRIMARY KEY,
    author_id BIGINT NOT NULL REFERENCES public.users (id),
    title VARCHAR(200) NOT NULL CHECK (title ~ '[^[:space:]]'),
    description TEXT NOT NULL CHECK (char_length(description) BETWEEN 1 AND 5500 AND description ~ '[^[:space:]]'),
    budget INTEGER CHECK (budget >= 0),
    industry_id BIGINT,
    deadline DATE,
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_help_requests_industry FOREIGN KEY (industry_id) REFERENCES public.industries (id)
);

CREATE INDEX IF NOT EXISTS idx_help_requests_open ON public.help_requests (created_at DESC, id DESC)
    WHERE deleted_at IS NULL AND status = 'open';
CREATE INDEX IF NOT EXISTS idx_help_requests_author ON public.help_requests (author_id, created_at DESC, id DESC)
    WHERE deleted_at IS NULL;

INSERT INTO public.permissions (code, description) VALUES
    ('help_requests.create', 'Create help requests'),
    ('help_requests.read_open', 'Read open help requests'),
    ('help_requests.read_own', 'Read own help requests'),
    ('help_requests.update_own', 'Update own help requests'),
    ('help_requests.delete_own', 'Delete own help requests')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_code, permission_code) VALUES
    ('mentee', 'help_requests.create'),
    ('mentor', 'help_requests.create'),
    ('mentor', 'help_requests.read_open')
ON CONFLICT (role_code, permission_code) DO NOTHING;

INSERT INTO public.role_permissions (role_code, permission_code)
SELECT r.code, p.code FROM public.roles r
CROSS JOIN (VALUES ('help_requests.read_own'), ('help_requests.update_own'), ('help_requests.delete_own')) AS p(code)
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- +goose Down
DELETE FROM public.role_permissions WHERE permission_code IN (
    'help_requests.create', 'help_requests.read_open', 'help_requests.read_own', 'help_requests.update_own', 'help_requests.delete_own'
);
DELETE FROM public.permissions WHERE code IN (
    'help_requests.create', 'help_requests.read_open', 'help_requests.read_own', 'help_requests.update_own', 'help_requests.delete_own'
);
DROP TABLE IF EXISTS public.help_requests;
