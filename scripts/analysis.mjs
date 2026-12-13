// Isolated Compose acceptance. Run with --load to seed ten learners.
import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { readFileSync } from "node:fs";
import { setTimeout as delay } from "node:timers/promises";
const origin = "http://127.0.0.1:" + (process.env.WEB_PORT ?? "8080");
const base = origin + "/api/v1/";
const manifest = readFileSync(
  new URL("../integration/testdata/games.pgn", import.meta.url),
  "utf8",
);
const expected = readFileSync(
  new URL("../integration/testdata/manifest.csv", import.meta.url),
  "utf8",
)
  .trim()
  .split("\n")
  .slice(1)
  .map((l) => l.split(","));
const cmd = (pgn) => ({
  commandId: randomUUID(),
  revision: 0,
  learner: "Learner",
  rights: true,
  pgn,
});
async function request(a, path, body, status = 200) {
  const res = await fetch(base + path, {
    method: body ? "POST" : "GET",
    headers: {
      cookie: a.cookie ?? "",
      "Content-Type": "application/json",
      "X-CSRF-Token": a.csrf ?? "",
    },
    body: body && JSON.stringify(body),
    signal: AbortSignal.timeout(12000),
  });
  assert.equal(res.status, status, path);
  if (res.headers.has("set-cookie"))
    a.cookie = res.headers.get("set-cookie").split(";")[0];
  return res.json();
}
async function account() {
  const a = {};
  await request(a, "register", {
    username: "r" + randomUUID().replaceAll("-", "").slice(0, 18),
    password: randomUUID(),
  });
  a.csrf = (await request(a, "session")).csrf;
  return a;
}
async function stream(a, id, cursor = 0, status = 200) {
  const res = await fetch(base + "jobs/" + id + "/events", {
    headers: {
      cookie: a.cookie,
      Origin: origin,
      "Last-Event-ID": String(cursor),
    },
    signal: AbortSignal.timeout(30000),
  });
  assert.equal(res.status, status);
  if (status !== 200) {
    await res.text();
    return;
  }
  assert.equal(res.headers.get("content-type"), "text/event-stream");
  let buf = "";
  for await (const chunk of res.body) {
    buf += Buffer.from(chunk).toString();
    if (buf.includes("\n\n")) {
      const [first, data] = buf.split("\n");
      const event = JSON.parse(data.slice(6));
      assert.equal(first, "id: " + event.sequence);
      assert.ok(event.sequence > cursor);
      assert.equal(event.type, "progress");
      assert.equal(event.resource_id, id);
      assert.equal(event.payload.id, id);
      assert.equal(event.sequence, event.payload.sequence);
      return event.payload;
    }
  }
  throw Error("missing snapshot");
}
async function waitForReport(a, id) {
  for (let i = 0; i < 600; i++) {
    const result = await request(a, "games/" + id + "/analysis");
    if (result.state === "complete") return result;
    assert.ok(["queued", "running"].includes(result.state), result.state);
    await delay(500);
  }
  throw Error("analysis deadline");
}
const a = await account(),
  other = await account();
