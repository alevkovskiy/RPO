package service

import (
	"fmt"

	"lab2/internal/models"
	"lab2/internal/repository"
)

// AuthorizeRequest описывает запрос терминала на авторизацию платежа.
type AuthorizeRequest struct {
	CardNumber     string  `json:"card_number"`
	TerminalSerial string  `json:"terminal_serial"`
	Amount         float64 `json:"amount"`
}

// AuthorizeResponse возвращается терминалу после проверки транзакции.
type AuthorizeResponse struct {
	Approved             bool                `json:"approved"`
	Message              string              `json:"message"`
	Transaction          *models.Transaction `json:"transaction,omitempty"`
	RemainingCardBalance float64             `json:"remaining_card_balance,omitempty"`
}

// TerminalAPIService реализует специализированные функции терминала.
type TerminalAPIService struct {
	terminals    *repository.TerminalRepository
	cards        *repository.CardRepository
	keys         *repository.KeyRepository
	transactions *repository.TransactionRepository
}

func NewTerminalAPIService(
	terminals *repository.TerminalRepository,
	cards *repository.CardRepository,
	keys *repository.KeyRepository,
	transactions *repository.TransactionRepository,
) *TerminalAPIService {
	return &TerminalAPIService{
		terminals:    terminals,
		cards:        cards,
		keys:         keys,
		transactions: transactions,
	}
}

func (s *TerminalAPIService) Authorize(req AuthorizeRequest) (*AuthorizeResponse, error) {
	if req.Amount <= 0 {
		return nil, fmt.Errorf("%w: сумма должна быть больше нуля", ErrValidation)
	}

	card, err := s.cards.GetByCardNumber(req.CardNumber)
	if err != nil {
		return nil, err
	}
	if card == nil {
		return nil, fmt.Errorf("%w: карта не найдена", ErrNotFound)
	}

	terminal, err := s.terminals.GetBySerialNumber(req.TerminalSerial)
	if err != nil {
		return nil, err
	}
	if terminal == nil {
		return nil, fmt.Errorf("%w: терминал не найден", ErrNotFound)
	}

	transaction, err := s.transactions.ExecuteAuthorization(card, terminal.ID, req.Amount)
	if err != nil {
		return nil, err
	}

	updatedCard, err := s.cards.GetByID(card.ID)
	if err != nil {
		return nil, err
	}

	response := &AuthorizeResponse{
		Approved:             transaction.Status == "approved",
		Message:              transaction.AuthorizationMsg,
		Transaction:          transaction,
		RemainingCardBalance: updatedCard.Balance,
	}

	return response, nil
}

func (s *TerminalAPIService) ListKeys() ([]models.Key, error) {
	return s.keys.List()
}
