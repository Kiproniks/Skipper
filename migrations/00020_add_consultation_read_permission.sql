-- +goose Up
INSERT INTO public.permissions (code, description)
VALUES ('consultations.read_own', 'Прочитать свои консультации')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_code, permission_code) VALUES
    ('mentee', 'consultations.read_own'),
    ('mentor', 'consultations.read_own')
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- +goose Down
DELETE FROM public.role_permissions WHERE permission_code = 'consultations.read_own';
DELETE FROM public.permissions WHERE code = 'consultations.read_own';
