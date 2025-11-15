package controller

import (
	"internal_transfer_system/internal/service/transactionservice"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type TransactionController struct {
	transactionSrv *transactionservice.TransactionService
}

type CreateTransactionRequest struct {
	FromAccountID string  `json:"source_account_id" binding:"required"`
	ToAccountID   string  `json:"destination_account_id" binding:"required"`
	Amount        float64 `json:"amount" `
}

func ProvideTransactionController(transactionserv *transactionservice.TransactionService) *TransactionController {
	return &TransactionController{
		transactionSrv: transactionserv,
	}
}

func (t *TransactionController) CreateTransaction(ctx *gin.Context) {
	var req CreateTransactionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
		})
		return
	}
	fromAccountID := req.FromAccountID
	toAccountID := req.ToAccountID
	amount := req.Amount

	amountDecimal := decimal.NewFromFloat(amount)

	if err := t.transactionSrv.CreateTransaction(ctx, &transactionservice.TransactionParam{
		FromAccountID: fromAccountID,
		ToAccountID:   toAccountID,
		Amount:        &amountDecimal,
	}); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "transaction created",
	})
}
