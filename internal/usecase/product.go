package usecase

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wess-os/golang_management_system/internal/repository"
)

type ProductUseCase struct {
	store repository.Store
}

func NewProductUseCase(store repository.Store) *ProductUseCase {
	return &ProductUseCase{
		store: store,
	}
}

func (uc *ProductUseCase) Create(ctx context.Context, arg repository.CreateProductParams) (repository.Product, error) {
	return uc.store.CreateProduct(ctx, arg)
}

func (uc *ProductUseCase) List(ctx context.Context) ([]repository.Product, error) {
	return uc.store.ListProducts(ctx)
}

type UpdateProductParams struct {
	ID          pgtype.UUID
	Name        string
	Description pgtype.Text
	Price       pgtype.Numeric
}

func (uc *ProductUseCase) Update(ctx context.Context, arg UpdateProductParams) (repository.Product, error) {
	return uc.store.UpdateProduct(ctx, repository.UpdateProductParams{
		ID:          arg.ID,
		Name:        arg.Name,
		Description: arg.Description,
		Price:       arg.Price,
	})
}

func (uc *ProductUseCase) Delete(ctx context.Context, id string) error {
	var pgID pgtype.UUID
	pgID.Scan(id)
	return uc.store.DeleteProduct(ctx, pgID)
}
