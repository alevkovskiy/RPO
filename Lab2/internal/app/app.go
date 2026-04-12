package app

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"lab2/internal/config"
	"lab2/internal/handlers"
	"lab2/internal/repository"
	"lab2/internal/service"
)

// App объединяет все зависимости приложения и управляет запуском HTTP-сервера.
type App struct {
	db     *sql.DB
	server *http.Server
}

// New подготавливает приложение: подключает БД, создаёт репозитории,
// сервисы и настраивает HTTP-маршруты.
func New(cfg config.Config) (*App, error) {
	db, err := initDB(cfg.DBPath)
	if err != nil {
		return nil, err
	}

	repositories := repository.NewRepositories(db)
	services := service.NewServices(repositories, cfg.JWTSecret)
	handler := handlers.NewHandler(services)

	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           handler.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &App{
		db:     db,
		server: server,
	}, nil
}

// Run запускает HTTP-сервер приложения.
func (a *App) Run() error {
	if a.server == nil {
		return fmt.Errorf("http-сервер не инициализирован")
	}

	return a.server.ListenAndServe()
}

func initDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть sqlite базу: %w", err)
	}

	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("не удалось включить внешние ключи: %w", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("не удалось проверить подключение к базе: %w", err)
	}

	return db, nil
}
