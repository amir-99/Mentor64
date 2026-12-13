import { afterEach, beforeEach, expect, it, vi } from "vitest";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { App } from "./App";
import { Board } from "./Board";
import { message, RequestError, board } from "./api";
import type { BoardState } from "./api";

const start: BoardState = {
  id: "practice",
  revision: 0,
  turn: "w",
  fen: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
  history: [],
  legal: ["e2e4", "e2e3"],
  canClaim: false,
  result: "*",
  reason: "",
};
const user = {
  username: "example",
  csrf: "test",
  goal: "",
  minutes: 15,
  timezone: "UTC",
  language: "English",
  experience: "beginner",
  aiSharing: false,
  revision: 0,
};
beforeEach(() => {
  HTMLDialogElement.prototype.close = function () {
    this.removeAttribute("open");
  };
  HTMLDialogElement.prototype.showModal = function () {
    this.setAttribute("open", "");
  };
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});
function mount() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false, staleTime: Infinity } },
  });
  render(
    <QueryClientProvider client={client}>
      <MemoryRouter>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return client;
}
const click = async (text: string) =>
  fireEvent.click(await screen.findByText(text));
const square = (name: string) =>
  screen.getByRole("button", { name: new RegExp("^" + name + " ") });
it("creates, moves, resumes, resigns and signs out", async () => {
  let logged = false;
  let game: BoardState | undefined;
  let saved = false;
  vi.stubGlobal("fetch", async (r: Request) => {
    const path = new URL(r.url).pathname;
    if (path.endsWith("register")) logged = true;
    if (path.endsWith("logout")) logged = false;
    if (path.endsWith("session"))
      return logged ? Response.json(user) : Response.json({}, { status: 401 });
    if (path.endsWith("settings")) saved = true;
    if (path.endsWith("games")) {
      if (r.method === "GET") return Response.json(game ? [game] : []);
      game = start;
    }
    if (path.endsWith("moves")) {
      const cmd = await r.json();
      if (cmd.action === "move" && cmd.uci === "e2e4")
        game = {
          ...start,
          turn: "b",
          revision: 1,
          history: [{ uci: cmd.uci, san: "e4" }],
          legal: ["e7e5"],
        };
      if (cmd.action === "resign")
        game = {
          ...start,
          result: "1-0",
          reason: "Resignation",
          revision: 2,
          legal: [],
        };
    }
    return Response.json(game ?? {});
  });
  mount();
  await click("Create an account");
  fireEvent.change(screen.getByLabelText("Username"), {
    target: { value: "example" },
  });
  fireEvent.change(screen.getByLabelText("Password"), {
    target: { value: "practice-password" },
  });
  await click("Create account");
  await click("Practice both sides");
  await screen.findByText("White to move");
  await click("↻ Flip board");
  fireEvent.click(square("e2"));
  fireEvent.click(square("e5"));
  await screen.findByText(/Illegal move/);
  fireEvent.click(square("e2"));
  fireEvent.click(square("e4"));
  await screen.findByText("Black to move");
  await click("Resign");
  fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
  await click("Resign");
  await click("Confirm resignation");
  await screen.findByText(/White wins · Resignation/);
  await click("Settings");
  await click("Save settings");
  await click("View last board");
  await waitFor(() => expect(saved).toBe(true));
  await screen.findByText(/White wins · Resignation/);
  await click("Sign out");
  await screen.findByText("Create an account");
  expect(screen.queryByText(/White wins · Resignation/)).toBeNull();
});

