-- name: CreateMovimientoCaja :one
INSERT INTO movimientos_caja (
    tipo, categoria, orden_id,
    monto_mano_obra_centavos, monto_repuestos_centavos,
    monto_total_centavos, descripcion, fecha
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: ListMovimientosCajaByRango :many
SELECT *
FROM movimientos_caja
WHERE fecha >= sqlc.arg(fecha_inicio)::timestamptz
  AND fecha < sqlc.arg(fecha_fin)::timestamptz
ORDER BY fecha DESC;

-- name: GetResumenCajaByRango :one
SELECT
    COALESCE(SUM(CASE WHEN tipo = 'ingreso' THEN monto_mano_obra_centavos ELSE 0 END), 0)::bigint AS total_mano_obra_centavos,
    COALESCE(SUM(CASE WHEN tipo = 'ingreso' THEN monto_repuestos_centavos ELSE 0 END), 0)::bigint AS total_repuestos_centavos,
    COALESCE(SUM(CASE WHEN tipo = 'ingreso' THEN monto_total_centavos ELSE 0 END), 0)::bigint AS total_ingresos_centavos,
    COALESCE(SUM(CASE WHEN tipo = 'egreso' THEN monto_total_centavos ELSE 0 END), 0)::bigint AS total_egresos_centavos
FROM movimientos_caja
WHERE fecha >= sqlc.arg(fecha_inicio)::timestamptz
  AND fecha < sqlc.arg(fecha_fin)::timestamptz;
