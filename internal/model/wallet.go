package model

import "time"

type Wallet struct {
	ID        int64      `json:"id"`
	UserID    string     `json:"user_id"`
	Balance   float64    `json:"balance"`
	UpdatedAt time.Time  `json:"updated_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type Transaction struct {
	ID int64 `json:"id"`
	WalletID int64 `json:"wallet_id"`
	Amount float64 `json:"amount"`
	TransactionType string `json:"transaction_type"`
	CreatedAt time.Time  `json:"created_at"`
}