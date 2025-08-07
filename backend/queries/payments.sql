-- name: CreatePayment :one
INSERT INTO payments (client_id, session_id, amount, payment_method, status, transaction_id)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetPaymentsBySession :many
SELECT p.*, sc.client_name 
FROM payments p
JOIN session_clients sc ON p.client_id = sc.id
WHERE p.session_id = ?;

-- name: GetPaymentsByClient :many
SELECT * FROM payments WHERE client_id = ?;

-- name: UpdatePaymentStatus :exec
UPDATE payments 
SET status = ?, completed_at = CURRENT_TIMESTAMP 
WHERE id = ?;
