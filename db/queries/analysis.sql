-- name: QueueRun :execrows
INSERT INTO analysis_runs(game_id,owner,revision,profile)
SELECT sqlc.arg(game_id)::text,sqlc.arg(owner)::bigint,sqlc.arg(revision)::integer,sqlc.arg(profile)::text
WHERE (SELECT count(*) FROM analysis_runs a WHERE a.owner=sqlc.arg(owner) AND a.state IN ('queued','running')) < 100;

-- name: GetRun :one
SELECT a.*,i.color FROM analysis_runs a JOIN imported_games i USING (owner,game_id)
JOIN games g ON g.id=a.game_id AND g.owner=a.owner
WHERE a.game_id=$1 AND a.owner=$2 AND g.revision=a.revision AND g.result<>'*' AND i.rights;

-- name: FailRun :exec
UPDATE analysis_runs SET state='failed',sequence=sequence+1
WHERE game_id=$1 AND owner=$2 AND state IN ('queued','running');

-- name: Checkpoint :execrows
WITH advanced AS (
    UPDATE analysis_runs a SET done=a.done+1,sequence=a.sequence+1,
        state=CASE WHEN a.done+1=a.revision THEN 'complete' ELSE 'running' END
    FROM imported_games i JOIN games g ON g.id=i.game_id AND g.owner=i.owner
    WHERE a.game_id=sqlc.arg(game_id) AND a.owner=sqlc.arg(owner) AND i.game_id=a.game_id
        AND i.owner=a.owner AND i.rights AND g.revision=a.revision AND g.result<>'*'
        AND a.profile=sqlc.arg(profile) AND a.done=sqlc.arg(previous)::integer
        AND a.state IN ('queued','running')
    RETURNING a.game_id,a.done
)
INSERT INTO analysis_decisions(game_id,ply,evidence)
SELECT game_id,done,sqlc.arg(evidence)::jsonb FROM advanced;

-- name: Library :many
SELECT a.game_id,a.state,a.revision,a.done,a.sequence,i.color,g.result,
    coalesce(i.metadata->'headers'->>'white','?')::text AS white,
    coalesce(i.metadata->'headers'->>'black','?')::text AS black,
    coalesce((SELECT min(d.ply) FROM analysis_decisions d
        WHERE d.game_id=a.game_id AND a.state='complete' AND d.evidence->>'critical'='true'
        AND (d.ply%2=1)=(i.color='w')),0)::integer AS focus,
    coalesce((SELECT t.ply FROM teaching_messages t WHERE t.owner=a.owner AND t.game_id=a.game_id
        ORDER BY t.revision DESC LIMIT 1),0)::integer AS cursor_ply,
    ARRAY(SELECT DISTINCT m.ply FROM review_memory m WHERE m.owner=a.owner AND m.game_id=a.game_id
        AND m.topic<>'' ORDER BY m.ply)::integer[] AS marked,
    ARRAY(SELECT DISTINCT m.topic FROM review_memory m WHERE m.owner=a.owner AND m.game_id=a.game_id
        AND m.topic<>'' ORDER BY m.topic)::text[] AS topics
FROM analysis_runs a JOIN imported_games i USING (owner,game_id)
JOIN games g ON g.id=a.game_id AND g.owner=a.owner
WHERE a.owner=$1 AND i.rights AND g.revision=a.revision
ORDER BY i.imported_at DESC,a.game_id LIMIT 50;

-- name: Decisions :many
SELECT d.evidence FROM analysis_decisions d JOIN analysis_runs a USING(game_id)
JOIN imported_games i USING(owner,game_id)
WHERE a.game_id=$1 AND a.owner=$2 AND i.rights AND d.ply<=$3 ORDER BY d.ply;

-- name: RetryRun :execrows
UPDATE analysis_runs a SET state='queued', sequence=a.sequence+1
FROM imported_games i JOIN games g ON g.id=i.game_id AND g.owner=i.owner
JOIN users u ON u.id=g.owner
WHERE a.owner=$1 AND a.game_id=$2 AND a.sequence=$3 AND a.profile=$4 AND a.state='failed'
AND i.owner=a.owner AND i.game_id=a.game_id AND i.rights AND g.revision=a.revision
AND g.result<>'*' AND NOT u.independent
AND (SELECT count(*) FROM analysis_runs r WHERE r.owner=a.owner AND r.state IN ('queued','running')) < 100;

-- name: OpeningLines :many
SELECT a.game_id,i.color,
    ARRAY(SELECT d.evidence->'move'->>'san' FROM analysis_decisions d
          WHERE d.game_id=a.game_id AND d.ply<=10 ORDER BY d.ply)::text[] AS moves
FROM analysis_runs a JOIN imported_games i USING (owner,game_id)
JOIN games g ON g.id=a.game_id AND g.owner=a.owner
JOIN users u ON u.id=a.owner
WHERE a.owner=$1 AND NOT u.independent AND i.rights AND g.revision=a.revision
AND g.result<>'*' AND a.state='complete'
ORDER BY i.imported_at DESC,a.game_id LIMIT 50;
