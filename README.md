# Mentor64

Mentor64 is a self-hosted chess trainer. Review a finished game, try an alternative or play against Stockfish. You can also play both sides on a saved board.

[Run locally](#run-locally) · [Try a checkmate](#try-a-two-move-checkmate) · [Development](#development) · [Roadmap](#roadmap)

![Mentor64 practice board after 1. f3 e5 2. g4, with Black’s queen selected and legal destinations marked](docs/images/mentor64-practice.png)

## What you can do today

**Today** suggests a saved review, lesson, due exercise or turning point. A live match takes priority. Choose five or ten minutes to change the suggestions for this visit. Your study plan stays intact.

- **Practice at your own pace.** Start from the standard position, flip the board, and follow the game in algebraic notation.
- **Play with a mouse, touch, or keyboard.** Drag a piece or select two squares. With the keyboard, press Tab to enter the board, use the arrow keys to move focus, and press Enter to select each square. Escape clears a selection.
- **Resume a game.** Choose your latest board on **Today**, or open **Practice** for your 50 most recent boards. Each account has its own games and training preferences.
- **Review completed games.** Open **Games** to [import finished games](#import-finished-games) from Lichess, Classic Chess, Chess.com or a PGN file. Follow the evaluation chart, select a critical move and compare the played line with a Stockfish 19 candidate.
- **Practice a prediction.** In **Games**, choose **Try one move** on a critical game or **Guided review** on another completed report. Play your prediction, reveal the continuation, or compare the candidate. Keep a private note and reopen the review later.
- **Play against Stockfish.** Start a timed game in **Arena** or branch from a saved analysis. Independent matches restrict help until the game ends. Open a finished match in **Games**, choose a decision and use **Play from here** to explore a separate line.
- **Revisit an opening.** When the same move order comes up at least twice on your side, open **Practice** and select a line to predict your next move.
- **Check your progress.** Open **Progress** and expand **See evidence** for individual attempts and **Academy** for review dates. Open **Settings** to download your data or permanently delete your account.

Saved practice works during engine outages. No hosted API keys are needed. Coaching uses saved evidence by default. Hosted generation and unreviewed lessons stay disabled. See the [release hold and test results](docs/quality/rehearsal.md).

Open **Academy → Create my plan** to study from 64 published lessons. Mentor64 selects a sequence that fits your goals, prerequisites and available time. For a specific opening or mating pattern, browse the [60 imported lessons](docs/quality/lesson-sources.md) and play the setup on a **Practice both sides** board.

## Run locally

The tested setup is Linux on x86-64 with Docker Engine, Docker Compose, OpenSSL, and port 8080 available. Docker builds the Go services and browser app for you.

From the repository root, create a database password on the first run and start the services.

```sh
mkdir -p secrets
chmod 700 secrets
if [ ! -e secrets/db_password.txt ]; then
  openssl rand -hex 32 > secrets/db_password.txt
  chmod 444 secrets/db_password.txt
fi
docker compose up --build -d
docker compose ps -a
```

Open [Mentor64](http://127.0.0.1:8080), choose **Create an account**, and set a password of at least 12 characters. Choose **Practice both sides** to start playing.

The migration service should exit with code 0. If the board does not load, check [readiness](http://127.0.0.1:8080/api/ready) and run `docker compose logs migrate api web`.

You can also open [Arena on localhost](http://localhost:8080/arena). Use the same hostname throughout your session because browsers keep separate cookies for the two addresses. If a match disconnects, copy its **Connection ID** and follow the [Arena tracing guide](docs/quality/arena.md#browser-connections). The clock continues during disconnects.

> **Keep this setup local.** Only Nginx listens on the host, at `127.0.0.1:8080`. The development stack uses HTTP and a shared database role. Keep the `secrets` directory private. The containers need read access to the password file inside it.

### Try a two-move checkmate

Recreate the position in the screenshot and look for Black’s checkmate.

| Move | White | Black |
| --- | --- | --- |
| 1 | f2 → f3 | e7 → e5 |
| 2 | g2 → g4 | Your move |

<details>
<summary>Show the finish</summary>

Move the black queen from **d8 to h4**. With g3 and f2 empty, the queen attacks the white king on e1. White has no escape. The move list ends with `Qh4#`, where `#` means checkmate.

Play again and try **g2 → g3** on White’s second turn. The pawn now blocks that diagonal.

</details>

### Import finished games

Open **Games → Import games** and select **Game source**. Only import standard games you have permission to process. Confirm that permission before submitting.

- **Lichess** takes your username and the number of recent games to fetch (1–50). Repeat the import to pick up new games. Previously saved games link to their existing reviews.
- **Classic Chess** takes the `username/game-slug` from a public imported game and your player name as written in the PGN.
- **Chess.com** takes your username, an archive month and a page of up to 50 completed standard games. Sync the same page again to pick up newly completed games and link previously saved games to their existing reviews.
- **PGN file or text** accepts a file or pasted text from other permitted sources, including Chess.com exports. Each batch accepts up to 50 games and 1 MiB.

Online imports send the requested username or game identifier to the selected service only when you submit. They require no external password. Set `ONLINE_IMPORTS=false` before starting Compose to use only local PGN imports. See the [source checks](docs/quality/analysis.md#online-imports).

### Review the example

Open **Games**, enter `Learner` as your name in the PGN, and paste the following synthetic game. Confirm processing permission, choose **Import PGN** and open **Full analysis** once the report is ready. Select **g4 · Critical** to see the position before White's second move. The played line ends in mate. Go checks every legal reply to the alternative before reporting that it avoids immediate mate.

```pgn
[Event "Training fixture"]
[White "Learner"]
[Black "Opponent"]
[Result "0-1"]

1. f3 e5 2. g4 Qh4# 0-1
```

The [analysis guide](docs/quality/analysis.md) covers supported formats, deduplication and scoring limits.

### Stop and resume

Run `docker compose stop` to pause the services and `docker compose up -d` to restart them. PostgreSQL keeps accounts and games in a named volume. Keep the matching database password file. **Running `docker compose down -v` deletes the saved data.**

## How it works

Nginx serves the React and TypeScript app and forwards [API requests](api/openapi.yaml) to Go. The server verifies ownership and move legality, then commits the move and position together in PostgreSQL. If two tabs submit moves from the same position, only one succeeds. The other tab reloads the saved board.

## Development

For local development, use Go 1.27.5 and Node.js 24.22.3. To run the chess rules and browser component tests without starting the services, use the following commands from the repository root.

```sh
go test ./internal/chess
cd web
npm ci
npm run test:coverage
```

The [test guide and results](docs/quality/foundation.md) cover PostgreSQL integration, worker recovery, browser accessibility, and restart checks. For an isolated HTTPS rehearsal, use the [operator runbook](docs/quality/runbook.md). See the [CI workflow](.github/workflows/foundation.yml) for the automated checks and the [commit guide](docs/GIT_COMMIT_RULES.md) for contribution conventions.

## Roadmap

The [learner redesign](docs/implementation/learner-redesign.md) prioritizes a short review of one decision from a finished game. The [research notes](docs/learner-research.md) compare eight chess tools and document the mobile experience before the redesign.

The [first milestone](docs/implementation/01-foundation.md) delivers saved practice games. The second adds [analysis of completed games](docs/implementation/02-analysis.md). The [guided review](docs/implementation/03-instructor.md) uses saved evidence with hosted coaching disabled. The [academy](docs/implementation/04-academy.md) builds courses from the published catalog. [Practice matches and assessments](docs/implementation/05-arena.md) support computer opponents. Independent transfer scoring requires approved unseen positions.

The [product specification](docs/PRODUCT_DESCRIPTION.md) describes the full vision. The [implementation map](docs/README.md) connects each feature to the delivery plan, including [release checks](docs/implementation/06-release.md) and [optional extensions](docs/implementation/07-expansion.md).
