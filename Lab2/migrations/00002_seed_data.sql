-- +goose Up
-- Начальные данные для удобной локальной проверки и демонстрации проекта.
INSERT INTO keys (name, version, key_value, description, is_active)
VALUES
    ('Основной ключ MIFARE', '1.0', 'A1B2C3D4E5F60708', 'Базовый ключ для демонстрационной карты', 1);

INSERT INTO terminals (serial_number, name, address, description, is_active)
VALUES
    ('TERM-001', 'Терминал автобуса №1', 'г. Москва, автобусный парк', 'Демонстрационный терминал', 1);

INSERT INTO cards (card_number, owner_name, balance, is_blocked, expires_at, key_id)
VALUES
    ('CARD-0001', 'Иван Иванов', 500.00, 0, '2030-01-01T00:00:00Z', 1);

-- Пароли начальных пользователей:
-- admin / admin123
-- user / user123
INSERT INTO users (login, full_name, password_hash, role)
VALUES
    ('admin', 'Администратор системы', '240be518fabd2724ddb6f04eeb1da5967448d7e831c08c8fa822809f74c720a9', 'admin'),
    ('user', 'Обычный пользователь', 'e606e38b0d8c19b24cf0ee3808183162ea7cd63ff7912dbb22b5e803286b4446', 'user');

-- +goose Down
DELETE FROM users WHERE login IN ('admin', 'user');
DELETE FROM cards WHERE card_number = 'CARD-0001';
DELETE FROM terminals WHERE serial_number = 'TERM-001';
DELETE FROM keys WHERE name = 'Основной ключ MIFARE' AND version = '1.0';
