-- +goose Up
PRAGMA foreign_keys = ON;

-- Таблица терминалов.
-- Серийный номер делаем уникальным, чтобы один и тот же терминал
-- не мог быть зарегистрирован в системе дважды.
CREATE TABLE terminals (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    serial_number TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    address TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Таблица ключей.
-- Один ключ может использоваться несколькими транспортными картами.
CREATE TABLE keys (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    key_value TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Таблица транспортных карт.
-- Поле key_id связывает карту с таблицей ключей отношением многие к одному.
CREATE TABLE cards (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    card_number TEXT NOT NULL UNIQUE,
    owner_name TEXT NOT NULL,
    balance NUMERIC NOT NULL DEFAULT 0 CHECK (balance >= 0),
    is_blocked INTEGER NOT NULL DEFAULT 0 CHECK (is_blocked IN (0, 1)),
    expires_at DATETIME,
    key_id INTEGER NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (key_id) REFERENCES keys(id) ON DELETE RESTRICT ON UPDATE CASCADE
);

-- Таблица пользователей.
-- Пароль хранится только в виде хеша.
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    login TEXT NOT NULL UNIQUE,
    full_name TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'user')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Таблица транзакций.
-- Хранит как успешные, так и отклоненные операции авторизации.
CREATE TABLE transactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    amount NUMERIC NOT NULL CHECK (amount > 0),
    card_id INTEGER NOT NULL,
    terminal_id INTEGER NOT NULL,
    status TEXT NOT NULL,
    authorization_message TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (card_id) REFERENCES cards(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    FOREIGN KEY (terminal_id) REFERENCES terminals(id) ON DELETE RESTRICT ON UPDATE CASCADE
);

-- Индексы ускоряют поиск по часто используемым полям.
CREATE INDEX idx_cards_key_id ON cards(key_id);
CREATE INDEX idx_transactions_card_id ON transactions(card_id);
CREATE INDEX idx_transactions_terminal_id ON transactions(terminal_id);
CREATE INDEX idx_transactions_created_at ON transactions(created_at);

-- +goose Down
DROP INDEX IF EXISTS idx_transactions_created_at;
DROP INDEX IF EXISTS idx_transactions_terminal_id;
DROP INDEX IF EXISTS idx_transactions_card_id;
DROP INDEX IF EXISTS idx_cards_key_id;

DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS cards;
DROP TABLE IF EXISTS keys;
DROP TABLE IF EXISTS terminals;