it("handles an outage, retries and recovers from a stale board", async () => {
  let offline = true;
  let stale = false;
  vi.stubGlobal("fetch", async (r: Request) => {
    if (offline) throw new Error();
    if (r.url.endsWith("session")) return Response.json(user);
    if (r.url.endsWith("games")) return Response.json([start]);
    if (r.url.endsWith("moves")) {
      stale = true;
      return Response.json({}, { status: 409 });
    }
    return Response.json(
      stale ? { ...start, revision: 1, turn: "b", canClaim: true } : start,
    );
  });
  mount();
  await screen.findByText(/Connection unavailable/);
  offline = false;
  await click("Retry");
  await click("Resume my board");
  await screen.findByText("White to move");
  fireEvent.click(square("e2"));
  fireEvent.click(square("e4"));
  await screen.findByText(/saved position changed/);
  await screen.findByText("Black to move");
  await click("Claim draw");
});
it("selects only a server-provided promotion with keyboard and pointer", () => {
  const move = vi.fn();
  const game: BoardState = {
    ...start,
    fen: "4k3/P7/8/8/8/8/8/4K3 w - - 0 1",
    legal: ["a7a8q", "a7a8n"],
  };
  render(<Board game={game} flipped={false} move={move} busy={false} />);
  fireEvent.click(square("a7"));
  fireEvent.keyDown(square("a7"), { key: "ArrowUp" });
  expect(document.activeElement).toBe(square("a8"));
  fireEvent.click(square("a8"));
  fireEvent.click(screen.getByText("knight"));
  expect(move).toHaveBeenCalledWith("a7a8n");
  fireEvent.keyDown(square("a8"), { key: "Escape" });
  fireEvent.click(square("a7"));
  fireEvent.click(square("a7"));
  fireEvent.click(square("b8"));
  document.elementFromPoint = () => square("a8");
  fireEvent.pointerDown(square("a7"));
  fireEvent.pointerUp(square("a8"));
  fireEvent.click(screen.getByText("Cancel"));
  expect(move).toHaveBeenCalledTimes(1);
});
it("rejects malformed boards and presents errors without internal details", () => {
  expect(board.safeParse({ ...start, turn: "?" }).success).toBe(false);
  for (const status of [400, 401, 403, 404, 409, 422, 429, 500])
    expect(message(new RequestError(status))).toBeTruthy();
});

it("imports a file and resumes from a progress snapshot after a gap", async () => {
  const progress = {
    id: "saved",
    sequence: 1,
    state: "queued",
    done: 0,
    revision: 2,
    color: "b",
  };
  const line = {
    depth: 10,
    stable: true,
    cp: 14,
    pv: ["e2e4"],
    bound: "exact",
    nodes: 12000,
  };
  const first = {
    id: "source/1",
    ply: 1,
    move: { uci: "e2e4", san: "e4" },
    fen: start.fen,
    critical: false,
    profile: "screen",
    loss: 0,
    played: line,
    candidate: line,
    verified: false,
    avoidsMate: false,
    features: [],
  };
  const second = {
    ...first,
    id: "source/2",
    ply: 2,
    critical: true,
    verified: true,
    avoidsMate: true,
    move: { uci: "e7e5", san: "e5" },
    played: { ...line, pv: ["e7e5"], cp: undefined, mate: 1, stable: false },
    features: [
      {
        id: "f",
        confidence: "tentative",
        kind: "fork",
        squares: ["d4"],
        pieces: ["N"],
      },
    ],
  };
  let complete = false,
    reads = 0,
    uploaded = false;
  const closed = vi.fn();
  let receive: (event: MessageEvent) => void = () => {};
  vi.stubGlobal(
    "EventSource",
    class {
      set onmessage(f: (event: MessageEvent) => void) {
        receive = f;
      }
      close = closed;
    },
  );
  vi.stubGlobal("fetch", async (r: Request) => {
    if (r.url.endsWith("/session")) return Response.json(user);
    if (r.url.endsWith("/games") || r.url.endsWith("/matches"))
      return Response.json([]);
    if (r.url.endsWith("/imports")) {
      expect(await r.json()).toMatchObject({
        pgn: "example",
        learner: "example",
        rights: true,
      });
      uploaded = true;
      return Response.json([
        { ordinal: 1, game: "saved", status: "accepted" },
        { ordinal: 2, status: "unknown_player" },
      ]);
    }
    if (r.url.endsWith("/library"))
      return Response.json(
        uploaded
          ? [{ ...progress, white: "A", black: "B", result: "1-0" }]
          : [],
      );
    if (r.url.includes("/today?")) return Response.json([]);
    reads++;
    return Response.json(
      complete
        ? {
            ...progress,
            sequence: 3,
            state: "complete",
            done: 2,
            moments: [first, second],
          }
        : { ...progress, moments: [] },
    );
  });
  mount();
  await click("Games");
  await screen.findByText(/Import a game/);
  const file = screen.getByLabelText("Open PGN file");
  fireEvent.change(file, { target: { files: [{ size: 1048577 }] } });
  await screen.findByRole("alert");
  fireEvent.change(file, {
    target: { files: [{ size: 10, text: async () => "example" }] },
  });
  await waitFor(() =>
    expect(screen.getByLabelText("PGN text")).toHaveProperty(
      "value",
      "example",
    ),
  );
  fireEvent.click(screen.getByRole("checkbox"));
  await click("Import PGN");
  await screen.findByText(/Enter the name next to White/);
  await screen.findByText("A vs B");
  await click("Open game");
  await screen.findByText(/Analysis queued/);
  const emit = (sequence: number, id = "saved") =>
    receive(
      new MessageEvent("message", {
        data: JSON.stringify({
          version: 1,
          type: "progress",
          resource_id: id,
          sequence,
          payload: { ...progress, sequence },
        }),
      }),
    );
  emit(1);
  emit(2, "other");
  expect(reads).toEqual(1);
  complete = true;
  emit(3);
  emit(3);
  await click("Full analysis");
  await screen.findByText("Verified alternative");
  expect(reads).toEqual(2);
  expect(closed).toHaveBeenCalled();
  await click("Flip board");
  await click("Previous");
  await screen.findByText("Before 1. e4");
  await click("Next");
  await click("e4");
  await screen.findByText("Move review");
});

