package transactionrepository

import (
	"context"
	"fmt"
	"internal_transfer_system/internal/model"
	"internal_transfer_system/internal/thirdparty/postgresql"
)

type TransactionRepository struct {
}

func NewTransactionRepository() *TransactionRepository {
	return &TransactionRepository{}
}

func (t *TransactionRepository) CreateTransaction(ctx context.Context, db postgresql.DBOperation, data *model.Transaction) error {
	if data == nil {
		return fmt.Errorf("transaction data is nil")
	}

	_, err := db.ExecContext(ctx, "INSERT INTO transactions (from_account_id, to_account_id, amount) VALUES ($1, $2, $3)",
		data.FromAccountID, data.ToAccountID, data.Amount)

	return err
}
