-- name: AllowAssistance :one
SELECT u.id FROM users u WHERE u.id=$1 AND NOT u.independent;

-- name: InstructorContext :one
SELECT s.experience,d.evidence,i.original FROM analysis_decisions d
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
INSERT INTO provider_usage(request_id,owner,caller,model,prompt,micros,provider,token_budget,decision_id)
SELECT sqlc.arg(request_id)::text,sqlc.arg(owner)::bigint,sqlc.arg(caller)::text,sqlc.arg(model)::text,sqlc.arg(prompt)::text,sqlc.arg(micros)::bigint,
 sqlc.arg(provider)::text,sqlc.arg(budget_tokens)::bigint,sqlc.arg(decision_id)::text
WHERE (SELECT coalesce(sum(token_budget),0) FROM provider_usage WHERE owner=sqlc.arg(owner))+sqlc.arg(budget_tokens)<=sqlc.arg(user_tokens)::bigint
AND (SELECT coalesce(sum(token_budget),0) FROM provider_usage)+sqlc.arg(budget_tokens)<=sqlc.arg(total_tokens)::bigint
AND (SELECT coalesce(sum(micros),0) FROM provider_usage WHERE owner=sqlc.arg(owner)) + sqlc.arg(micros) <= sqlc.arg(learner_limit)::bigint
AND (SELECT coalesce(sum(micros),0) FROM provider_usage) + sqlc.arg(micros) <= sqlc.arg(total_limit)::bigint
ON CONFLICT DO NOTHING;

-- name: FinishUsage :execrows
UPDATE provider_usage SET state=$3,input_tokens=$4,output_tokens=$5,micros=$6,token_budget=$7,finished_at=clock_timestamp()
WHERE request_id=$1 AND owner=$2 AND state='reserved';

-- name: AddMessage :execrows
INSERT INTO teaching_messages(id,owner,game_id,revision,ply,evidence_id,objective,prediction)
SELECT sqlc.arg(id),g.owner,g.id,sqlc.arg(rev)::integer,sqlc.arg(ply)::integer,sqlc.arg(evidence_id),sqlc.arg(objective),sqlc.arg(prediction)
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

-- name: Memories :many
SELECT m.kind,m.topic,m.note,m.revision,m.ply FROM review_memory m
JOIN imported_games i USING(owner,game_id) JOIN users u ON u.id=m.owner
WHERE m.owner=$1 AND m.game_id=$2 AND i.rights AND NOT u.independent
ORDER BY m.ply,m.kind;

-- name: MemoryContext :many
SELECT m.kind,m.topic FROM review_memory m JOIN consent c USING(owner)
JOIN imported_games i USING(owner,game_id) JOIN users u ON u.id=m.owner
WHERE m.owner=$1 AND m.game_id=$2 AND m.ply=$3 AND m.topic<>'' AND c.ai_sharing AND i.rights AND NOT u.independent
ORDER BY m.kind;

-- name: UpdateMemory :execrows
INSERT INTO review_memory(owner,game_id,ply,kind,topic,note,revision)
SELECT i.owner,i.game_id,d.ply,sqlc.arg(kind),sqlc.arg(topic),sqlc.arg(note),sqlc.arg(next)::integer
FROM imported_games i JOIN analysis_decisions d USING(game_id) JOIN users u ON u.id=i.owner
WHERE i.owner=sqlc.arg(owner) AND i.game_id=sqlc.arg(game_id) AND d.ply=sqlc.arg(ply)
AND i.rights AND NOT u.independent
AND (sqlc.arg(next)=1 OR EXISTS(SELECT 1 FROM review_memory m WHERE m.owner=i.owner AND m.game_id=i.game_id AND m.ply=d.ply AND m.kind=sqlc.arg(kind)))
ON CONFLICT (owner,game_id,ply,kind) DO UPDATE SET topic=excluded.topic,note=excluded.note,revision=excluded.revision,updated_at=now()
WHERE review_memory.revision=excluded.revision-1;

-- name: AssistanceCount :one
SELECT count(*)::int AS total FROM teaching_messages
WHERE owner=$1 AND game_id=$2 AND objective IN ('hint','explain','compare','reveal');

-- name: LastPrediction :one
SELECT coalesce((SELECT prediction FROM teaching_messages
WHERE owner=$1 AND game_id=$2 AND ply=$3 AND objective='predict'
ORDER BY revision DESC LIMIT 1),'')::text AS prediction;