it("predicts, previews a saved variation and manages a private note", async () => {
  const state = {
    revision: 0,
    ply: 1,
    evidence: ["one", "two"],
    fen: start.fen,
    turn: "w",
    legal: start.legal,
    state: "complete",
    source: "saved",
    text: "Choose a prediction",
    prediction: "",
    assistance: 0,
  };
  let display: unknown;
  let note: unknown;
  let receive: (event: MessageEvent) => void = () => {};
  vi.stubGlobal(
    "EventSource",
    class {
      set onmessage(f: (event: MessageEvent) => void) {
        receive = f;
      }
      close() {}
    },
  );
  vi.stubGlobal("fetch", async (r: Request) => {
    if (r.url.endsWith("/session")) return Response.json(user);
    if (r.url.endsWith("/games") || r.url.endsWith("/matches"))
      return Response.json([]);
    if (r.url.endsWith("/library"))
      return Response.json([
        {
          id: "game",
          white: "Learner",
          black: "Opponent",
          revision: 2,
          state: "complete",
          sequence: 3,
          done: 2,
          color: "w",
          result: "1-0",
        },
      ]);
    if (r.url.endsWith("/memory")) {
      if (r.method === "PUT") {
        const body = await r.json();
        note = { ...body, revision: body.revision + 1 };
        return Response.json({});
      }
      return Response.json(note ? [note] : []);
    }
    if (r.url.endsWith("/messages")) {
      const body = await r.json();
      state.revision++;
      state.ply = body.ply;
      if (body.prediction) state.prediction = body.prediction;
      if (body.objective === "compare") {
        display = {
          kind: "show_variation",
          evidence: "one",
          revision: 0,
          moves: ["d2d4"],
          positions: [start.fen],
        };
        state.state = "pending";
      } else {
        display = undefined;
        state.text = body.objective + " received";
      }
      return Response.json({ game: "game", revision: state.revision });
    }
    return Response.json({
      ...state,
      display,
      practice: display ? "king-safety" : undefined,
    });
  });
  mount();
  await click("Games");
  await click("Guided review");
  await screen.findByText("Choose a prediction");
  fireEvent.click(square("e2"));
  fireEvent.click(square("e4"));
  await screen.findByText("Your prediction · e2e4");
  await click("Compare");
  await screen.findByText("Preparing your review…");
  state.state = "complete";
  state.text = "Compare these moves";
  receive(
    new MessageEvent("message", {
      data: JSON.stringify({
        version: 1,
        resource_id: "game",
        message_id: "m",
        revision: 2,
        board_revision: 0,
        sequence: 8,
        type: "end",
      }),
    }),
  );
  await screen.findByText("Compare these moves");
  expect(screen.getByText("Practice this idea").getAttribute("href")).toBe(
    "/academy?practice=king-safety&source=one",
  );
  await click("d2d4");
  await screen.findByText("Preview");
  await click("Start");
  await click("My notes");
  fireEvent.change(screen.getByLabelText("Entry type"), {
    target: { value: "summary" },
  });
  fireEvent.change(screen.getByLabelText("Private note"), {
    target: { value: "Look for forcing moves." },
  });
  await click("Save note");
  await screen.findByText("Note saved");
  await click("Delete note");
  await screen.findByText("Note deleted");
  for (const [label, objective] of [
    ["Hint", "hint"],
    ["Show what happened", "reveal"],
    ["Explain", "explain"],
    ["Is it the only move?", "verify"],
    ["Next", "question"],
  ]) {
    await click(label);
    await screen.findByText(objective + " received");
  }
  await click("Previous");
  await screen.findByText("White’s first move");
});

