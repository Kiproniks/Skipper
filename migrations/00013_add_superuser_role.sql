-- +goose Up
INSERT INTO public.roles (code, name)
VALUES ('superuser', 'Суперпользователь')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.permissions (code, description)
VALUES ('users.grant_admin', 'Назначить пользователю роль администратора')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_code, permission_code)
VALUES ('superuser', 'users.grant_admin')
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- +goose Down
DELETE FROM public.role_permissions WHERE role_code = 'superuser' AND permission_code = 'users.grant_admin';
DELETE FROM public.permissions WHERE code = 'users.grant_admin';
DELETE FROM public.roles WHERE code = 'superuser';
