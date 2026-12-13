-- name: FindImport :one
SELECT game_id FROM imported_games WHERE owner=$1 AND source='pgn' AND (digest=$2 OR metadata->>'externalId'=sqlc.arg(external_id)::text) ORDER BY game_id LIMIT 1;

-- name: ImportGame :exec
INSERT INTO games(id,owner,start_fen,revision,result) VALUES ($1,$2,$3,$4,$5);

-- name: SaveSource :exec
INSERT INTO imported_games(game_id,owner,source,rights,digest,color,original,metadata)
VALUES ($1,$2,'pgn',true,$3,$4,$5,$6);

-- name: SaveRecord :exec
INSERT INTO import_records(owner,command_id,ordinal,status,game_id)
VALUES($1,$2,$3,$4,nullif(sqlc.arg(game)::text,''));

-- name: ImportResults :many
SELECT ordinal,status,coalesce(game_id,'')::text AS game FROM import_records
WHERE owner=$1 AND command_id=$2 ORDER BY ordinal;
