package main

import (
	"context"
	"internal_transfer_system/internal/controller"
	"internal_transfer_system/internal/repostory/accountrepository"
	"internal_transfer_system/internal/repostory/transactionrepository"
	"internal_transfer_system/internal/route"
	"internal_transfer_system/internal/server"
	"internal_transfer_system/internal/service/accountservice"
	"internal_transfer_system/internal/service/transactionservice"
	"internal_transfer_system/internal/thirdparty/postgresql"
	"internal_transfer_system/internal/thirdparty/redis"
)

func main() {
	postgresqlDB, err := postgresql.ProvidePostgresDB()
	if err != nil {
		panic(err)
	}

	accountRepo := accountrepository.NewAccountRepository()
	transactionRepo := transactionrepository.NewTransactionRepository()
	redisClient := redis.ProvideRedisClient()
	service := accountservice.ProvideAccountService(redisClient, accountRepo, postgresqlDB)
	transactionSrv := transactionservice.ProvideTransactionService(redisClient, accountRepo, transactionRepo, postgresqlDB)

	transactionCtrl := controller.ProvideTransactionController(transactionSrv)
	accountCtrl := controller.ProvideAccountController(service)
	router := route.ProvideRouter(accountCtrl, transactionCtrl)
	server := server.ProvideServer(accountCtrl, router)
	server.Run(context.Background())
}
