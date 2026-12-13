// Destructive fault injection is restricted to the named synthetic loopback stack.
// Never use this script against a shared or production deployment.
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import {
  randomUUID,
  randomBytes,
  createCipheriv,
  createDecipheriv,
} from "node:crypto";
import { readFileSync, writeFileSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { setTimeout as delay } from "node:timers/promises";
const env = process.env;
assert.equal(env.COMPOSE_PROJECT_NAME, "mentor64fresh");
assert.equal(env.WEB_ORIGIN, "https://127.0.0.1:18444");
const dir = mkdtempSync(join(tmpdir(), "mentor-restore-"));
const target = "mentor64restore" + randomUUID().slice(0, 8);
const override = join(dir, "images.json");
const dest = {
  ...env,
  COMPOSE_FILE: env.COMPOSE_FILE + ":" + override,
  COMPOSE_PROJECT_NAME: target,
  HTTP_PORT: "18093",
  HTTPS_PORT: "18445",
  WEB_ORIGIN: "https://127.0.0.1:18445",
};
function compose(e, args, input) {
  return execFileSync("docker", ["compose", ...args], {
    env: e,
    input,
    stdio: ["pipe", "pipe", "pipe"],
    maxBuffer: 128 * 1024 * 1024,
    timeout: 120000,
  });
}
function db(e, args, input) {
  return compose(
    e,
    [
      "exec",
      "-T",
      "postgres",
      ...args,
      "-U",
      "chess",
      "-d",
      "chess_instructor",
    ],
    input,
  );
}
function sql(e, q) {
  return db(e, ["psql", "-X", "-At", "-v", "ON_ERROR_STOP=1"], q)
    .toString()
    .trim();
}
const config = JSON.parse(compose(env, ["config", "--format", "json"]));
assert.equal(config.name, "mentor64fresh");
assert.ok(config.services.web.ports.every((p) => p.host_ip === "127.0.0.1"));
assert.deepEqual(
  config.services.worker.secrets.map((s) => s.source),
  ["runtime_password"],
);
assert.equal(config.networks.app.internal, true);
const services = {};
for (const name of ["postgres", "engine", "migrate", "web", "api", "worker"]) {
  const id = compose(env, ["ps", "-aq", name]).toString().trim();
  const img = execFileSync("docker", ["inspect", "-f", "{{.Config.Image}}", id])
    .toString()
    .trim();
  assert.match(img, /^mentor64[a-z0-9]+-[a-z]+$/);
  services[name] = { image: img };
}
writeFileSync(override, JSON.stringify({ services }));
const rendered = JSON.parse(compose(dest, ["config", "--format", "json"]));
assert.equal(rendered.volumes.postgres_data.name, target + "_postgres_data");
assert.ok(
  !execFileSync("docker", ["volume", "ls", "-q"])
    .toString()
    .split("\n")
    .includes(rendered.volumes.postgres_data.name),
);
console.log("Restore project", target);
async function request(e, a, path, body, status = 200) {
  const r = await fetch(e.WEB_ORIGIN + "/api/v1/" + path, {
    method: body ? "POST" : "GET",
    headers: {
      cookie: a.cookie ?? "",
      "content-type": "application/json",
      "x-csrf-token": a.csrf ?? "",
    },
    body: body ? JSON.stringify(body) : undefined,
    signal: AbortSignal.timeout(12000),
  });
  assert.equal(r.status, status, path);
  if (path === "register") a.cookie = r.headers.get("set-cookie").split(";")[0];
  return r.json();
}
async function account() {
  const a = {
    password: randomUUID(),
    username: "d" + randomUUID().slice(0, 8),
  };
  await request(env, a, "register", a);
  a.csrf = (await request(env, a, "session")).csrf;
  return a;
}
const command = () => ({ commandId: randomUUID(), revision: 0 });
async function waitReady(e) {
  for (let i = 0; i < 60; i++) {
    try {
      const r = await fetch(e.WEB_ORIGIN + "/api/ready", {
        signal: AbortSignal.timeout(1000),
      });
      if (r.ok) return;
    } catch {}
    await delay(1000);
  }
  throw Error("Readiness failed");
}
const a = await account(),
  b = await account();
const game = await request(env, b, "games", command());
const path = "games/" + game.id;
const pgn = readFileSync(
  new URL("../integration/testdata/games.pgn", import.meta.url),
  "utf8",
).split(/(?=^\[Event )/m)[0];
async function enqueue(actor) {
  const [row] = await request(env, actor, "imports", {
    ...command(),
    learner: "Learner",
    rights: true,
    pgn,
  });
  assert.equal(row.status, "accepted");
  return row.game;
}
const original = await enqueue(a);
const duplicate = () => request(env, a, "games/" + original + "/analysis");
for (let n = 0; (await duplicate()).state !== "complete"; n++) {
  assert.ok(n < 120);
  await delay(250);
}
const tables = [
  "users",
  "sessions",
  "learner_settings",
  "consent",
  "games",
  "game_plies",
  "positions",
  "commands",
  "imported_games",
  "analysis_runs",
  "analysis_decisions",
  "teaching_messages",
  "review_memory",
  "learning_events",
  "courses",
  "lesson_events",
  "exercise_events",
  "exercise_keys",
  "scheduled_reviews",
  "variations",
  "matches",
  "match_events",
  "match_reports",
  "assessment_positions",
  "provider_usage",
  "erasures",
  "river_job",
  "audit_events",
  "import_records",
];
function manifest(e) {
  return sql(
    e,
    tables
      .map(
        (t) =>
          "SELECT '" +
          t +
          "',count(*),md5(coalesce(string_agg(to_jsonb(r)::text,'' ORDER BY to_jsonb(r)::text),'')) FROM " +
          t +
          " r",
      )
      .join(" UNION ALL ") + " ORDER BY 1;",
  );
}
const key = randomBytes(32);
function preserve(name, plain) {
  const nonce = randomBytes(12);
  const encrypt = createCipheriv("aes-256-gcm", key, nonce);
  const data = Buffer.concat([encrypt.update(plain), encrypt.final()]);
  writeFileSync(
    join(dir, name),
    Buffer.concat([nonce, encrypt.getAuthTag(), data]),
    { mode: 0o600 },
  );
}
function recover(name) {
  const data = readFileSync(join(dir, name));
  const decrypt = createDecipheriv("aes-256-gcm", key, data.subarray(0, 12));
  decrypt.setAuthTag(data.subarray(12, 28));
  return Buffer.concat([decrypt.update(data.subarray(28)), decrypt.final()]);
}
const pgready = (e) => {
  try {
    return db(e, ["pg_isready", "-h", "127.0.0.1"])
      .toString()
      .includes("accepting connections");
  } catch {
    return false;
  }
};
let sourceStopped = false;
let restoring = false;
try {
  compose(env, ["stop", "worker"]);
  sourceStopped = true;
  const id = await enqueue(b);
  const owner = sql(
    env,
    "SELECT id FROM users WHERE username='" + b.username + "';",
  );
  assert.match(owner, /^[0-9]+$/);
  // Archived synthetic study rows test storage and the due list only.
  sql(
    env,
    `BEGIN;
 INSERT INTO courses(owner,revision,plan) VALUES (${owner},1,'{"revision":1,"policy":"restore-fixture","items":[]}');
 INSERT INTO lesson_events(owner,course,revision,cursor_state,completed) VALUES(${owner},1,1,'{"step":"complete","revision":1}','restore-fixture');
 INSERT INTO exercise_keys VALUES(${owner},1,'restore-fixture','{"fixture":true}');
 INSERT INTO exercise_events(owner,course,concept,revision,display,action,started_at) VALUES(${owner},1,'restore-fixture',1,'{"fixture":true}','answer',now());
 INSERT INTO scheduled_reviews(owner,course,concept,attempt,policy,timezone,due_at) VALUES(${owner},1,'restore-fixture',1,'interval-v1','UTC',now()+interval '1 day');
 INSERT INTO learning_events(owner,source_id,concept,control,mode,success) VALUES(${owner},'exercise/1/restore-fixture/1','restore-fixture','exercise','practice',true);
 COMMIT;`,
  );
  const due = await request(env, b, "reviews");
  assert.equal(due.length, 1);
  const pending = sql(
    env,
    "SELECT count(*) FROM river_job WHERE kind='analyze' AND state='available' AND args->>'owner'='" +
      owner +
      "';",
  );
  assert.equal(pending, "1");
  const checkpoint = performance.now();
  const expected = manifest(env);
  preserve("checkpoint", db(env, ["pg_dump", "-Fc"]));
  assert.equal(manifest(env), expected);
  const move = { ...command(), action: "move", uci: "e2e4" };
  const advanced = await request(env, b, path + "/moves", move);
  await request(env, a, "account/erase", {
    ...command(),
    password: a.password,
    confirm: true,
  });
  await request(env, a, "account/export", null, 401);
  const journal = sql(
    env,
    "SELECT recovery_id FROM erasures ORDER BY recovery_id;",
  );
  assert.ok(journal.split("\n").every((r) => /^[a-f0-9-]{36}$/.test(r)));
  preserve("journal", journal);
  const age = (performance.now() - checkpoint) / 1000;
  const interruption = performance.now();
  compose(env, ["stop", "web", "api", "postgres"]);
  compose(env, ["up", "--no-build", "-d", "--force-recreate", "engine"]);
  compose(env, ["up", "--no-build", "-d"]);
  await waitReady(env);
  sourceStopped = false;
  async function verify(e) {
    await request(e, a, "session", null, 401);
    assert.deepEqual(await request(e, b, path), advanced);
    assert.deepEqual(await request(e, b, "reviews"), due);
    await request(e, b, "games/" + original, null, 404);
    for (
      let n = 0;
      (await request(e, b, "games/" + id + "/analysis")).state !== "complete";
      n++
    ) {
      assert.ok(n < 120);
      await delay(250);
    }
    const data = await request(e, b, "account/export");
    assert.equal(data.username, b.username);
    assert.equal(data.analysis_decisions.length, 4);
    assert.equal(data.learning_events.length, 1);
    assert.equal(data.scheduled_reviews.length, 1);
    assert.equal(data.lesson_events.length, 1);
    assert.equal(
      sql(e, "SELECT count(*) FROM users WHERE username='" + a.username + "';"),
      "0",
    );
    for (let n = 0; ; n++) {
      const completed = sql(
        e,
        "SELECT count(*) FROM river_job WHERE kind='analyze' AND args->>'owner'='" +
          owner +
          "' AND state='completed';",
      );
      if (completed === "1") break;
      assert.ok(completed === "0" && n < 10);
      await delay(250);
    }
  }
  await verify(env);
  console.log(
    "Restart and engine replacement seconds",
    ((performance.now() - interruption) / 1000).toFixed(2),
  );
  const recovery = performance.now();
  restoring = true;
  compose(dest, ["up", "--no-build", "-d", "postgres"]);
  for (let n = 0; !pgready(dest); n++) {
    assert.ok(n < 60);
    await delay(1000);
  }
  db(
    dest,
    ["pg_restore", "--exit-on-error", "--single-transaction"],
    recover("checkpoint"),
  );
  assert.equal(manifest(dest), expected);
  const keys = recover("journal")
    .toString()
    .split("\n")
    .map((v) => "'" + v + "'")
    .join(",");
  sql(
    dest,
    "BEGIN; DELETE FROM users WHERE recovery_id IN (" + keys + "); COMMIT;",
  );
  assert.equal(
    sql(dest, "SELECT recovery_id FROM erasures ORDER BY recovery_id;"),
    journal,
  );
  assert.equal(
    sql(
      dest,
      "SELECT count(*) FROM users WHERE username='" + a.username + "';",
    ),
    "0",
  );
  compose(dest, ["up", "--no-build", "-d"]);
  await waitReady(dest);
  assert.deepEqual(await request(dest, b, path), game);
  for (let i = 0; i < 2; i++)
    assert.deepEqual(await request(dest, b, path + "/moves", move), advanced);
  await verify(dest);
  const elapsed = (performance.now() - recovery) / 1000;
  console.log(
    "Tables",
    tables.length,
    "checkpoint age seconds",
    age.toFixed(2),
    "restore seconds",
    elapsed.toFixed(2),
  );
  assert.ok(age <= 900 && elapsed <= 600);
  console.log(
    "Deletion reconciliation, post-checkpoint command replay, reviews and ownership passed",
  );
} finally {
  key.fill(0);
  if (sourceStopped) compose(env, ["up", "--no-build", "-d"]);
  if (restoring) compose(dest, ["stop"]);
}
