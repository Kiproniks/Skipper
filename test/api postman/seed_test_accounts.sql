-- Тестовые аккаунты Postman, пароль всех четырёх аккаунтов: 12345678
-- Требуется база с применёнными миграциями проекта
-- Запуск: psql -X -v ON_ERROR_STOP=1 -d <база> -f seed_test_accounts.sql
-- Повторный запуск сохраняет ID, обновляет пароль и роль, снимает блокировку
-- Существующие профиль и данные ментора сохраняются

BEGIN;

INSERT INTO public.users (
    name, last_name, email, password_hash, role, created_at
)
VALUES
    ('QA', 'mentee', 'mentee@tskipper.ru', '$argon2id$v=19$m=65536,t=3,p=4$R4HQx9p/gUMjv7txd0D3Fg$7AmQAuC4P+VuIQVJ+sUxtrlvsnsjAnqlmIt8xwEi8sk', 'mentee', CURRENT_TIMESTAMP),
    ('QA', 'mentor', 'mentor@tskipper.ru', '$argon2id$v=19$m=65536,t=3,p=4$j3kZ1bva9Y506ZKbFISBJw$enYYHrHoZFt3B5qvne+I7W2WIlPpEUaLkiyHchkIRuM', 'mentor', CURRENT_TIMESTAMP),
    ('QA', 'admin', 'admin@tskipper.ru', '$argon2id$v=19$m=65536,t=3,p=4$z170L5IF1LW98mtM4sjbzA$6wXfVaxoUmWVGst7iMgsdb2qm48rahjEFKXkRbdyX9E', 'admin', CURRENT_TIMESTAMP),
    ('QA', 'superuser', 'superuser@tskipper.ru', '$argon2id$v=19$m=65536,t=3,p=4$oQDXIADZafUkAZ01LmPJSA$577GI1ZHrlUUjmC8k6i6iQQSysiVqbZRWFG1LPg0zNY', 'superuser', CURRENT_TIMESTAMP)
ON CONFLICT (email) DO UPDATE SET
    password_hash = EXCLUDED.password_hash,
    role = EXCLUDED.role,
    disabled_at = NULL;

INSERT INTO public.mentor_profiles (user_id, headline)
SELECT id, 'Ментор'
FROM public.users
WHERE email = 'mentor@tskipper.ru'
ON CONFLICT (user_id) DO NOTHING;

COMMIT;

SELECT id, email, role
FROM public.users
WHERE email IN (
    'mentee@tskipper.ru',
    'mentor@tskipper.ru',
    'admin@tskipper.ru',
    'superuser@tskipper.ru'
)
ORDER BY email;
