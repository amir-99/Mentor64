import { Arena, Match } from "./Arena";
import { Branch, Simulation } from "./Simulation";
import { Academy } from "./Academy";
import { useEffect, useRef, useState } from "react";
import {
  Link,
  Navigate,
  useLocation,
  Route,
  Routes,
  useNavigate,
  useParams,
} from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  api,
  board,
  command,
  empty,
  games,
  header,
  message,
  read,
  RequestError,
  session,
} from "./api";
import type { Action, BoardState, Session } from "./api";
import { Walkthrough } from "./Walkthrough";
import { Library, Review } from "./Library";
import { Board } from "./Board";
import { Piece } from "./Piece";

function Retry({ retry }: { retry: () => void }) {
  return (
    <div role="alert">
      Connection unavailable. <button onClick={retry}>Retry</button>
    </div>
  );
}
function Login({ refresh }: { refresh: () => void }) {
  const [register, toggle] = useState(false);
  const auth = useMutation({
    mutationFn: async (form: FormData) => {
      const body = {
        username: String(form.get("username")),
        password: String(form.get("password")),
      };
      read(
        await api.POST(register ? "/api/v1/register" : "/api/v1/login", {
          body,
        }),
        empty,
      );
    },
    onSuccess: refresh,
  });
  return (
    <main className="welcome">
      <section className="poster" aria-label="Practice chess">
        <div className="art">
          <Piece code="N" />
          <Piece code="p" />
        </div>
        <h1>Learn from your games.</h1>
        <p>
          Review a finished game, try a better move, or play at your own pace.
        </p>
      </section>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          auth.mutate(new FormData(e.currentTarget));
        }}
      >
        <h2>{register ? "Create an account" : "Sign in"}</h2>
        <label>
          Username
          <input
            name="username"
            required
            pattern="[A-Za-z0-9_]{3,32}"
            autoComplete="username"
          />
        </label>
        {register && <small>3–32 letters, numbers or underscores</small>}
        <label>
          Password
          <input
            name="password"
            type="password"
            minLength={12}
            maxLength={256}
            required
            autoComplete={register ? "new-password" : "current-password"}
          />
        </label>
        {register && <small>At least 12 characters</small>}
        {auth.error && (
          <p role="alert">
            {auth.error instanceof RequestError && auth.error.status === 409
              ? "That username is taken."
              : message(auth.error)}
          </p>
        )}
        <button className="primary" disabled={auth.isPending}>
          {register ? "Create account" : "Sign in"}
        </button>
        <button
          type="button"
          className="plain"
          disabled={auth.isPending}
          onClick={() => {
            toggle(!register);
            auth.reset();
          }}
        >
          {register ? "Already registered? Sign in" : "Create an account"}
        </button>
      </form>
    </main>
  );
}

function Privacy({ user }: { user: Session }) {
  const client = useQueryClient();
  const nav = useNavigate();
  const form = useRef<HTMLFormElement>(null);
  const erase = useMutation({
    mutationFn: async () => {
      if (!form.current) throw Error();
      const data = new FormData(form.current);
      form.current.reset();
      read(
        await api.POST("/api/v1/account/erase", {
          params: { header: header(user) },
          body: {
            ...command(user.revision),
            password: String(data.get("password")),
            confirm: data.has("confirm"),
          },
        }),
        empty,
      );
    },
    onSuccess: async () => {
      await client.cancelQueries();
      client.setQueryData(["session"], null);
      client.removeQueries({ predicate: (q) => q.queryKey[0] !== "session" });
      if (typeof BroadcastChannel !== "undefined") {
        const channel = new BroadcastChannel("mentor-assessment");
        channel.postMessage("erased");
        channel.close();
      }
      nav("/", { replace: true });
    },
  });
  return (
    <section className="settings panel">
      <h2>Personal data</h2>
      <a href="/api/v1/account/export" download="mentor64.json">
        Download my data (JSON)
      </a>
      <details>
        <summary>Delete my account</summary>
        <p>
          This permanently removes your games, coaching history and progress and
          signs you out on all devices.
        </p>
        <form
          className="settings"
          ref={form}
          onSubmit={(e) => {
            e.preventDefault();
            erase.mutate();
          }}
        >
          <label>
            Current password
            <input
              type="password"
              autoComplete="current-password"
              name="password"
              minLength={12}
              maxLength={256}
              required
            />
          </label>
          <label>
            <input type="checkbox" name="confirm" required />I understand that
            deletion is permanent
          </label>
          {erase.error && <p role="alert">{message(erase.error)}</p>}
          <button disabled={erase.isPending}>Permanently delete account</button>
        </form>
      </details>
    </section>
  );
}

