-- name: GetIdempotencyKey :one
SELECT key, endpoint, status_code, response_body, creada_en
FROM idempotency_keys
WHERE key = $1;

-- name: SaveIdempotencyKey :exec
INSERT INTO idempotency_keys (key, endpoint, status_code, response_body)
VALUES ($1, $2, $3, $4)
ON CONFLICT (key) DO NOTHING;
