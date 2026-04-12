package service

import (
	"fmt"
	"strings"

	"lab2/internal/models"
	"lab2/internal/repository"
)

// UserService содержит бизнес-логику управления пользователями.
type UserService struct {
	users *repository.UserRepository
}

func NewUserService(users *repository.UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) List() ([]models.User, error) {
	return s.users.List()
}

func (s *UserService) GetByID(id int64) (*models.User, error) {
	user, err := s.users.GetByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrNotFound
	}

	return user, nil
}

func (s *UserService) Create(user *models.User, password string) error {
	if strings.TrimSpace(user.Login) == "" || strings.TrimSpace(user.FullName) == "" || strings.TrimSpace(password) == "" {
		return fmt.Errorf("%w: логин, имя и пароль обязательны", ErrValidation)
	}
	if user.Role != models.RoleAdmin && user.Role != models.RoleUser {
		return fmt.Errorf("%w: некорректная роль", ErrValidation)
	}

	user.PasswordHash = HashPassword(password)
	return s.users.Create(user)
}

func (s *UserService) Update(user *models.User, newPassword string) error {
	existing, err := s.users.GetByID(user.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}

	if strings.TrimSpace(user.Login) == "" || strings.TrimSpace(user.FullName) == "" {
		return fmt.Errorf("%w: логин и имя обязательны", ErrValidation)
	}
	if user.Role != models.RoleAdmin && user.Role != models.RoleUser {
		return fmt.Errorf("%w: некорректная роль", ErrValidation)
	}

	if strings.TrimSpace(newPassword) == "" {
		user.PasswordHash = existing.PasswordHash
	} else {
		user.PasswordHash = HashPassword(newPassword)
	}

	return s.users.Update(user)
}

func (s *UserService) Delete(id int64) error {
	user, err := s.users.GetByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrNotFound
	}

	return s.users.Delete(id)
}