function Settings({ user }: { user: Session }) {
  const client = useQueryClient();
  const nav = useNavigate();
  const save = useMutation({
    mutationFn: async (f: FormData) => {
      const experience = f.get("experience");
      if (
        experience !== "beginner" &&
        experience !== "advanced" &&
        experience !== "intermediate"
      )
        throw Error();
      const body = {
        ...command(user.revision),
        experience,
        minutes: Number(f.get("minutes")),
        goal: String(f.get("goal")),
        timezone: String(f.get("timezone")),
        language: String(f.get("language")),
        aiSharing: f.has("aiSharing"),
      } as const;
      read(
        await api.PUT("/api/v1/settings", {
          params: { header: header(user) },
          body,
        }),
        empty,
      );
    },
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["session"] });
      nav("/");
    },
  });
  return (
    <main>
      <form
        className="settings panel"
        onSubmit={(e) => {
          e.preventDefault();
          save.mutate(new FormData(e.currentTarget));
        }}
      >
        <h1>Practice settings</h1>
        <label>
          Training goal
          <input name="goal" maxLength={300} defaultValue={user.goal} />
        </label>
        <label>
          Experience
          <select name="experience" defaultValue={user.experience}>
            <option value="beginner">Beginner</option>
            <option value="intermediate">Intermediate</option>
            <option value="advanced">Advanced</option>
          </select>
        </label>
        <label>
          Minutes per day
          <input
            type="number"
            name="minutes"
            min={1}
            max={1440}
            required
            defaultValue={user.minutes}
          />
        </label>
        <label>
          Language
          <input
            name="language"
            required
            maxLength={64}
            defaultValue={user.language}
          />
        </label>
        <label>
          Time zone
          <input
            name="timezone"
            required
            defaultValue={user.timezone}
            placeholder="Europe/Paris"
          />
        </label>
        <label>
          <input
            type="checkbox"
            name="aiSharing"
            defaultChecked={user.aiSharing}
          />{" "}
          Allow sharing for AI coaching
        </label>
        <small>
          Coaching is disabled. Your preference is saved locally on this server.
          No games are sent to a provider.
        </small>
        {save.error && <p role="alert">{message(save.error)}</p>}
        <button className="primary" disabled={save.isPending}>
          Save settings
        </button>
        <Link to="/">Back to Today</Link>
      </form>
      <Privacy user={user} />
    </main>
  );
}

const results = {
  "1-0": "White wins",
  "0-1": "Black wins",
  "1/2-1/2": "Draw",
  "*": "In progress",
};
function Game({ user, id }: { user: Session; id: string }) {
  const client = useQueryClient();
  const key = ["practice", user.username, user.csrf, id];
  const [flipped, flip] = useState(false);
  const [confirm, resign] = useState(false);
  const current = useQuery({
    queryKey: key,
    queryFn: async ({ signal }) =>
      read(
        await api.GET("/api/v1/games/{id}", {
          params: { path: { id } },
          signal,
        }),
        board,
      ),
  });
  const move = useMutation({
    mutationFn: async (input: Action & { revision: number }) =>
      read(
        await api.POST("/api/v1/games/{id}/moves", {
          params: { path: { id }, header: header(user) },
          body: { ...command(input.revision), ...input },
        }),
        board,
      ),
    onSuccess: async (b) => {
      await client.cancelQueries({ queryKey: key });
      if (client.getQueryData<Session>(["session"])?.csrf !== user.csrf) return;
      client.setQueryData<BoardState>(key, (old) =>
        old && old.revision > b.revision ? old : b,
      );
      void client.invalidateQueries({
        queryKey: ["games", user.username, user.csrf],
      });
    },
    onError: () => {
      if (client.getQueryData<Session>(["session"])?.csrf === user.csrf)
        void current.refetch();
    },
  });
  const game = current.data;
  const history = useRef<HTMLDivElement>(null);
  useEffect(() => {
    resign(false);
    if (history.current)
      history.current.scrollTop = history.current.scrollHeight;
  }, [game?.revision]);
  if (current.isError)
    return (
      <p role="alert">
        {message(current.error)}{" "}
        <button onClick={() => current.refetch()}>Retry</button>
      </p>
    );
  if (!game) return <p>Loading position…</p>;
  const submit = (action: Action) => {
    resign(false);
    move.mutate({ ...action, revision: game.revision });
  };
  const status =
    game.result === "*"
      ? (game.turn === "w" ? "White" : "Black") + " to move"
      : results[game.result] + " · " + game.reason;
  return (
    <div className="practice">
      <section>
        <div className="row">
          <h1>Practice board</h1>
          <button className="plain" onClick={() => flip(!flipped)}>
            ↻ Flip board
          </button>
        </div>
        <Board
          game={game}
          flipped={flipped}
          busy={move.isPending}
          move={(uci) => submit({ action: "move", uci })}
        />
      </section>
      <section className="panel score">
        {game.result === "*" && (
          <Branch
            user={user}
            source={{ game: id, revision: game.revision, ply: game.revision }}
          />
        )}
        <div role="status" className="turn">
          <Piece code={game.turn === "w" ? "P" : "p"} />
          <div>
            <small>{game.history.at(-1)?.san ?? "Starting position"}</small>
            <h2>{status}</h2>
          </div>
        </div>
        {move.error && <p role="alert">{message(move.error)}</p>}
        <div className="row">
          <h3>Move history</h3>
          <small>{game.result === "*" ? "Saved" : game.result}</small>
        </div>
        <div
          ref={history}
          className="history"
          tabIndex={0}
          role="region"
          aria-label="Move history"
        >
          {game.history.length === 0 ? (
            <p>Play the first move to begin.</p>
          ) : (
            <table aria-label="Moves">
              <thead>
                <tr>
                  <th>#</th>
                  <th>White</th>
                  <th>Black</th>
                </tr>
              </thead>
              <tbody>
                {game.history.map(
                  (ply, i) =>
                    i % 2 === 0 && (
                      <tr key={i}>
                        <th>{i / 2 + 1}.</th>
                        <td>{ply.san}</td>
                        <td>{game.history[i + 1]?.san}</td>
                      </tr>
                    ),
                )}
              </tbody>
            </table>
          )}
        </div>
        {game.result === "*" && (
          <div className="actions">
            {game.canClaim && (
              <button
                disabled={move.isPending}
                onClick={() => submit({ action: "claim" })}
              >
                Claim draw
              </button>
            )}
            {confirm ? (
              <>
                <button
                  disabled={move.isPending}
                  onClick={() => submit({ action: "resign" })}
                >
                  Confirm resignation
                </button>
                <button onClick={() => resign(false)}>Cancel</button>
              </>
            ) : (
              <button className="plain" onClick={() => resign(true)}>
                Resign
              </button>
            )}
          </div>
        )}
      </section>
    </div>
  );
}

