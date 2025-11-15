package controller

import (
	"internal_transfer_system/internal/service/accountservice"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type AccountController struct {
	accountService *accountservice.AccountService
}

type CreateAccountRequest struct {
	AccountId      string  `json:"account_id" binding:"required"`
	InitialBalance float64 `json:"initial_balance" binding:"required"`
}

type AccountInfoResponse struct {
	AccountID string
	Balance   float64
}

func ProvideAccountController(accountService *accountservice.AccountService) *AccountController {
	return &AccountController{
		accountService: accountService,
	}
}

func (c *AccountController) GetAccount(ctx *gin.Context) {
	accountID := ctx.Param("account_id")

	accountInfo, err := c.accountService.GetAccount(ctx, accountID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, AccountInfoResponse{
		AccountID: accountInfo.AccountID,
		Balance:   accountInfo.Balance,
	})
}

func (c *AccountController) CreateAccount(ctx *gin.Context) {
	var req CreateAccountRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
		})

		return
	}
	balance := decimal.NewFromFloat(req.InitialBalance)

	if err := c.accountService.CreateAccount(ctx, req.AccountId, &balance); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})

		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "account created",
	})
}
