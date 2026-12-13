-- name: AddVariation :exec
INSERT INTO variations(owner,id,parent,root,source_game,source_course,position)
VALUES ($1,$2,nullif(sqlc.arg(parent_id)::text,''),$3,nullif(sqlc.arg(game)::text,''),nullif(sqlc.arg(course)::integer,0),$4);

-- name: Variation :one
SELECT position FROM variations WHERE owner=$1 AND id=$2;

-- name: Children :many
SELECT id,(position->>'move')::text AS move FROM variations
WHERE owner=$1 AND parent=sqlc.arg(parent_id)::text ORDER BY id LIMIT 100;

-- name: StartMatch :execrows
INSERT INTO matches(owner,id,branch,mode,color,seconds,difficulty,start_fen)
VALUES ($1,$2,nullif(sqlc.arg(source)::text,''),$3,$4,$5,$6,$7)
ON CONFLICT DO NOTHING;

-- name: MatchEvent :one
SELECT e.snapshot,m.start_fen FROM match_events e
JOIN matches m ON e.owner=m.owner AND e.match_id=m.id
WHERE e.owner=$1 AND e.match_id=$2 AND (e.revision=$3 OR $3=-1)
ORDER BY e.revision DESC LIMIT 1;

-- name: ActiveMatch :one
SELECT id FROM matches WHERE owner=$1 AND NOT finished;

-- name: RecordMatch :exec
INSERT INTO match_events(owner,match_id,revision,snapshot) VALUES ($1,$2,$3,$4);

-- name: EndMatch :exec
UPDATE matches SET finished=true WHERE owner=$1 AND id=$2;

-- name: SetIndependent :exec
UPDATE users SET independent=$2 WHERE id=$1;
