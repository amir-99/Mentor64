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
