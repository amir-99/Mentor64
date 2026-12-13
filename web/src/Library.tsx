import { Branch } from "./Simulation";
import { useEffect, useState } from "react";
import { Link, useParams, useSearchParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { z } from "zod";
import { api, command, header, message, read, type Session } from "./api";
import { Board } from "./Board";
import type { components } from "./schema";

const progress = z.object({
  id: z.string(),
  color: z.enum(["w", "b"]),
  state: z.enum(["queued", "running", "complete", "failed", "cancelled"]),
  revision: z.number().int().positive(),
  done: z.number().int().nonnegative(),
  sequence: z.number().int().positive(),
});
export const list = z.array(
  progress.extend({
    white: z.string(),
    black: z.string(),
    result: z.string(),
    focus: z.number().int().optional(),
    cursor: z.number().int().optional(),
    marked: z.array(z.number().int()).optional(),
    topics: z.array(z.string()).optional(),
  }),
);
const receipt = z.array(
  z.object({
    ordinal: z.number(),
    game: z.string().optional(),
    status: z.string(),
  }),
);
const line = z
  .object({
    cp: z.number().optional(),
    mate: z.number().optional(),
    bound: z.enum(["exact", "lower", "upper"]),
    stable: z.boolean(),
    pv: z.array(z.string()).min(1),
    depth: z.number(),
    nodes: z.number(),
  })
  .refine((l) => (l.cp === undefined) !== (l.mate === undefined));
const event = z.object({
  version: z.literal(1),
  resource_id: z.string(),
  sequence: z.number(),
  type: z.literal("progress"),
  payload: progress,
});
const report = progress.extend({
  moments: z.array(
    z.object({
      id: z.string(),
      ply: z.number(),
      fen: z.string(),
      critical: z.boolean(),
      verified: z.boolean(),
      avoidsMate: z.boolean(),
      loss: z.number().optional(),
      profile: z.string(),
      move: z.object({ uci: z.string(), san: z.string() }),
      candidate: line,
      played: line,
      features: z.array(
        z.object({
          id: z.string(),
          kind: z.string(),
          confidence: z.string(),
          squares: z.array(z.string()),
          pieces: z.array(z.string()),
        }),
      ),
    }),
  ),
}) satisfies z.ZodType<components["schemas"]["Report"]>;
type Line = z.infer<typeof line>;
type Report = z.infer<typeof report>;
const active = (state: string) => state === "queued" || state === "running";

const fixes: Record<string, string> = {
  unknown_player:
    "Enter the name next to White or Black in this game. It must match one player.",
  variant: "Choose standard chess from the starting position.",
  unfinished: "Finish the game first. Only completed games can be reviewed.",
  malformed:
    "Check the move list and matching result in the header and at the end of the game.",
};
function RetryAnalysis({
  user,
  id,
  sequence,
  refresh,
}: {
  user: Session;
  id: string;
  sequence: number;
  refresh: () => void;
}) {
  const retry = useMutation({
    mutationFn: async () =>
      read(
        await api.POST("/api/v1/games/{id}/retry", {
          params: { path: { id }, header: header(user) },
          body: command(sequence),
        }),
        z.object({}),
      ),
    onSettled: refresh,
  });
  return (
    <div>
      <p>Analysis stopped. Your game and finished steps are saved.</p>
      <button disabled={retry.isPending} onClick={() => retry.mutate()}>
        Retry analysis
      </button>
      {retry.error && <p role="alert">{message(retry.error)}</p>}
    </div>
  );
}
const matches = z.array(
  z.object({
    id: z.string(),
    color: z.enum(["w", "b"]),
    mode: z.enum(["guided", "exam"]),
    seconds: z.number(),
    difficulty: z.string(),
    result: z.string(),
    started: z.iso.datetime({ offset: true }),
  }),
);
function FinishedMatches({ user }: { user: Session }) {
  const recent = useQuery({
    queryKey: ["finished", user.csrf],
    queryFn: async ({ signal }) =>
      read(await api.GET("/api/v1/matches", { signal }), matches),
  });
  if (recent.error)
    return (
      <button onClick={() => recent.refetch()}>Retry match history</button>
    );
  if (!recent.data?.length) return null;
  return (
    <section>
      <h2>Computer matches</h2>
      {recent.data.map((m) => (
        <Link className="entry" to={"/arena/" + m.id} key={m.id}>
          <strong>
            {m.color === "w" ? "White" : "Black"} vs {m.difficulty} · {m.result}
          </strong>
          <span>
            {m.mode === "exam" ? "Independent" : "Guided"} · {m.seconds / 60}{" "}
            min ·{" "}
            {new Date(m.started).toLocaleString(undefined, {
              timeZone: user.timezone,
            })}
          </span>
        </Link>
      ))}
    </section>
  );
}
export function Library({ user }: { user: Session }) {
  const [side, setSide] = useState("");
  const [result, setResult] = useState("");
  const [topic, setTopic] = useState("");
  const key = ["library", user.csrf];
  const games = useQuery({
    queryKey: key,
    queryFn: async ({ signal }) =>
      read(await api.GET("/api/v1/library", { signal }), list),
    refetchInterval: (query) =>
      query.state.data?.some((row) => active(row.state)) ? 3000 : false,
  });
  const visible = games.data?.filter(
    (g) =>
      (!side || g.color === side) &&
      (!result || g.result === result) &&
      (!topic || g.topics?.includes(topic)),
  );
  return (
    <main>
      <div className="row">
        <h1>Game library</h1>
        <Link to="/practice">Practice options</Link>
      </div>
      <div className="imports">
        <section className="panel library">
          <h2>Completed games</h2>
          {!!games.data?.length && (
            <div className="filters">
              <label>
                My side
                <select value={side} onChange={(e) => setSide(e.target.value)}>
                  <option value="">Both</option>
                  <option value="w">White</option>
                  <option value="b">Black</option>
                </select>
              </label>
              <label>
                Result
                <select
                  value={result}
                  onChange={(e) => setResult(e.target.value)}
                >
                  <option value="">All</option>
                  <option value="1-0">White won</option>
                  <option value="0-1">Black won</option>
                  <option value="1/2-1/2">Draw</option>
                </select>
              </label>
              <label>
                Note topic
                <select
                  value={topic}
                  onChange={(e) => setTopic(e.target.value)}
                >
                  <option value="">All</option>
                  {Array.from(
                    new Set(games.data.flatMap((g) => g.topics ?? [])),
                  ).map((t) => (
                    <option key={t}>{t}</option>
                  ))}
                </select>
              </label>
            </div>
          )}
          {games.isPending ? (
            <p>Loading games…</p>
          ) : games.isError ? (
            <button onClick={() => games.refetch()}>Retry loading games</button>
          ) : games.data.length === 0 ? (
            <p>Import a game to see its move-by-move analysis here.</p>
          ) : !visible?.length ? (
            <p>No matches in your last 50 games. Change the filters.</p>
          ) : (
            visible.map((g) => (
              <div key={g.id} className="entry">
                <strong>
                  {g.white} vs {g.black}
                </strong>
                <span>
                  {g.result} · {g.state} · {g.done}/{g.revision} plies
                </span>
                {g.state === "complete" && (
                  <>
                    <Link className="guided" to={"/guided/" + g.id}>
                      {g.cursor
                        ? "Resume guided review"
                        : g.focus
                          ? "Try one move"
                          : "Guided review"}
                    </Link>
                    {g.marked?.map((ply) => (
                      <Link
                        key={ply}
                        to={"/guided/" + g.id + "?ply=" + ply + "&notes=1"}
                      >
                        My notes · {ply % 2 ? "White" : "Black"} move{" "}
                        {Math.ceil(ply / 2)}
                      </Link>
                    ))}
                  </>
                )}
                {g.state === "failed" && (
                  <RetryAnalysis
                    user={user}
                    id={g.id}
                    sequence={g.sequence}
                    refresh={() => void games.refetch()}
                  />
                )}
                {active(g.state) && (
                  <p>Analyzing your game. You can return here later.</p>
                )}
                <Link to={"/review/" + g.id}>
                  {g.state === "complete" ? "Full analysis" : "Check progress"}
                </Link>
              </div>
            ))
          )}
          <FinishedMatches user={user} />
        </section>
        <div>
          <ImportGames user={user} games={games.data ?? []} />
        </div>
      </div>
    </main>
  );
}

class SourceError extends Error {}

function ImportGames({
  user,
  games,
}: {
  user: Session;
  games: z.infer<typeof list>;
}) {
  const client = useQueryClient();
  const [source, setSource] = useState("pgn");
  const [pgn, setPGN] = useState("");
  const [fileError, setError] = useState("");
  const upload = useMutation({
    mutationFn: async (form: FormData) => {
      const params = { header: header(user) };
      const base = {
        ...command(),
        learner: String(form.get("learner")).trim(),
        rights: form.has("rights"),
      };
      if (source === "pgn")
        return read(
          await api.POST("/api/v1/imports", { params, body: { ...base, pgn } }),
          receipt,
        );
      const result = await api.POST("/api/v1/imports/online", {
        params,
        body:
          source === "lichess"
            ? { ...base, source, limit: Number(form.get("limit")) }
            : source === "classic"
              ? { ...base, source, game: String(form.get("game")).trim() }
              : {
                  ...base,
                  source: "chesscom",
                  month: String(form.get("month")),
                  page: Number(form.get("page")),
                },
      });
      switch (result.error?.code) {
        case "source_not_found":
          throw new SourceError(
            "No public games found. Check the username or game address.",
          );
        case "source_throttled":
          throw new SourceError(
            "The provider is limiting requests. Wait a few minutes before trying again.",
          );
        case "source_unavailable":
          throw new SourceError(
            "The provider couldn’t return these games. Try again later.",
          );
      }
      return read(result, receipt);
    },
    onSuccess: () =>
      client.invalidateQueries({ queryKey: ["library", user.csrf] }),
  });
  return (
    <form
      className="panel"
      onSubmit={(e) => {
        e.preventDefault();
        upload.mutate(new FormData(e.currentTarget));
      }}
    >
      <h2>Import games</h2>
      {user.onlineImports && (
        <label>
          Game source
          <select
            value={source}
            disabled={upload.isPending}
            onChange={(e) => {
              setSource(e.target.value);
              upload.reset();
            }}
          >
            <option value="pgn">PGN file or text</option>
            <option value="lichess">Lichess</option>
            <option value="classic">Classic Chess</option>
            <option value="chesscom">Chess.com</option>
          </select>
        </label>
      )}
      {source === "pgn" ? (
        <p>Paste or open up to 50 finished standard games (1 MiB total).</p>
      ) : source === "classic" ? (
        <label>
          Public game on Classic Chess
          <input
            required
            name="game"
            placeholder="username/game-slug"
            pattern="[a-zA-Z0-9_\-]{1,64}/[a-zA-Z0-9_\-]{1,128}"
          />
          <small>Enter the username and game slug from a public import.</small>
        </label>
      ) : (
        <p>
          Mentor64 sends the username to{" "}
          {source === "lichess" ? "Lichess" : "Chess.com"} to fetch completed
          standard games. Already saved games are skipped.
        </p>
      )}
      <label key={source}>
        {source === "lichess"
          ? "Lichess username"
          : source === "chesscom"
            ? "Chess.com username"
            : "Your name in the PGN"}
        <input
          name="learner"
          required
          maxLength={source === "pgn" || source === "classic" ? 128 : 32}
          defaultValue={source === "pgn" ? user.username : ""}
          autoCapitalize="none"
          spellCheck={false}
        />
      </label>
      {source === "lichess" && (
        <label>
          Recent games
          <input
            name="limit"
            type="number"
            min={1}
            max={50}
            required
            defaultValue={10}
          />
          <small>Choose between 1 and 50 games.</small>
        </label>
      )}
      {source === "chesscom" && (
        <>
          <label>
            Archive month
            <input
              type="month"
              name="month"
              required
              defaultValue={new Date().toISOString().slice(0, 7)}
              placeholder="YYYY-MM"
            />
          </label>
          <label>
            Page
            <input
              name="page"
              type="number"
              required
              min={1}
              max={1000}
              defaultValue={1}
            />
            <small>
              50 games per page, oldest first. Sync the last page again to check
              for new games.
            </small>
          </label>
        </>
      )}
      {source === "pgn" && (
        <>
          <label>
            Open PGN file
            <input
              type="file"
              accept=".pgn,.txt"
              onChange={async (e) => {
                const file = e.target.files?.[0];
                if (!file) return;
                setError("");
                setPGN("");
                if (file.size > 1048576) {
                  setError("Select a file up to 1 MiB.");
                  return;
                }
                try {
                  setPGN(await file.text());
                } catch {
                  setError("Unable to read the file.");
                }
              }}
            />
          </label>
          {fileError && <p role="alert">{fileError}</p>}
          <label>
            PGN text
            <textarea
              rows={6}
              required
              value={pgn}
              onChange={(e) => {
                setPGN(e.target.value);
                setError("");
              }}
              placeholder="Paste up to 50 games here"
            />
          </label>
        </>
      )}
      <label>
        <input key={source} type="checkbox" name="rights" required /> I have
        permission to process these completed games.
      </label>
      <button className="primary" disabled={upload.isPending}>
        {upload.isPending
          ? "Importing…"
          : source === "pgn"
            ? "Import PGN"
            : source === "chesscom"
              ? "Sync Chess.com"
              : source === "classic"
                ? "Import from Classic Chess"
                : "Import from Lichess"}
      </button>
      {upload.error && (
        <p role="alert">
          {upload.error instanceof SourceError
            ? upload.error.message
            : message(upload.error)}
        </p>
      )}
      {upload.data && (
        <div role="status">
          {upload.data.length === 0 && (
            <p>No completed games found for this selection.</p>
          )}
          {upload.data.map((r) => (
            <p key={r.ordinal}>
              Game {r.ordinal} ·{" "}
              {r.game ? (
                <>
                  {r.status === "duplicate" ? "Already saved. " : "Saved. "}
                  {games.some(
                    (g) => g.id === r.game && g.state === "complete",
                  ) ? (
                    <Link to={"/guided/" + r.game}>Open guided review</Link>
                  ) : (
                    <Link to={"/review/" + r.game + "?intro=1"}>Open game</Link>
                  )}
                </>
              ) : (
                (fixes[r.status] ?? "Check this game and try again.")
              )}
            </p>
          ))}
        </div>
      )}
    </form>
  );
}

function score(l: Line) {
  const sign = l.bound === "exact" ? "" : l.bound === "lower" ? "≥ " : "≤ ";
  return (
    sign +
    (l.mate === undefined
      ? l.cp + " cp"
      : (l.mate > 0 ? "White" : "Black") + " mates in " + Math.abs(l.mate)) +
    (l.stable ? "" : " · uncertain")
  );
}
function Variation({ name, value }: { name: string; value: Line }) {
  return (
    <section>
      <h3>{name}</h3>
      <p>{score(value)}</p>
      <details>
        <summary>Engine line</summary>
        <p className="pv">{value.pv.join(" ")}</p>
        <small>
          Depth {value.depth} · {value.nodes.toLocaleString()} nodes
        </small>
      </details>
    </section>
  );
}
function Timeline({ data, user }: { data: Report; user: Session }) {
  const [params, setParams] = useSearchParams();
  const moments = data.moments;
  const selected =
    moments[Number(params.get("ply")) - 1] ??
    moments.find((m) => m.critical) ??
    moments[0];
  const [flip, setFlip] = useState(data.color === "b");
  const select = (ply: number) => setParams({ ply: String(ply) });
  if (!selected) return null;
  const index = selected.ply - 1;
  const points = moments.flatMap((m, i) =>
    m.played.cp === undefined
      ? []
      : [
          {
            x: 5 + (390 * i) / Math.max(1, moments.length - 1),
            y: 50 - Math.max(-45, Math.min(45, m.played.cp / 10)),
            ply: m.ply,
          },
        ],
  );
  return (
    <div className="practice">
      <section>
        <div className="row">
          <h2 aria-live="polite">
            Before {Math.floor(index / 2) + 1}
            {index % 2 === 0 ? "." : "..."} {selected.move.san}
          </h2>
          <button onClick={() => setFlip(!flip)}>Flip board</button>
        </div>
        <Board
          game={{
            revision: index,
            fen: selected.fen,
            legal: [],
            history: moments.slice(0, index).map((m) => m.move),
          }}
          flipped={flip}
          busy
          move={() => {}}
          readOnly
        />
        <div className="row">
          <button disabled={index === 0} onClick={() => select(index)}>
            Previous
          </button>
          <span>
            Ply {selected.ply} of {data.revision}
          </span>
          <button
            disabled={index + 1 === moments.length}
            onClick={() => select(index + 2)}
          >
            Next
          </button>
        </div>
      </section>
      <section className="panel review">
        <h2>{selected.critical ? "Critical position" : "Move review"}</h2>
        <Branch
          user={user}
          source={{ game: data.id, revision: data.revision, ply: index }}
        />
        <p>
          Scores favor White when positive. Values are in centipawns (cp) or
          moves to mate.
        </p>
        <Variation name="Played line" value={selected.played} />
        <Variation
          name={selected.verified ? "Verified alternative" : "Engine candidate"}
          value={selected.candidate}
        />
        {selected.avoidsMate && (
          <p>This alternative prevents checkmate on the next move.</p>
        )}
        {selected.loss !== undefined && (
          <p>Estimated loss · {selected.loss} cp</p>
        )}
        {selected.features.map((f) => (
          <p key={f.id}>
            {f.kind} ({f.confidence}) ·{" "}
            {f.squares.map((sq, i) => f.pieces[i] + " " + sq).join(", ")}
          </p>
        ))}
        <details>
          <summary>Evidence</summary>
          <small>
            Stockfish 19 · {selected.profile} · {selected.id}
          </small>
        </details>
        {data.state === "complete" && (
          <p>
            <Link to={"/guided/" + data.id + "?ply=" + selected.ply}>
              Try this position
            </Link>
          </p>
        )}
        <h3>Played evaluations</h3>
        <svg
          role="img"
          aria-label="Centipawns by ply, capped at ±450. Mate scores appear in the table."
          viewBox="0 0 400 100"
        >
          <path d="M0 50H400" stroke="#958e80" />
          {points.map((p) => (
            <line
              key={p.ply}
              x1={p.x}
              x2={p.x}
              y1={50}
              y2={p.y}
              stroke={selected.ply === p.ply ? "#aa4700" : "#225747"}
              strokeWidth={Math.min(18, 360 / moments.length)}
            />
          ))}
        </svg>
        <div className="timeline">
          <table>
            <caption>Move timeline</caption>
            <thead>
              <tr>
                <th>Ply</th>
                <th>Move</th>
                <th>Score</th>
              </tr>
            </thead>
            <tbody>
              {moments.map((m) => (
                <tr key={m.id}>
                  <td>{m.ply}</td>
                  <td>
                    <button
                      className="plain"
                      aria-current={m === selected ? "step" : undefined}
                      onClick={() => select(m.ply)}
                    >
                      {m.move.san}
                      {m.critical ? " · Critical" : ""}
                    </button>
                  </td>
                  <td>{score(m.played)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
}

export function Review({ user }: { user: Session }) {
  const id = useParams().id ?? "";
  const query = useQuery({
    queryKey: ["review", user.csrf, id],
    queryFn: async ({ signal }) =>
      read(
        await api.GET("/api/v1/games/{id}/analysis", {
          params: { path: { id } },
          signal,
        }),
        report,
      ),
  });
  const { data, refetch } = query;
  const [params, setParams] = useSearchParams();
  useEffect(() => {
    if (!data || !active(data.state)) return;
    const stream = new EventSource(
      "/api/v1/jobs/" + encodeURIComponent(id) + "/events",
    );
    let last = data.sequence;
    stream.onmessage = (e) => {
      try {
        const next = event.parse(JSON.parse(e.data));
        if (
          next.resource_id !== id ||
          next.payload.id !== id ||
          next.sequence !== next.payload.sequence ||
          next.sequence <= last
        )
          return;
        last = next.sequence;
        void refetch({ cancelRefetch: false });
      } catch {
        void refetch();
      }
    };
    stream.onerror = () => {
      void refetch({ cancelRefetch: false });
    };
    return () => stream.close();
  }, [id, data, refetch]);
  return (
    <main>
      <div className="row">
        <Link to="/library">← Game library</Link>
        {data && (
          <p role="status">
            Analysis {data.state} · {data.done}/{data.revision}
          </p>
        )}
      </div>
      {query.isError ? (
        <div role="alert">
          {message(query.error)}{" "}
          <button onClick={() => refetch()}>Retry</button>
        </div>
      ) : data ? (
        data.state === "failed" ? (
          <RetryAnalysis
            user={user}
            id={id}
            sequence={data.sequence}
            refresh={() => void refetch()}
          />
        ) : params.has("intro") ? (
          <section className="panel review">
            {data.state === "complete" ? (
              <>
                <h1>Review ready</h1>
                <p>Try a move before seeing the game and engine lines.</p>
                <Link className="primary" to={"/guided/" + id}>
                  Guided review
                </Link>{" "}
                <button onClick={() => setParams({})}>Full analysis</button>
              </>
            ) : (
              <p>
                {data.state === "cancelled"
                  ? "Analysis cancelled."
                  : "Analyzing your game. You can return from Games."}
              </p>
            )}
          </section>
        ) : (
          <Timeline user={user} key={id} data={data} />
        )
      ) : (
        <p>Loading analysis…</p>
      )}
    </main>
  );
}
