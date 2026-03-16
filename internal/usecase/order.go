package usecase

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/wess-os/golang_management_system/internal/repository"
)

type OrderUseCase struct {
	store repository.Store
}

func NewOrderUseCase(store repository.Store) *OrderUseCase {
	return &OrderUseCase{
		store: store,
	}
}

type OrderItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
}

type CreateOrderInput struct {
	UserID string           `json:"user_id"`
	Items  []OrderItemInput `json:"items"`
}

func (uc *OrderUseCase) Create(ctx context.Context, input CreateOrderInput) (repository.Order, error) {
	var finalOrder repository.Order

	err := uc.store.ExecTx(ctx, func(q *repository.Queries) error {
		var totalAmount float64

		for _, item := range input.Items {
			product, err := q.GetProductForUpdate(ctx, convertUUID(item.ProductID))
			if err != nil {
				return fmt.Errorf("product %s not found: %w", item.ProductID, err)
			}

			if product.StockQuantity < item.Quantity {
				return fmt.Errorf("insufficient stock for product %s", product.Name)
			}

			val, _ := product.Price.Float64Value()
			price := val.Float64
			subtotal := price * float64(item.Quantity)
			totalAmount += subtotal
		}

		var pgTotal pgtype.Numeric
		pgTotal.Scan(fmt.Sprintf("%f", totalAmount))

		order, err := q.CreateOrder(ctx, repository.CreateOrderParams{
			UserID:      convertUUID(input.UserID),
			TotalAmount: pgTotal,
			Status:      "completed",
		})
		if err != nil {
			return err
		}
		finalOrder = order

		for _, item := range input.Items {
			product, _ := q.GetProductForUpdate(ctx, convertUUID(item.ProductID))

			val, _ := product.Price.Float64Value()
			price := val.Float64
			subtotal := price * float64(item.Quantity)

			var pgPrice, pgSub pgtype.Numeric
			pgPrice.Scan(fmt.Sprintf("%f", price))
			pgSub.Scan(fmt.Sprintf("%f", subtotal))

			_, err = q.CreateOrderItem(ctx, repository.CreateOrderItemParams{
				OrderID:   order.ID,
				ProductID: product.ID,
				Quantity:  item.Quantity,
				UnitPrice: pgPrice,
				Subtotal:  pgSub,
			})
			if err != nil {
				return err
			}

			_, err = q.UpdateStock(ctx, repository.UpdateStockParams{
				ID:            product.ID,
				StockQuantity: -item.Quantity,
			})
			if err != nil {
				return err
			}
		}

		_, err = q.CreateFinancialTransaction(ctx, repository.CreateFinancialTransactionParams{
			OrderID:         pgtype.UUID{Bytes: order.ID.Bytes, Valid: true},
			TransactionType: "income",
			Amount:          pgTotal,
			Status:          "paid",
		})
		if err != nil {
			return err
		}

		return nil
	})

	return finalOrder, err
}

func convertUUID(s string) pgtype.UUID {
	var u pgtype.UUID
	u.Scan(s)
	return u
}
