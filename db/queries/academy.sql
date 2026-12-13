-- name: RecordLearning :execrows
INSERT INTO learning_events(owner,source_id,concept,control,mode,success)
VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT DO NOTHING;

-- name: LearningHistory :many
SELECT source_id,concept,control,mode,success,occurred_at FROM learning_events WHERE learning_events.owner=$1
UNION ALL
SELECT (d.evidence->>'id')::text,'king-safety'::text,
    coalesce(nullif(i.metadata->'headers'->>'timecontrol',''),'unknown')::text,
    'import'::text,false,i.imported_at
FROM analysis_decisions d JOIN analysis_runs a USING(game_id)
JOIN imported_games i USING(game_id,owner)
JOIN games g ON g.id=i.game_id AND g.owner=i.owner
WHERE a.owner=$1 AND i.rights AND a.state='complete' AND g.revision=a.revision
AND (d.evidence->>'avoidsMate')='true'
AND ((i.color='w' AND d.ply%2=1) OR (i.color='b' AND d.ply%2=0));
