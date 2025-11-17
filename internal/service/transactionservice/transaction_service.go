package transactionservice

import (
	"context"
	"fmt"
	"internal_transfer_system/internal/model"
	"internal_transfer_system/internal/repostory/accountrepository"
	"internal_transfer_system/internal/repostory/transactionrepository"
	"internal_transfer_system/internal/thirdparty/postgresql"
	"internal_transfer_system/internal/thirdparty/redis"
	"sync"

	"github.com/shopspring/decimal"
)

type TransactionService struct {
	redisClient         *redis.RedisClient
	accountRepo         *accountrepository.AccountRepository
	transactionRepo     *transactionrepository.TransactionRepository
	postgresqlDB        *postgresql.PostgresDB
	userTransactionLock map[string]*sync.Mutex
	mapLock             sync.Mutex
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
		redisClient:         redisClient,
		accountRepo:         accountRepo,
		transactionRepo:     transactionRepo,
		postgresqlDB:        db,
		userTransactionLock: make(map[string]*sync.Mutex),
		mapLock:             sync.Mutex{},
	}
}

func (t *TransactionService) GetTransactionLock(accountID string) *sync.Mutex {
	t.mapLock.Lock()
	defer t.mapLock.Unlock()

	if _, ok := t.userTransactionLock[accountID]; !ok {
		t.userTransactionLock[accountID] = &sync.Mutex{}
	}

	return t.userTransactionLock[accountID]
}

func (t *TransactionService) CreateTransaction(ctx context.Context, params *TransactionParam) error {
	// 1. Validate input
	if params.FromAccountID == params.ToAccountID {
		return fmt.Errorf("cannot transfer to the same account")
	}
	if params.Amount == nil || params.Amount.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("transaction amount must be positive")
	}

	getAccountLock := t.GetTransactionLock(params.FromAccountID)
	getAccountLock.Lock()
	defer getAccountLock.Unlock()

	getToAccountLock := t.GetTransactionLock(params.ToAccountID)
	getToAccountLock.Lock()
	defer getToAccountLock.Unlock()

	// 2. Acquire Redis lock to prevent concurrent transactions
	lockKey := fmt.Sprintf("transaction_%s", params.FromAccountID)
	wasSet, err := t.redisClient.SetNx(ctx, lockKey)
	if err != nil {
		return fmt.Errorf("failed to acquire redis lock: %w", err)
	}
	if !wasSet {
		return fmt.Errorf("a transaction between these accounts is already in progress")
	}
	// Release the lock when the function finishes, allowing other attempts.
	defer t.redisClient.Del(ctx, lockKey)

	toAccountlockKey := fmt.Sprintf("transaction_%s", params.ToAccountID)
	wasToAccountSet, err := t.redisClient.SetNx(ctx, toAccountlockKey)
	if err != nil {
		return fmt.Errorf("failed to acquire redis lock: %w", err)
	}
	if !wasToAccountSet {
		return fmt.Errorf("a transaction between these accounts is already in progress")
	}
	// Release the lock when the function finishes, allowing other attempts.
	defer t.redisClient.Del(ctx, toAccountlockKey)

	// 3. Start a single database transaction
	tx, err := t.postgresqlDB.GetDBClient().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin database transaction: %w", err)
	}
	// Defer a rollback. If Commit() is called, Rollback() does nothing.
	// If any error occurs, Rollback() will execute.
	defer tx.Rollback()

	// 4. Get and lock the accounts within the transaction
	// In a high-concurrency system, you would use "SELECT ... FOR UPDATE" here.
	accounts, err := t.accountRepo.GetAccounts(ctx, tx, []string{params.FromAccountID, params.ToAccountID})
	if err != nil {
		return fmt.Errorf("failed to get accounts: %w", err)
	}

	if len(accounts) != 2 {
		return fmt.Errorf("one or both accounts not found")
	}

	// 5. Identify from and to accounts and check balance
	var fromAccount, toAccount model.Account
	if accounts[0].AccountID == params.FromAccountID {
		fromAccount = accounts[0]
		toAccount = accounts[1]
	} else {
		fromAccount = accounts[1]
		toAccount = accounts[0]
	}

	if fromAccount.Balance == nil || fromAccount.Balance.LessThan(*params.Amount) {
		return fmt.Errorf("insufficient funds in account %s", fromAccount.AccountID)
	}

	// 6. Update balances in memory
	newFromBalance := fromAccount.Balance.Sub(*params.Amount)
	fromAccount.Balance = &newFromBalance
	newToBalance := toAccount.Balance.Add(*params.Amount)
	toAccount.Balance = &newToBalance

	// 7. Update accounts in the database
	if err := t.accountRepo.UpdateAccount(ctx, tx, &fromAccount); err != nil {
		return fmt.Errorf("failed to update sender's account: %w", err)
	}
	if err := t.accountRepo.UpdateAccount(ctx, tx, &toAccount); err != nil {
		return fmt.Errorf("failed to update receiver's account: %w", err)
	}

	// 8. Create the transaction record
	transaction := &model.Transaction{
		FromAccountID: params.FromAccountID,
		ToAccountID:   params.ToAccountID,
		Amount:        params.Amount,
	}
	if err := t.transactionRepo.CreateTransaction(ctx, tx, transaction); err != nil {
		return fmt.Errorf("failed to create transaction record: %w", err)
	}

	// 9. Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
