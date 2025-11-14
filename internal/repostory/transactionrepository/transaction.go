package transactionrepository

import (
	"fmt"
	"internal_transfer_system/internal/model"
	"internal_transfer_system/internal/thirdparty/postgresql"
)

type TransactionRepository struct {
	db *postgresql.PostgresDB
}

func NewTransactionRepository(db *postgresql.PostgresDB) *TransactionRepository {
	return &TransactionRepository{
		db: db,
	}
}

func (t *TransactionRepository) CreateTransaction(data *model.Transaction) error {
	if data == nil {
		return fmt.Errorf("data is nil")
	}

	db := t.db.GetDBClient()
	db.Exec("INSERT INTO transaction (from_account_id, to_account_id, balance) VALUES ($1, $2, $3)",
		data.FromAccountID, data.ToAccountID, data.Amount)

	return nil
}
