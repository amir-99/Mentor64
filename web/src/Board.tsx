import { useEffect, useRef, useState } from "react";
import type { KeyboardEvent } from "react";
import type { BoardState } from "./api";
import { Piece } from "./Piece";

const files = "abcdefgh";
const squares = Array.from(
  { length: 64 },
  (_, i) => files[i % 8] + (8 - Math.floor(i / 8)),
);
const names: Record<string, string> = {
  k: "king",
  q: "queen",
  b: "bishop",
  r: "rook",
  n: "knight",
  p: "pawn",
};
export function pieces(fen: string) {
  return fen
    .split(" ")[0]
    .replaceAll("/", "")
    .replace(/[1-8]/g, (n) => " ".repeat(Number(n)));
}
export function Board({
  game,
  flipped,
  busy,
  move,
  readOnly = false,
}: {
  game: Pick<BoardState, "revision" | "fen" | "legal" | "history"> &
    Partial<Pick<BoardState, "result">>;
  readOnly?: boolean;
  flipped: boolean;
  busy: boolean;
  move: (uci: string) => void;
}) {
  const [from, select] = useState("");
  const [note, announce] = useState("");
  const [promotion, promote] = useState<string[]>([]);
  const [focus, setFocus] = useState("e2");
  const drag = useRef("");
  const suppress = useRef(false);
  const dialog = useRef<HTMLDialogElement>(null);
  const grid = useRef<HTMLDivElement>(null);
  useEffect(() => {
    select("");
    announce("");
    dialog.current?.close();
  }, [game.revision]);
  const order = flipped ? [...squares].reverse() : squares;
  const layout = pieces(game.fen);
  const last = game.history.at(-1)?.uci;
  const destinations = game.legal.filter((m) => from && m.startsWith(from));
  function choose(sq: string, source = from) {
    if (readOnly || busy || game.result !== "*") return;
    announce("");
    if (source === sq) {
      select("");
      return;
    }
    const options = game.legal.filter(
      (m) => source && m.startsWith(source + sq),
    );
    if (options.length > 1) {
      promote(options);
      dialog.current?.showModal();
    } else if (options.length === 1) {
      select("");
      move(options[0]);
    } else if (game.legal.some((m) => m.startsWith(sq))) {
      select(sq);
      announce(sq + " selected");
    } else {
      select("");
      announce(
        source
          ? "Illegal move. Select a piece again."
          : "Select a piece that can move.",
      );
    }
  }
  function key(e: KeyboardEvent, i: number) {
    if (e.key === "Escape") {
      select("");
      announce("");
      return;
    }
    const offset: Record<string, number> = {
      ArrowLeft: -1,
      ArrowRight: 1,
      ArrowUp: -8,
      ArrowDown: 8,
    };
    const d = offset[e.key];
    if (!d) return;
    e.preventDefault();
    if ((d === 1 && i % 8 === 7) || (d === -1 && i % 8 === 0)) return;
    grid.current?.querySelectorAll("button")[i + d]?.focus();
  }
  return (
    <>
      <div
        className="board"
        ref={grid}
        role="group"
        aria-label={
          readOnly
            ? "Review board. Use arrow keys to inspect squares."
            : "Chessboard. Arrow keys move focus. Enter selects a square."
        }
      >
        {order.map((sq, i) => {
          const piece = layout[squares.indexOf(sq)]?.trim();
          const label = piece
            ? (piece === piece.toLowerCase() ? "Black " : "White ") +
              names[piece.toLowerCase()]
            : "empty";
          const legal = destinations.some((m) => m.slice(2, 4) === sq);
          const recent = last?.slice(0, 2) === sq || last?.slice(2, 4) === sq;
          return (
            <button
              key={sq}
              data-square={sq}
              aria-label={
                sq + " " + label + (legal ? ", legal destination" : "")
              }
              tabIndex={focus === sq ? 0 : -1}
              aria-pressed={from === sq}
              aria-disabled={busy}
              onFocus={() => setFocus(sq)}
              onKeyDown={(e) => key(e, i)}
              className={[
                "square",
                (i + Math.floor(i / 8)) % 2 ? "dark" : "light",
                recent ? "recent" : "",
                legal ? "legal" : "",
              ].join(" ")}
              onPointerDown={() => {
                suppress.current = false;
                drag.current = sq;
              }}
              onPointerUp={(e) => {
                const target = document
                  .elementFromPoint(e.clientX, e.clientY)
                  ?.closest("button")?.dataset.square;
                if (target && target !== drag.current && drag.current) {
                  suppress.current = true;
                  choose(target, drag.current);
                }
                drag.current = "";
              }}
              onPointerCancel={() => {
                drag.current = "";
              }}
              onClick={(e) => {
                if (!suppress.current || e.detail === 0) choose(sq);
                suppress.current = false;
              }}
            >
              {i % 8 === 0 && (
                <small aria-hidden="true" className="rank" data-label={sq[1]} />
              )}
              {i >= 56 && (
                <small aria-hidden="true" className="file" data-label={sq[0]} />
              )}
              {piece && <Piece code={piece} />}
            </button>
          );
        })}
      </div>
      <div role="status" className="note">
        {readOnly
          ? "Use the timeline to review a position."
          : note ||
            "Select two squares or drag a piece. Use arrow keys and Enter to play."}
      </div>
      <dialog
        ref={dialog}
        aria-label="Promote pawn"
        onClose={() => {
          select("");
          promote([]);
        }}
      >
        <h2>Promote pawn</h2>
        {promotion.map((m) => (
          <button
            key={m}
            onClick={() => {
              dialog.current?.close();
              move(m);
            }}
          >
            {names[m[4]]}
          </button>
        ))}
        <button onClick={() => dialog.current?.close()}>Cancel</button>
      </dialog>
    </>
  );
}
