import { Link, useNavigate, useParams } from "react-router";
import { useMutation, useQuery } from "@tanstack/react-query";
import { z } from "zod";
import {
  api,
  board,
  command,
  header,
  message,
  read,
  type Session,
} from "./api";
import { Board } from "./Board";
import type { components } from "./schema";

const view = z.object({
  board,
  root: z.string(),
  parent: z.string(),
  original: z.string(),
  hypothetical: z.literal(true),
  children: z.array(z.object({ id: z.string(), move: z.string() })),
}) satisfies z.ZodType<components["schemas"]["Simulation"]>;
type Source = Omit<components["schemas"]["Branch"], "commandId">;
const path = (id: string) => "/lab/" + id;
function useBranch(user: Session) {
  const nav = useNavigate();
  return useMutation({
    mutationFn: async (source: Source) =>
      read(
        await api.POST("/api/v1/simulations", {
          params: { header: header(user) },
          body: { ...command(), ...source },
        }),
        view,
      ),
    onSuccess: (d) => nav(path(d.board.id)),
  });
}
export function Branch({
  user,
  source,
  label = "Explore variation",
}: {
  user: Session;
  source: Source;
  label?: string;
}) {
  const create = useBranch(user);
  return (
    <>
      <button disabled={create.isPending} onClick={() => create.mutate(source)}>
        {label}
      </button>
      {create.error && <p role="alert">{message(create.error)}</p>}
    </>
  );
}
export function Simulation({ user }: { user: Session }) {
  const id = useParams().id ?? "";
  const current = useQuery({
    queryKey: ["simulation", user.csrf, id],
    queryFn: async ({ signal }) =>
      read(
        await api.GET("/api/v1/simulations/{id}", {
          signal,
          params: { path: { id } },
        }),
        view,
      ),
  });
  const create = useBranch(user);
  const analysis = useQuery({
    queryKey: ["suggestion", user.csrf, id],
    enabled: false,
    queryFn: async ({ signal }) =>
      read(
        await api.GET("/api/v1/simulations/{id}/analysis", {
          signal,
          params: { path: { id } },
        }),
        z.array(z.string()),
      ),
  });
  const d = current.data;
  if (current.error) return <p role="alert">{message(current.error)}</p>;
  if (!d) return <p>Loading variation…</p>;
  return (
    <main className="practice">
      <section>
        <h1>Hypothetical play</h1>
        <Board
          key={id}
          game={d.board}
          busy={create.isPending}
          flipped={false}
          move={(uci) =>
            create.mutate({ parent: id, revision: d.board.revision, uci })
          }
        />
      </section>
      <section className="panel review">
        {d.board.result === "*" && (
          <Link to={"/arena?branch=" + id}>Play this position</Link>
        )}
        <h2>
          {d.board.result !== "*"
            ? d.board.reason
            : d.board.turn === "w"
              ? "White to move"
              : "Black to move"}
        </h2>
        {d.original && <p>Original move at the branch · {d.original}</p>}
        <p>
          Variation ·{" "}
          {d.board.history.map((p) => p.san).join(" ") || "Starting position"}
        </p>
        <div className="actions">
          {d.parent && (
            <>
              <Link to={path(d.parent)}>Undo</Link>
              <Link to={path(d.root)}>Reset variation</Link>
            </>
          )}
        </div>
        {d.children.length > 0 && (
          <>
            <h3>Saved continuations</h3>
            {d.children.map((c) => (
              <Link key={c.id} to={path(c.id)}>
                {c.move}{" "}
              </Link>
            ))}
          </>
        )}
        {d.board.result === "*" && (
          <button
            disabled={analysis.isFetching}
            onClick={() => analysis.refetch()}
          >
            Calculate a continuation
          </button>
        )}
        {analysis.data && (
          <p role="status">Possible line · {analysis.data.join(" ")}</p>
        )}
        {analysis.error && <p role="alert">{message(analysis.error)}</p>}
        {create.error && <p role="alert">{message(create.error)}</p>}
      </section>
    </main>
  );
}
