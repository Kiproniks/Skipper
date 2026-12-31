-- +goose Up
INSERT INTO public.permissions (code, description) VALUES
    ('consultations.conduct_own', 'Отметить проведение своей консультации'),
    ('consultations.confirm_own', 'Подтвердить проведение своей консультации')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_code, permission_code) VALUES
    ('mentor', 'consultations.conduct_own'),
    ('mentee', 'consultations.confirm_own')
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- +goose Down
DELETE FROM public.role_permissions WHERE permission_code IN ('consultations.conduct_own', 'consultations.confirm_own');
DELETE FROM public.permissions WHERE code IN ('consultations.conduct_own', 'consultations.confirm_own');
