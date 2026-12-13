-- name: AddVariation :exec
INSERT INTO variations(owner,id,parent,root,source_game,source_course,position)
VALUES ($1,$2,nullif(sqlc.arg(parent_id)::text,''),$3,nullif(sqlc.arg(game)::text,''),nullif(sqlc.arg(course)::integer,0),$4);

-- name: Variation :one
SELECT position FROM variations WHERE owner=$1 AND id=$2;

-- name: Children :many
SELECT id,(position->>'move')::text AS move FROM variations
WHERE owner=$1 AND parent=sqlc.arg(parent_id)::text ORDER BY id LIMIT 100;
