-- name: Register :one
INSERT INTO users (username,password_hash,salt) VALUES ($1,$2,$3)
ON CONFLICT DO NOTHING RETURNING id;

-- name: CreateSettings :exec
INSERT INTO learner_settings (owner) VALUES ($1);

-- name: CreateConsent :exec
INSERT INTO consent (owner) VALUES ($1);

-- name: Credentials :one
SELECT id, salt, password_hash FROM users WHERE username=$1;

-- name: Login :exec
INSERT INTO sessions (digest,owner,expires_at) VALUES ($1,$2,now()+interval '24 hours');

-- name: Logout :exec
DELETE FROM sessions WHERE digest=$1;

-- name: Actor :one
SELECT u.id,u.username,u.role,u.independent,coalesce((SELECT m.id FROM matches m WHERE m.owner=u.id AND m.mode='exam' AND NOT m.finished),'')::text AS exam FROM sessions s JOIN users u ON u.id=s.owner
WHERE s.digest=$1 AND s.expires_at>now();

-- name: Profile :one
SELECT s.*, c.ai_sharing FROM learner_settings s JOIN consent c USING (owner) WHERE s.owner=$1;

-- name: UpdateProfile :execrows
UPDATE learner_settings SET goal=$2, experience=$3, minutes=$4, language=$5, timezone=$6,
revision=revision+1 WHERE owner=$1 AND revision=$7;

-- name: SetConsent :exec
UPDATE consent SET ai_sharing=$2, updated_at=now() WHERE owner=$1;

-- name: Audit :exec
INSERT INTO audit_events (owner, action) VALUES (sqlc.arg(actor)::bigint,sqlc.arg(action));

-- name: AuditJob :exec
INSERT INTO audit_events (owner,action,job_id)
SELECT users.id,'worker_probe',sqlc.arg(job_id)::bigint FROM users WHERE users.id=sqlc.arg(owner) ON CONFLICT (job_id) DO NOTHING;

-- name: LockOwner :one
SELECT id FROM users WHERE id=$1 FOR UPDATE;

-- name: EraseAccount :execrows
DELETE FROM users u USING learner_settings s
WHERE u.id=$1 AND s.owner=u.id AND s.revision=$2 AND NOT u.independent;

-- name: ExpireData :exec
WITH expired AS (DELETE FROM sessions WHERE expires_at<=now()),
 old_audit AS (DELETE FROM audit_events WHERE created_at<now()-interval '90 days')
DELETE FROM erasures WHERE erased_at<now()-interval '60 days';

-- name: ExportAccount :one
SELECT jsonb_build_object('version',1,'username',u.username,
 'settings',(SELECT to_jsonb(s)-'owner' FROM learner_settings s WHERE owner=u.id),
 'consent',(SELECT to_jsonb(c)-'owner' FROM consent c WHERE owner=u.id),
 'games',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY id) FROM games r WHERE r.owner=u.id),'[]'::jsonb),
 'imported_games',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY game_id) FROM imported_games r WHERE r.owner=u.id),'[]'::jsonb),
 'import_records',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY command_id,ordinal) FROM import_records r WHERE r.owner=u.id),'[]'::jsonb),
 'positions',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY game_id,revision) FROM positions r WHERE r.game_id IN (SELECT g.id FROM games g WHERE g.owner=u.id)),'[]'::jsonb),
 'game_plies',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY game_id,revision) FROM game_plies r WHERE r.game_id IN (SELECT g.id FROM games g WHERE g.owner=u.id)),'[]'::jsonb),
 'analysis_runs',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY game_id) FROM analysis_runs r WHERE r.owner=u.id),'[]'::jsonb),
 'analysis_decisions',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY game_id,ply) FROM analysis_decisions r WHERE r.game_id IN (SELECT g.id FROM games g WHERE g.owner=u.id)),'[]'::jsonb),
 'teaching_messages',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY game_id,revision) FROM teaching_messages r WHERE r.owner=u.id),'[]'::jsonb),
 'review_memory',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY game_id,ply,kind) FROM review_memory r WHERE r.owner=u.id),'[]'::jsonb),
 'learning_events',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY occurred_at,source_id) FROM learning_events r WHERE r.owner=u.id),'[]'::jsonb),
 'courses',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY revision) FROM courses r WHERE r.owner=u.id),'[]'::jsonb),
 'lesson_events',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY course,revision) FROM lesson_events r WHERE r.owner=u.id),'[]'::jsonb),
 'exercise_events',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY course,concept,revision) FROM exercise_events r WHERE r.owner=u.id),'[]'::jsonb),
 'scheduled_reviews',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY course,concept,attempt) FROM scheduled_reviews r WHERE r.owner=u.id),'[]'::jsonb),
 'variations',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY id) FROM variations r WHERE r.owner=u.id),'[]'::jsonb),
 'matches',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY id) FROM matches r WHERE r.owner=u.id),'[]'::jsonb),
 'match_events',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY match_id,revision) FROM match_events r WHERE r.owner=u.id),'[]'::jsonb),
 'match_reports',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY match_id) FROM match_reports r WHERE r.owner=u.id),'[]'::jsonb),
 'assessment_positions',coalesce((SELECT jsonb_agg(to_jsonb(r)-'owner'-'digest'-'command_id' ORDER BY match_id,ply) FROM assessment_positions r WHERE r.owner=u.id),'[]'::jsonb),
 'usage',coalesce((SELECT jsonb_agg(to_jsonb(p)-'owner'-'request_id'-'decision_id' ORDER BY created_at) FROM provider_usage p WHERE p.owner=u.id),'[]'::jsonb)
)::jsonb AS archive FROM users u WHERE u.id=$1 AND NOT u.independent;

-- name: RevokePending :exec
UPDATE teaching_messages SET state='incomplete' WHERE owner=$1 AND state='pending';