await request(a, "imports", { ...cmd(manifest), rights: false }, 403);
const start = performance.now();
const rows = await request(a, "imports", cmd(manifest));
assert.deepEqual(
  rows.map((r) => r.status),
  expected.map((r) => r[3]),
);
const id = rows[29].game;
const first = await stream(a, id);
assert.ok(first.state !== "complete");
await stream(other, id, 0, 404);
await request(other, "games/" + id + "/analysis", null, 404);
const repeat = await request(a, "imports", cmd(manifest));
assert.equal(repeat.filter((r) => r.status === "duplicate").length, 33);
assert.equal((await request(a, "library")).length, 30);
const resumed = await stream(a, id, first.sequence);
console.log(
  "30 imports, 3 duplicates, 3 rejections, 33 repeats. SSE",
  first.sequence,
  "→",
  resumed.sequence,
);
for (const [i, row] of rows.slice(0, 30).entries()) {
  const result = await waitForReport(a, row.game);
  const board = await request(a, "games/" + row.game);
  assert.equal(board.result, expected[i][2]);
  assert.equal(result.color, expected[i][1]);
  assert.equal(result.moments.length, board.revision);
  result.moments.forEach((m, j) => {
    assert.equal(m.ply, j + 1);
    assert.equal(m.move.uci, board.history[j].uci);
    assert.equal(m.played.pv[0], m.move.uci);
    assert.ok(m.features.every((f) => f.id.startsWith(m.id + "/")));
  });
  if (expected[i][4]) {
    const m = result.moments[Number(expected[i][4]) - 1];
    assert.ok(m.critical && m.verified && m.avoidsMate);
    assert.equal(Math.sign(m.played.mate), i === 0 ? -1 : 1);
    assert.equal(m.loss, undefined);
    assert.notEqual(m.candidate.pv[0], m.move.uci);
    console.log(
      "critical",
      m.ply,
      m.played.pv,
      m.played.mate,
      m.candidate.pv,
      "verified",
      m.verified,
    );
  }
}
assert.equal((await stream(a, id)).state, "complete");
console.log(
  "30 reports replayed in",
  Math.round(performance.now() - start),
  "ms",
);
// Inspect the saved review and replay every suffix of the teaching stream.
const sample = rows[0].game;
const session = "instructor/sessions/" + sample;
const before = await request(a, "games/" + sample);
let lesson = await request(a, session);
assert.equal(lesson.ply, 3);
assert.equal(lesson.display, undefined);
await request(other, session, null, 404);
for (const objective of ["predict", "reveal", "compare", "verify"]) {
  const command = {
    commandId: randomUUID(),
    revision: lesson.revision,
    ply: lesson.ply,
    evidence: lesson.evidence[lesson.ply - 1],
    objective,
    prediction: objective === "predict" ? "g2g3" : undefined,
  };
  const receipt = await request(a, session + "/messages", command);
  assert.deepEqual(await request(a, session + "/messages", command), receipt);
  const readEvents = async (last) => {
    const res = await fetch(base + session + "/events", {
      headers: {
        cookie: a.cookie,
        Origin: origin,
        "Last-Event-ID": String(last),
      },
      signal: AbortSignal.timeout(15000),
    });
    assert.equal(res.status, 200);
    return (await res.text())
      .split("\n")
      .filter((l) => l.startsWith("data: "))
      .map((l) => JSON.parse(l.slice(6)));
  };
  const firstID = 4 * (receipt.revision - 1);
  const events = await readEvents(firstID);
  assert.deepEqual(
    events.map((e) => e.type),
    ["status", "text", "display", "end"],
  );
  for (let i = 0; i < 4; i++) {
    assert.equal(events[i].board_revision, 2);
    assert.equal(events[i].sequence, firstID + i + 1);
    assert.deepEqual(await readEvents(firstID + i + 1), events.slice(i + 1));
  }
  lesson = await request(a, session);
  assert.equal(lesson.revision, receipt.revision);
  assert.equal(lesson.prediction, "g2g3");
  assert.equal(lesson.source, "saved");
  if (objective === "compare") assert.equal(lesson.display.moves[0], "e2e4");
}
assert.equal(lesson.assistance, 2);
assert.match(lesson.text, /does not prove a unique/);
assert.deepEqual(before, await request(a, "games/" + sample));
console.log(
  "Prediction, reveal, comparison, uncertainty, 16 reconnects and unchanged game passed",
);
if (process.argv.includes("--load")) {
  const games = manifest.split(/(?=^\[Event )/m).slice(0, 30);
  for (const w of ["a3", "b3", "h3", "h4"])
    for (const b of ["e5", "d5", "c5", "e6", "Nf6"])
      games.push(
        `[Event "Load"]\n[White "Learner"]\n[Black "Opponent"]\n[Result "1/2-1/2"]\n\n1. ${w} ${b} 1/2-1/2\n`,
      );
  const sessions = [];
  for (let i = 0; i < 10; i++) {
    const actor = await account();
    const results = await request(actor, "imports", cmd(games.join("\n")));
    assert.equal(results.filter((r) => r.status === "accepted").length, 50);
    sessions.push({ actor, results });
  }
  for (const s of sessions) await waitForReport(s.actor, s.results.at(-1).game);
  console.log("500 games seeded. Warming for 60 seconds.");
  async function read(s, i) {
    const path = "games/" + s.results[i % 50].game;
    const now = performance.now();
    const board = await request(s.actor, path);
    assert.ok(board.result !== "*");
    return performance.now() - now;
  }
  const until = performance.now() + 60000;
  await Promise.all(
    sessions.map(async (s) => {
      let i = 0;
      while (performance.now() < until) {
        await read(s, i++);
        await delay(100);
      }
    }),
  );
  const times = [];
  await Promise.all(
    sessions.map(async (s) => {
      for (let i = 0; i < 100; i++) times.push(await read(s, i));
    }),
  );
  const p95 = times.sort((a, b) => a - b)[949];
  console.log("game detail 1000 reads, p95", p95.toFixed(2), "ms");
  assert.ok(p95 < 300);
}
