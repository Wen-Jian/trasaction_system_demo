package accountservice

import (
	"context"
	"database/sql"
	"fmt"
	"internal_transfer_system/internal/model"
	"internal_transfer_system/internal/repostory/accountrepository"
	"internal_transfer_system/internal/thirdparty/postgresql"
	"internal_transfer_system/internal/thirdparty/redis"

	"github.com/shopspring/decimal"
)

type AccountService struct {
	redisClient *redis.RedisClient
	accountRepo *accountrepository.AccountRepository
	dbClient    *postgresql.PostgresDB
}

type AccountInfo struct {
	AccountID string
	Balance   float64
}

func ProvideAccountService(redisClient *redis.RedisClient, accountRepo *accountrepository.AccountRepository, dbClient *postgresql.PostgresDB) *AccountService {
	return &AccountService{
		redisClient: redisClient,
		accountRepo: accountRepo,
		dbClient:    dbClient,
	}
}

func (a *AccountService) CreateAccount(ctx context.Context, accountID string, balance *decimal.Decimal) error {
	// 1. Acquire Redis lock to prevent concurrent creation attempts for the same accountID
	wasSet, err := a.redisClient.SetNx(ctx, accountID)
	if err != nil {
		return fmt.Errorf("failed to check or acquire redis lock for account %s: %w", accountID, err)
	}
	if !wasSet {
		// Lock was not acquired, meaning another process is already creating this account.
		return fmt.Errorf("account creation for %s is already in progress", accountID)
	}
	// IMPORTANT: The Redis lock should only be released AFTER the DB transaction commits successfully.
	// We'll handle this manually at the end of the function.

	// 2. Start a database transaction
	dbTx, err := a.dbClient.GetDBClient().BeginTx(ctx, nil)
	if err != nil {
		// If we can't even start a DB transaction, release the Redis lock immediately
		a.redisClient.Del(ctx, accountID) // Best effort, log if it fails
		return fmt.Errorf("failed to begin database transaction: %w", err)
	}

	// 3. Defer a rollback. This ensures the transaction is rolled back if any error occurs
	// before a successful commit. sql.ErrTxDone is returned if the transaction was already committed/rolled back.
	defer func() {
		if rbe := dbTx.Rollback(); rbe != nil && rbe != sql.ErrTxDone {
			// Log the rollback error, but don't return it as it might mask the original error
			fmt.Printf("Warning: transaction rollback failed for account %s: %v\n", accountID, rbe)
		}
	}()

	// 4. Call the repository to create the account within the transaction
	if err := a.accountRepo.CreateAccount(ctx, dbTx, &model.Account{
		AccountID: accountID,
		Balance:   balance,
	}); err != nil {
		// The deferred rollback will handle the transaction.
		return fmt.Errorf("failed to create account %s in repository: %w", accountID, err)
	}

	// 5. Commit the database transaction
	if err := dbTx.Commit(); err != nil {
		// If commit fails, the transaction is implicitly rolled back.
		// We still need to release the Redis lock.
		a.redisClient.Del(ctx, accountID) // Best effort, log if it fails
		return fmt.Errorf("failed to commit database transaction for account %s: %w", accountID, err)
	}

	// 6. Release the Redis lock ONLY AFTER a successful database commit
	if err := a.redisClient.Del(ctx, accountID); err != nil {
		// Log this error, but the account creation is already successful.
		fmt.Printf("Warning: failed to release redis lock for account %s: %v\n", accountID, err)
	}

	return nil
}

func (a *AccountService) GetAccount(ctx context.Context, accountID string) (*AccountInfo, error) {
	var accounts []model.Account
	// TODO: add redis
	db := a.dbClient.GetDBClient()

	accounts, err := a.accountRepo.GetAccounts(ctx, db, []string{accountID})
	if err != nil {
		return nil, err
	}

	if len(accounts) == 0 {
		return nil, fmt.Errorf("account not found")
	}

	if accounts[0].Balance == nil {
		return nil, fmt.Errorf("account balance not found")
	}

	balance, _ := (accounts[0]).Balance.Float64()

	return &AccountInfo{
		AccountID: accounts[0].AccountID,
		Balance:   balance,
	}, nil
}
