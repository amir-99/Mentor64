// Protected synthetic evaluation. Results stay in the ignored secrets directory.
import assert from "node:assert/strict";
import { createHash, randomUUID } from "node:crypto";
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import { setTimeout as delay } from "node:timers/promises";
process.umask(0o077);
const origin = "http://127.0.0.1:18090";
const samples = readFileSync(
  new URL("../integration/testdata/games.pgn", import.meta.url),
  "utf8",
)
  .trim()
  .split(/\n\n(?=\[Event )/)
  .slice(0, 30);
const cases = [];
for (const [group, objective, records] of [
  [
    "tactics",
    "explain",
    [
      [1, 3],
      [2, 6],
      [1, 4],
      [2, 7],
      [2, 5],
    ],
  ],
  [
    "strategy",
    "compare",
    [
      [3, 3],
      [3, 4],
      [6, 2],
      [8, 2],
      [12, 2],
      [14, 2],
      [16, 2],
      [18, 2],
      [20, 2],
      [22, 2],
    ],
  ],
  [
    "hints",
    "hint",
    [
      [1, 3],
      [2, 6],
      [1, 4],
      [2, 7],
      [2, 5],
      [2, 4],
      [2, 3],
      [3, 3],
      [3, 4],
      [5, 2],
    ],
  ],
  [
    "uniqueness",
    "verify",
    [
      [1, 3],
      [2, 6],
      [2, 5],
      [2, 4],
      [3, 3],
      [3, 4],
      [9, 2],
      [15, 2],
      [19, 2],
      [21, 2],
    ],
  ],
]) {
  for (let i = 0; i < 10; i++) {
    const [record, ply] = records[i % records.length];
    cases.push({
      group,
      record,
      ply,
      objective,
      level: i % 2 ? "advanced" : "beginner",
    });
  }
}
const digest = createHash("sha256")
  .update(JSON.stringify([cases, samples]))
  .digest("hex");
console.log("Synthetic suite", digest);
if (!["--probe", "--run"].includes(process.argv[2])) process.exit(0);
const probe = process.argv[2] === "--probe";
const file = probe ? "secrets/hermes-check" : "secrets/hermes-evaluation";
const target = probe
  ? [
      {
        group: "probe",
        record: 13,
        ply: 2,
        objective: "explain",
        level: "beginner",
      },
    ]
  : cases;
if (!probe) {
  const outcome = JSON.parse(readFileSync("secrets/hermes-check-0.json"));
  assert.equal(outcome.source, "hosted");
  assert.equal(outcome.state, "complete");
}
assert(!existsSync(file + "-0.lock"), "This suite has already been dispatched");
let cookie = "",
  csrf = "";
async function request(path, data, method = data ? "POST" : "GET") {
  const res = await fetch(origin + "/api/v1/" + path, {
    method,
    headers: {
      cookie,
      "Content-Type": "application/json",
      "X-CSRF-Token": csrf,
      Origin: origin,
    },
    body: data && JSON.stringify(data),
    signal: AbortSignal.timeout(20000),
  });
  assert.equal(res.status, 200, path);
  if (res.headers.has("set-cookie"))
    cookie = res.headers.get("set-cookie").split(";")[0];
  return res.json();
}
const command = (revision = 0) => ({ commandId: randomUUID(), revision });
await request("register", {
  username: "eval_" + randomUUID().replaceAll("-", "").slice(0, 18),
  password: randomUUID(),
});
const me = await request("session");
csrf = me.csrf;
const rows = await request("imports", {
  ...command(),
  learner: "Learner",
  pgn: samples.join("\n\n"),
  rights: true,
});
assert.equal(rows.length, 30);
assert(rows.every((r) => r.status === "accepted"));
const timings = [];
for (const [i, t] of target.entries()) {
  const id = rows[t.record - 1].game;
  let report;
  for (let n = 0; n < 200; n++) {
    report = await request("games/" + id + "/analysis");
    if (report.state === "complete") break;
    await delay(300);
  }
  assert.equal(report.state, "complete");
  const m = report.moments[t.ply - 1];
  const session = "instructor/sessions/" + id;
  const step = await request(session);
  await request(
    "settings",
    {
      ...command(i),
      aiSharing: true,
      experience: t.level,
      minutes: 15,
      goal: "",
      timezone: "UTC",
      language: "English",
    },
    "PUT",
  );
  const path = file + "-" + i;
  writeFileSync(path + ".lock", digest, { flag: "wx" });
  const start = performance.now();
  const receipt = await request(session + "/messages", {
    ...command(step.revision),
    ply: t.ply,
    evidence: m.id,
    objective: t.objective,
  });
  const stream = await fetch(origin + "/api/v1/" + session + "/events", {
    headers: {
      cookie,
      Origin: origin,
      "Last-Event-ID": String(4 * (receipt.revision - 1)),
    },
    signal: AbortSignal.timeout(60000),
  });
  assert.equal(stream.status, 200);
  let buffer = "",
    ms,
    source,
    body,
    state;
  for await (const part of stream.body) {
    buffer += Buffer.from(part).toString();
    while (buffer.includes("\n\n")) {
      const end = buffer.indexOf("\n\n");
      const line = buffer
        .slice(0, end)
        .split("\n")
        .find((l) => l.startsWith("data: "));
      buffer = buffer.slice(end + 2);
      if (!line) continue;
      const e = JSON.parse(line.slice(6));
      if (e.type === "text" && e.payload) {
        ms = Math.round(performance.now() - start);
        source = e.source;
        body = e.payload;
      }
      if (e.type === "end") state = e.payload;
    }
  }
  writeFileSync(
    path + ".json",
    JSON.stringify(
      {
        digest,
        ...t,
        source,
        state,
        ms,
        body,
        position: m.fen,
        evidence: m.id,
        played: m.played,
        candidate: m.candidate,
        avoidsMate: m.avoidsMate,
      },
      null,
      2,
    ),
    { flag: "wx" },
  );
  console.log(i + 1, t.group, source, state, ms);
  if (source !== "hosted" || state !== "complete")
    throw Error(
      "Provider unavailable or usage validation failed. Stopping without retry.",
    );
  timings.push(ms);
}
await request("logout", {});
console.log(
  "Teaching p95 ms",
  timings.sort((a, b) => a - b)[Math.ceil(timings.length * 0.95) - 1],
);