function Workspace({
  user,
  today = false,
}: {
  user: Session;
  today?: boolean;
}) {
  const client = useQueryClient();
  const nav = useNavigate();
  const { id } = useParams();
  const key = ["games", user.username, user.csrf];
  const recent = useQuery({
    queryKey: key,
    queryFn: async ({ signal }) =>
      read(await api.GET("/api/v1/games", { signal }), games),
  });
  const create = useMutation({
    mutationFn: async () =>
      read(
        await api.POST("/api/v1/games", {
          params: { header: header(user) },
          body: command(),
        }),
        board,
      ),
    onSuccess: async (g) => {
      if (client.getQueryData<Session>(["session"])?.csrf !== user.csrf) return;
      client.setQueryData(["practice", user.username, user.csrf, g.id], g);
      nav("/games/" + g.id);
      await client.invalidateQueries({ queryKey: key });
    },
  });
  if (recent.isError) return <Retry retry={() => recent.refetch()} />;
  if (!recent.data) return <p>Loading games…</p>;
  const latest = recent.data[0];
  const selected = id;
  if (!selected)
    return (
      <main className="home">
        <h1>{today ? "Today" : "Practice"}</h1>
        {today && (
          <section className="spotlight">
            <div>
              <h2>Review a finished game</h2>
              <p>Bring a game file and try a move before seeing the reply.</p>
              <Link className="primary" to="/library">
                Review a game
              </Link>
            </div>
            <div className="art">
              <Piece code="N" />
              <Piece code="p" />
            </div>
          </section>
        )}
        {latest && (
          <Link className="resume panel" to={"/games/" + latest.id}>
            <Piece code="R" />
            <span>
              <strong>
                {latest.result === "*" ? "Resume my board" : "View last board"}
              </strong>
              <small>
                {results[latest.result]} · {latest.revision} half-moves
              </small>
            </span>
            <span aria-hidden="true">→</span>
          </Link>
        )}
        <h2>{today ? "More ways to practice" : "Choose an activity"}</h2>
        <section className="choices">
          <button
            className="panel"
            disabled={create.isPending}
            onClick={() => create.mutate()}
          >
            <Piece code="P" />
            <strong>Practice both sides</strong>
            <small>New board · No clock</small>
          </button>
          <Link className="panel" to="/arena">
            <Piece code="n" />
            <strong>Play the computer</strong>
            <small>Arena · Timed match</small>
          </Link>
          <Link className="panel" to="/academy">
            <Piece code="B" />
            <strong>Academy</strong>
            <small>Lessons and due reviews</small>
          </Link>
        </section>
        {create.error && <p role="alert">{message(create.error)}</p>}
        {!today && recent.data.length > 0 && (
          <section className="panel library">
            <h2>Saved boards</h2>
            {recent.data.map((g, i) => (
              <Link className="entry" key={g.id} to={"/games/" + g.id}>
                {i + 1}. {results[g.result]} · {g.revision} half-moves
              </Link>
            ))}
          </section>
        )}
      </main>
    );
  return (
    <main>
      <Game key={selected} id={selected} user={user} />
      <div className="toolbar">
        <Link to="/academy">Academy</Link>
        <Link to="/arena">Arena</Link>
        {recent.data.length > 0 && (
          <label>
            Recent games{" "}
            <select
              value={selected}
              onChange={(e) => nav("/games/" + e.target.value)}
            >
              {recent.data.map((g, i) => (
                <option key={g.id} value={g.id}>
                  {i + 1}. {results[g.result]} · Rev {g.revision}
                </option>
              ))}
            </select>
          </label>
        )}
        <button
          className="primary"
          disabled={create.isPending}
          onClick={() => create.mutate()}
        >
          + New game
        </button>
      </div>
      {create.error && <p role="alert">{message(create.error)}</p>}
    </main>
  );
}

