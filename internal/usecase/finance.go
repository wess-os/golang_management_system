package usecase

import (
	"context"

	"github.com/wess-os/golang_management_system/internal/repository"
)

type FinanceUseCase struct {
	store repository.Store
}

func NewFinanceUseCase(store repository.Store) *FinanceUseCase {
	return &FinanceUseCase{
		store: store,
	}
}

func (uc *FinanceUseCase) List(ctx context.Context) ([]repository.FinancialTransaction, error) {
	return uc.store.ListFinancialTransactions(ctx)
}
