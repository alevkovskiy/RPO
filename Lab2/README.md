# Лабораторная работа: REST API сервера авторизации платежей транспортными картами

## Что реализовано

Проект соответствует основным требованиям задания:

- backend написан на Go;
- база данных использует SQLite3;
- структура БД описана миграциями `goose`;
- реализована авторизация по логину и паролю с выдачей JWT;
- реализованы CRUD API для всех таблиц:
  - `users`
  - `keys`
  - `cards`
  - `terminals`
  - `transactions`
- реализован terminal API:
  - авторизация платежной транзакции
  - загрузка ключей
- реализована Swagger-страница;
- подготовлен Docker-образ с Go API и Nginx;
- доступ снаружи идёт по HTTPS через Nginx:
  - `https://localhost:8888/api/v1`

## Структура проекта

- `cmd/server` - точка входа приложения
- `internal/app` - сборка зависимостей приложения
- `internal/config` - конфигурация
- `internal/models` - модели предметной области
- `internal/repository` - работа с SQLite
- `internal/service` - бизнес-логика
- `internal/handlers` - REST API
- `internal/middleware` - JWT middleware
- `migrations` - SQL-миграции `goose`
- `deploy/nginx` - конфигурация Nginx
- `deploy/entrypoint.sh` - запуск миграций, API и Nginx
- `docs` - описание архитектуры и БД

## Схема БД

Реализованы таблицы:

- `terminals`
- `cards`
- `transactions`
- `keys`
- `users`

Связи:

- один ключ может использоваться несколькими картами;
- одна карта может иметь много транзакций;
- один терминал может иметь много транзакций.

Подробности описаны в файлах:

- `docs/database.md`
- `migrations/00001_init_schema.sql`

## Тестовые данные

После применения миграций создаются:

- пользователь `admin` с паролем `admin123`
- пользователь `user` с паролем `user123`
- тестовый терминал `TERM-001`
- тестовая карта `CARD-0001`
- тестовый ключ MIFARE

## Права доступа

### `admin`

Имеет полный доступ ко всем таблицам.

### `user`

Имеет ограничения по заданию:

- не может редактировать таблицу ключей;
- не может редактировать данные других пользователей.

## Основные маршруты API

### Авторизация

- `POST /api/v1/auth/login`

### Пользователи

- `GET /api/v1/users`
- `POST /api/v1/users`
- `GET /api/v1/users/{id}`
- `PUT /api/v1/users/{id}`
- `DELETE /api/v1/users/{id}`

### Ключи

- `GET /api/v1/keys`
- `POST /api/v1/keys`
- `GET /api/v1/keys/{id}`
- `PUT /api/v1/keys/{id}`
- `DELETE /api/v1/keys/{id}`

### Карты

- `GET /api/v1/cards`
- `POST /api/v1/cards`
- `GET /api/v1/cards/{id}`
- `PUT /api/v1/cards/{id}`
- `DELETE /api/v1/cards/{id}`

### Терминалы

- `GET /api/v1/terminals`
- `POST /api/v1/terminals`
- `GET /api/v1/terminals/{id}`
- `PUT /api/v1/terminals/{id}`
- `DELETE /api/v1/terminals/{id}`

### Транзакции

- `GET /api/v1/transactions`
- `POST /api/v1/transactions`
- `GET /api/v1/transactions/{id}`
- `PUT /api/v1/transactions/{id}`
- `DELETE /api/v1/transactions/{id}`

### Terminal API

- `POST /api/v1/terminal/authorize`
- `GET /api/v1/terminal/keys`

### Swagger

- `GET /api/v1/swagger`
- `GET /api/v1/openapi.json`

## Локальный запуск без Docker

### 1. Подготовить переменные окружения

Можно использовать значения из `.env.example`.

### 2. Установить goose

Пример:

```bash
GOBIN=$(pwd)/bin go install github.com/pressly/goose/v3/cmd/goose@latest
```

### 3. Применить миграции

```bash
make goose-up
```

### 4. Запустить сервер

```bash
go run ./cmd/server
```

По умолчанию приложение стартует на `http://localhost:8080`.

## Запуск через Docker

### Сборка образа

```bash
docker build -t lab2-transport-api .
```

### Запуск контейнера

```bash
docker run --rm -p 8888:8888 lab2-transport-api
```

После запуска будут доступны:

- `https://localhost:8888/api/v1/health`
- `https://localhost:8888/api/v1/swagger`

Сертификат самоподписанный, поэтому в браузере будет предупреждение безопасности. Это нормально для локальной лабораторной работы.

## Примеры запросов

### Вход

```bash
curl -k -X POST https://localhost:8888/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"login":"admin","password":"admin123"}'
```

### Авторизация платежа терминалом

```bash
curl -k -X POST https://localhost:8888/api/v1/terminal/authorize \
  -H "Content-Type: application/json" \
  -d '{"card_number":"CARD-0001","terminal_serial":"TERM-001","amount":75}'
```

### Получение списка пользователей по JWT

```bash
curl -k https://localhost:8888/api/v1/users \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

## Проверка проекта

Ручная проверка Docker-образа:

```bash
docker build -t lab2-transport-api .
docker run --rm -p 8888:8888 lab2-transport-api
```

## Дополнительные замечания

- В коде добавлены комментарии на русском языке, чтобы было проще разбирать архитектуру и бизнес-логику.
- JWT реализован через HMAC SHA-256.
- Для учебного проекта пароль хранится в виде SHA-256 хеша. Для production-систем лучше использовать `bcrypt` или `argon2`.