it("offers an optional diagnostic and completes a lesson with help", async () => {
  const position = { ...start, objective: "Choose a central move" };
  const sample = {
    concept: "king-safety",
    control: "exercise",
    sources: ["exercise/1/king-safety/4"],
    last: "2026-03-01T10:00:00Z",
    score: 100,
    samples: 1,
    misses: 0,
    assisted: 0,
    independent: 0,
    independentCorrect: 0,
    delayed: 1,
    delayedCorrect: 1,
    confidence: "low",
    mastery: false,
  };
  const profile = {
    policy: "skills-v1",
    available: true,
    skills: [
      sample,
      {
        ...sample,
        control: "300+0",
        sources: ["match/demo/sf19-v1/2", "sample/sf19-v1/5"],
        observations: [
          {
            id: "match/demo/sf19-v1/2",
            at: sample.last,
            mode: "independent",
            success: true,
            delayed: false,
          },
          {
            id: "sample/sf19-v1/5",
            at: sample.last,
            mode: "import",
            success: false,
            delayed: false,
          },
        ],
        samples: 2,
        delayed: 0,
        delayedCorrect: 0,
        independent: 1,
        independentCorrect: 1,
      },
    ],
  };
  const steps = [
    "explain",
    "demonstrate",
    "predict",
    "move",
    "compare",
    "complete",
  ];
  let done = false;
  let saved = false;
  let drill = 0;
  let hints = 0;
  let revision = 0;
  let i = 0;
  const course = {
    revision: 1,
    goal: "",
    budget: 15,
    minutes: 3,
    policy: "course-v1",
    baseline: profile,
    items: [
      {
        concept: "open-white",
        version: 1,
        objective: position.objective,
        minutes: 3,
        reason: "starter",
        evidence: [],
      },
    ],
  };
  vi.stubGlobal("fetch", async (r: Request) => {
    const path = new URL(r.url).pathname;
    if (path.endsWith("session")) return Response.json(user);
    if (path.endsWith("games")) return Response.json([]);
    if (path.endsWith("skills"))
      return Response.json(
        done ? profile : { ...profile, diagnostic: position },
      );
    if (path.endsWith("diagnostic")) {
      done = true;
      return Response.json({ success: true });
    }
    if (path.endsWith("reviews"))
      return Response.json(
        drill === 3
          ? [
              {
                concept: "open-white",
                ready: true,
                at: "2026-03-01T10:00:00Z",
                policy: "interval-v1",
              },
            ]
          : [],
      );
    if (path.includes("/exercises")) {
      if (r.method === "POST") drill++;
      return drill
        ? Response.json({
            board: position,
            course: 1,
            revision: drill,
            feedback: "Practice step " + drill,
            elapsedMs: 1000,
            success: drill === 3,
            played: drill === 3 ? "e2e4" : undefined,
            hints: drill > 1 ? 1 : 0,
          })
        : Response.json({}, { status: 404 });
    }
    if (path.endsWith("generate")) saved = true;
    if (path.includes("courses/"))
      return saved ? Response.json(course) : Response.json({}, { status: 404 });
    if (path.endsWith("advance")) {
      const body = await r.json();
      expect(body.revision).toBe(revision++);
      if (body.action === "hint") hints++;
      else i++;
    }
    return Response.json({
      course: 1,
      revision,
      index: i === 5 ? 1 : 0,
      step: steps[i],
      text: "Stage " + steps[i],
      prediction: i >= 3 ? "e2e4" : "",
      played: "",
      hints,
      board: i === 5 ? undefined : { ...position, revision },
    });
  });
  mount();
  await click("Progress");
  await screen.findByText(
    /Unaided recall after at least 24 hours · 1\/1 correct/,
  );
  await click("See evidence (2)");
  await screen.findByText(/allowed a checkmate/);
  expect(screen.getByText("Match move 1").getAttribute("href")).toBe(
    "/arena/demo?ply=2",
  );
  expect(screen.getByText("White move 3").getAttribute("href")).toBe(
    "/review/sample?ply=5",
  );
  await click("See review queue");
  await click("Try one position");
  await click("Skip for now");
  await click("Try one position");
  const move = () => {
    fireEvent.click(square("e2"));
    fireEvent.click(square("e4"));
  };
  move();
  await screen.findByText("Objective met.");
  await click("Create my plan");
  await click("Continue");
  await screen.findByText("Stage demonstrate");
  await waitFor(() =>
    expect(screen.getByText("Continue").hasAttribute("disabled")).toBe(false),
  );
  await click("Continue");
  await screen.findByText("Stage predict");
  await click("Hint (0/2)");
  await screen.findByText("Hint (1/2)");
  move();
  await screen.findByText("Stage move");
  move();
  await click("Finish lesson");
  await screen.findByText("Course complete");
  expect(hints).toBe(1);
  await screen.findByText("Play out this opening");
  await click("Practice this idea");
  await click("Start exercise");
  await click("Practice hint (0/2)");
  await screen.findByText("Practice step 2");
  move();
  await screen.findByText("Try again");
  await screen.findByText("Due now");
  await screen.findByText(/Next review ·/);
  expect(screen.getByText(/Next review ·/).textContent).toContain("(UTC)");
  await click("Close practice");
  await click("Open practice");
  await screen.findByText("Try again");
});

