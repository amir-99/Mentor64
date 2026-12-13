import { Branch } from "./Simulation";
import { Drill } from "./Drill";
import { useState } from "react";
import { Link, useSearchParams } from "react-router";
import { useMutation, useQuery } from "@tanstack/react-query";
import { z } from "zod";
import {
  api,
  board,
  command,
  header,
  message,
  read,
  RequestError,
  type Session,
} from "./api";
import { Board } from "./Board";
import type { components } from "./schema";

type Schemas = components["schemas"];
const task = board.extend({ objective: z.string() });
const skills = z.object({
  policy: z.string(),
  available: z.boolean(),
  diagnostic: task.optional(),
  skills: z.array(
    z.object({
      concept: z.string(),
      control: z.string(),
      sources: z.array(z.string()),
      observations: z
        .array(
          z.object({
            id: z.string(),
            at: z.iso.datetime(),
            mode: z.string(),
            success: z.boolean(),
            delayed: z.boolean(),
          }),
        )
        .optional(),
      last: z.string(),
      score: z.number(),
      samples: z.number(),
      assisted: z.number(),
      independent: z.number(),
      independentCorrect: z.number(),
      delayed: z.number(),
      delayedCorrect: z.number(),
      misses: z.number(),
      confidence: z.enum(["low", "medium", "high"]),
      mastery: z.boolean(),
    }),
  ),
}) satisfies z.ZodType<Schemas["Skills"]>;
const course = z.object({
  revision: z.number(),
  goal: z.string(),
  budget: z.number(),
  minutes: z.number(),
  policy: z.string(),
  baseline: skills,
  items: z.array(
    z.object({
      concept: z.string(),
      version: z.number(),
      objective: z.string(),
      minutes: z.number(),
      reason: z.enum(["starter", "goal", "prerequisite", "review"]),
      evidence: z.array(z.string()),
    }),
  ),
}) satisfies z.ZodType<Schemas["Course"]>;
const lesson = z.object({
  course: z.number(),
  revision: z.number(),
  index: z.number(),
  step: z.enum([
    "explain",
    "demonstrate",
    "predict",
    "move",
    "compare",
    "complete",
  ]),
  text: z.string(),
  prediction: z.string(),
  played: z.string(),
  hints: z.number(),
  board: task.optional(),
}) satisfies z.ZodType<Schemas["Lesson"]>;

