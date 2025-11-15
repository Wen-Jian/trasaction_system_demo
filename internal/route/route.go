package route

import (
	"internal_transfer_system/internal/controller"

	"github.com/gin-gonic/gin"
)

type Router struct {
	accountCtrl     *controller.AccountController
	transactionCtrl *controller.TransactionController
}

func ProvideRouter(accoutnController *controller.AccountController, transactionController *controller.TransactionController) *Router {
	return &Router{
		accountCtrl:     accoutnController,
		transactionCtrl: transactionController,
	}
}

func (r *Router) RegisterRoutes(router *gin.Engine) {
	router.GET("/account/:account_id", r.accountCtrl.GetAccount)
	router.POST("/accounts", r.accountCtrl.CreateAccount)
	router.POST("/transactions", r.transactionCtrl.CreateTransaction)
}
