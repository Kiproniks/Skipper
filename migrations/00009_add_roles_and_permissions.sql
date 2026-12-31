-- +goose Up
CREATE TABLE IF NOT EXISTS public.roles (
    code VARCHAR(15) PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS public.permissions (
    code TEXT PRIMARY KEY,
    description TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS public.role_permissions (
    role_code VARCHAR(15) REFERENCES public.roles (code),
    permission_code TEXT REFERENCES public.permissions (code),
    PRIMARY KEY (role_code, permission_code)
);

INSERT INTO public.roles (code, name) VALUES
    ('mentee', 'Менти'),
    ('mentor', 'Ментор'),
    ('admin', 'Администратор')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.permissions (code, description) VALUES
    ('account.read_own', 'Прочитать свой аккаунт'),
    ('account.update_own', 'Изменить свой аккаунт'),
    ('account.delete_own', 'Удалить свой аккаунт'),
    ('account.avatar.manage_own', 'Загрузить или удалить свой аватар'),
    ('auth.sessions.manage_own', 'Просмотреть или отозвать свои сессии'),
    ('mentor_profile.update_own', 'Изменить свой профиль ментора'),
    ('mentor_services.manage_own', 'Управлять своими услугами ментора'),
    ('mentor_applications.create', 'Подать заявку на специализацию'),
    ('mentor_applications.read_own', 'Прочитать свои заявки'),
    ('mentor_applications.update_own', 'Изменить свою заявку'),
    ('mentor_applications.delete_own', 'Удалить или архивировать свою заявку'),
    ('mentor_applications.read_any', 'Просмотреть список всех заявок или открыть чужую заявку'),
    ('mentor_applications.start_review', 'Взять заявку на рассмотрение'),
    ('mentor_applications.approve', 'Одобрить заявку'),
    ('mentor_applications.reject', 'Отклонить заявку'),
    ('dictionaries.write', 'Добавлять и изменять записи справочников')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_code, permission_code) VALUES
    ('mentee', 'account.read_own'),
    ('mentee', 'account.update_own'),
    ('mentee', 'account.delete_own'),
    ('mentee', 'account.avatar.manage_own'),
    ('mentee', 'auth.sessions.manage_own'),
    ('mentee', 'mentor_applications.create'),
    ('mentee', 'mentor_applications.read_own'),
    ('mentee', 'mentor_applications.update_own'),
    ('mentee', 'mentor_applications.delete_own'),
    ('mentor', 'account.read_own'),
    ('mentor', 'account.update_own'),
    ('mentor', 'account.delete_own'),
    ('mentor', 'account.avatar.manage_own'),
    ('mentor', 'auth.sessions.manage_own'),
    ('mentor', 'mentor_profile.update_own'),
    ('mentor', 'mentor_services.manage_own'),
    ('mentor', 'mentor_applications.create'),
    ('mentor', 'mentor_applications.read_own'),
    ('mentor', 'mentor_applications.update_own'),
    ('mentor', 'mentor_applications.delete_own'),
    ('admin', 'account.read_own'),
    ('admin', 'account.update_own'),
    ('admin', 'account.delete_own'),
    ('admin', 'account.avatar.manage_own'),
    ('admin', 'auth.sessions.manage_own'),
    ('admin', 'mentor_applications.read_any'),
    ('admin', 'mentor_applications.start_review'),
    ('admin', 'mentor_applications.approve'),
    ('admin', 'mentor_applications.reject'),
    ('admin', 'dictionaries.write')
ON CONFLICT (role_code, permission_code) DO NOTHING;

ALTER TABLE public.users
    ADD CONSTRAINT fk_users_role FOREIGN KEY (role) REFERENCES public.roles (code);

-- +goose Down
ALTER TABLE IF EXISTS public.users DROP CONSTRAINT IF EXISTS fk_users_role;
DROP TABLE IF EXISTS public.role_permissions;
DROP TABLE IF EXISTS public.permissions;
DROP TABLE IF EXISTS public.roles;
