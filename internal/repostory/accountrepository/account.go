package accountrepository

import (
	"context"
	"internal_transfer_system/internal/model"
	"internal_transfer_system/internal/thirdparty/postgresql"

	"github.com/lib/pq"
)

type AccountRepository struct {
}

func NewAccountRepository() *AccountRepository {
	return &AccountRepository{}
}

func (a *AccountRepository) CreateAccount(ctx context.Context, tx postgresql.DBOperation, account *model.Account) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO accounts (account_id, balance) VALUES ($1, $2)", account.AccountID, account.Balance)
	return err
}

func (a *AccountRepository) GetAccounts(ctx context.Context, tx postgresql.DBOperation, accountIDs []string) ([]model.Account, error) {
	rows, err := tx.QueryContext(ctx, "SELECT account_id, balance FROM accounts WHERE account_id = ANY($1)", pq.Array(accountIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []model.Account
	for rows.Next() {
		var acc model.Account
		if err := rows.Scan(&acc.AccountID, &acc.Balance); err != nil {
			return nil, err
		}
		accounts = append(accounts, acc)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}

func (a *AccountRepository) UpdateAccount(ctx context.Context, tx postgresql.DBOperation, account *model.Account) error {
	_, err := tx.ExecContext(ctx, "UPDATE accounts SET balance = $1 WHERE account_id = $2", account.Balance, account.AccountID)
	return err
}
