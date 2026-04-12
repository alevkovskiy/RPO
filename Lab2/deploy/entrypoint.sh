#!/usr/bin/env sh

# если завершится ошибкой - прерывание, если есть неопределенная переменная - ошибка
set -eu

# если они уже существуют - нет ошибки
mkdir -p /app/storage /app/certs


# если нет файлов - генерируем сертификат (сразу х.509, не шифруем, на 10 лет, длина 2048 бит)
# subj - субъект сертификата, страна - Россия, город и регион Москва, орга - лаба 2, common name - localhost
if [ ! -f /app/certs/server.key ] || [ ! -f /app/certs/server.crt ]; then
  echo "Генерация самоподписанного сертификата TLS..."
  openssl req -x509 -nodes -days 3650 -newkey rsa:2048 \
    -keyout /app/certs/server.key \
    -out /app/certs/server.crt \
    -subj "/C=RU/ST=Moscow/L=Moscow/O=Lab2/CN=localhost"
fi

echo "Применение миграций goose..."

# миграции лежат в migrations, sqlite - бд, up - применить если не применены
goose -dir /app/migrations sqlite3 /app/storage/app.db up

echo "Запуск Go API..."
# & - запуск в фоне
/app/lab2 &
# $! - айди последнего фонов
APP_PID=$!

# завершаем процесс и скрыть ошибки из stderr (даже если фатальная ошибка - не важно)
cleanup() {
  kill "${APP_PID}" 2>/dev/null || true
}

# если получен сигнал INT (ctrl+c) TERM (штатное завершение) - cleanup
trap cleanup INT TERM

echo "Запуск Nginx..."

# не в фоне
nginx -c /app/deploy/nginx/nginx.conf -g "daemon off;"
