-- name: GetTables :many
SELECT * FROM tables WHERE restaurant_id = ?;

-- name: GetTableByQRCode :one
SELECT * FROM tables WHERE qr_code = ?;

-- name: GetTableById :one
SELECT * FROM tables WHERE id = ?;

-- name: UpdateTableStatus :exec
UPDATE tables SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: CreateTableSession :one
INSERT INTO table_sessions (table_id, session_code, status) 
VALUES (?, ?, ?) 
RETURNING *;

-- name: GetActiveTableSession :one
SELECT * FROM table_sessions 
WHERE table_id = ? AND status = 'active' 
ORDER BY started_at DESC LIMIT 1;

-- name: GetTableSessionByCode :one
SELECT * FROM table_sessions WHERE session_code = ?;

-- name: CompleteTableSession :exec
UPDATE table_sessions 
SET status = 'completed', completed_at = CURRENT_TIMESTAMP, total_amount = ?
WHERE id = ?;

-- name: GetSessionClients :many
SELECT * FROM session_clients WHERE session_id = ? ORDER BY joined_at;

-- name: AddClientToSession :one
INSERT INTO session_clients (session_id, client_name, client_phone)
VALUES (?, ?, ?)
RETURNING *;

-- name: UpdateClientPaymentStatus :exec
UPDATE session_clients 
SET payment_status = ?, total_amount = ?
WHERE id = ?;
