package service

import "lab2/internal/repository"

// Services объединяет все сервисы приложения.
type Services struct {
	Auth         *AuthService
	Users        *UserService
	Keys         *KeyService
	Cards        *CardService
	Terminals    *TerminalService
	Transactions *TransactionService
	Terminal     *TerminalAPIService
}

// NewServices создаёт набор сервисов, использующих общие репозитории.
func NewServices(repositories *repository.Repositories, jwtSecret string) *Services {
	auth := NewAuthService(repositories.Users, jwtSecret)

	return &Services{
		Auth:         auth,
		Users:        NewUserService(repositories.Users),
		Keys:         NewKeyService(repositories.Keys),
		Cards:        NewCardService(repositories.Cards, repositories.Keys),
		Terminals:    NewTerminalService(repositories.Terminals),
		Transactions: NewTransactionService(repositories.Transactions, repositories.Cards, repositories.Terminals),
		Terminal:     NewTerminalAPIService(repositories.Terminals, repositories.Cards, repositories.Keys, repositories.Transactions),
	}
}
