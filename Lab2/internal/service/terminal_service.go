package service

import (
	"fmt"
	"strings"

	"lab2/internal/models"
	"lab2/internal/repository"
)

// TerminalService управляет терминалами.
type TerminalService struct {
	terminals *repository.TerminalRepository
}

func NewTerminalService(terminals *repository.TerminalRepository) *TerminalService {
	return &TerminalService{terminals: terminals}
}

func (s *TerminalService) List() ([]models.Terminal, error) {
	return s.terminals.List()
}

func (s *TerminalService) GetByID(id int64) (*models.Terminal, error) {
	item, err := s.terminals.GetByID(id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}

	return item, nil
}

func (s *TerminalService) Create(item *models.Terminal) error {
	if err := s.validate(item); err != nil {
		return err
	}

	return s.terminals.Create(item)
}

func (s *TerminalService) Update(item *models.Terminal) error {
	existing, err := s.terminals.GetByID(item.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	if err := s.validate(item); err != nil {
		return err
	}

	return s.terminals.Update(item)
}

func (s *TerminalService) Delete(id int64) error {
	existing, err := s.terminals.GetByID(id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}

	return s.terminals.Delete(id)
}

func (s *TerminalService) validate(item *models.Terminal) error {
	if strings.TrimSpace(item.SerialNumber) == "" || strings.TrimSpace(item.Name) == "" || strings.TrimSpace(item.Address) == "" {
		return fmt.Errorf("%w: серийный номер, название и адрес обязательны", ErrValidation)
	}

	return nil
}
