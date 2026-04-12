package service

import (
	"fmt"
	"strings"

	"lab2/internal/models"
	"lab2/internal/repository"
)

// CardService содержит бизнес-логику управления транспортными картами.
type CardService struct {
	cards *repository.CardRepository
	keys  *repository.KeyRepository
}

func NewCardService(cards *repository.CardRepository, keys *repository.KeyRepository) *CardService {
	return &CardService{
		cards: cards,
		keys:  keys,
	}
}

func (s *CardService) List() ([]models.Card, error) {
	return s.cards.List()
}

func (s *CardService) GetByID(id int64) (*models.Card, error) {
	item, err := s.cards.GetByID(id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}

	return item, nil
}

func (s *CardService) Create(item *models.Card) error {
	if err := s.validate(item); err != nil {
		return err
	}

	return s.cards.Create(item)
}

func (s *CardService) Update(item *models.Card) error {
	existing, err := s.cards.GetByID(item.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	if err := s.validate(item); err != nil {
		return err
	}

	return s.cards.Update(item)
}

func (s *CardService) Delete(id int64) error {
	existing, err := s.cards.GetByID(id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}

	return s.cards.Delete(id)
}

func (s *CardService) validate(item *models.Card) error {
	if strings.TrimSpace(item.CardNumber) == "" || strings.TrimSpace(item.OwnerName) == "" {
		return fmt.Errorf("%w: номер карты и имя владельца обязательны", ErrValidation)
	}
	if item.Balance < 0 {
		return fmt.Errorf("%w: баланс не может быть отрицательным", ErrValidation)
	}

	key, err := s.keys.GetByID(item.KeyID)
	if err != nil {
		return err
	}
	if key == nil {
		return fmt.Errorf("%w: указанный ключ не найден", ErrValidation)
	}

	return nil
}
