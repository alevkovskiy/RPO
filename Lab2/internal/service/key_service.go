package service

import (
	"fmt"
	"strings"

	"lab2/internal/models"
	"lab2/internal/repository"
)

// KeyService содержит бизнес-правила для управления ключами.
type KeyService struct {
	keys *repository.KeyRepository
}

func NewKeyService(keys *repository.KeyRepository) *KeyService {
	return &KeyService{keys: keys}
}

func (s *KeyService) List() ([]models.Key, error) {
	return s.keys.List()
}

func (s *KeyService) GetByID(id int64) (*models.Key, error) {
	item, err := s.keys.GetByID(id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}

	return item, nil
}

func (s *KeyService) Create(item *models.Key) error {
	if strings.TrimSpace(item.Name) == "" || strings.TrimSpace(item.Version) == "" || strings.TrimSpace(item.KeyValue) == "" {
		return fmt.Errorf("%w: имя, версия и значение ключа обязательны", ErrValidation)
	}

	return s.keys.Create(item)
}

func (s *KeyService) Update(item *models.Key) error {
	existing, err := s.keys.GetByID(item.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	if strings.TrimSpace(item.Name) == "" || strings.TrimSpace(item.Version) == "" || strings.TrimSpace(item.KeyValue) == "" {
		return fmt.Errorf("%w: имя, версия и значение ключа обязательны", ErrValidation)
	}

	return s.keys.Update(item)
}

func (s *KeyService) Delete(id int64) error {
	existing, err := s.keys.GetByID(id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}

	return s.keys.Delete(id)
}
