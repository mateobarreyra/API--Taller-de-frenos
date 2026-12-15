-- name: CreateUsuario :one
INSERT INTO usuarios (username, password_hash, rol)
VALUES ($1, $2, $3)
RETURNING id, username, password_hash, rol, creado_en;

-- name: GetUsuarioByUsername :one
SELECT id, username, password_hash, rol, creado_en
FROM usuarios
WHERE username = $1;
