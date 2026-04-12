package main

import (
	"log"

	"lab2/internal/app"
	"lab2/internal/config"
)

func main() {
	// Загружаем конфигурацию приложения из переменных окружения.
	cfg := config.Load()

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("не удалось создать приложение: %v", err)
	}

	// Запускаем HTTP-сервер приложения.
	if err := application.Run(); err != nil {
		log.Fatalf("ошибка запуска приложения: %v", err)
	}
}
