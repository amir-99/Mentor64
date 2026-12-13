# What helps a chess player learn from one game?

Research notes · 13 December 2026 · [Redesign plan and feature priorities](implementation/learner-redesign.md)

**The strongest opportunity is the handoff between seeing a mistake and trying again.** A learner should be able to answer three questions after one short session. What did I miss? What could I try instead? When will I get to practice it again?

This is a desk review of eight comparables, three public discussions and Mentor64's current interface. The sources describe workflows. They do not establish learning gains, market share or demand among Mentor64 users. I used public documentation and project READMEs for the comparisons, without testing subscription features. The layout measurements below are from Mentor64 only.

## What players ask for

| Signal from an individual player | Design hypothesis to test | What would challenge it |
| --- | --- | --- |
| A [beginner reviewing engine suggestions](https://www.reddit.com/r/chessbeginners/comments/1yibqy7/how_to_analyze_games/) struggles to explain an apparently arbitrary pawn move. | Show the opponent's concrete reply to the original move first. Then let the learner compare a defense on the same board. | Learners can repeat the alternative but still cannot identify the threat. |
| A [new player reviewing losses](https://www.reddit.com/r/chessbeginners/comments/1wrgw46/everybody_says_analyzing_your_games_is_one_way/) finds that analysis ends in the same vague resolution to pay more attention. | End each review with one specific check to use next game and a chance to try it. | Learners dismiss the takeaway or cannot apply it to a different position. |
| A [player planning study time](https://www.reddit.com/r/chess/comments/1rjbzf0/how_to_build_a_study_plan/) asks how to divide time and identify weaknesses. | Offer one activity with its duration and reason, with an easy way to choose something else. | Returning players repeatedly bypass it to find a different task or their saved board. |

These are deliberately selected examples. Recruit people who rarely analyze, people who prefer free play and people who use assistive technology to challenge the assumptions.

## Comparable workflows

| Product and primary source | Documented interaction | Decision for Mentor64 |
| --- | --- | --- |
| [Chess.com Game Review](https://support.chess.com/en/articles/8584089-how-does-game-review-work) | A finished game leads into a review that can jump between key moves, retry a decision or show a line. | Offer a direct retry when a report is ready. Keep detailed analysis available for players who want to investigate. No connector is needed. |
| [Lichess Practice](https://lichess.org/practice) and [Blind Mode](https://lichess.org/page/blind-mode-tutorial) | Topic exercises are available without bringing a game. Players can enter notation and control how pieces and squares are announced. | Give first-time learners an example they can play. Test whether a screen-reader user can identify the turn, try a move and hear the reply. |
| [Noctie personal puzzles](https://noctie.ai/puzzles-from-your-games/) | Mistakes from games become a deck that resurfaces over time. | Link a verified exercise back to its game. Preserve the difference between remembering that position and solving a new one. |
| [ChessDojo Taskmaster](https://www.chessdojo.club/blog/dojo-digest/vol-21) | The player sets a weekly time budget and gets smaller daily and weekly tasks. | Use Mentor64's existing daily minutes and allow a shorter session today. Preserve the underlying plan. |
| [ChessTempo manual, §17.4.3](https://chesstempo.com/manual/en/manual.html) | In opening practice, playing a correction immediately after seeing it does not earn the same scheduling credit as recalling it. | Explain the effect of help at the point of use. Keep the existing server schedule and distinguish corrections from later recall. |
| [Chessbook getting started](https://wiki.chessbook.com/getting-started) | Players choose between a recommended subset and the full due list, then try their repertoire in training games. | Bound the first session and keep the full queue reachable. Offer a way to play out a studied position before investing in a repertoire editor. |
| [Blitzr project README](https://github.com/franverona/blitzr) | This single-user local trainer combines pending analysis, due work and weekly activity. Drills can show the player's own note after the answer. | Show whether saved work is ready and bring back a private note after the attempt. Preserve account isolation and avoid spoilers. |
| [Blunder project README](https://github.com/LucaBienz/Blunder) | This self-hosted trainer plays through the opponent's response after an error. | Let players step through a verified refutation at their own pace. Label hypothetical replies separately from moves actually played. |

**Where to compete.** A local trainer with personal puzzles already exists. The proposition worth testing is whether a beginner can trace a recommendation back to a game, practice privately without sending it to a model and later distinguish remembering the answer from recognizing the same danger elsewhere. An expert can still go directly to the board or the full report. Automatic source sync, a bigger catalog and a more prominent chatbot would each leave the immediate handoff unresolved.

## Current Mentor64 journey

Code inspection at `498bed7`. The middle column describes the implementation. The last column is an interpretation to investigate with players.

| Point in the journey | Current behavior | Likely friction |
| --- | --- | --- |
| [Sign in and resume](../web/src/App.tsx) | Sign-in introduces playing both colors. Home opens the latest practice game or an empty board prompt. Library is in the header. Academy and Arena are below the practice area. | A learner looking for coaching may never encounter a lesson or computer opponent. A returning board user has a useful shortcut worth preserving. |
| [Import and review](../web/src/Library.tsx) | The import receipt links to analysis. A complete Library entry also offers Guided review. The analysis shows played and candidate lines, centipawns, depth and nodes. | Following the receipt can reveal the answer before the learner sees a prediction prompt. A status such as `unknown_player` gives little help correcting the file. |
| [Move between views](../web/src/Walkthrough.tsx) | The analysis URL can select a ply. Links between analysis and guided review carry only the game ID. [Go](../internal/instructor/walkthrough.go) resumes the last guided cursor or starts at the learner's first critical decision, falling back to ply 1. | The two views can open different positions. “Resume” and “try this move” need distinct behavior. |
| [Practice again](../web/src/Academy.tsx) | The queue offers practice for concepts on the current plan. [Graded attempts](quality/academy.md#46-review-queue) schedule concept reviews. [Guided predictions](quality/instructor.md#35-guided-review) are separate. | A saved prediction can feel like a completed drill. A due concept outside the plan can have no action. |
| [After a match](../web/src/Arena.tsx) | A report lists learner moves and candidates. A suggested concept can link to Academy. [Grading](quality/arena.md#55-post-game-evidence) covers a narrow set of mate decisions. | A list of candidate moves may leave the player unsure which move to revisit. Many games will have no supported exercise. |

### Layout measurements

On the existing local web build, the mobile learner must scroll to find both the route to training and the first hint. The table gives the **top edge in CSS pixels from the top of the page** at initial scroll position. A value of 800 or more is below the first 360 × 800 screen.

| Screen and control | Chromium 360 × 800 | Firefox 360 × 800 | Chromium 1440 × 900 | Firefox 1440 × 900 |
| --- | ---: | ---: | ---: | ---: |
| Resumed board · Academy and Arena | 867 | 867 | 855 | 855 |
| Resumed board · New game | 964 | 964 | 842 | 842 |
| Guided review · Hint | 832 | 832 | 348 | 348 |
| Guided review · Compare | 887 | 887 | 348 | 348 |

Reproduction for the baseline uses Playwright 1.65.1 on Linux, headless, default zoom, touch on the narrow viewport. Serve the existing bundle (`index-DAl1WVnu.js`, `index-DhQ6hd69.css`) locally and intercept requests with synthetic responses. Use a signed-in beginner with one in-progress board after `1. f3 e5` and a fresh saved-evidence walkthrough at decision 3 of the [four-ply example](README.md#one-fixture-across-the-phases). Use the default prediction prompt with zero assists. Load each route fresh, wait for the control and round its bounding box's y coordinate. One observation per browser, size and route. The test used no live account or server calls. It measures placement only. It cannot tell us whether users notice a control or complete a task.

The [release decision](quality/rehearsal.md#66-decision-on-2026-12-13) also limits what the design can promise. Hosted instruction missed its latency target, lessons await review and the independent assessment set awaits approval. Test the first improvements with saved evidence and synthetic accounts.

### Check of the example used in the plan

I replayed the [first import fixture](../integration/testdata/games.pgn) and enumerated Black's legal replies with the [Go rules](../internal/chess/game.go) after each White choice. After `1. f3 e5 2. g4`, one of 30 replies gives mate, `2... Qh4#`. After `2. g3`, none of 30 replies gives mate. After `2. e4`, none of 29 does. This checks only the immediate threat. It gives no ranking of the defenses and does not qualify the [draft material](../content/catalog.json) for publication.