it("starts a timed match and renders authoritative socket revisions", async () => {
  const state = {
    color: "w",
    mode: "guided",
    difficulty: "easy",
    seconds: 300,
    board: start,
    whiteMs: 300000,
    blackMs: 300000,
    suspended: false,
    stamp: Date.now(),
  };
  vi.stubGlobal("fetch", async (r: Request) => {
    const path = new URL(r.url).pathname;
    if (path.endsWith("session")) return Response.json(user);
    if (path.endsWith("games")) return Response.json([]);
    if (path.endsWith("current")) return Response.json({}, { status: 404 });
    if (path.includes("/simulations")) {
      if (r.method === "POST")
        expect(await r.json()).toMatchObject({
          match: "practice",
          ply: 0,
          revision: 3,
        });
      return Response.json({
        board: start,
        original: "g2g4",
        root: "practice",
        parent: "",
        children: [],
        hypothetical: true,
      });
    }
    if (path.endsWith("/report"))
      return Response.json({
        policy: "match-v1",
        result: "0-1",
        proposed: "king-safety",
        findings: [
          {
            ply: 1,
            played: "g2g4",
            candidate: "e2e4",
            evidence: "move",
            grade: { concept: "king-safety", success: false, mode: "assisted" },
          },
        ],
      });
    return Response.json(state);
  });
  let sent = 0;
  class MockSocket {
    static OPEN = 1;
    readyState = 1;
    onmessage?: (event: { data: string }) => void;
    constructor() {
      queueMicrotask(() => this.frame(0));
    }
    frame(revision: number) {
      const b = {
        ...start,
        revision,
        ...(revision === 3 ? { result: "0-1", reason: "Resignation" } : {}),
      };
      this.onmessage?.({
        data: JSON.stringify({
          version: 1,
          sequence: revision + 1,
          serverTime: Date.now(),
          state: { ...state, board: b },
          rejected: false,
        }),
      });
    }
    send(raw: string) {
      sent++;
      const cmd = JSON.parse(raw);
      expect(cmd.revision).toBe(sent === 1 ? 0 : 2);
      queueMicrotask(() => {
        this.frame(sent === 1 ? 2 : 3);
        this.frame(0);
      });
    }
    close() {}
  }
  vi.stubGlobal("WebSocket", MockSocket);
  mount();
  await click("Play the computer");
  await click("Confirm and start match");
  await screen.findByText("Your turn");
  fireEvent.click(square("e2"));
  fireEvent.click(square("e4"));
  await click("Resign match");
  await click("Keep playing");
  await click("Resign match");
  await click("Confirm resignation");
  await screen.findByText("Result · 0-1");
  await screen.findByText("Post-game review");
  expect(sent).toBe(2);
  await click("Play from here");
  await screen.findByText("Hypothetical play");
  await screen.findByText("Play this position");
});

