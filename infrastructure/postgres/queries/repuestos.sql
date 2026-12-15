-- name: CreateRepuesto :one
INSERT INTO repuestos (
    codigo, nombre, categoria, stock_actual, stock_minimo,
    precio_costo_centavos, precio_venta_centavos
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListRepuestos :many
SELECT *
FROM repuestos
ORDER BY nombre ASC;

-- name: ListRepuestosStockBajo :many
SELECT *
FROM repuestos
WHERE stock_actual <= stock_minimo
ORDER BY stock_actual ASC, nombre ASC;

-- name: GetRepuestoByID :one
SELECT *
FROM repuestos
WHERE id = $1;

-- name: GetRepuestoByIDForUpdate :one
SELECT *
FROM repuestos
WHERE id = $1
FOR UPDATE;

-- name: AjustarStockRepuesto :one
UPDATE repuestos
SET stock_actual = stock_actual + sqlc.arg(delta)::int
WHERE id = sqlc.arg(id)::int
RETURNING *;
