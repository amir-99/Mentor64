// Isolated Compose acceptance. Run with --load to seed ten learners.
import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { readFileSync } from "node:fs";
import { setTimeout as delay } from "node:timers/promises";
const tlsPort = process.env.REHEARSAL_HTTPS_PORT;
if (tlsPort && !/^[0-9]{1,5}$/.test(tlsPort))
  throw Error("Invalid local HTTPS port");
const origin = tlsPort
  ? "https://127.0.0.1:" + tlsPort
  : "http://127.0.0.1:" + (process.env.WEB_PORT ?? "8080");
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
  for await (const chunk of res.body.pipeThrough(new TextDecoderStream())) {
    buf += chunk;
    while (buf.includes("\n\n")) {
      const end = buf.indexOf("\n\n");
      const frame = buf.slice(0, end);
      buf = buf.slice(end + 2);
      if (frame.startsWith(":")) continue;
      const [first, data] = frame.split("\n");
      assert.ok(data?.startsWith("data: "));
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
// Reconcile suggestions and progress with completed owner-scoped reports.
const openings = await request(a, "openings");
assert.ok(openings.length > 0 && openings.length <= 5);
assert.deepEqual(await request(other, "openings"), []);
for (const item of openings) {
  const pos = await request(
    a,
    "instructor/sessions/" + item.game + "?ply=" + item.ply,
  );
  assert.equal(pos.ply, item.ply);
  assert.equal(pos.display, undefined);
  assert.equal(item.line.split(" ").length, item.ply - 1);
  assert.ok(item.count >= 2);
}
const skills = await request(a, "profile/skills");
assert.ok(skills.skills.length > 0);
for (const s of skills.skills) {
  assert.equal(s.samples, s.observations.length);
  assert.equal(s.misses, s.observations.filter((o) => !o.success).length);
  assert.deepEqual(s.sources, s.observations.map((o) => o.id));
}
console.log("Repeated openings and progress evidence passed");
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
    const start = performance.now();
    const b = await request(s.actor, "games/" + s.results[i % 50].game);
    assert.notEqual(b.result, "*");
    const a = performance.now();
    const profile = await request(s.actor, "profile/skills");
    assert.equal(profile.policy, "skills-v1");
    return [a - start, performance.now() - a];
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
  function report(route, times, limit) {
    const ordered = times.sort((a, b) => a - b);
    const p95 = ordered[Math.ceil(ordered.length * 0.95) - 1];
    console.log(route, ordered.length, "p95", p95.toFixed(2), "ms");
    assert.ok(p95 < limit, route);
  }
  async function measure(label) {
    const times = [],
      skills = [];
    await Promise.all(
      sessions.map(async (s) => {
        for (let i = 0; i < 100; i++) {
          const [g, k] = await read(s, i);
          times.push(g);
          skills.push(k);
        }
      }),
    );
    report(label + " games", times, 300);
    report(label + " skills", skills, 300);
  }
  await measure("reference");
  if (process.argv.includes("--mixed")) {
    const { chromium } =
      await import("../web/node_modules/playwright/index.mjs");
    const browser = await chromium.launch();
    try {
      const s = sessions[0];
      const context = await browser.newContext({
        ignoreHTTPSErrors: Boolean(tlsPort),
      });
      await context.addCookies([
        {
          url: origin,
          name: "chess_session",
          value: s.actor.cookie.split("=")[1],
          httpOnly: true,
        },
      ]);
      const page = await context.newPage();
      await page.goto(origin);
      const branch = await request(s.actor, "simulations", {
        commandId: randomUUID(),
        revision: 4,
        game: s.results[0].game,
        ply: 2,
      });
      const extra = await account();
      const batch = await request(extra, "imports", cmd(games.join("\n")));
      assert.equal(batch.filter((r) => r.status === "accepted").length, 50);
      let stopped = false;
      const replenish = async () => {
        let user = extra,
          last = batch.at(-1).game;
        while (!stopped) {
          await delay(500);
          const state = await request(user, "games/" + last + "/analysis");
          if (state.state === "complete" && !stopped) {
            user = await account();
            last = (await request(user, "imports", cmd(games.join("\n")))).at(
              -1,
            ).game;
          }
        }
      };
      const running = replenish();
      const searches = async () => {
        const times = [];
        for (let i = 0; i < 100; i++) {
          const before = performance.now();
          const line = await request(
            s.actor,
            "simulations/" + branch.board.id + "/analysis",
          );
          assert.ok(branch.board.legal.includes(line[0]));
          times.push(performance.now() - before);
        }
        report("interactive", times, 2000);
      };
      const play = async () => {
        const times = await page.evaluate(async (csrf) => {
          const times = [];
          while (times.length < 100) {
            const res = await fetch("/api/v1/matches", {
              method: "POST",
              headers: {
                "X-CSRF-Token": csrf,
                "Content-Type": "application/json",
              },
              body: JSON.stringify({
                commandId: crypto.randomUUID(),
                revision: 0,
                confirm: true,
                color: "w",
                mode: "guided",
                difficulty: "medium",
                seconds: 300,
              }),
            });
            if (!res.ok) throw Error("start " + res.status);
            const state = await res.json();
            await new Promise((resolve, reject) => {
              const socket = new WebSocket(
                (location.protocol === "https:" ? "wss://" : "ws://") +
                  location.host +
                  "/api/v1/matches/" +
                  state.board.id +
                  "/ws",
                ["mentor.v1", "csrf." + csrf],
              );
              let sent = 0,
                local = 0,
                terminal = false;
              const timeout = setTimeout(
                () => reject(Error("socket deadline")),
                60000,
              );
              socket.onclose = () => {
                clearTimeout(timeout);
                if (!terminal) reject(Error("socket closed"));
              };
              socket.onmessage = (event) => {
                const frame = JSON.parse(event.data),
                  b = frame.state.board;
                if (frame.rejected) return reject(Error("move rejected"));
                if (sent) {
                  times.push(performance.now() - sent);
                  sent = 0;
                }
                if (b.result !== "*") {
                  terminal = true;
                  resolve();
                  return;
                }
                if (b.turn !== "w") return;
                const command = {
                  revision: b.revision,
                  commandId: crypto.randomUUID(),
                  action: "resign",
                };
                if (local < 10 && times.length < 100) {
                  command.action = "move";
                  command.uci =
                    b.legal[(times.length * 7 + local) % b.legal.length];
                  local++;
                  sent = performance.now();
                }
                socket.send(JSON.stringify(command));
              };
            });
          }
          return times;
        }, s.actor.csrf);
        report("match", times, 250);
      };
      try {
        await Promise.all([play(), searches(), measure("mixed")]);
      } finally {
        stopped = true;
        await running;
      }
    } finally {
      await browser.close();
    }
  }
}
