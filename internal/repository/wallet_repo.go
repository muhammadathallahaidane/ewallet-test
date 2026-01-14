package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type WalletRepositoryIntf interface {
	GetBalanceByUserID(ctx context.Context, userID string) (float64, error)
	WithdrawAtomic(ctx context.Context, userID string, amount float64) (float64, error)
}

type walletRepo struct {
	db *sql.DB
}

func NewWalletRepository(db *sql.DB) *walletRepo {
	return &walletRepo{db: db}
}

func (r *walletRepo) GetBalanceByUserID(ctx context.Context, userID string) (float64, error) {
	var balance float64
	query := "SELECT balance FROM wallets WHERE user_id = $1"

	err := r.db.QueryRowContext(ctx, query, userID).Scan(&balance)
	if err == sql.ErrNoRows {
		return 0, errors.New("user not found")
	}
	if err != nil {
		return 0, err
	}
	return balance, nil
}

func (r *walletRepo) WithdrawAtomic(ctx context.Context, userID string, amount float64) (float64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()


	var walletID int64
	var currentBalance float64
	queryCheck := "SELECT id, balance FROM wallets WHERE user_id = $1 FOR UPDATE"

	err = tx.QueryRowContext(ctx, queryCheck, userID).Scan(&walletID, &currentBalance)
	if err == sql.ErrNoRows {
		return 0, errors.New("user not found")
	}
	if err != nil {
		return 0, err
	}

	if currentBalance < amount {
		return 0, errors.New("insufficient balance")
	}

	newBalance := currentBalance - amount
	queryUpdate := "UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2"
	_, err = tx.ExecContext(ctx, queryUpdate, newBalance, walletID)
	if err != nil {
		return 0, fmt.Errorf("failed to update balance: %v", err)
	}

	queryLog := "INSERT INTO transactions (wallet_id, amount, transaction_type) VALUES ($1, $2, 'WITHDRAW')"
	_, err = tx.ExecContext(ctx, queryLog, walletID, amount)
	if err != nil {
		return 0, fmt.Errorf("failed to create log: %v", err)
	}

	if err = tx.Commit(); err != nil {
		return 0, err
	}

	return newBalance, nil
}
