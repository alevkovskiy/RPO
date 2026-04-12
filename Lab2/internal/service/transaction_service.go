package service

import (
	"fmt"
	"strings"

	"lab2/internal/models"
	"lab2/internal/repository"
)

// TransactionService управляет CRUD-операциями над транзакциями.
type TransactionService struct {
	transactions *repository.TransactionRepository
	cards        *repository.CardRepository
	terminals    *repository.TerminalRepository
}

func NewTransactionService(
	transactions *repository.TransactionRepository,
	cards *repository.CardRepository,
	terminals *repository.TerminalRepository,
) *TransactionService {
	return &TransactionService{
		transactions: transactions,
		cards:        cards,
		terminals:    terminals,
	}
}

func (s *TransactionService) List() ([]models.Transaction, error) {
	return s.transactions.List()
}

func (s *TransactionService) GetByID(id int64) (*models.Transaction, error) {
	item, err := s.transactions.GetByID(id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}

	return item, nil
}

func (s *TransactionService) Create(item *models.Transaction) error {
	if err := s.validate(item); err != nil {
		return err
	}

	return s.transactions.Create(item)
}

func (s *TransactionService) Update(item *models.Transaction) error {
	existing, err := s.transactions.GetByID(item.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	if err := s.validate(item); err != nil {
		return err
	}

	return s.transactions.Update(item)
}

func (s *TransactionService) Delete(id int64) error {
	existing, err := s.transactions.GetByID(id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}

	return s.transactions.Delete(id)
}

func (s *TransactionService) validate(item *models.Transaction) error {
	if item.Amount <= 0 {
		return fmt.Errorf("%w: сумма транзакции должна быть больше нуля", ErrValidation)
	}
	if strings.TrimSpace(item.Status) == "" {
		return fmt.Errorf("%w: статус транзакции обязателен", ErrValidation)
	}
	card, err := s.cards.GetByID(item.CardID)
	if err != nil {
		return err
	}
	if card == nil {
		return fmt.Errorf("%w: карта не найдена", ErrValidation)
	}
	terminal, err := s.terminals.GetByID(item.TerminalID)
	if err != nil {
		return err
	}
	if terminal == nil {
		return fmt.Errorf("%w: терминал не найден", ErrValidation)
	}

	return nil
}
