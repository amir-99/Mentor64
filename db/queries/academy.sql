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

-- name: SaveCourse :exec
INSERT INTO courses(owner,revision,plan) VALUES ($1,$2,$3);

-- name: CourseRevision :one
SELECT coalesce(max(revision),0)::integer FROM courses WHERE owner=$1;

-- name: ReadCourse :one
SELECT plan FROM courses WHERE owner=$1 AND revision=$2;

-- name: SaveLesson :exec
INSERT INTO lesson_events(owner,course,revision,cursor_state,completed) VALUES ($1,$2,$3,$4,$5);

-- name: ReadLesson :one
SELECT cursor_state FROM lesson_events WHERE owner=$1 AND course=$2
AND (revision=$3 OR $3=0) ORDER BY revision DESC LIMIT 1;

-- name: SaveKey :exec
INSERT INTO exercise_keys(owner,course,concept,solution) VALUES($1,$2,$3,$4);

-- name: GetKey :one
SELECT solution FROM exercise_keys WHERE owner=$1 AND course=$2 AND concept=$3;

-- name: SaveExercise :exec
INSERT INTO exercise_events(owner,course,concept,revision,display,action,started_at)
VALUES ($1,$2,$3,$4,$5,$6,$7);

-- name: ExerciseAt :one
SELECT display,started_at FROM exercise_events WHERE owner=$1 AND course=$2 AND concept=$3
AND (revision=$4 OR $4=0) ORDER BY revision DESC LIMIT 1;