function Navigation() {
  const section = useLocation().pathname.split("/")[1];
  const items = [
    ["Today", "/", [""]],
    ["Games", "/library", ["library", "review", "guided"]],
    ["Practice", "/practice", ["practice", "academy", "arena", "games", "lab"]],
    ["Progress", "/progress", ["progress"]],
  ] as const;
  return (
    <nav aria-label="Main">
      {items.map(([name, path, routes]) => (
        <Link
          key={name}
          to={path}
          aria-current={routes.some((r) => r === section) ? "page" : undefined}
        >
          {name}
        </Link>
      ))}
    </nav>
  );
}

export function App() {
  const client = useQueryClient();
  const nav = useNavigate();
  const me = useQuery({
    queryKey: ["session"],
    queryFn: async ({ signal }) => {
      const result = await api.GET("/api/v1/session", { signal });
      return result.response.status === 401 ? null : read(result, session);
    },
  });
  const logout = useMutation({
    mutationFn: async (user: Session) =>
      read(
        await api.POST("/api/v1/logout", { params: { header: header(user) } }),
        empty,
      ),
    onSuccess: () => {
      client.setQueryData(["session"], null);
      client.removeQueries({ predicate: (q) => q.queryKey[0] !== "session" });
      nav("/");
    },
  });
  const user = me.data;
  useEffect(() => {
    if (!user) return;
    function recheck() {
      void client.invalidateQueries({ queryKey: ["session"] });
    }
    const channel =
      typeof BroadcastChannel !== "undefined"
        ? new BroadcastChannel("mentor-assessment")
        : null;
    if (channel) channel.onmessage = recheck;
    window.addEventListener("pageshow", recheck);
    window.addEventListener("focus", recheck);
    return () => {
      channel?.close();
      window.removeEventListener("pageshow", recheck);
      window.removeEventListener("focus", recheck);
    };
  }, [client, user]);
  useEffect(() => {
    if (!user || user.exam)
      client.removeQueries({ predicate: (q) => q.queryKey[0] !== "session" });
  }, [client, user]);
  return (
    <>
      <header>
        <Link className="brand" to="/">
          <Piece code="n" />
          Mentor64
        </Link>
        {user && (
          <>
            {!user.exam && <Navigation />}
            <div className="account">
              {!user.exam && <Link to="/settings">Settings</Link>}
              <button className="plain" onClick={() => logout.mutate(user)}>
                Sign out
              </button>
            </div>
          </>
        )}
      </header>
      {logout.error && <p role="alert">{message(logout.error)}</p>}
      {me.isPending ? (
        <p>Loading…</p>
      ) : me.isError ? (
        <Retry retry={() => me.refetch()} />
      ) : !user ? (
        <Login
          refresh={() => {
            void me.refetch();
          }}
        />
      ) : user.exam ? (
        <Routes key={user.exam}>
          <Route
            path={"/arena/" + user.exam}
            element={<Match user={user} exam={user.exam} />}
          />
          <Route
            path="*"
            element={<Navigate to={"/arena/" + user.exam} replace />}
          />
        </Routes>
      ) : (
        <Routes key={user.csrf}>
          <Route path="/" element={<Workspace user={user} today />} />
          <Route path="/practice" element={<Workspace user={user} />} />
          <Route path="/progress" element={<Academy user={user} progress />} />
          <Route path="/games/:id" element={<Workspace user={user} />} />
          <Route path="/guided/:id" element={<Walkthrough user={user} />} />
          <Route path="/library" element={<Library user={user} />} />
          <Route path="/academy" element={<Academy user={user} />} />
          <Route path="/arena" element={<Arena user={user} />} />
          <Route path="/arena/:id" element={<Match user={user} />} />
          <Route path="/lab/:id" element={<Simulation user={user} />} />
          <Route path="/review/:id" element={<Review user={user} />} />
          <Route path="/settings" element={<Settings user={user} />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      )}
    </>
  );
}
