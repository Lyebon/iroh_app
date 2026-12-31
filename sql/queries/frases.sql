-- name: CreadorFrase :one
INSERT INTO frases(id, frase)
VALUES ($1, $2)
RETURNING *;

-- name: SeleccionadorFrase :one
SELECT * FROM frases
WHERE id = $1;