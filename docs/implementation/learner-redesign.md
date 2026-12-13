# Mentor64 redesign plan

[Research and current interface](../learner-research.md) · [Product specification](../PRODUCT_DESCRIPTION.md) · [Implementation map](../README.md) · [Release hold](../quality/rehearsal.md#66-decision-on-2026-12-13)

**Start with one decision from a finished game.** Let the player try a move before seeing the answer, understand the opponent's threat and leave with one thing to practice. Make that possible on a phone, in a short break, with hosted coaching switched off. Keep the saved board one action away.

This plan records the design proposed on 13 December 2026 and the resulting local implementation. The [product specification](../PRODUCT_DESCRIPTION.md#7-core-user-workflows) remains authoritative. The priorities below sequence design work within the existing phases. They do not change release scope, approve content or enable services.

## Implementation status on 13 December 2026

[Engineering checks](../quality/learner.md) cover the local implementation. Learner outcomes and the pilot targets below remain unmeasured.

| Features | Available in the local build | Limits |
| --- | --- | --- |
| 1–6 | Today, Games, Practice and Progress, guided prediction, replay of the actual reply, saved notes, retry and branching | A prediction is ungraded. A fresh preview changes the stored decision only on submission. |
| 7–9 | Time-aware suggestions, example reset, confirmation for a personal exercise and direct review links | Example and exercise paths were tested with private fixtures. The four embedded concepts await review. A personal exercise currently supports an imported missed defense against immediate mate. |
| 10–11 | Games includes finished matches and Progress lists the observations behind each total | Match replay requires a completed report. Independent transfer still needs approved unseen positions. |
| 12–13 | Library filters by side, result and private note topic. Practice offers repeated opening decisions. A course can launch an opening or ending on the board. | Filters cover the latest 50 imports. Opening practice groups identical move orders in the first five moves of the latest 50 analyzed imports. Broader repertoire and ending content await review. |

## Who the first version serves

| Situation | What a useful session looks like |
| --- | --- |
| A beginner with no game file and five minutes | Play a move, see what the opponent can do and learn one thing to check before moving. No rating, import or coaching opt-in required. |
| A recreational player who just lost a game | Bring one permitted completed game, choose their side, retry a turning point and explain the danger in their own words. |
| A returning club player with a short break | Resume a board or complete one due task, see why it was chosen and stop without losing a variation. Inspect full engine evidence on demand. |

These are hypotheses for the [initial audience](../PRODUCT_DESCRIPTION.md#12-target-users). The [comparison and interface audit](../learner-research.md) support testing short, guided sessions first. Two questions remain open. How often do learners have a usable game file? How much do they value resuming free play?

## Candidate features in priority order

The first group removes obstacles on paths that already work. The next group needs additional server support or reviewed material. Explore the last group after measuring use of the first two. Effort is relative. **S** changes presentation, **M** coordinates multiple views or a bounded contract change, **L** requires new durable behavior, domain review or both.

| Priority | Feature | Learner benefit and scope | Effort | Modules |
| --- | --- | --- | --- | --- |
| First | 1. Start or resume | Choose **Review a game**, **Play the computer** or **Practice both sides**. Keep the latest board directly accessible. Explain which game types use a clock. | S | M01, M18 |
| First | 2. Import with recovery | Explain what a PGN contains, show required player name and permission, translate each result into a next action and link duplicates to the existing game. | M | M01, M07, M24 |
| First | 3. Try one decision | Offer guided prediction first on completed reports. Show whose turn it is and use “White's second move” in place of “Ply 3” in the prompt. Leave full analysis one action away. | M | M01, M08, M16 |
| First | 4. Explain the reply | Step through the threat, compare a saved alternative and show one supported takeaway. Keep engine detail expandable and identify uncertain lines. | M | M05, M08, M09, M16 |
| First | 5. Compact board controls | Keep the prompt, board, turn and main action together. Support keyboard, touch and screen-reader use across review and replay. | M | M01, M26 |
| First | 6. End with a clear choice | Distinguish **Prediction saved** from a graded result. Offer **Try another line**, **Add a private note** or **Done**. Reopen notes after a retry to avoid giving away the answer. | M | M11, M16, M17 |
| Next | 7. A first example without a file | Start a short reviewed example with a visible goal and reset. Keep demonstration results outside personal game history and assessment. | M | M12, M14, M21 |
| Next | 8. Today in five or ten minutes | Offer one doable activity, a reason, an estimate and **Choose another**. Allow a shorter session without replacing the course. | M | M02, M13, M22 |
| Next | 9. Practice this idea again | Take a verified personal exercise from a report into the active plan. Show the next local review time after grading and reopen due work directly. | L | M13, M15, M22 |
| Next | 10. Replay a match decision | Open one supported moment from a finished Arena match on the board. Continue a hypothetical line against the computer after confirmation. | L | M17, M18, M19 |
| Next | 11. Progress with examples | Explain what was practiced, what was remembered later and what was solved on a new position. Link each count to eligible evidence. | M | M10, M21 |
| Explore | 12. Find a past position | Filter an owner's completed games by side, result and supported theme. Reopen a marked decision with its private note. Test with 50 games. | M | M07, M11, M23 |
| Explore | 13. Opening and endgame practice | Let a player choose a small set of recurring opening decisions or a reviewed ending, then play it out. Expand only where enough verified examples exist. | L | M15, M17, M20 |

Accessibility, privacy and assessment integrity apply to every row. Defer voice, coach accounts and advanced opponent styles. Keep Chess.com sync and restricted imports disabled. The first six features can be tested without an external connector, a generated explanation or a published course.

## How the experience would work

### Navigation and first visit

Test four persistent destinations. **Today** offers a next action and resumable work. **Games** holds imports, reports and completed matches. **Practice** holds free play, training games, lessons and the full review queue. **Progress** explains the learner's evidence. Keep Settings and sign-out in the account menu. Preserve existing links to Library, Academy, Arena, individual games and variations. A direct link still opens its destination after authorization.

On sign-in, introduce the jobs in plain language. “Review a finished game, try a better move, or play at your own pace.” Ask for experience and time only when they help select an activity. Make both skippable. Keep sharing off by default and show the actual service status separately from the learner's preference.

Use the following order to choose the main action. If an item is unavailable, continue down the list. Never start a clock, change a course or submit a move merely by opening Today.

| State | Main action | Context or fallback |
| --- | --- | --- |
| Independent match active | Return directly to that match | The server denies all assistance. Do not fetch a dashboard or show cached study material. |
| Timed guided match active | Resume match | Show that the clock continues while disconnected. |
| Review or lesson in progress | Continue from the saved decision or step | Show the game or lesson and whose turn it is. Dismiss the suggestion without deleting progress. |
| Eligible exercise due | Practice the earliest due concept that fits | Show why it is due and the estimated duration. Keep the full queue available. |
| Completed report with a suitable learner decision | Try one move | Identify the game and side. If analysis is pending, show its status and let the player leave. |
| No suitable material | Try a reviewed example when available | Until publication, offer free practice, a guided computer match or import. Never present draft lessons or a synthetic loss as the learner's own. |

Keep **Resume my board** alongside the recommendation whenever available. Test an alternative that opens the last board with a compact training link for frequent board users. Start with the simple choices in feature 1. Add cross-session recommendations only when Go can return eligible owner-scoped work.

Two sketches for testing the first screen after sign-in show how the main action changes. The returning player has a completed report, a saved practice board and no active match or due lesson.

```text
First visit                         Returning player
───────────────────────────────     ───────────────────────────────
Today                    Account    Today                    Account

What would you like to do?          Try one move as White
                                    Your game against Opponent
[ Review a finished game ]          Review ready · Move 2
  Paste or open a game file
                                    [ Try the position ]
  Play the computer · Timed           Open full analysis
  Practice both sides · No clock
                                      Resume my board · White to move
                                      Choose another activity

Today  Games  Practice  Progress     Today  Games  Practice  Progress
```

### A first review on a phone

Use the [synthetic game](../README.md#one-fixture-across-the-phases) as the design walkthrough. This is sample interface copy for testing. Teaching copy needs chess review before publication.

| Moment | What the learner sees and does | Evidence or recovery |
| --- | --- | --- |
| Bring a game | **Review a finished game** → paste or open a PGN game record → enter the name used in the game → confirm processing rights. | Keep the [import limits](../quality/analysis.md#22-import). For an unmatched player, say “Enter the name next to White or Black in this game.” Keep the draft available for correction. Reject unfinished and restricted sources without suggesting a workaround. |
| Wait or leave | “Analyzing your game. You can come back from Games.” When ready, offer **Try one move** and **View full analysis**. | Show per-game progress for a batch. Reconnect to the saved job. Open a duplicate's existing report. Give a failed job a safe recovery path without importing it twice. |
| Predict | After `1. f3 e5`, show **White to move** and “What would you play?” The player tries `2. g3` or asks for a hint. | Start at decision 3, board revision 2. Keep the continuation hidden. Save the legal prediction. A prediction alone earns no grade. |
| Understand | **Show what happened** steps through `2. g4 Qh4#`. “Black's queen reached h4. The diagonal through g3 and f2 was open to your king on e1.” | Replay the actual history. Label engine continuations as possible replies. When evidence is inconclusive, offer exploration and withhold a verdict. |
| Compare | **Try another line** returns to the same position. In the example branch, `2. g3` blocks that diagonal. “Before moving a pawn near your king, check which lines it opens.” | Preserve the original game and result. Avoid claims of a unique solution. Only show feedback on the player's own move when verified for that move. |
| Finish | “Prediction saved. You can reopen this move from Games.” Offer **Done**. If an eligible exercise exists, offer **Practice this idea**. | Only a graded exercise produces a review date. For a hinted success under [interval v1](../quality/academy.md#46-review-queue), show 09:00 the next local day. Without a verified task, keep the note and variation options. |

**Position continuity.** Distinguish **Resume guided review** from **Try this position**. The first restores the last accepted cursor. The second explicitly selects the current decision using the game, evidence ID and revision. Returning to analysis selects the same ply. If a newer action wins in another tab, reload the saved position and explain the change. Track hints, reveals and exposures even when switching views. Do not present an opponent's move as the learner's mistake when no suitable decision exists.

### Board and feedback

| At 360 × 800 | At 1440 × 900 |
| --- | --- |
| Put the turn and one short question directly above the board. Keep **Hint** and **Show what happened** below it. After reveal, replace that row with **Back**, **Next** and **Compare**. | Keep the board beside the same question and controls. Show the move list and explanation together after reveal. |
| Put notes, move history and engine details in labeled expandable sections. Return focus to the triggering control on close. | Allow a wider evidence panel with chart and table, the source move, score perspective, uncertainty and engine profile. |

Keep orientation stable through a replay. Announce move, side to move and result in text. Pair highlights with square names. Preserve keyboard, click, touch, drag and promotion paths. Test narrow views with large text and the on-screen keyboard open. Allow scrolling before shrinking controls or hiding the current question.

**Progress example.** After one verified imported miss, try “You missed a checkmate threat in one game. Review White's second move.” Link to that game. Keep confidence low. Show “No unseen test results yet” when appropriate. Keep assisted practice, unaided recall after at least 24 hours and first attempts on approved unseen positions separate, with sample sizes and comparable time controls. Suppress unsupported trends and rating predictions.

## Delivery and proposed checks

Start with a prototype using synthetic records. The following checks supplement the linked implementation steps if the design is adopted. Record results with the [evidence template](../quality/evidence.md). The table describes the acceptance plan. See the implementation status above for completed work.

| Order and responsibility | Work and dependencies | Demonstration before expanding |
| --- | --- | --- |
| A. Product and design | Establish a baseline with the tasks below. Prototype features 1–6, including a no-file start, a pending report and an interrupted review. | Compare the two landing options. Observe whether returning players can resume directly and whether beginners can describe the threat. Revise the weaker path. |
| B. Web and Go | Connect features 1–6 to [1.3, 1.5](01-foundation.md), [2.2–2.5](02-analysis.md), [3.4–3.5](03-instructor.md) and [5.1](05-arena.md). Reuse saved reports. Extend the cursor contract only where needed. | Repeat the [import manifest](../../integration/testdata/manifest.csv). Expect 30 accepted, three duplicates and three rejected. Retry the White and Black examples, switch views, refresh and branch. No lost cursor, answer shown before a fresh prediction, changed original or duplicate effect. |
| C. Chess reviewer and learning team | For 7–9 apply [4.1–4.6](04-academy.md). Review rights, objectives and alternatives. Resolve due concepts absent from the current plan with a clear reason and an explicit plan choice. | With catalog empty, no blocked start. With approved fixtures, both `2. g3` and `2. e4` avoid immediate mate. Reject `2. g4` for that objective. One graded submission retried twice produces one schedule update. Test short budgets, zone changes and restart. |
| D. Arena and reporting teams | For 10–11 apply [5.1–5.5](05-arena.md) and [6.1–6.2](06-release.md). Build the match replay from authorized terminal history. Recompute displayed totals from eligible events. | Check assistance denial across tabs, back navigation, streams and tools. Only after completion may a match lead to review. Exclude prior exposure, even by transposition. Deletion removes derived suggestions. |
| E. Release owner | Run [6.3–6.6](06-release.md) on one candidate. Evaluate later expansion under [7.1, 7.3 and 7.7](07-expansion.md) where applicable. | Rehearse disabling the new entry flow and restoring the previous routes with saved work intact. Stop on any privacy leak, exam assistance, lost history or invalid move. The existing release hold stands until all gates pass. |

Apply the [stack gates](../quality/README.md) to each change. Keep React on server snapshots through Nginx. Go authorizes every destination and owns eligibility, legality, grading and clocks. Keep Stockfish behind its private gateway. If a new search fails, preserve saved lines and free play. If hosted coaching is disabled, declined, over budget or unavailable, use saved evidence. Only the Go API and worker may call approved hosted providers with consent, budgets and permitted tools enforced in both.

## How to decide whether it helps

**First usability round.** Recruit six beginners and six recreational or club players, including regular board users, mobile users and keyboard or screen-reader users. First ask them to describe their last loss, how they reviewed it and how they could obtain a game file. Use synthetic accounts and a local test environment for the tasks. Alternate which design participants see first and use different matched positions to reduce recall. Collect task times, wrong turns, requests for help and the participant's explanation. Report raw counts by group. These are proposed pilot targets, with no learner baseline yet.

| Task given without naming controls | Proposed decision rule |
| --- | --- |
| “You have five minutes and no game file. Try a move.” | At least 5 of 6 beginners make a legal move within two minutes of sign-in without facilitator help. Report free play and guided starts separately. |
| “Find where this finished game went wrong and show a safer choice.” | At least 9 of 12 identify the threat and demonstrate a legal defense within five minutes. Include processing time and report it separately. A chess reviewer checks explanations. |
| “Yesterday you stopped halfway through a game. Continue it. Now return to your review.” | At least 10 of 12 restore both positions unaided. If board resumption gets slower than the current median, test the board-first option again. |
| “What did the app save, and what will you practice next?” | At least 10 of 12 distinguish a saved prediction from scheduled practice. Revise labels if learners believe a revealed answer establishes mastery. |

If fewer than half can describe a permitted way to bring a game, move the reviewed example and post-match replay ahead of deeper import work. If players can find a defense but cannot explain it, revise the explanation with a chess reviewer before adding more topics. Repeat failed tasks with fresh participants.

Independently check the [browser matrix](../quality/web.md#browser-gate) on both viewport sizes and engines. For the default narrow layout, verify the entry to training and the initial hint are fully visible without scrolling on their respective screens. Require a pointer-free journey, announced state changes, zero clipped controls and zero serious or critical accessibility findings.

**Follow-up pilot.** After approval, measure the share of learners with a ready, eligible report who submit a prediction and inspect a reply within seven days. Count each learner once. Separately report import failures, games with no eligible decision and the share of learners with a due exercise who complete one within 48 hours. Use consented, minimal local records with defined retention. Exclude identities, PGNs, move text and notes from analytics.

Treat return activity as engagement. For learning, compare first unaided correct attempts divided by eligible unseen tasks attempted against the conventional analysis path. Match starting skill and time spent, report uncertainty and delayed recall separately, and show insufficient evidence for empty groups. Agree on sample size, minimum useful difference and stop conditions [before the comparison](07-expansion.md). Until unseen material is approved, make no claim of improved playing strength.
