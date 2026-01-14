package usecase

import (
	"context"
	"errors"
	"ewallet-test/internal/repository"
)

type WalletUsecaseIntf interface {
	GetBalance(ctx context.Context, userID string) (float64, error)
	Withdraw(ctx context.Context, userID string, amount float64) (float64, error)

}

type walletUsecase struct {
	walletRepo repository.WalletRepositoryIntf
}

func NewWalletUseCase(repo repository.WalletRepositoryIntf) *walletUsecase {
	return &walletUsecase{walletRepo: repo}
}

func (uc *walletUsecase) GetBalance(ctx context.Context, userID string) (float64, error) {
	return uc.walletRepo.GetBalanceByUserID(ctx, userID)
}

func (uc *walletUsecase) Withdraw(ctx context.Context, userID string, amount float64) (float64, error) {
	if amount <= 0 {
		return 0, errors.New("invalid amount: must be greater than 0")
	}
	return uc.walletRepo.WithdrawAtomic(ctx, userID, amount)
}