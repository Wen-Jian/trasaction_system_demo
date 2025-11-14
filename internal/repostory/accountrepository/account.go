package accountrepository

import (
	"database/sql"
	"internal_transfer_system/internal/model"
)

type AccountRepository struct {
}

func NewAccountRepository() *AccountRepository {
	return &AccountRepository{}
}

func (a *AccountRepository) CreateAccount(tx *sql.Tx, account *model.Account) error {
	if _, err := tx.Exec("INSERT INTO account (account_id, balance) VALUES ($1, $2)", account.AccountID, account.Balance); err != nil {
		return err
	}

	return nil
}

func (a *AccountRepository) GetAccounts(tx *sql.Tx, accountIDs []string) ([]model.Account, error) {
	var account []model.Account

	sqlRaw := tx.QueryRow("SELECT * FROM account where account_id in ($1)", accountIDs)

	err := sqlRaw.Scan(&account)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (a *AccountRepository) UpdateAccount(tx *sql.Tx, account *model.Account) error {
	if _, err := tx.Exec("UPDATE account SET balance = $1 WHERE account_id = $2", account.Balance, account.AccountID); err != nil {
		return err
	}

	return nil
}