it.each(["error", "stall"])(
  "shows a safe connection ID on socket %s",
  async (failure) => {
    const timers = vi.spyOn(window, "setTimeout");
    const marker = "never-include-this-secret";
    const calls: unknown[][] = [];
    const info = vi.spyOn(console, "info").mockImplementation((...args) => {
      calls.push(args);
    });
    const warn = vi.spyOn(console, "warn").mockImplementation((...args) => {
      calls.push(args);
    });
    try {
      vi.stubGlobal("fetch", async (r: Request) => {
        const path = new URL(r.url).pathname;
        if (path.endsWith("session"))
          return Response.json({ ...user, csrf: marker });
        if (path.endsWith("games")) return Response.json([]);
        return Response.json({
          color: "w",
          mode: "guided",
          difficulty: "easy",
          seconds: 300,
          board: start,
          whiteMs: 300000,
          blackMs: 300000,
          suspended: false,
          stamp: Date.now(),
        });
      });
      let ref = "";
      class FailedSocket {
        onclose?: (event: { code: number }) => void;
        onerror?: () => void;
        constructor(url: URL) {
          ref = url.searchParams.get("attempt") ?? "";
          expect(url.toString()).not.toContain(marker);
          if (failure === "stall") return;
          queueMicrotask(() => {
            this.onerror?.();
            this.onclose?.({ code: 1006 });
          });
        }
        close() {}
      }
      vi.stubGlobal("WebSocket", FailedSocket);
      mount();
      await click("Play the computer");
      await click("Resume match");
      if (failure === "stall") {
        await screen.findByText("Connecting to the arena…");
        const deadline = timers.mock.calls.find(
          ([, delay]) => delay === 10000,
        )?.[0];
        if (typeof deadline !== "function") throw Error("No snapshot watchdog");
        act(() => {
          deadline();
        });
      }
      await screen.findByText("Reconnect now");
      expect(ref).toMatch(/^[a-f0-9-]{36}$/);
      expect(screen.getByText(ref)).toBeTruthy();
      expect(JSON.stringify(calls)).not.toContain(marker);
      expect(JSON.stringify(calls)).not.toContain(start.fen);
      expect(calls.map((c) => c[0])).toEqual(
        expect.arrayContaining([
          "arena.connect",
          ...(failure === "stall"
            ? ["arena.snapshot_timeout"]
            : ["arena.error", "arena.closed"]),
          "arena.retry",
        ]),
      );
    } finally {
      timers.mockRestore();
      info.mockRestore();
      warn.mockRestore();
    }
  },
);

it("filters marked decisions and retries a failed job at its last sequence", async () => {
  const entry = {
    id: "saved",
    revision: 4,
    sequence: 6,
    done: 4,
    color: "w",
    white: "Learner",
    black: "Opponent",
    state: "complete",
    result: "0-1",
    cursor: 3,
    focus: 3,
    marked: [3],
    topics: ["king safety"],
  };
  let retried = false;
  vi.stubGlobal("fetch", async (r: Request) => {
    const path = new URL(r.url).pathname;
    if (path.endsWith("session")) return Response.json(user);
    if (path.endsWith("games")) return Response.json([]);
    if (path.endsWith("retry")) {
      expect(await r.json()).toMatchObject({ revision: 7 });
      retried = true;
      return Response.json({});
    }
    return Response.json([
      entry,
      ...Array.from({ length: 48 }, (_, i) => ({
        ...entry,
        id: "sample-" + i,
        white: "Sample " + i,
        marked: [],
        topics: [],
        cursor: 0,
        color: "w",
        result: "1/2-1/2",
      })),
      {
        ...entry,
        id: "failed",
        color: "b",
        white: "Other",
        result: "1-0",
        done: 1,
        sequence: 7,
        state: retried ? "running" : "failed",
        marked: [],
        topics: [],
      },
    ]);
  });
  mount();
  await click("Games");
  expect(
    (await screen.findByText("My notes · White move 2")).getAttribute("href"),
  ).toBe("/guided/saved?ply=3&notes=1");
  const choose = (label: string, value: string) =>
    fireEvent.change(screen.getByLabelText(label), { target: { value } });
  expect(screen.getAllByText(/^Sample \d+ vs/)).toHaveLength(48);
  choose("My side", "b");
  expect(screen.queryByText("Resume guided review")).toBeNull();
  choose("Note topic", "king safety");
  await screen.findByText(/No matches/);
  choose("My side", "");
  choose("Result", "0-1");
  await screen.findByText("Resume guided review");
  choose("Result", "");
  choose("Note topic", "");
  await click("Retry analysis");
  await screen.findByText(/Analyzing your game/);
  expect(retried).toBe(true);
});

