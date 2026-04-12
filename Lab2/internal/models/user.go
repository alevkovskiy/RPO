package models

import "time"

const (
	// RoleAdmin может управлять всеми сущностями системы.
	RoleAdmin = "admin"
	// RoleUser имеет ограниченные права и не может изменять ключи
	// или данные других пользователей.
	RoleUser = "user"
)

// User описывает пользователя системы.
type User struct {
	ID           int64     `json:"id"`
	Login        string    `json:"login"`
	FullName     string    `json:"full_name"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
