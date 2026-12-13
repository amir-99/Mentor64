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

-- name: AddMessage :execrows
INSERT INTO teaching_messages(id,owner,game_id,revision,ply,evidence_id,objective)
SELECT sqlc.arg(id),g.owner,g.id,sqlc.arg(rev)::integer,sqlc.arg(ply)::integer,sqlc.arg(evidence_id),sqlc.arg(objective)
FROM games g JOIN users u ON g.owner=u.id JOIN imported_games i ON g.id=i.game_id AND i.owner=g.owner
WHERE g.owner=sqlc.arg(owner) AND g.id=sqlc.arg(game_id) AND NOT u.independent AND i.rights
AND sqlc.arg(rev)=1+(SELECT coalesce(max(t.revision),0) FROM teaching_messages t WHERE t.owner=g.owner AND t.game_id=g.id);

-- name: LatestMessage :one
SELECT t.* FROM teaching_messages t
JOIN imported_games i USING(owner,game_id)
JOIN users u ON u.id=t.owner
WHERE t.owner=$1 AND t.game_id=$2 AND i.rights AND NOT u.independent
ORDER BY t.revision DESC LIMIT 1;

-- name: FinishMessage :execrows
UPDATE teaching_messages t SET state=sqlc.arg(state),body=sqlc.arg(body),source=sqlc.arg(source),display=sqlc.arg(display)
WHERE t.id=sqlc.arg(id) AND t.owner=sqlc.arg(owner) AND t.state='pending'
AND EXISTS (SELECT 1 FROM users u JOIN consent c ON c.owner=u.id WHERE u.id=t.owner AND NOT u.independent
AND (sqlc.arg(source)::text<>'hosted' OR c.ai_sharing))
AND NOT EXISTS (SELECT 1 FROM teaching_messages newer WHERE newer.game_id=t.game_id AND newer.owner=t.owner AND newer.revision>t.revision);

-- name: InterruptMessages :exec
UPDATE teaching_messages SET state='incomplete' WHERE owner=$1 AND game_id=$2 AND state='pending' AND revision<$3;
