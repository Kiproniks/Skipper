-- +goose Up
ALTER TABLE public.mentor_profiles
    ADD COLUMN IF NOT EXISTS contacts JSONB NOT NULL DEFAULT '[]'::jsonb
    CONSTRAINT chk_mentor_profiles_contacts_array CHECK (jsonb_typeof(contacts) = 'array');

UPDATE public.mentor_profiles p
SET contacts = u.contacts
FROM public.users u
WHERE u.id = p.user_id;

ALTER TABLE public.users
    DROP COLUMN IF EXISTS contacts;

-- +goose Down
ALTER TABLE public.users
    ADD COLUMN IF NOT EXISTS contacts JSONB NOT NULL DEFAULT '[]'::jsonb
    CONSTRAINT chk_users_contacts_array CHECK (jsonb_typeof(contacts) = 'array');

UPDATE public.users u
SET contacts = p.contacts
FROM public.mentor_profiles p
WHERE p.user_id = u.id;

ALTER TABLE public.mentor_profiles
    DROP COLUMN IF EXISTS contacts;
