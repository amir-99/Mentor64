import { Branch } from "./Simulation";
import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { z } from "zod";
import { Board } from "./Board";
import {
  api,
  board,
  command,
  header,
  message,
  read,
  type Session,
  type Action,
} from "./api";
import type { components } from "./schema";

const config = z.object({
  color: z.enum(["w", "b"]),
  difficulty: z.enum(["easy", "medium", "hard"]),
  seconds: z.union([
    z.literal(60),
    z.literal(180),
    z.literal(300),
    z.literal(600),
  ]),
  mode: z.enum(["guided", "exam"]),
  branch: z.string().optional(),
});
const match = config.extend({
  board,
  stamp: z.number(),
  whiteMs: z.number(),
  blackMs: z.number(),
  suspended: z.boolean(),
}) satisfies z.ZodType<components["schemas"]["Match"]>;
const frame = z.object({
  state: match,
  version: z.literal(1),
  sequence: z.number().int(),
  serverTime: z.number(),
  rejected: z.boolean(),
});
function traceRequest(event: string, response: Response) {
  const requestId = response.headers.get("X-Request-ID");
  console.info(event, {
    status: response.status,
    requestId:
      requestId && /^[A-Z2-7]{26}$/.test(requestId) ? requestId : undefined,
  });
}

function notifyExam() {
  if (typeof BroadcastChannel !== "undefined") {
    const channel = new BroadcastChannel("mentor-assessment");
    channel.postMessage("refresh");
    channel.close();
  }
}
export function Arena({ user }: { user: Session }) {
  const nav = useNavigate();
  const [params] = useSearchParams();
  const branch = params.get("branch") ?? undefined;
  const current = useQuery({
    queryKey: ["active-match", user.csrf],
    queryFn: async ({ signal }) => {
      const result = await api.GET("/api/v1/matches/{id}", {
        signal,
        params: { path: { id: "current" } },
      });
      traceRequest("arena.resume", result.response);
      return result.response.status === 404 ? null : read(result, match);
    },
  });
  const create = useMutation({
    mutationFn: async (data: FormData) => {
      const settings = config.parse({
        branch,
        color: data.get("color"),
        difficulty: data.get("difficulty"),
        seconds: Number(data.get("seconds")),
        mode: data.get("mode") ?? "guided",
      });
      const result = await api.POST("/api/v1/matches", {
        params: { header: header(user) },
        body: { ...command(), ...settings, confirm: true },
      });
      traceRequest("arena.create", result.response);
      return read(result, match);
    },
    onSuccess: (v) => {
      if (v.mode === "exam") {
        notifyExam();
        location.replace("/arena/" + v.board.id);
      } else nav("/arena/" + v.board.id);
    },
  });
  return (
    <main>
      <section className="panel review">
        <h1>Training arena</h1>
        {current.isPending ? (
          <p>Checking active match…</p>
        ) : current.error ? (
          <p role="alert">{message(current.error)}</p>
        ) : current.data ? (
          <Link to={"/arena/" + current.data.board.id}>Resume match</Link>
        ) : (
          <form
            onSubmit={(e) => {
              e.preventDefault();
              create.mutate(new FormData(e.currentTarget));
            }}
          >
            <h2>
              {branch
                ? "Continue your variation"
                : "Start from the initial position"}
            </h2>
            {!branch && (
              <label>
                Mode
                <select name="mode">
                  <option value="guided">Guided</option>
                  <option value="exam">Independent assessment</option>
                </select>
              </label>
            )}
            <label>
              Your color
              <select name="color">
                <option value="w">White</option>
                <option value="b">Black</option>
              </select>
            </label>
            <label>
              Opponent
              <select name="difficulty">
                <option value="easy">Easy</option>
                <option value="medium">Medium</option>
                <option value="hard">Hard</option>
              </select>
            </label>
            <label>
              Time per side
              <select name="seconds" defaultValue="300">
                {[60, 180, 300, 600].map((n) => (
                  <option key={n} value={n}>
                    {n / 60} min
                  </option>
                ))}
              </select>
            </label>
            <p>
              Guided games count as assisted. Independent assessment disables
              assistance on all tabs until the match ends. Clocks continue
              during disconnects. If the server cannot verify elapsed time after
              a restart, it suspends play and excludes the result from scoring.
            </p>
            <button className="primary" disabled={create.isPending}>
              Confirm and start match
            </button>
            {create.error && <p role="alert">{message(create.error)}</p>}
          </form>
        )}
      </section>
    </main>
  );
}
function clock(ms: number) {
  const n = Math.max(0, Math.ceil(ms / 1000));
  return Math.floor(n / 60) + ":" + String(n % 60).padStart(2, "0");
}
export function Match({ user, exam }: { user: Session; exam?: string }) {
  const requested = useParams().id;
  const id = exam ?? requested ?? "";
  return <Live key={id} id={id} user={user} />;
}
function Live({ id, user }: { id: string; user: Session }) {
  const ws = useRef<WebSocket | null>(null);
  const [snapshot, save] =
    useState<Pick<z.infer<typeof frame>, "state" | "rejected">>();
  const [pending, setPending] = useState(false);
  const [online, connect] = useState(false);
  const [now, tick] = useState(0);
  const [confirm, ask] = useState(false);
  const [fault, setFault] = useState<string>();
  const attempt = useRef("");
  const ack = useRef<number | undefined>(undefined);
  const disconnect = useRef<() => void>(() => {});
  useEffect(() => {
    let closed = false;
    let recovery: AbortController | undefined;
    let retry: number | undefined;
    let deadline: number | undefined;
    let last = 0;
    let finished = false;
    let received = 0;
    let failures = 0;
    const open = () => {
      const ref = crypto.randomUUID();
      attempt.current = ref;
      const started = performance.now();
      const elapsed = () => Math.round(performance.now() - started);
      let retired = false;
      const reconnect = () => {
        if (closed || retired || finished) return;
        retired = true;
        clearTimeout(deadline);
        clearTimeout(ack.current);
        connect(false);
        setPending(false);
        setFault(ref);
        const delay = Math.min(1500 * 2 ** failures, 10000);
        failures++;
        console.info("arena.retry", { attempt: ref, delayMs: delay });
        // The socket may disappear between a terminal commit and its
        // acknowledgement. A read can recover a final board, never enable play.
        const request = new AbortController();
        recovery = request;
        retry = window.setTimeout(() => {
          request.abort();
          open();
        }, delay);
        void api
          .GET("/api/v1/matches/{id}", {
            signal: request.signal,
            params: { path: { id } },
          })
          .then((result) => {
            if (closed || request.signal.aborted || !result.response.ok) return;
            const state = read(result, match);
            if (
              state.board.id !== id ||
              state.board.revision + 1 < last ||
              (!state.suspended && state.board.result === "*")
            )
              return;
            clearTimeout(retry);
            finished = true;
            setFault(undefined);
            save({ state, rejected: false });
            if (state.mode === "exam") notifyExam();
          })
          .catch(() => {
            // The scheduled socket retry handles offline and incomplete reads.
          });
      };
      const url = new URL(
        "/api/v1/matches/" + encodeURIComponent(id) + "/ws",
        location.origin,
      );
      url.protocol = location.protocol === "https:" ? "wss:" : "ws:";
      url.searchParams.set("attempt", ref);
      console.info("arena.connect", { attempt: ref, retry: failures });
      let socket: WebSocket;
      try {
        socket = new WebSocket(url, ["mentor.v1", "csrf." + user.csrf]);
      } catch {
        console.warn("arena.socket_unavailable", { attempt: ref });
        reconnect();
        return;
      }
      ws.current = socket;
      // A stalled connection may never finish the closing handshake.
      const retire = () => {
        reconnect();
        socket.close();
      };
      disconnect.current = retire;
      deadline = window.setTimeout(() => {
        console.warn("arena.snapshot_timeout", { attempt: ref });
        retire();
      }, 10000);
      socket.onopen = () =>
        console.info("arena.open", { attempt: ref, elapsedMs: elapsed() });
      socket.onerror = () => {
        if (!closed)
          console.warn("arena.error", { attempt: ref, elapsedMs: elapsed() });
      };
      socket.onmessage = (event) => {
        if (closed || retired) return;
        try {
          const v = frame.parse(JSON.parse(event.data));
          if (
            v.state.board.id !== id ||
            v.sequence !== v.state.board.revision + 1
          ) {
            console.warn("arena.invalid_sequence", { attempt: ref });
            retire();
            return;
          }
          if (v.sequence < last) {
            console.warn("arena.stale_frame", {
              attempt: ref,
              sequence: v.sequence,
              last,
            });
            return;
          }
          clearTimeout(deadline);
          clearTimeout(ack.current);
          failures = 0;
          setFault(undefined);
          last = v.sequence;
          finished = v.state.suspended || v.state.board.result !== "*";
          console.info("arena.snapshot", {
            attempt: ref,
            revision: v.state.board.revision,
            rejected: v.rejected,
            finished,
            elapsedMs: elapsed(),
          });
          if (finished && v.state.mode === "exam") notifyExam();
          connect(true);
          setPending(false);
          ask(false);
          received = v.serverTime - performance.now();
          tick(v.serverTime);
          save(v);
        } catch {
          console.warn("arena.invalid_frame", { attempt: ref });
          retire();
        }
      };
      socket.onclose = (event) => {
        if (closed || retired) return;
        console.info("arena.closed", {
          attempt: ref,
          code: event.code,
          finished,
          elapsedMs: elapsed(),
        });
        reconnect();
      };
    };
    open();
    const interval = window.setInterval(() => {
      if (!finished && received) tick(received + performance.now());
    }, 250);
    return () => {
      closed = true;
      recovery?.abort();
      ws.current?.close();
      clearTimeout(retry);
      clearTimeout(deadline);
      clearTimeout(ack.current);
      clearInterval(interval);
    };
  }, [id, user.csrf]);
  const notice = fault && (
    <div role="status">
      <p>
        Connection lost. Retrying automatically. The match clock keeps running.
      </p>
      <p>
        Connection ID <code style={{ overflowWrap: "anywhere" }}>{fault}</code>
      </p>
      <button onClick={() => location.reload()}>Reconnect now</button>
    </div>
  );
  if (!snapshot)
    return (
      <main>
        {notice || <p role="status">Connecting to the arena…</p>}
        <Link to="/arena">Check active match</Link>
      </main>
    );
  const v = snapshot.state;
  const b = v.board;
  const done = v.suspended || b.result !== "*";
  const mine = b.turn === v.color;
  const elapsed = done ? 0 : Math.max(0, now - v.stamp);
  const play = (action: Action) => {
    if (ws.current?.readyState !== WebSocket.OPEN || pending || !mine || done)
      return;
    const socket = ws.current;
    const ref = attempt.current;
    console.info("arena.command", { attempt: ref, revision: b.revision });
    try {
      socket.send(JSON.stringify({ ...command(b.revision), ...action }));
    } catch {
      console.warn("arena.send_failed", { attempt: ref });
      disconnect.current();
      return;
    }
    setPending(true);
    ack.current = window.setTimeout(() => {
      console.warn("arena.command_timeout", {
        attempt: ref,
        revision: b.revision,
      });
      disconnect.current();
    }, 10000);
  };
  return (
    <main className="practice">
      <section>
        <div className="row">
          <strong>
            White · {clock(v.whiteMs - (b.turn === "w" ? elapsed : 0))}
          </strong>
          <strong>
            Black · {clock(v.blackMs - (b.turn === "b" ? elapsed : 0))}
          </strong>
        </div>
        <Board
          game={b}
          flipped={v.color === "b"}
          busy={pending || !online || !mine || done}
          move={(uci) => play({ action: "move", uci })}
        />
      </section>
      <section className="panel review">
        <small>
          {v.mode === "exam" ? "Independent assessment" : "Guided · Assisted"} ·{" "}
          {v.difficulty}
        </small>
        <h1 aria-live="polite">
          {v.suspended
            ? "Clock suspended"
            : done
              ? b.reason
              : !online
                ? "Reconnecting…"
                : pending
                  ? "Saving move…"
                  : mine
                    ? "Your turn"
                    : "Opponent thinking…"}
        </h1>
        {notice}
        {snapshot.rejected && (
          <p role="alert">Move declined. Check the current position.</p>
        )}
        <p>Moves played · {b.history.length}</p>
        <p>{b.history.map((p) => p.san).join(" ")}</p>
        {done ? (
          <>
            <p>Result · {b.result}</p>
            {!v.suspended && (
              <Findings user={user} id={id} revision={b.revision} />
            )}
            <a href="/arena">Return to arena</a>
          </>
        ) : (
          mine &&
          online &&
          !pending && (
            <>
              {b.canClaim && (
                <button onClick={() => play({ action: "claim" })}>
                  Claim draw
                </button>
              )}
              {confirm ? (
                <>
                  <button onClick={() => play({ action: "resign" })}>
                    Confirm resignation
                  </button>
                  <button onClick={() => ask(false)}>Keep playing</button>
                </>
              ) : (
                <button onClick={() => ask(true)}>Resign match</button>
              )}
            </>
          )
        )}
      </section>
    </main>
  );
}

