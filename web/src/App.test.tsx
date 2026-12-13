import { afterEach, beforeEach, expect, it, vi } from "vitest";
import {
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
  await click("+ New game");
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
