import { useState } from "react";
import { Link, useParams } from "react-router";
import { useQuery, useMutation } from "@tanstack/react-query";
import { z } from "zod";
import { api, board, header, read, message, type Session } from "./api";
import { Piece } from "./Piece";
import { Board } from "./Board";
import type { components } from "./schema";

type Activity = components["schemas"]["Activity"];
const activity = z.object({
  kind: z.enum([
    "match",
    "resume",
    "lesson",
    "review",
    "game",
    "pending",
    "example",
  ]),
  id: z.string(),
  title: z.string(),
  minutes: z.number(),
  ply: z.number(),
}) satisfies z.ZodType<Activity>;
const example = z.object({
  board: board.extend({ objective: z.string() }),
  feedback: z.string(),
}) satisfies z.ZodType<components["schemas"]["Example"]>;
const route = "/api/v1/examples/{concept}";

function suggestion(a?: Activity) {
  if (!a)
    return {
      title: "Review a finished game",
      reason: "Bring a game file and try a move before seeing the reply.",
      label: "Review a game",
      to: "/library",
    };
  const { kind, id, ply, title } = a;
  switch (kind) {
    case "match":
      return {
        title,
        reason: "The clock keeps running while you’re away.",
        label: "Resume match",
        to: "/arena/" + id,
      };
    case "game":
    case "resume":
      return {
        title,
        reason:
          (ply % 2 ? "White" : "Black") +
          " to move · Move " +
          Math.ceil(ply / 2) +
          (kind === "game"
            ? " was a turning point."
            : " is where you left off."),
        label: kind === "game" ? "Try one move" : "Continue review",
        to: "/guided/" + id + (kind === "game" ? "?ply=" + ply : ""),
      };
    case "lesson":
      return {
        title,
        reason: "Continue at your saved lesson step.",
        label: "Resume lesson",
        to: "/academy",
      };
    case "review":
      return {
        title,
        reason: "Your next scheduled exercise is due. Try it without a hint.",
        label: "Start review",
        to: "/academy?practice=" + id,
      };
    case "pending":
      return {
        title,
        reason: "Analysis is in progress. You can leave and return later.",
        label: "Check progress",
        to: "/review/" + id,
      };
    case "example":
      return {
        title,
        reason: "Try one unscored move. No game file needed.",
        label: "Try an example",
        to: "/examples/" + id,
      };
  }
}

export function Today({ user }: { user: Session }) {
  const [minutes, setMinutes] = useState(user.minutes);
  const [index, choose] = useState(0);
  const query = useQuery({
    queryKey: ["today", user.csrf, minutes],
    queryFn: async ({ signal }) =>
      read(
        await api.GET("/api/v1/today", {
          params: { query: { minutes } },
          signal,
        }),
        z.array(activity),
      ),
    refetchInterval: 60000,
  });
  const choices = query.data ?? [];
  const current = choices[index];
  const action = suggestion(current);
  return (
    <>
      <div className="row">
        <h1>Today</h1>
        <select
          aria-label="Time for this session"
          value={minutes}
          onChange={(e) => {
            setMinutes(Number(e.target.value));
            choose(0);
          }}
        >
          {[...new Set([user.minutes, 5, 10])].map((m) => (
            <option key={m} value={m}>
              {m} min{m === user.minutes ? " · usual" : ""}
            </option>
          ))}
        </select>
      </div>
      <section className="spotlight">
        <div aria-live="polite">
          {current?.minutes ? <span>About {current.minutes} min</span> : null}
          <h2>{action.title}</h2>
          <p>{action.reason}</p>
          <Link className="primary" to={action.to}>
            {action.label}
          </Link>
          {choices.length > 0 && choices[0].kind !== "match" && (
            <button
              className="plain"
              onClick={() => choose((index + 1) % (choices.length + 1))}
            >
              Choose another
            </button>
          )}
        </div>
        <div className="art">
          <Piece code="N" />
          <Piece code="p" />
        </div>
      </section>
    </>
  );
}

export function Example({ user }: { user: Session }) {
  const { concept = "" } = useParams();
  return <Trial key={concept} user={user} concept={concept} />;
}
function Trial({ user, concept }: { user: Session; concept: string }) {
  const path = { concept };
  const task = useQuery({
    queryKey: ["example", user.csrf, concept],
    queryFn: async ({ signal }) =>
      read(await api.GET(route, { params: { path }, signal }), example),
  });
  const attempt = useMutation({
    mutationFn: async (body: { uci: string; revision: number }) =>
      read(
        await api.POST(route, {
          params: { path, header: header(user) },
          body,
        }),
        example,
      ),
  });
  if (task.error)
    return (
      <main>
        <p role="alert">This example is unavailable.</p>
        <Link to="/practice">Choose an activity</Link>
      </main>
    );
  if (!task.data) return <p>Loading example…</p>;
  const v = attempt.data ?? task.data;
  return (
    <main className="practice">
      <section>
        <h1>{v.board.objective}</h1>
        <p>Unscored example · No progress saved</p>
        <Board
          key={attempt.data ? "after" : "before"}
          game={v.board}
          flipped={task.data.board.turn === "b"}
          busy={attempt.isPending}
          readOnly={!!attempt.data}
          move={(uci) => attempt.mutate({ uci, revision: v.board.revision })}
        />
      </section>
      <section className="panel review">
        <div role="status">
          {v.feedback ? (
            v.feedback
              .split("\n\n")
              .map((line) => <p key={line}>{line.replace("# ", "")}</p>)
          ) : (
            <p>
              {v.board.turn === "w" ? "White" : "Black"} to move. Try one move
              on the board.
            </p>
          )}
        </div>
        {attempt.error && <p role="alert">{message(attempt.error)}</p>}
        {attempt.data && (
          <button onClick={() => attempt.reset()}>Reset example</button>
        )}
        <Link to="/">Done</Link>
      </section>
    </main>
  );
}

const openings = z.array(
  z.object({
    game: z.string(),
    ply: z.number().int(),
    line: z.string(),
    count: z.number().int().min(2),
  }),
);
export function Openings({ user }: { user: Session }) {
  const query = useQuery({
    queryKey: ["openings", user.csrf],
    queryFn: async ({ signal }) =>
      read(await api.GET("/api/v1/openings", { signal }), openings),
  });
  if (!query.data?.length) return null;
  return (
    <section className="panel library">
      <h2>Openings you’ve played</h2>
      <p>
        Try a decision you faced more than once in your last 50 analyzed games.
      </p>
      {query.data.map((o) => (
        <Link
          className="entry"
          key={o.line}
          to={"/guided/" + o.game + "?ply=" + o.ply}
        >
          <strong>After {o.line}</strong>
          <span>
            {o.count} games · {o.ply % 2 ? "White" : "Black"} to move
          </span>
        </Link>
      ))}
    </section>
  );
}
