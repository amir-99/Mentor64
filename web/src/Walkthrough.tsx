import { useEffect, useState } from "react";
import { Branch } from "./Simulation";
import { Link, useParams, useSearchParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { z } from "zod";
import {
  api,
  command,
  empty,
  header,
  message,
  read,
  RequestError,
  type Session,
} from "./api";
import { Board } from "./Board";
import type { components } from "./schema";

const route = "/api/v1/instructor/sessions/{id}";
const notesRoute = "/api/v1/instructor/sessions/{id}/memory";
const snapshot = z.object({
  revision: z.number().int(),
  ply: z.number().int().positive(),
  evidence: z.array(z.string()),
  fen: z.string(),
  turn: z.enum(["w", "b"]),
  legal: z.array(z.string()),
  state: z.enum(["pending", "complete", "incomplete"]),
  source: z.enum(["saved", "hosted"]),
  text: z.string(),
  prediction: z.string(),
  assistance: z.number(),
  practice: z.string().optional(),
  learner: z.enum(["w", "b"]).optional(),
  lineLabel: z.string().optional(),
  notation: z.array(z.string()).optional(),
  display: z
    .object({
      kind: z.literal("show_variation"),
      evidence: z.string(),
      revision: z.number(),
      moves: z.array(z.string()),
      positions: z.array(z.string()),
    })
    .optional(),
}) satisfies z.ZodType<components["schemas"]["Walkthrough"]>;
const topic = z.enum([
  "",
  "checks",
  "captures",
  "threats",
  "development",
  "king safety",
]);
const memory = z.object({
  revision: z.number(),
  kind: z.enum(["observation", "summary"]),
  ply: z.number(),
  topic,
  note: z.string(),
}) satisfies z.ZodType<components["schemas"]["Memory"]>;
const event = z.object({
  version: z.literal(1),
  resource_id: z.string(),
  message_id: z.string(),
  revision: z.number(),
  board_revision: z.number(),
  sequence: z.number(),
  type: z.enum(["status", "text", "display", "end"]),
});
type Objective =
  "predict" | "hint" | "question" | "reveal" | "compare" | "explain" | "verify";

function Notes({
  user,
  id,
  ply,
  open,
}: {
  user: Session;
  id: string;
  ply: number;
  open: boolean;
}) {
  const [selected, select] = useState<"observation" | "summary">();
  const notes = useQuery({
    queryKey: ["memory", user.csrf, id],
    queryFn: async ({ signal }) =>
      read(
        await api.GET(notesRoute, { params: { path: { id } }, signal }),
        z.array(memory),
      ),
  });
  const kind =
    selected ??
    notes.data?.find((r) => r.ply === ply && r.topic)?.kind ??
    "observation";
  const record = notes.data?.find((r) => r.ply === ply && r.kind === kind);
  const save = useMutation({
    mutationFn: async (form?: FormData) =>
      read(
        await api.PUT(notesRoute, {
          params: { path: { id }, header: header(user) },
          body: {
            ...command(record?.revision),
            ply,
            kind,
            topic: topic.parse(form?.get("topic") ?? ""),
            note: String(form?.get("note") ?? ""),
          },
        }),
        empty,
      ),
    onSuccess: async () => {
      await notes.refetch();
    },
  });
  return (
    <details open={open}>
      <summary>My notes</summary>
      {notes.isError ? (
        <button onClick={() => notes.refetch()}>Retry notes</button>
      ) : (
        notes.data && (
          <form
            key={kind + "-" + record?.revision}
            onSubmit={(e) => {
              e.preventDefault();
              save.mutate(new FormData(e.currentTarget));
            }}
          >
            <label>
              Entry type
              <select
                value={kind}
                onChange={(e) => {
                  select(
                    e.target.value === "summary" ? "summary" : "observation",
                  );
                  save.reset();
                }}
              >
                <option value="observation">Observation</option>
                <option value="summary">Summary</option>
              </select>
            </label>
            <label>
              Topic
              <select
                name="topic"
                required
                defaultValue={record?.topic || "checks"}
              >
                {topic.options.filter(Boolean).map((t) => (
                  <option key={t}>{t}</option>
                ))}
              </select>
            </label>
            <label>
              Private note
              <textarea
                name="note"
                maxLength={280}
                defaultValue={record?.note}
                rows={3}
              />
            </label>
            <small>
              Only the topic can be shared if AI coaching is enabled.
            </small>
            <button disabled={save.isPending}>Save note</button>
            {record?.topic && (
              <button
                type="button"
                disabled={save.isPending}
                onClick={() => save.mutate(undefined)}
              >
                Delete note
              </button>
            )}
            {save.error && <p role="alert">{message(save.error)}</p>}
            {save.isSuccess && (
              <p role="status">
                {record?.topic ? "Note saved" : "Note deleted"}
              </p>
            )}
          </form>
        )
      )}
    </details>
  );
}

export function Walkthrough({ user }: { user: Session }) {
  const id = useParams().id ?? "";
  const [params, setParams] = useSearchParams();
  const requested = params.has("ply") ? Number(params.get("ply")) : undefined;
  const client = useQueryClient();
  const { data, refetch, error } = useQuery({
    queryKey: ["walkthrough", user.csrf, id, requested],
    queryFn: async ({ signal }) =>
      read(
        await api.GET(route, {
          params: { path: { id }, query: { ply: requested } },
          signal,
        }),
        snapshot,
      ),
  });
  const [preview, setPreview] = useState(0);
  const send = useMutation({
    mutationFn: async ({
      objective,
      prediction,
      ply,
    }: {
      objective: Objective;
      prediction?: string;
      ply?: number;
    }) => {
      if (!data) throw Error();
      const target = ply ?? data.ply;
      return read(
        await api.POST("/api/v1/instructor/sessions/{id}/messages", {
          params: { path: { id }, header: header(user) },
          body: {
            ...command(data.revision),
            ply: target,
            evidence: data.evidence[target - 1],
            objective,
            prediction,
          },
        }),
        z.object({ game: z.string(), revision: z.number() }),
      );
    },
    onSuccess: async () => {
      setPreview(0);
      if (requested !== undefined) {
        client.removeQueries({
          queryKey: ["walkthrough", user.csrf, id, undefined],
          exact: true,
        });
        setParams({}, { replace: true });
      } else await refetch();
    },
    onError: async (err) => {
      if (err instanceof RequestError && err.status === 409) {
        setPreview(0);
        if (requested !== undefined) setParams({}, { replace: true });
        await client.invalidateQueries({
          queryKey: ["walkthrough", user.csrf, id],
        });
      }
    },
  });
  useEffect(() => {
    if (!data || data.state !== "pending") return;
    const stream = new EventSource(
      "/api/v1/instructor/sessions/" + encodeURIComponent(id) + "/events",
    );
    let last = (data.revision - 1) * 4;
    stream.onmessage = (e) => {
      try {
        const next = event.parse(JSON.parse(e.data));
        if (next.resource_id !== id || next.sequence <= last) return;
        if (
          next.revision !== data.revision ||
          next.board_revision !== data.ply - 1 ||
          next.sequence !== last + 1 ||
          next.type === "end"
        ) {
          stream.close();
          void refetch();
        }
        last = next.sequence;
      } catch {
        void refetch();
      }
    };
    stream.onerror = () => {
      void refetch();
    };
    return () => stream.close();
  }, [id, data, refetch]);
  if (error)
    return (
      <main role="alert">
        {message(error)} <button onClick={() => refetch()}>Retry</button>
      </main>
    );
  if (!data) return <main>Opening guided review…</main>;
  const busy = send.isPending || data.state === "pending";
  const line = data.display;
  const position = line?.positions[preview - 1];
  const allowPredict = !position && !busy;
  const ask = (objective: Objective) => send.mutate({ objective });
  const side = data.turn === "w" ? "White" : "Black";
  const moveNo = Math.ceil(data.ply / 2);
  const name =
    moveNo === 1
      ? "first move"
      : moveNo === 2
        ? "second move"
        : "move " + moveNo;
  const revealed = !!line || !!data.prediction;
  return (
    <main className="guided-page">
      <div className="row">
        <Link to="/library">← Game library</Link>
        <Link to={"/review/" + id + "?ply=" + data.ply}>Full analysis</Link>
      </div>
      <div className="practice">
        <section>
          <div className="row">
            <h1>
              {side}’s {name}
            </h1>
            <strong>{position ? "Preview" : side + " to move"}</strong>
          </div>
          <p role="status" className="question">
            {busy ? "Preparing your review…" : data.text}
          </p>
          <Board
            key={data.ply + "-" + preview}
            game={{
              revision: data.ply - 1 + (position ? preview : 0),
              fen: position ?? data.fen,
              legal: position ? [] : data.legal,
              history: [],
              result: "*",
            }}
            flipped={(data.learner ?? data.turn) === "b"}
            busy={!allowPredict}
            readOnly={!!position}
            move={(prediction) =>
              send.mutate({ objective: "predict", prediction })
            }
          />
        </section>
        <div className="guided-controls">
          <div className="actions immediate">
            <button disabled={busy} onClick={() => ask("hint")}>
              Hint
            </button>
            <button
              className="primary"
              disabled={busy}
              onClick={() => ask("reveal")}
            >
              Show what happened
            </button>
            {revealed && (
              <button disabled={busy} onClick={() => ask("compare")}>
                Compare
              </button>
            )}
          </div>
          {send.error && <p role="alert">{message(send.error)}</p>}
          <section className="panel review coach">
            <h2>Guided review</h2>
            {line && (
              <>
                <p aria-live="polite">
                  {data.lineLabel ?? "Possible line"} ·{" "}
                  {preview
                    ? (data.notation?.[preview - 1] ?? line.moves[preview - 1])
                    : "Start position"}
                </p>
                <div className="actions">
                  <button
                    onClick={() => setPreview(0)}
                    aria-pressed={preview === 0}
                  >
                    Start
                  </button>
                  {line.moves.map((move, i) => (
                    <button
                      onClick={() => setPreview(i + 1)}
                      aria-pressed={preview === i + 1}
                      key={i}
                    >
                      {data.notation?.[i] ?? move}
                    </button>
                  ))}
                </div>
              </>
            )}
            {data.prediction && (
              <>
                <p>Your prediction · {data.prediction}</p>
                <small>
                  Saved for practice. Only a graded exercise schedules a review.
                </small>
              </>
            )}
            <small>
              {data.source === "hosted" ? "AI coaching" : "Saved evidence"} ·{" "}
              {data.assistance} assists
            </small>
            {data.state === "incomplete" && (
              <p>
                Coaching was interrupted. You can continue with the saved line.
              </p>
            )}
            <div className="actions">
              <button
                disabled={busy || data.ply === 1}
                onClick={() =>
                  send.mutate({ objective: "question", ply: data.ply - 1 })
                }
              >
                Previous
              </button>
              <button
                disabled={busy || data.ply === data.evidence.length}
                onClick={() =>
                  send.mutate({ objective: "question", ply: data.ply + 1 })
                }
              >
                Next
              </button>
            </div>
            <details>
              <summary>More help</summary>
              <button disabled={busy} onClick={() => ask("explain")}>
                Explain
              </button>
              <button disabled={busy} onClick={() => ask("verify")}>
                Is it the only move?
              </button>
            </details>
            {(revealed || params.has("notes")) && (
              <Notes
                key={data.ply}
                id={id}
                user={user}
                ply={data.ply}
                open={params.has("notes")}
              />
            )}
            {revealed && (
              <Branch
                user={user}
                source={{
                  game: id,
                  revision: data.evidence.length,
                  ply: data.ply - 1,
                }}
              />
            )}
            <div className="actions">
              {revealed && (
                <button
                  disabled={busy}
                  onClick={() => {
                    setPreview(0);
                    setParams({ ply: String(data.ply) });
                  }}
                >
                  Try again
                </button>
              )}
              {line && data.practice && (
                <Link
                  className="primary"
                  to={
                    "/academy?" +
                    new URLSearchParams({
                      practice: data.practice,
                      source: data.evidence[data.ply - 1],
                    })
                  }
                >
                  Practice this idea
                </Link>
              )}
              <Link to="/">Done</Link>
            </div>
          </section>
        </div>
      </div>
    </main>
  );
}
