-- name: ListProducts :many
SELECT * FROM products;

-- name: FindProductsById :one
SELECT * FROM products WHERE id = $1;

-- name: UpdateProductsQuantityByID :one
UPDATE products SET quantity = $2 WHERE id = $1 RETURNING *;

-- name: InsertOrders :one
INSERT INTO orders (customer_id) VALUES ($1) RETURNING *;

-- name: InsertOrderItems :one
INSERT INTO order_items (order_id, product_id, quantity, price_cents) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: ListOrders :many
SELECT * FROM orders;

-- name: ListOrderItems :many
SELECT * FROM order_items;

-- name: ListOrderItemsByOrderId :many
SELECT * FROM order_items WHERE order_id = $1;