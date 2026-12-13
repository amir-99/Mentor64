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

const exercise = z.object({
  board: board.extend({ objective: z.string() }),
  course: z.number(),
  revision: z.number(),
  hints: z.number(),
  feedback: z.string(),
  elapsedMs: z.number(),
  success: z.boolean(),
  played: z.string().optional(),
  line: z.array(z.string()).optional(),
}) satisfies z.ZodType<components["schemas"]["Exercise"]>;
export function Drill({
  user,
  course,
  concept,
  refresh,
}: {
  user: Session;
  course: number;
  concept: string;
  refresh: () => void;
}) {
  const params = { header: header(user) };
  const current = useQuery({
    queryKey: ["exercise", user.csrf, course, concept],
    queryFn: async ({ signal }) => {
      const result = await api.GET("/api/v1/exercises/{concept}", {
        params: { path: { concept } },
        signal,
      });
      return result.response.status === 404 ? null : read(result, exercise);
    },
  });
  const d = current.data;
  const submit = useMutation({
    mutationFn: async (
      input: Pick<components["schemas"]["ExerciseCommand"], "action" | "uci">,
    ) =>
      read(
        await api.POST("/api/v1/exercises", {
          params,
          body: { ...command(d?.revision), course, concept, ...input },
        }),
        exercise,
      ),
    onSettled: async () => {
      await current.refetch();
      refresh();
    },
  });
  if (current.error) return <p role="alert">{message(current.error)}</p>;
  if (current.isPending) return <p>Loading position…</p>;
  return (
    <section>
      {d && (
        <>
          <p>
            {d.played
              ? "Your move · " + d.played
              : d.board.turn === "w"
                ? "White to move"
                : "Black to move"}
          </p>
          <Board
            key={d.revision}
            game={d.board}
            flipped={d.played ? d.board.turn === "w" : d.board.turn === "b"}
            busy={submit.isPending}
            readOnly={!!d.played}
            move={(uci) => submit.mutate({ action: "answer", uci })}
          />
          <p role="status">{d.feedback}</p>
          {d.played ? (
            <p>
              {(d.elapsedMs / 1000).toFixed(1)} s · {d.hints} hints{" "}
              {d.line && " · " + d.line.join(" ")}
            </p>
          ) : (
            <button
              disabled={submit.isPending || d.hints >= 2}
              onClick={() => submit.mutate({ action: "hint" })}
            >
              Practice hint ({d.hints}/2)
            </button>
          )}
        </>
      )}
      {(!d || d.played) && (
        <button
          disabled={submit.isPending}
          onClick={() => submit.mutate({ action: "start" })}
        >
          {submit.isPending
            ? "Preparing exercise…"
            : d
              ? "Try again"
              : "Start exercise"}
        </button>
      )}
      {submit.error && <p role="alert">{message(submit.error)}</p>}
    </section>
  );
}
