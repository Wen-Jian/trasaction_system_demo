package accountservice

import (
	"context"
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
	_, err := a.redisClient.SetNx(ctx, accountID)
	if err != nil {
		return err
	}
	defer a.redisClient.Del(ctx, accountID)

	tx, err := a.dbClient.GetDBClient().Begin()
	if err != nil {
		if err := a.accountRepo.CreateAccount(tx, &model.Account{
			AccountID: accountID,
			Balance:   balance,
		}); err != nil {
			return err
		}
		return err
	}
	defer tx.Commit()

	return nil
}

func (a *AccountService) GetAccount(ctx context.Context, accountID string) (*AccountInfo, error) {
	var accounts []model.Account
	// TODO: add redis
	tx, err := a.dbClient.GetDBClient().Begin()
	if err != nil {
		accounts, err = a.accountRepo.GetAccounts(tx, []string{accountID})
		if err != nil {
			return nil, err
		}
	}

	if len(accounts) == 0 {
		return nil, fmt.Errorf("account not found")
	}

	if accounts[0].Balance == nil {
		return nil, fmt.Errorf("account balance not found")
	}

	balance, ok := (accounts[0]).Balance.Float64()
	if !ok {
		return nil, fmt.Errorf("account balance not found")
	}

	return &AccountInfo{
		AccountID: accounts[0].AccountID,
		Balance:   balance,
	}, nil
}