it("changes the session budget and resets an unscored example", async () => {
  const position = {
    ...start,
    id: "open-white",
    revision: 1,
    objective: "Choose a central move",
  };
  const requests: string[] = [];
  vi.stubGlobal("fetch", async (r: Request) => {
    const url = new URL(r.url);
    if (url.pathname.endsWith("/session")) return Response.json(user);
    if (url.pathname.endsWith("/today"))
      return Response.json([
        {
          kind: "example",
          title: position.objective,
          id: position.id,
          minutes: 3,
          ply: 0,
        },
      ]);
    if (url.pathname.endsWith("/examples/open-white")) {
      if (r.method === "POST") {
        requests.push(r.url);
        expect(await r.json()).toEqual({ revision: 1, uci: "e2e4" });
      }
      return Response.json({
        board: position,
        feedback: r.method === "GET" ? "" : "Objective met.",
      });
    }
    return Response.json([]);
  });
  mount();
  await screen.findByText("Try an example");
  fireEvent.change(screen.getByLabelText("Time for this session"), {
    target: { value: "5" },
  });
  await click("Try an example");
  await screen.findByText(/White to move/);
  fireEvent.click(square("e2"));
  fireEvent.click(square("e4"));
  await screen.findByText("Objective met.");
  await click("Reset example");
  await screen.findByText(/White to move/);
  expect(requests).toHaveLength(1);
});

it("waits for confirmation before replacing a plan for a selected game", async () => {
  const source = "game/sf19-v1/3";
  const profile = { skills: [], available: true, policy: "skills-v1" };
  let plan = {
    revision: 1,
    policy: "course-v1",
    budget: 10,
    minutes: 5,
    goal: "",
    baseline: profile,
    items: [
      {
        concept: "king-safety",
        objective: "Protect the king",
        minutes: 5,
        reason: "review",
        evidence: ["other/sf19-v1/5"],
        version: 1,
      },
    ],
  };
  vi.stubGlobal("fetch", async (r: Request) => {
    const path = new URL(r.url).pathname;
    if (path.endsWith("session")) return Response.json(user);
    if (path.endsWith("skills")) return Response.json(profile);
    if (path.endsWith("generate")) {
      expect(await r.json()).toMatchObject({
        revision: 1,
        confirm: true,
        source,
      });
      plan = {
        ...plan,
        revision: 2,
        items: [{ ...plan.items[0], evidence: [source] }],
      };
    }
    if (path.includes("/courses/")) return Response.json(plan);
    if (path.includes("/exercises/")) return Response.json({}, { status: 404 });
    return Response.json([]);
  });
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={client}>
      <MemoryRouter
        initialEntries={[
          "/academy?practice=king-safety&source=" + encodeURIComponent(source),
        ]}
      >
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  await screen.findByText(/This position is outside/);
  expect(screen.queryByText("Start exercise")).toBeNull();
  await click("Confirm replacement plan");
  await screen.findByText("Start exercise");
  expect(plan.revision).toBe(2);
});

it("reopens a repeated opening without revealing the played move", async () => {
  vi.stubGlobal("fetch", async (r: Request) => {
    if (r.url.endsWith("/session")) return Response.json(user);
    if (r.url.endsWith("/openings"))
      return Response.json([
        { game: "demo", line: "e4 c5 Nf3", count: 3, ply: 4 },
      ]);
    return Response.json([]);
  });
  mount();
  await click("Practice");
  const line = await screen.findByText("After e4 c5 Nf3");
  expect(line.closest("a")?.getAttribute("href")).toBe("/guided/demo?ply=4");
  await screen.findByText("3 games · Black to move");
});

