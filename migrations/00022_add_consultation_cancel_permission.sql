-- +goose Up
INSERT INTO public.permissions (code, description)
VALUES ('consultations.cancel_own', 'Отменить свою консультацию')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_code, permission_code) VALUES
    ('mentee', 'consultations.cancel_own'),
    ('mentor', 'consultations.cancel_own')
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- +goose Down
DELETE FROM public.role_permissions WHERE permission_code = 'consultations.cancel_own';
DELETE FROM public.permissions WHERE code = 'consultations.cancel_own';
