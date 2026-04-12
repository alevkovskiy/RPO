package repository

import "database/sql"

// Repositories объединяет все репозитории приложения.
type Repositories struct {
	Users        *UserRepository
	Keys         *KeyRepository
	Cards        *CardRepository
	Terminals    *TerminalRepository
	Transactions *TransactionRepository
}

// NewRepositories создаёт набор репозиториев, работающих с одной БД.
func NewRepositories(db *sql.DB) *Repositories {
	return &Repositories{
		Users:        NewUserRepository(db),
		Keys:         NewKeyRepository(db),
		Cards:        NewCardRepository(db),
		Terminals:    NewTerminalRepository(db),
		Transactions: NewTransactionRepository(db),
	}
}
