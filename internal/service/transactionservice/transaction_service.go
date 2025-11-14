package transactionservice

import (
	"context"
	"fmt"
	"internal_transfer_system/internal/model"
	"internal_transfer_system/internal/repostory/accountrepository"
	"internal_transfer_system/internal/repostory/transactionrepository"
	"internal_transfer_system/internal/thirdparty/postgresql"
	"internal_transfer_system/internal/thirdparty/redis"

	"github.com/shopspring/decimal"
)

type TransactionService struct {
	redisClient     *redis.RedisClient
	accountRepo     *accountrepository.AccountRepository
	transactionRepo *transactionrepository.TransactionRepository
	postgresqlDB    *postgresql.PostgresDB
}

type TransactionParam struct {
	FromAccountID string
	ToAccountID   string
	Amount        *decimal.Decimal
}

func ProvideTransactionService(
	redisClient *redis.RedisClient,
	accountRepo *accountrepository.AccountRepository,
	transactionRepo *transactionrepository.TransactionRepository,
	db *postgresql.PostgresDB,
) *TransactionService {
	return &TransactionService{
		redisClient:     redisClient,
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
		postgresqlDB:    db,
	}
}

func (t *TransactionService) CreateTransaction(ctx context.Context, params *TransactionParam) error {
	if _, err := t.redisClient.SetNx(context.Background(), fmt.Sprintf("transaction_%s_%s", params.FromAccountID, params.ToAccountID)); err != nil {
		return err
	}
	defer t.redisClient.Del(context.Background(), fmt.Sprintf("transaction_%s_%s", params.FromAccountID, params.ToAccountID))

	tx, err := t.postgresqlDB.GetDBClient().Begin()
	if err != nil {

	}
	accounts, err := t.accountRepo.GetAccounts(tx, []string{params.FromAccountID, params.ToAccountID})
	if err != nil {
		return err
	}

	if len(accounts) != 2 {
		return fmt.Errorf("account not found")
	}

	var fromAccount, toAccount *model.Account
	for _, account := range accounts {
		if account.AccountID == params.FromAccountID {
			fromAccount = &account
		}
		if account.AccountID == params.ToAccountID {
			toAccount = &account
		}
	}

	if fromAccount == nil || toAccount == nil {
		return fmt.Errorf("account not found")
	}

	if fromAccount.Balance == nil || toAccount.Balance == nil {
		return fmt.Errorf("account balance not found")
	}

	fromBalance := fromAccount.Balance.Sub(*params.Amount)
	if fromBalance.LessThan(decimal.Zero) {
		return fmt.Errorf("account balance not enough")
	}

	fromAccount.Balance = &fromBalance

	toBalance := toAccount.Balance.Add(*params.Amount)

	toAccount.Balance = &toBalance

	dbClient := t.postgresqlDB.GetDBClient()
	// do transaction
	tx, err = dbClient.Begin()
	if err != nil {
		return err
	}
	if err := t.accountRepo.UpdateAccount(tx, fromAccount); err != nil {
		tx.Rollback()
		return err
	}
	if err := t.accountRepo.UpdateAccount(tx, toAccount); err != nil {
		tx.Rollback()
		return err
	}

	if err = t.transactionRepo.CreateTransaction(
		&model.Transaction{
			FromAccountID: params.FromAccountID,
			ToAccountID:   params.ToAccountID,
			Amount:        params.Amount,
		},
	); err != nil {
		tx.Rollback()
		return err
	}

	defer tx.Commit()

	return nil
}
