-- name: GetMenuCategories :many
SELECT * FROM menu_categories WHERE restaurant_id = ? ORDER BY display_order;

-- name: GetMenuItems :many
SELECT * FROM menu_items WHERE restaurant_id = ? AND is_available = true;

-- name: GetMenuItemsByCategory :many
SELECT * FROM menu_items WHERE category_id = ? AND is_available = true;

-- name: GetMenuItemById :one
SELECT * FROM menu_items WHERE id = ?;
