# Imported lesson review guide

[Academy checks](academy.md#41-catalog) · [Lesson catalog](../../content/catalog.json) · [Opening lines](#opening-lines) · [Curriculum examples](#curriculum-examples) · [Mate in one](#mate-in-one)

These 60 published lessons cover 28 decisions for White and 32 for Black. To try one now, open a fresh **Practice both sides** board and play the setup column from left to right. Read the linked lesson, choose a move and compare it with the example. Practice saves the board as usual. The Academy also uses these lessons when building a personalized plan. See the [approval record](academy.md#41-catalog).

## Sources and conversion

| Collection | Selection and terms | Conversion |
| --- | --- | --- |
| [Lichess chess openings](https://github.com/lichess-org/chess-openings/tree/48a8c0e733facfdc9a3723fe882e51ec28014074) | 30 lines from ECO volumes A–E, [CC0 1.0](https://github.com/lichess-org/chess-openings/blob/48a8c0e733facfdc9a3723fe882e51ec28014074/COPYING.txt) | Match the ECO code and full line in the TSV. Replay the PGN, save the preceding moves as history and ask for the last move. |
| [Chess Local Learning by Ragnar Pitla](https://github.com/RagnarPitla/chess-local-learning/blob/fe12ac591edfe3e96c4306c7f9848fad9c7d405c/public/data/lessons-data.js) | First position of four fundamentals lessons and all 14 opening lessons, [MIT notice](../../content/chess-local-learning.LICENSE) | Read the lesson array as data. Reconstruct the position, match the side to move and convert the SAN answer to UCI. The early queen attack uses the immediate mate prevention rule. |
| [Lichess puzzle database](https://database.lichess.org/#puzzles) | 12 opening mates from the 2 December 2026 export, [CC0](https://database.lichess.org/) | Match the case-sensitive puzzle ID and starting FEN. Append the opponent's first UCI move to the history. The second move must give checkmate. |

The puzzle selection used the first 2 MiB of the compressed CSV, SHA-256 `26fac89ca7ba69ccabaa6371b5c0ffc728b7983678760be08613f168c1303de8`. The download changes over time. The table preserves each selected line, including the setup move. No player accounts, game archives or automated downloads are needed at runtime.

The [Go rules](../../internal/chess/game.go) replay every line from the standard start. Reconstructed move orders are teaching examples and can differ from the original games. They preserve the source position, castling rights, legal en passant captures and move counters. Four curriculum positions omit an en passant target after a double pawn advance where no capture is legal. The comparison used the game's normalized position identity and checked both counters separately.

Each Markdown file contains a new explanation and prompt. Difficulty, estimated minutes and prerequisites are local editorial choices. Recall tests the specified line even when several moves are sound. The defense accepts every move that prevents mate on the next turn. Mate tasks accept any immediate checkmate. Review the prose and alternative moves before approving a lesson and its prerequisites.

## Opening lines

| Lesson | Source record | Play to this position | Example |
| --- | --- | --- | --- |
| [Réti Opening](../../content/reti.md) | A09 | `1. Nf3 d5` | `c4` |
| [King's English response to c4](../../content/kings-english.md) | A20 | `1. c4` | `e5` |
| [Dutch Defense](../../content/dutch.md) | A80 | `1. d4` | `f5` |
| [Benoni Defense](../../content/benoni.md) | A56 | `1. d4 Nf6 2. c4` | `c5` |
| [Scandinavian Defense](../../content/scandinavian.md) | B01 | `1. e4` | `d5` |
| [Alekhine Defense](../../content/alekhine.md) | B02 | `1. e4` | `Nf6` |
| [Pirc Defense](../../content/pirc.md) | B07 | `1. e4 d6 2. d4 Nf6 3. Nc3` | `g6` |
| [Caro-Kann Defense](../../content/caro-kann.md) | B12 | `1. e4 c6 2. d4` | `d5` |
| [Sicilian Defense](../../content/sicilian.md) | B20 | `1. e4` | `c5` |
| [Alapin Variation in the Sicilian Defense](../../content/alapin.md) | B22 | `1. e4 c5` | `c3` |
| [Closed Sicilian](../../content/closed-sicilian.md) | B23 | `1. e4 c5` | `Nc3` |
| [Central exchange in the Open Sicilian](../../content/open-sicilian.md) | B50 | `1. e4 c5 2. Nf3 d6 3. d4` | `cxd4` |
| [Dragon Variation in the Sicilian Defense](../../content/dragon.md) | B70 | `1. e4 c5 2. Nf3 d6 3. d4 cxd4 4. Nxd4 Nf6 5. Nc3` | `g6` |
| [Najdorf Variation in the Sicilian Defense](../../content/najdorf.md) | B90 | `1. e4 c5 2. Nf3 d6 3. d4 cxd4 4. Nxd4 Nf6 5. Nc3` | `a6` |
| [French Defense](../../content/french.md) | C00 | `1. e4 e6 2. d4` | `d5` |
| [Winawer Variation in the French Defense](../../content/winawer.md) | C15 | `1. e4 e6 2. d4 d5 3. Nc3` | `Bb4` |
| [Petrov's Defense](../../content/petrov.md) | C42 | `1. e4 e5 2. Nf3` | `Nf6` |
| [Scotch Game](../../content/scotch.md) | C44 | `1. e4 e5 2. Nf3 Nc6` | `d4` |
| [Four Knights Game](../../content/four-knights.md) | C47 | `1. e4 e5 2. Nf3 Nc6 3. Nc3` | `Nf6` |
| [Italian Game](../../content/italian.md) | C50 | `1. e4 e5 2. Nf3 Nc6` | `Bc4` |
| [Giuoco Piano in the Italian Game](../../content/piano.md) | C50 | `1. e4 e5 2. Nf3 Nc6 3. Bc4` | `Bc5` |
| [Ruy Lopez](../../content/ruy-lopez.md) | C60 | `1. e4 e5 2. Nf3 Nc6` | `Bb5` |
| [Morphy Defense in the Ruy Lopez](../../content/morphy.md) | C70 | `1. e4 e5 2. Nf3 Nc6 3. Bb5` | `a6` |
| [Queen's Gambit](../../content/queens-gambit.md) | D06 | `1. d4 d5` | `c4` |
| [Slav Defense](../../content/slav.md) | D10 | `1. d4 d5 2. c4` | `c6` |
| [Queen's Gambit Accepted](../../content/gambit-accepted.md) | D20 | `1. d4 d5 2. c4` | `dxc4` |
| [Queen's Gambit Declined](../../content/gambit-declined.md) | D30 | `1. d4 d5 2. c4` | `e6` |
| [Catalan Opening](../../content/catalan.md) | E00 | `1. d4 Nf6 2. c4 e6` | `g3` |
| [Nimzo-Indian Defense](../../content/nimzo.md) | E20 | `1. d4 Nf6 2. c4 e6 3. Nc3` | `Bb4` |
| [Normal Variation in the King's Indian Defense](../../content/kings-indian.md) | E70 | `1. d4 Nf6 2. c4 g6 3. Nc3 Bg7 4. e4` | `d6` |

## Curriculum examples

| Lesson | Source record | Play to this position | Example |
| --- | --- | --- | --- |
| [Challenge two white pawns in the Nimzo-Indian](../../content/challenge-center.md) | fund-centre-control | `1. d4 Nf6 2. c4 e6 3. Nc3 Bb4 4. e4` | `d5` |
| [Prevent mate on f7 against the early queen](../../content/defend-f7.md) | fund-development | `1. e4 e5 2. Qh5 Nc6 3. Bc4` | `g6` |
| [Win a queen for a knight in the Scotch](../../content/loose-queen.md) | fund-queen-early | `1. e4 e5 2. Nf3 Nc6 3. d4 exd4 4. Qxd4` | `Nxd4` |
| [Open the center after a slow pawn move](../../content/punish-delay.md) | fund-out-of-book | `1. e4 e5 2. Nf3 h6` | `d4` |
| [Prepare the central break in the Italian](../../content/piano-center.md) | open-italian | `1. e4 e5 2. Nf3 Nc6 3. Bc4 Bc5` | `c3` |
| [Keep pressure on c6 in the Ruy Lopez](../../content/lopez-retreat.md) | open-ruy-lopez | `1. e4 e5 2. Nf3 Nc6 3. Bb5 a6` | `Ba4` |
| [Defend e4 in the Open Sicilian](../../content/sicilian-knight.md) | open-sicilian-open | `1. e4 c5 2. Nf3 d6 3. d4 cxd4 4. Nxd4 Nf6` | `Nc3` |
| [Gain kingside space in the Closed Sicilian](../../content/closed-attack.md) | open-sicilian-closed | `1. e4 c5 2. Nc3 Nc6 3. g3 g6 4. Bg2 Bg7 5. d3 d6` | `f4` |
| [Strike back in the Alapin](../../content/alapin-counter.md) | open-sicilian-alapin | `1. e4 c5 2. c3` | `d5` |
| [Build a pawn chain against the Winawer](../../content/french-chain.md) | open-french | `1. e4 e6 2. d4 d5 3. Nc3 Bb4` | `e5` |
| [Protect e4 in the Caro-Kann](../../content/caro-knight.md) | open-caro-kann | `1. e4 c6 2. d4 d5` | `Nc3` |
| [Pin the knight in the Queen's Gambit Declined](../../content/declined-pin.md) | open-qgd | `1. d4 d5 2. c4 e6 3. Nc3 Nf6` | `Bg5` |
| [Control e5 after the Queen's Gambit is accepted](../../content/accepted-development.md) | open-qga | `1. d4 d5 2. c4 dxc4` | `Nf3` |
| [Reinforce d4 against the Slav](../../content/slav-knight.md) | open-slav | `1. d4 d5 2. c4 c6` | `Nf3` |
| [Develop behind the center in the King's Indian](../../content/indian-development.md) | open-kings-indian | `1. d4 Nf6 2. c4 g6 3. Nc3 Bg7 4. e4 d6` | `Nf3` |
| [Prepare a bishop recapture in the Nimzo-Indian](../../content/nimzo-bishop.md) | open-nimzo-indian | `1. d4 Nf6 2. c4 e6 3. Nc3 Bb4` | `e3` |
| [Add pressure on d5 in the English](../../content/english-knight.md) | open-english | `1. c4 e5` | `Nc3` |
| [Develop the London bishop before e3](../../content/london-bishop.md) | open-london | `1. d4 d5` | `Bf4` |

## Mate in one

| Lesson | Source record | Play to this position | Example |
| --- | --- | --- | --- |
| [Mate in one on the exposed e8 diagonal](../../content/mate-barnes.md) | [0IOGk](https://lichess.org/training/0IOGk) | `1. e4 f6 2. Bc4 g5` | `Qh5#` |
| [Mate in one after the g-pawn captures](../../content/mate-bishop.md) | [098RM](https://lichess.org/training/098RM) | `1. e4 f5 2. exf5 g6 3. Be2 gxf5` | `Bh5#` |
| [Mate in one after losing the queen](../../content/mate-queen-bait.md) | [01YNx](https://lichess.org/training/01YNx) | `1. Nf3 d6 2. e4 Bg4 3. Bc4 h6 4. Ne5 Bxd1` | `Bxf7#` |
| [Mate in one against the Bird Opening](../../content/mate-bird.md) | [0GLqN](https://lichess.org/training/0GLqN) | `1. f4 d5 2. Na3 e6 3. g4 h6 4. Nb1` | `Qh4#` |
| [Mate in one with two attackers on the same pawn](../../content/mate-vant-kruijs.md) | [0I8Af](https://lichess.org/training/0I8Af) | `1. e3 e6 2. a4 Bc5 3. Na3 Qf6 4. e4` | `Qxf2#` |
| [Mate in one down the f-file](../../content/mate-f-file.md) | [0Jfvm](https://lichess.org/training/0Jfvm) | `1. e4 e5 2. Bc4 Nf6 3. Qf3 Nc6 4. Ne2 Nxe4` | `Qxf7#` |
| [Mate in one using the pin on e7](../../content/mate-pinned-pawn.md) | [0L9US](https://lichess.org/training/0L9US) | `1. e4 c6 2. Nc3 d5 3. Qe2 Nf6 4. h3 dxe4 5. Nxe4 Nbd7` | `Nd6#` |
| [Mate in one with a knight and a supporting queen](../../content/mate-d-file.md) | [00Bn0](https://lichess.org/training/00Bn0) | `1. d4 e6 2. Bf4 c5 3. Nc3 cxd4 4. Qxd4 Nc6 5. Qd1 Nge7 6. Nb5 e5` | `Nd6#` |
| [Mate in one beside a blocked white king](../../content/mate-crowded-king.md) | [0HrIQ](https://lichess.org/training/0HrIQ) | `1. e4 e5 2. Nc3 Nc6 3. g3 Bb4 4. Nge2 Nge7 5. d3 Nd4 6. Bd2` | `Nf3#` |
| [Mate in one while the bishop is under attack](../../content/mate-bishop-net.md) | [0Ip8y](https://lichess.org/training/0Ip8y) | `1. b3 d5 2. Bb2 Nf6 3. e3 Bg4 4. Qf3 Nc6 5. Qg3 Nb4 6. h3` | `Nxc2#` |
| [Mate in one after the d-pawn advances](../../content/mate-english.md) | [0JDhv](https://lichess.org/training/0JDhv) | `1. c4 c5 2. e4 Nc6 3. Nc3 g6 4. Nge2 Bg7 5. g3 Ne5 6. d4` | `Nf3#` |
| [Mate in one after a queen sacrifice](../../content/mate-queen-sacrifice.md) | [09GYu](https://lichess.org/training/09GYu) | `1. f4 e5 2. fxe5 d6 3. exd6 Bxd6 4. g3 Qg5 5. Nf3 Qxg3+ 6. hxg3` | `Bxg3#` |
