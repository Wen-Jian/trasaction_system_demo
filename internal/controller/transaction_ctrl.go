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

func ProvideTransactionController(transactionserv *transactionservice.TransactionService) *TransactionController {
	return &TransactionController{
		transactionSrv: transactionserv,
	}
}

func (t *TransactionController) CreateTransaction(ctx *gin.Context) {
	toAccountID := ctx.Param("to_account_id")
	fromAccountID := ctx.Param("from_account_id")
	amount := ctx.Param("amount")

	amountDecimal, err := decimal.NewFromString(amount)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid amount",
		})
		return
	}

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
