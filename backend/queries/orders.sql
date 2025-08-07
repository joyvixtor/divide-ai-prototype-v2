-- name: CreateOrder :one
INSERT INTO orders (session_id, client_id, menu_item_id, quantity, unit_price, total_price, special_instructions)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetOrdersBySession :many
SELECT o.*, mi.name as item_name, sc.client_name 
FROM orders o
JOIN menu_items mi ON o.menu_item_id = mi.id
JOIN session_clients sc ON o.client_id = sc.id
WHERE o.session_id = ?
ORDER BY o.created_at DESC;

-- name: GetOrdersByClient :many
SELECT o.*, mi.name as item_name 
FROM orders o
JOIN menu_items mi ON o.menu_item_id = mi.id
WHERE o.client_id = ?
ORDER BY o.created_at DESC;

-- name: UpdateOrderStatus :exec
UPDATE orders SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: CreateOrderSplit :exec
INSERT INTO order_splits (order_id, client_id, split_percentage, amount)
VALUES (?, ?, ?, ?);

-- name: GetOrderSplits :many
SELECT os.*, sc.client_name 
FROM order_splits os
JOIN session_clients sc ON os.client_id = sc.id
WHERE os.order_id = ?;
