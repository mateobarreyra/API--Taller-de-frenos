-- name: CreateOrdenTrabajo :one
INSERT INTO ordenes_trabajo (
    patente, vehiculo, cliente_nombre, cliente_telefono
)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: CreateOrdenItem :one
INSERT INTO orden_items (
    orden_id, tipo, repuesto_id, descripcion, cantidad, precio_unitario_centavos
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetOrdenByID :one
SELECT *
FROM ordenes_trabajo
WHERE id = $1;

-- name: ListOrdenes :many
SELECT *
FROM ordenes_trabajo
ORDER BY creada_en DESC;

-- name: ListOrdenesByEstado :many
SELECT *
FROM ordenes_trabajo
WHERE estado = $1
ORDER BY creada_en DESC;

-- name: ListItemsByOrdenID :many
SELECT *
FROM orden_items
WHERE orden_id = $1
ORDER BY id ASC;

-- name: CompletarOrdenTrabajo :one
UPDATE ordenes_trabajo
SET estado = 'completada',
    porcentaje_recargo = $2,
    subtotal_mano_obra_centavos = $3,
    subtotal_repuestos_centavos = $4,
    monto_recargo_centavos = $5,
    neto_sin_iva_centavos = $6,
    monto_iva_centavos = $7,
    total_final_centavos = $8,
    cerrada_en = $9
WHERE id = $1
RETURNING *;

-- name: CancelarOrdenTrabajo :one
UPDATE ordenes_trabajo
SET estado = 'cancelada'
WHERE id = $1 AND estado = 'abierta'
RETURNING *;
