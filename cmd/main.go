package main

import (
	"context"
	"internal_transfer_system/internal/controller"
	"internal_transfer_system/internal/repostory/accountrepository"
	"internal_transfer_system/internal/route"
	"internal_transfer_system/internal/server"
	"internal_transfer_system/internal/service/accountservice"
	"internal_transfer_system/internal/thirdparty/postgresql"
	"internal_transfer_system/internal/thirdparty/redis"
)

func main() {
	postgresqlDB, err := postgresql.ProvidePostgresDB()
	if err != nil {
		panic(err)
	}

	accountRepo := accountrepository.NewAccountRepository()
	redisClient := redis.ProvideRedisClient()
	service := accountservice.ProvideAccountService(redisClient, accountRepo, postgresqlDB)
	accountCtrl := controller.ProvideAccountController(service)
	router := route.ProvideRouter(accountCtrl)
	server := server.ProvideServer(accountCtrl, router)
	server.Run(context.Background())
}
