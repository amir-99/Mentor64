-- name: CreateGame :exec
INSERT INTO games (id,owner,start_fen) VALUES ($1,$2,$3);

-- name: RecentGames :many
SELECT id,revision,result FROM games WHERE games.owner=$1 AND NOT EXISTS (SELECT 1 FROM imported_games i WHERE i.game_id=games.id AND i.owner=games.owner) ORDER BY updated_at DESC,id LIMIT 50;

-- name: GameForUpdate :one
SELECT * FROM games WHERE id=$1 AND owner=$2 FOR UPDATE;

-- name: History :many
SELECT g.result,g.revision AS final_revision,p.revision,p.fen,p.action,coalesce(m.uci,'')::text AS uci,coalesce(m.san,'')::text AS san
FROM positions p JOIN games g ON g.id=p.game_id LEFT JOIN game_plies m ON m.game_id=p.game_id AND m.revision=p.revision
WHERE p.game_id=$1 AND g.owner=$2 AND p.revision <= $3 ORDER BY p.revision;

-- name: AddPosition :exec
INSERT INTO positions (game_id,revision,fen,action)
SELECT id,$3,$4,$5 FROM games WHERE id=$1 AND owner=$2;

-- name: AddPly :exec
INSERT INTO game_plies (game_id,revision,uci,san)
SELECT id,$3,$4,$5 FROM games WHERE id=$1 AND owner=$2;

-- name: Advance :execrows
UPDATE games SET revision=revision+1,result=$4,updated_at=clock_timestamp()
WHERE id=$1 AND owner=$2 AND revision=$3 AND result='*';

-- name: Remember :execrows
INSERT INTO commands (owner,command_id,payload_hash,game_id,revision)
VALUES (sqlc.arg(owner),sqlc.arg(command_id),sqlc.arg(payload_hash),nullif(sqlc.arg(resource)::text,''),sqlc.arg(revision)) ON CONFLICT DO NOTHING;

-- name: Recall :one
SELECT payload_hash,coalesce(game_id,'')::text AS resource,revision FROM commands
WHERE owner=$1 AND command_id=$2;
