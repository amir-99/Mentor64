// Run only against the isolated synthetic Compose project. Keeps its volume.
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { randomUUID } from "node:crypto";
import { setTimeout as delay } from "node:timers/promises";

const tlsPort = process.env.REHEARSAL_HTTPS_PORT;
if (tlsPort && !/^[0-9]{1,5}$/.test(tlsPort))
  throw Error("Invalid local HTTPS port");
const base = tlsPort
  ? "https://127.0.0.1:" + tlsPort
  : "http://127.0.0.1:" + (process.env.WEB_PORT ?? "8080");
function compose(...args) {
  return execFileSync("docker", ["compose", ...args], { encoding: "utf8" });
}
async function ready() {
  for (let n = 0; n < 60; n++) {
    try {
      const r = await fetch(base + "/api/ready", {
        signal: AbortSignal.timeout(1000),
      });
      if (r.ok && (await r.json()).status === "ready") return;
    } catch {
      /* Service may still be starting. */
    }
    await delay(1000);
  }
  throw Error("Readiness deadline exceeded");
}
const config = JSON.parse(compose("config", "--format", "json"));
assert.deepEqual(
  Object.keys(config.services).filter((k) => config.services[k].ports?.length),
  ["web"],
);
assert.equal(config.services.web.ports[0].host_ip, "127.0.0.1");
assert.equal(config.networks.app.internal, true);
await ready();
assert.match(await (await fetch(base + "/courses/demo")).text(), /id="root"/);
assert.equal((await fetch(base + "/assets/missing.js")).status, 404);
async function request(actor, path, body, status = 200) {
  const r = await fetch(base + "/api/v1/" + path, {
    method: body ? "POST" : "GET",
    headers: {
      cookie: actor.cookie ?? "",
      "content-type": "application/json",
      "x-csrf-token": actor.csrf ?? "",
    },
    body: body && JSON.stringify(body),
    signal: AbortSignal.timeout(12000),
  });
  assert.equal(r.status, status, path);
  assert.match(r.headers.get("content-type"), /application\/json/);
  if (r.headers.has("set-cookie"))
    actor.cookie = r.headers.get("set-cookie").split(";")[0];
  const data = await r.json();
  if (status !== 200) {
    assert.ok(data.code && data.requestId);
    assert.equal(data.fen, undefined);
  }
  return data;
}
await request({}, "unknown", null, 404);
await request({}, "session", null, 401);
await request({}, "login", { password: "x".repeat(9000) }, 413);
async function learner() {
  const actor = {};
  await request(actor, "register", {
    username: "p" + randomUUID().slice(0, 8),
    password: randomUUID(),
  });
  actor.csrf = (await request(actor, "session")).csrf;
  return actor;
}
const owner = await learner(),
  other = await learner();
const command = (revision) => ({ commandId: randomUUID(), revision });
let game = await request(owner, "games", command(0));
assert.match(game.id, /^[A-Za-z0-9]+$/);
const path = "games/" + game.id;
const timeline = [game.fen];
for (const uci of ["f2f3", "e7e5", "g2g4", "d8h4"]) {
  assert.ok(game.legal.includes(uci));
  game = await request(owner, path + "/moves", {
    ...command(game.revision),
    action: "move",
    uci,
  });
  timeline.push(game.fen);
}
assert.equal(game.revision, 4);
assert.equal(game.result, "0-1");
assert.deepEqual(game.legal, []);
assert.deepEqual(
  game.history.map((m) => m.san),
  ["f3", "e5", "g4", "Qh4#"],
);
await request(
  owner,
  path + "/moves",
  { ...command(4), action: "move", uci: "e1e2" },
  409,
);
const positions = () =>
  compose(
    "exec",
    "-T",
    "postgres",
    "psql",
    "-U",
    "chess",
    "-d",
    "chess_instructor",
    "-Atc",
    "select fen from positions where game_id='" +
      game.id +
      "' order by revision",
  )
    .trim()
    .split("\n");
assert.deepEqual(positions(), timeline);
compose("stop", "web", "api", "worker", "postgres");
compose("up", "-d", "--no-build");
await ready();
assert.deepEqual(await request(owner, path), game);
await request(other, path, null, 404);
assert.deepEqual(positions(), timeline);
compose(
  "up",
  "-d",
  "--no-build",
  "--force-recreate",
  "--no-deps",
  "api",
  "worker",
);
await ready();
assert.deepEqual(await request(owner, path), game);
console.log(
  "Passed gateway probes, five saved positions, terminal rejection, restart, owner isolation and upstream recreation",
);
