-- +goose Up
INSERT INTO public.permissions (code, description)
VALUES ('consultations.progress_own', 'Установить прогресс своей консультации')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_code, permission_code)
VALUES ('mentor', 'consultations.progress_own')
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- +goose Down
DELETE FROM public.role_permissions WHERE permission_code = 'consultations.progress_own';
DELETE FROM public.permissions WHERE code = 'consultations.progress_own';