it("recovers a terminal result when reconnecting after resignation", async () => {
  const terminal = {
    color: "w",
    mode: "guided",
    difficulty: "easy",
    seconds: 300,
    whiteMs: 300000,
    blackMs: 300000,
    stamp: Date.now(),
    suspended: false,
    board: { ...start, revision: 1, result: "0-1", reason: "Resignation" },
  };
  vi.stubGlobal("fetch", async (r: Request) => {
    const path = new URL(r.url).pathname;
    if (path.endsWith("session")) return Response.json(user);
    if (path.endsWith("/matches/practice")) return Response.json(terminal);
    if (path.endsWith("/report")) return Response.json({}, { status: 404 });
    return Response.json([]);
  });
  vi.stubGlobal(
    "WebSocket",
    class {
      onclose?: (event: { code: number }) => void;
      constructor() {
        queueMicrotask(() => this.onclose?.({ code: 1006 }));
      }
      close() {}
    },
  );
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={["/arena/practice"]}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  await screen.findByText("Result · 0-1");
  expect(screen.queryByText("Reconnect now")).toBeNull();
  expect(screen.queryByText("Resign match")).toBeNull();
});

it("imports from enabled sources with fresh permission and preserves the PGN draft", async () => {
  const calls: unknown[] = [];
  vi.stubGlobal("fetch", async (r: Request) => {
    if (r.url.endsWith("/session"))
      return Response.json({
        ...user,
        onlineImports: true,
        chessComSync: false,
      });
    if (r.url.endsWith("/imports/online")) {
      calls.push(await r.json());
      if (calls.length === 1)
        return Response.json(
          { code: "source_throttled", requestId: "1" },
          { status: 429 },
        );
      if (calls.length === 2)
        return Response.json([{ ordinal: 1, game: "a", status: "duplicate" }]);
      return Response.json([]);
    }
    return Response.json([]);
  });
  mount();
  await click("Games");
  const source = await screen.findByLabelText("Game source");
  expect(screen.getByRole("option", { name: /Chess.com/ })).toHaveProperty(
    "disabled",
    false,
  );
  fireEvent.change(screen.getByLabelText("PGN text"), {
    target: { value: "my draft" },
  });
  fireEvent.click(screen.getByRole("checkbox"));
  fireEvent.change(source, { target: { value: "lichess" } });
  expect(screen.getByRole("checkbox")).toHaveProperty("checked", false);
  fireEvent.change(screen.getByLabelText("Lichess username"), {
    target: { value: "Player_1" },
  });
  fireEvent.click(screen.getByRole("checkbox"));
  await click("Import from Lichess");
  await screen.findByText(/limiting requests/);
  expect(calls[0]).toMatchObject({
    source: "lichess",
    learner: "Player_1",
    limit: 10,
    rights: true,
  });
  expect(calls[0]).not.toHaveProperty("pgn");
  await click("Import from Lichess");
  await screen.findByText(/Already saved/);
  fireEvent.change(source, { target: { value: "classic" } });
  fireEvent.change(screen.getByLabelText("Your name in the PGN"), {
    target: { value: "Player" },
  });
  fireEvent.change(screen.getByPlaceholderText("username/game-slug"), {
    target: { value: "learner/game-1" },
  });
  fireEvent.click(screen.getByRole("checkbox"));
  await click("Import from Classic Chess");
  await screen.findByText(/No completed games/);
  expect(calls[2]).toMatchObject({
    source: "classic",
    learner: "Player",
    game: "learner/game-1",
    rights: true,
  });
  fireEvent.change(source, { target: { value: "pgn" } });
  expect(screen.getByLabelText("PGN text")).toHaveProperty("value", "my draft");
});

it("offers monthly Chess.com sync with online imports", async () => {
  let body: unknown;
  vi.stubGlobal("fetch", async (r: Request) => {
    if (r.url.endsWith("/session"))
      return Response.json({
        ...user,
        onlineImports: true,
        chessComSync: false,
      });
    if (r.url.endsWith("/imports/online")) body = await r.json();
    return Response.json([]);
  });
  mount();
  await click("Games");
  fireEvent.change(await screen.findByLabelText("Game source"), {
    target: { value: "chesscom" },
  });
  fireEvent.change(screen.getByLabelText("Chess.com username"), {
    target: { value: "Learner" },
  });
  fireEvent.change(screen.getByLabelText("Archive month"), {
    target: { value: "2026-03" },
  });
  fireEvent.click(screen.getByRole("checkbox"));
  await click("Sync Chess.com");
  await screen.findByText(/No completed games/);
  expect(body).toMatchObject({
    source: "chesscom",
    learner: "Learner",
    month: "2026-03",
    page: 1,
    rights: true,
  });
});
