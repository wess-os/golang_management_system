-- name: ListFinancialTransactions :many
SELECT id, order_id, transaction_type, amount, status, created_at
FROM financial_transactions
ORDER BY created_at DESC;