-- name: CreateOrder :one
INSERT INTO orders (user_id, total_amount, status)
VALUES ($1, $2, $3)
RETURNING id, user_id, total_amount, status, created_at;

-- name: CreateOrderItem :one
INSERT INTO order_items (order_id, product_id, quantity, unit_price, subtotal)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, order_id, product_id, quantity, unit_price, subtotal;

-- name: CreateFinancialTransaction :one
INSERT INTO financial_transactions (order_id, transaction_type, amount, status)
VALUES ($1, $2, $3, $4)
RETURNING id, order_id, transaction_type, amount, status, created_at;

-- name: GetProductForUpdate :one
SELECT id, name, price, stock_quantity
FROM products
WHERE id = $1 FOR NO KEY UPDATE;