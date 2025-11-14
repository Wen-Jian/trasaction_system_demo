package model

import "github.com/shopspring/decimal"

type Account struct {
	AccountID string           `json:"account_id"`
	Balance   *decimal.Decimal `json:"balance"`
}
