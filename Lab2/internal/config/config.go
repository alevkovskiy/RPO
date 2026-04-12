package config

import "os"

const (
	defaultHTTPPort  = "8080"
	defaultDBPath    = "./storage/app.db"
	defaultJWTSecret = "change-me"
)

// Config хранит базовые параметры запуска приложения.
// Позже сюда будут добавлены настройки БД, TLS, Swagger и Nginx-прокси.
type Config struct {
	HTTPPort  string
	DBPath    string
	JWTSecret string
}

// Load читает конфигурацию из переменных окружения
// и подставляет безопасные значения по умолчанию для локальной разработки.
func Load() Config {
	return Config{
		HTTPPort:  getEnv("APP_PORT", defaultHTTPPort),
		DBPath:    getEnv("DB_PATH", defaultDBPath),
		JWTSecret: getEnv("JWT_SECRET", defaultJWTSecret),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