function Player({
  user,
  plan,
  refresh,
}: {
  user: Session;
  plan: Schemas["Course"];
  refresh: () => void;
}) {
  const cursor = useQuery({
    queryKey: ["lesson", user.csrf, plan.revision],
    queryFn: async ({ signal }) =>
      read(await api.GET("/api/v1/lessons/current", { signal }), lesson),
  });
  const v = cursor.data;
  const submit = useMutation({
    mutationFn: async (
      input: Pick<Schemas["LessonCommand"], "action" | "uci">,
    ) => {
      if (!v || v.course !== plan.revision) throw new RequestError(409);
      return read(
        await api.POST("/api/v1/lessons/advance", {
          params: { header: header(user) },
          body: { ...command(v.revision), course: v.course, ...input },
        }),
        lesson,
      );
    },
    onSettled: async () => {
      await cursor.refetch();
      refresh();
    },
  });
  if (cursor.error) return <p role="alert">{message(cursor.error)}</p>;
  if (!v) return <p>Loading lesson…</p>;
  const interactive = v.step === "predict" || v.step === "move";
  return (
    <div className="practice">
      {v.board && (
        <section>
          <Board
            key={v.revision}
            game={v.board}
            flipped={
              v.step === "demonstrate" || v.step === "compare"
                ? v.board.turn === "w"
                : v.board.turn === "b"
            }
            busy={submit.isPending}
            readOnly={!interactive}
            move={(uci) =>
              submit.mutate({
                action: v.step === "predict" ? "predict" : "move",
                uci,
              })
            }
          />
        </section>
      )}
      <section className="panel review coach">
        <small>
          Lesson {Math.min(v.index + 1, plan.items.length)} of{" "}
          {plan.items.length} · {v.step}
        </small>
        <h2>{v.board?.objective ?? "Course complete"}</h2>
        {v.board && (
          <Branch
            user={user}
            source={{ revision: plan.revision, lesson: v.board.id }}
          />
        )}
        <div role="status">
          {v.text.split("\n\n").map((line) => (
            <p key={line}>{line.replace(/^# /, "")}</p>
          ))}
        </div>
        {v.prediction && v.step === "move" && (
          <p>Prediction · {v.prediction}</p>
        )}
        {interactive ? (
          <button
            disabled={v.hints >= 2 || submit.isPending}
            onClick={() => submit.mutate({ action: "hint" })}
          >
            Hint ({v.hints}/2)
          </button>
        ) : (
          v.board && (
            <button
              disabled={submit.isPending}
              onClick={() => submit.mutate({ action: "next" })}
            >
              {v.step === "compare" ? "Finish lesson" : "Continue"}
            </button>
          )
        )}
        {submit.error && <p role="alert">{message(submit.error)}</p>}
      </section>
    </div>
  );
}

export function Academy({
  user,
  progress = false,
}: {
  user: Session;
  progress?: boolean;
}) {
  const [params, setParams] = useSearchParams();
  const drill = params.get("practice") ?? "";
  const setDrill = (concept: string) =>
    setParams(concept ? { practice: concept } : {});
  const reviews = useQuery({
    queryKey: ["reviews", user.csrf],
    enabled: !progress,
    refetchInterval: 60000,
    queryFn: async ({ signal }) =>
      read(
        await api.GET("/api/v1/reviews", { signal }),
        z.array(
          z.object({
            concept: z.string(),
            at: z.iso.datetime(),
            ready: z.boolean(),
            policy: z.string(),
          }),
        ),
      ),
  });
  const [show, setShow] = useState(false);
  const profile = useQuery({
    queryKey: ["skills", user.csrf],
    queryFn: async ({ signal }) =>
      read(await api.GET("/api/v1/profile/skills", { signal }), skills),
  });
  const current = useQuery({
    queryKey: ["course", user.csrf],
    enabled: !progress,
    queryFn: async ({ signal }) => {
      const result = await api.GET("/api/v1/courses/current", { signal });
      return result.response.status === 404 ? null : read(result, course);
    },
  });
  const plan = current.data;
  const requested = params.get("source") ?? "";
  const source =
    drill === "king-safety" && /^[^/]+\/sf[^/]+\/[1-9]\d{0,2}$/.test(requested)
      ? requested
      : undefined;
  const item = plan?.items.find((i) => i.concept === drill);
  const active =
    source &&
    item?.evidence.find(
      (e) => e.split("/").length === 3 && e.includes("/sf"),
    ) !== source
      ? undefined
      : item;
  const due = reviews.data?.find((i) => i.concept === drill);
  const localTime = (at: string) =>
    new Date(at).toLocaleString(undefined, {
      timeZone: user.timezone,
      dateStyle: "medium",
      timeStyle: "short",
    });
  const generate = useMutation({
    mutationFn: async () =>
      read(
        await api.POST("/api/v1/courses/generate", {
          params: { header: header(user) },
          body: { ...command(plan?.revision), confirm: true, source },
        }),
        course,
      ),
    onSettled: async () => {
      await current.refetch();
    },
  });
  const d = profile.data?.diagnostic;
  const diagnose = useMutation({
    mutationFn: async (uci: string) =>
      read(
        await api.POST("/api/v1/profile/diagnostic", {
          params: { header: header(user) },
          body: { ...command(d?.revision), uci },
        }),
        z.object({ success: z.boolean() }),
      ),
    onSuccess: async () => {
      setShow(false);
      await profile.refetch();
    },
  });
  if (profile.error || (!progress && current.error))
    return <p role="alert">{message(profile.error || current.error)}</p>;
  if (!profile.data || (!progress && current.isPending))
    return <p>Loading academy…</p>;
  return (
    <main>
      <div className="row">
        <h1>{progress ? "Progress" : "Academy"}</h1>
        <Link to={progress ? "/academy" : "/progress"}>
          {progress ? "See review queue" : "See progress"}
        </Link>
      </div>
      {!progress && (
        <>
          {drill && (
            <section className="panel review coach">
              <div className="row">
                <h2>
                  {active?.objective ??
                    (source
                      ? "Practice this decision"
                      : "Practice unavailable")}
                </h2>
                <button onClick={() => setDrill("")}>Close practice</button>
              </div>
              {source && (
                <p>
                  Personal exercise · Move{" "}
                  {Math.ceil(Number(source.split("/").at(-1)) / 2)} from your
                  game. Find a defense against immediate checkmate.
                </p>
              )}
              {active && plan ? (
                <>
                  <Drill
                    key={plan.revision + drill}
                    user={user}
                    course={plan.revision}
                    concept={drill}
                    refresh={() => {
                      void profile.refetch();
                      void reviews.refetch();
                    }}
                  />
                  {due && (
                    <p role="status">
                      Next review ·{" "}
                      <time dateTime={due.at}>{localTime(due.at)}</time> (
                      {user.timezone})
                    </p>
                  )}
                </>
              ) : source ? (
                <p>
                  This position is outside your current plan.{" "}
                  <a href="#plan">Review your plan</a> to include it. Your saved
                  game stays unchanged.
                </p>
              ) : (
                <p>
                  This idea is outside your current plan. Check your study time
                  and goal before creating a plan. Replacing a plan requires
                  confirmation.
                </p>
              )}
            </section>
          )}
          {plan && !drill && (
            <Player
              key={plan.revision}
              user={user}
              plan={plan}
              refresh={() => {
                void profile.refetch();
                void current.refetch();
              }}
            />
          )}
          <section className="panel review">
            <h2>Review queue</h2>
            {reviews.error && <p role="alert">{message(reviews.error)}</p>}
            {reviews.data?.length === 0 && (
              <p>Complete an exercise to schedule your first review.</p>
            )}
            {reviews.data?.map((item) => (
              <p key={item.concept}>
                {item.concept} ·{" "}
                <time dateTime={item.at}>
                  {item.ready ? "Due now" : localTime(item.at)}
                </time>{" "}
                {plan?.items.some((i) => i.concept === item.concept) ? (
                  item.concept !== drill && (
                    <button onClick={() => setDrill(item.concept)}>
                      Open practice
                    </button>
                  )
                ) : (
                  <span>
                    Outside this plan · <a href="#plan">Review study plan</a>
                  </span>
                )}
              </p>
            ))}
            <h2 id="plan">Study plan</h2>
            {plan && (
              <>
                <p>
                  Version {plan.revision} · {plan.minutes} of {plan.budget} min
                </p>
                <ol>
                  {plan.items.map((i) => (
                    <li key={i.concept}>
                      {i.objective} · {i.minutes} min · {i.reason}
                      {["open-white", "open-black", "queen-mate"].includes(
                        i.concept,
                      ) && (
                        <Branch
                          user={user}
                          source={{
                            lesson: i.concept,
                            revision: plan.revision,
                          }}
                          label={
                            i.concept === "queen-mate"
                              ? "Play out this ending"
                              : "Play out this opening"
                          }
                        />
                      )}
                      {drill !== i.concept && (
                        <button onClick={() => setDrill(i.concept)}>
                          Practice this idea
                        </button>
                      )}
                    </li>
                  ))}
                </ol>
              </>
            )}
            {profile.data.available ? (
              <>
                <p>
                  Use your <Link to="/settings">study settings</Link> for up to{" "}
                  {user.minutes} minutes.
                </p>
                {source && (
                  <p>
                    Start a new plan with this decision as your king safety
                    exercise. Lesson progress will start over for the new plan.
                  </p>
                )}
                <button
                  disabled={generate.isPending}
                  onClick={() => generate.mutate()}
                >
                  {plan ? "Confirm replacement plan" : "Create my plan"}
                </button>
              </>
            ) : (
              <p>
                The first lessons are awaiting chess review. You can still{" "}
                <Link to="/library">review your games</Link>.
              </p>
            )}
            {generate.error && (
              <p role="alert">
                {generate.error instanceof RequestError &&
                generate.error.status === 409
                  ? "Check the active plan, your available minutes and whether the selected game is still eligible."
                  : message(generate.error)}
              </p>
            )}
          </section>
          {d && (
            <section className="panel">
              <h2>Optional diagnostic</h2>
              <button onClick={() => setShow(!show)}>
                {show ? "Skip for now" : "Try one position"}
              </button>
              {show && (
                <>
                  <p>{d.objective}</p>
                  <Board
                    game={d}
                    flipped={d.turn === "b"}
                    busy={diagnose.isPending}
                    move={(uci) => diagnose.mutate(uci)}
                  />
                </>
              )}
              {diagnose.error && <p role="alert">{message(diagnose.error)}</p>}
            </section>
          )}
          {diagnose.data && (
            <p role="status">
              {diagnose.data.success
                ? "Objective met."
                : "Keep practicing this position."}
            </p>
          )}
        </>
      )}
      {progress && (
        <section className="panel review">
          <h2>Skill evidence</h2>
          <p>
            Practice includes help and repeats. Unseen tests measure what you
            can do independently. Each time control is tracked separately.
          </p>
          {!profile.data.skills.length && (
            <p>
              No scored opportunities yet.{" "}
              <Link to="/library">Review a game</Link> or{" "}
              <Link to="/practice">start practicing</Link>.
            </p>
          )}
          {profile.data.skills.map((s) => (
            <article key={s.concept + "/" + s.control}>
              <h3>
                {s.concept.replaceAll("-", " ")} · {s.control}
              </h3>
              <p>
                {s.samples} {s.samples === 1 ? "observation" : "observations"} ·{" "}
                {s.misses} {s.misses === 1 ? "miss" : "misses"} · {s.assisted}{" "}
                assisted · {s.independent} independent
              </p>
              <p>
                {s.confidence === "low"
                  ? "Too little evidence for a reliable score"
                  : "Evidence score " + s.score + "%"}{" "}
                · {s.confidence} confidence
              </p>
              <p>
                Unseen test positions ·{" "}
                {s.independent
                  ? s.independentCorrect + "/" + s.independent + " correct"
                  : "Insufficient evidence"}
              </p>
              {s.control === "exercise" && (
                <p>
                  Unaided recall after at least 24 hours ·{" "}
                  {s.delayed
                    ? s.delayedCorrect + "/" + s.delayed + " correct"
                    : "Insufficient evidence"}
                </p>
              )}
              {s.observations?.some((o) => o.mode === "import") &&
                s.concept === "king-safety" && (
                  <p>
                    In your imported games, you allowed a checkmate in one that
                    you could have prevented.
                  </p>
                )}
              <details>
                <summary>See evidence ({s.samples})</summary>
                {s.sources.map((id, index) => {
                  const o = s.observations?.[index];
                  const parts = id.split("/");
                  const match = parts[0] === "match";
                  const ply = Number(parts.at(-1));
                  return (
                    <div key={id} className="entry">
                      {o && o.id === id && (
                        <span>
                          <time dateTime={o.at}>{localTime(o.at)}</time> ·{" "}
                          {o.delayed
                            ? "Delayed recall"
                            : o.mode === "import"
                              ? "Imported game"
                              : o.mode}{" "}
                          · {o.success ? "Objective met" : "Missed"}
                        </span>
                      )}
                      {id.includes("/sf") ? (
                        <Link
                          to={
                            match
                              ? "/arena/" + parts[1] + "?ply=" + ply
                              : "/review/" + parts[0] + "?ply=" + ply
                          }
                        >
                          {match ? "Match" : ply % 2 ? "White" : "Black"} move{" "}
                          {Math.ceil(ply / 2)}
                        </Link>
                      ) : (
                        <span>
                          {parts[0] === "diagnostic"
                            ? "Initial diagnostic"
                            : "Plan " + parts[1] + " · " + parts[0]}
                        </span>
                      )}
                    </div>
                  );
                })}
              </details>
            </article>
          ))}
        </section>
      )}
    </main>
  );
}