const report = z.object({
  policy: z.string(),
  result: z.string(),
  proposed: z.string(),
  findings: z.array(
    z.object({
      ply: z.number(),
      played: z.string(),
      candidate: z.string(),
      evidence: z.string(),
      grade: z.object({
        concept: z.string(),
        success: z.boolean(),
        mode: z.enum(["independent", "practice", "assisted"]),
      }),
    }),
  ),
}) satisfies z.ZodType<components["schemas"]["MatchReport"]>;
function Findings({
  user,
  id,
  revision,
}: {
  user: Session;
  id: string;
  revision: number;
}) {
  const [params, setParams] = useSearchParams();
  const query = useQuery({
    queryKey: ["match-report", user.csrf, id],
    queryFn: async ({ signal }) => {
      const result = await api.GET("/api/v1/matches/{id}/report", {
        params: { path: { id } },
        signal,
      });
      traceRequest("arena.report", result.response);
      return result.response.status === 404 ? null : read(result, report);
    },
    refetchInterval: (q) =>
      q.state.data === null && q.state.dataUpdateCount < 60 ? 2000 : false,
  });
  if (query.error) return <p role="alert">{message(query.error)}</p>;
  if (!query.data)
    return (
      <p>
        Preparing post-game review…{" "}
        <button onClick={() => query.refetch()}>Check again</button>
      </p>
    );
  const findings = query.data.findings;
  const selected =
    findings.find((f) => f.ply === Number(params.get("ply"))) ??
    findings.find((f) => f.grade.concept && !f.grade.success) ??
    findings.find((f) => f.played !== f.candidate) ??
    findings[0];
  return (
    <>
      <h2>Post-game review</h2>
      {selected && (
        <>
          <label>
            Revisit a decision
            <select
              value={selected.ply}
              onChange={(e) => setParams({ ply: e.target.value })}
            >
              {findings.map((f) => (
                <option key={f.evidence} value={f.ply}>
                  Move {Math.ceil(f.ply / 2)} · {f.played}
                </option>
              ))}
            </select>
          </label>
          {selected.grade.concept && (
            <p>
              {selected.grade.concept.replaceAll("-", " ")} ·{" "}
              {selected.grade.mode}
            </p>
          )}
          <Branch
            user={user}
            source={{ match: id, revision, ply: selected.ply - 1 }}
            label="Play from here"
          />
          <details>
            <summary>Engine comparison</summary>
            <p>
              You played {selected.played}. Engine candidate ·{" "}
              {selected.candidate}
            </p>
          </details>
        </>
      )}
      {!query.data.findings.length && <p>No learner moves to analyze.</p>}
      {query.data.proposed && (
        <a href="/academy">Review {query.data.proposed} in the academy</a>
      )}
    </>
  );
}
