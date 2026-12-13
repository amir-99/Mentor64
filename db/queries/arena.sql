-- name: AddVariation :exec
INSERT INTO variations(owner,id,parent,root,source_game,source_course,source_match,position)
VALUES ($1,$2,nullif(sqlc.arg(parent_id)::text,''),$3,nullif(sqlc.arg(game)::text,''),nullif(sqlc.arg(course)::integer,0),nullif(sqlc.arg(match_id)::text,''),$4);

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

-- name: SaveReport :execrows
INSERT INTO match_reports(owner,match_id,summary) VALUES($1,$2,$3) ON CONFLICT DO NOTHING;

-- name: ReadReport :one
SELECT summary FROM match_reports WHERE owner=$1 AND match_id=$2;

-- name: HoldPosition :execrows
INSERT INTO assessment_positions(owner,identity,match_id,ply)
SELECT sqlc.arg(learner)::bigint,sqlc.arg(identity)::text,sqlc.arg(game)::text,sqlc.arg(ply)::integer
WHERE NOT EXISTS (
 SELECT 1 FROM positions p JOIN games g ON g.id=p.game_id
 WHERE g.owner=sqlc.arg(learner) AND starts_with(p.fen,sqlc.arg(prefix)::text)
 UNION ALL SELECT 1 FROM match_events e WHERE e.owner=sqlc.arg(learner)
 AND (e.match_id<>sqlc.arg(game) OR e.revision<sqlc.arg(ply)-1)
 AND starts_with(e.snapshot->'board'->>'fen',sqlc.arg(prefix))
 UNION ALL SELECT 1 FROM exercise_events x WHERE x.owner=sqlc.arg(learner) AND starts_with(x.display->'board'->>'fen',sqlc.arg(prefix))
 UNION ALL SELECT 1 FROM lesson_events l WHERE l.owner=sqlc.arg(learner) AND starts_with(l.cursor_state->'board'->>'fen',sqlc.arg(prefix))
 UNION ALL SELECT 1 FROM variations v WHERE v.owner=sqlc.arg(learner) AND
 (v.position->>'fen' IS NULL OR starts_with(v.position->>'fen',sqlc.arg(prefix)))
)
ON CONFLICT DO NOTHING;

-- name: FinishedMatches :many
SELECT m.id,m.color,m.mode,m.seconds,m.difficulty,
    (last_event.snapshot->'board'->>'result')::text AS result, e.created_at
FROM matches m
JOIN LATERAL (
    SELECT f.snapshot FROM match_events f
    WHERE f.owner=m.owner AND f.match_id=m.id ORDER BY f.revision DESC LIMIT 1
) last_event ON true
JOIN match_events e ON e.owner=m.owner AND e.match_id=m.id AND e.revision=0
JOIN users u ON u.id=m.owner
WHERE m.owner=$1 AND m.finished AND NOT u.independent
AND last_event.snapshot->'board'->>'result'<>'*'
ORDER BY e.created_at DESC,m.id LIMIT 50;
