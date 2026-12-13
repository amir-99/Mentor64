-- name: AllowAssistance :one
SELECT u.id FROM users u WHERE u.id=$1 AND NOT u.independent;

-- name: InstructorContext :one
SELECT s.experience,d.evidence FROM analysis_decisions d
JOIN analysis_runs a USING(game_id)
JOIN imported_games i USING(game_id,owner)
JOIN games g ON g.id=a.game_id AND g.owner=a.owner
JOIN users u ON u.id=g.owner
JOIN learner_settings s ON s.owner=u.id
JOIN consent c ON c.owner=u.id
WHERE a.game_id=$1 AND d.ply=$2 AND a.owner=$3 AND a.state='complete'
AND i.rights AND g.revision=a.revision AND NOT u.independent AND c.ai_sharing;

-- name: LockLedger :exec
SELECT pg_advisory_xact_lock(640031);

-- name: ReserveUsage :execrows
INSERT INTO provider_usage(request_id,owner,caller,model,prompt,micros)
SELECT sqlc.arg(request_id)::text,sqlc.arg(owner)::bigint,sqlc.arg(caller)::text,sqlc.arg(model)::text,sqlc.arg(prompt)::text,sqlc.arg(micros)::bigint
WHERE (SELECT coalesce(sum(micros),0) FROM provider_usage WHERE owner=sqlc.arg(owner)) + sqlc.arg(micros) <= sqlc.arg(learner_limit)::bigint
AND (SELECT coalesce(sum(micros),0) FROM provider_usage) + sqlc.arg(micros) <= sqlc.arg(total_limit)::bigint
ON CONFLICT DO NOTHING;

-- name: FinishUsage :execrows
UPDATE provider_usage SET state=$3,input_tokens=$4,output_tokens=$5,micros=$6,finished_at=clock_timestamp()
WHERE request_id=$1 AND owner=$2 AND state='reserved';
