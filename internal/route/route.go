package route

import (
	"internal_transfer_system/internal/controller"

	"github.com/gin-gonic/gin"
)

type Router struct {
	accountCtrl *controller.AccountController
}

func ProvideRouter(accoutnController *controller.AccountController) *Router {
	return &Router{
		accountCtrl: accoutnController,
	}
}

func (r *Router) RegisterRoutes(router *gin.Engine) {
	router.GET("/account/:account_id", r.accountCtrl.GetAccount)
	router.POST("/accounts", r.accountCtrl.CreateAccount)
}
