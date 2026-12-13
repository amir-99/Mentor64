# Mentor64

## Product Description & Technical Architecture

**Version:** 0.2 — Proposed product specification\
**Date:** 2026-12-13  
**Platform:** Browser-based, self-hostable web application  
**Primary technology:** Go, React with TypeScript, PostgreSQL, Stockfish 19, Nginx, hosted LLM APIs, Docker Compose\
**Status:** Design proposal. See the [delivery plan](README.md) for implementation steps and quality gates.

---

## Table of contents

1. [Product overview](#1-product-overview)
2. [Product principles and scope](#2-product-principles-and-scope)
3. [System architecture](#3-system-architecture)
4. [Product module catalog](#4-product-module-catalog)
5. [Module descriptions](#5-module-descriptions)
6. [LLM tool interface](#6-llm-tool-interface)
7. [Core user workflows](#7-core-user-workflows)
8. [Browser interface and experience](#8-browser-interface-and-experience)
9. [Data architecture](#9-data-architecture)
10. [Go-first technology stack](#10-go-first-technology-stack)
11. [Dockerized deployment](#11-dockerized-deployment)
12. [Repository structure](#12-repository-structure)
13. [Security, privacy, licensing and fair play](#13-security-privacy-licensing-and-fair-play)
14. [Performance and operational requirements](#14-performance-and-operational-requirements)
15. [Quality assurance and product evaluation](#15-quality-assurance-and-product-evaluation)
16. [Development roadmap and MVP](#16-development-roadmap-and-mvp)
17. [Risks and open decisions](#17-risks-and-open-decisions)
18. [References](#18-references)

---

## 1. Product overview

Mentor64 is a personalized chess learning platform. Its goal is to give each student a private coach that combines Stockfish 19 analysis with explanations from a large language model (LLM).

The platform analyzes a student's completed games, develops an evolving understanding of their chess abilities, identifies recurring mistakes, and builds an individual learning program. Students can discuss positions with the instructor, walk through their games, explore alternative continuations, practice targeted exercises, and play simulated matches in a controlled training environment.

The product is designed to accompany a student over months or years. As the student improves, the instructor adjusts its teaching style, lesson difficulty, training priorities and simulated opposition.

### 1.1 Value proposition

| Capability | Benefit to the student |
| --- | --- |
| Historical game analysis | Understand mistakes in the games the student actually plays. |
| Persistent skill assessment | Learn which abilities need improvement beyond a single rating. |
| Conversational AI instruction | Ask questions and receive explanations appropriate to experience. |
| Customized courses | Follow a learning pathway based on goals and demonstrated weaknesses. |
| Interactive game walkthroughs | Revisit decisions and develop better reasoning habits. |
| Position simulations | Explore alternative strategies and practice difficult situations. |
| Adaptive simulated matches | Apply newly acquired knowledge against controlled opposition. |
| Progress assessment | Measure retention, recurring errors and independent playing ability. |
| Self-hostable deployment | Run the application and chess engine on personal infrastructure. AI instruction requires an external API. |

### 1.2 Target users

- Beginners learning rules, fundamentals and basic tactical awareness.
- Recreational players seeking structured improvement rather than isolated engine evaluations.
- Intermediate club players developing calculation, strategy and endgame technique.
- Advanced players seeking specialized training and repertoire development.
- Chess coaches who may eventually use the system as a teaching and student-assessment aid.

The initial product should prioritize beginner and intermediate individual learners. Coach accounts, shared classrooms and advanced tournament preparation are later opportunities.

### 1.3 The learning cycle

```mermaid
flowchart LR
    A[Import completed games] --> B[Analyze decisions]
    B --> C[Update skill profile]
    C --> D[Plan personalized curriculum]
    D --> E[Teach and demonstrate]
    E --> F[Practice and simulate]
    F --> G[Assess independently]
    G --> C
    G --> H[Measure progress]
```

The distinguishing feature is the closed learning loop: analysis is not the final product; it becomes the evidence used to select, teach and reassess skills.

## 2. Product principles and scope

1. **Stockfish calculates; the LLM teaches.** Numerical evaluations and candidate lines originate from the engine. The LLM interprets verified evidence, asks questions and explains ideas.
2. **Go owns chess state.** Board positions, legal moves, clocks, outcomes, assessments and authorization are controlled by deterministic backend code, not by the LLM or the browser.
3. **Personalization must be evidence-based.** Skill estimates link back to games, exercises and tests, with confidence and sample size recorded. Guesses about a player's thought process are not treated as facts.
4. **Education takes priority over engine perfection.** A sound, understandable move may be preferable for a learner to a difficult top engine move. Multiple reasonable solutions can be accepted.
5. **Practice and assessment are distinct.** Hints are available during instruction, but independent tests and examination matches are scored without assistance.
6. **Fair play is mandatory.** The platform is for completed-game review and isolated training, never real-time assistance in an external competitive game.
7. **Go-first and container-first.** All application business logic runs in Go. TypeScript handles the browser UI. Stockfish remains native C++. Only the Go API and worker may call approved hosted AI APIs over HTTPS. This applies to every model-backed feature, including background jobs.
8. **Start simple and scale deliberately.** Use a modular Go application with separate worker and engine processes rather than building a large microservice fleet before demand exists.

### Initial boundaries

Standard chess, single-student learning accounts, completed-game imports, browser UI, adaptive courses, position exercises and training matches are in scope. Chess variants, live external game assistance, native mobile applications, multiplayer matchmaking, automatic LLM fine-tuning, payments and coach marketplaces are excluded from the MVP.

## 3. System architecture

### 3.1 Logical architecture

```mermaid
flowchart TB
    U[Student] --> W[Browser: React / TypeScript]
    W <-->|HTTPS / REST / SSE / WebSocket| P[Web gateway: Nginx]
    P <--> A[Go API and application modules]
    A --> D[(PostgreSQL)]
    A --> O[Go LLM orchestration]
    A --> E[Private Go engine gateway]
    D <--> J[Go background workers]
    J --> E
    J --> O
    O -. future .-> M[Approved speech or opponent API]
    J --> S[Approved game import adapters]
    O --> L[Hosted LLM API via HTTPS]
    O --> T[Validated application tools]
    T --> E
    T --> D
    E --> F[Stockfish 19 process pool / UCI]
    E -. optional .-> Y[Syzygy tablebases]
```

### 3.2 Architectural layers

| Layer | Responsibility |
| --- | --- |
| Presentation | Chessboard, conversation, lessons, reports, interactive training. |
| Application | Go use cases, authorization, workflow management and API contracts. |
| Chess domain | Legal state, notation, game rules, position features and scoring. |
| Engine integration | Stockfish lifecycle, UCI communication, analysis and opponent search. |
| AI orchestration | LLM provider adapters, prompts, tool calls and response validation. |
| Learning intelligence | Skill evidence, course planning, exercise selection and assessments. |
| Persistence | Games, variations, profiles, lessons, attempts, jobs and provenance. |
| Infrastructure | Containers, routing, configuration, telemetry, backups and resource controls. |

### 3.3 Deployment and service boundaries

Use one Go monorepository with explicit internal module boundaries. Compile separate API, worker and engine-gateway binaries. The API handles interactive use cases; workers run long-running imports, batch game analysis, exercise generation and progress aggregation; the engine gateway manages native Stockfish processes. They can scale independently without each product module becoming a network service.

The LLM orchestrator is initially a Go package shared by API and worker binaries. PostgreSQL provides persistent application state, initial analysis caching and a durable job queue. The browser never communicates directly with Stockfish, PostgreSQL or an LLM provider.

## 4. Product module catalog

| ID | Module | Purpose | Stage |
| --- | --- | --- | --- |
| M01 | Browser interface | Interactive learning workspace and chessboard | MVP |
| M02 | Accounts and onboarding | User identity, goals, preferences and access | MVP |
| M03 | Chess domain and notation | Authoritative rules and board state | MVP |
| M04 | Stockfish 19 engine gateway | Engine analysis and opponent calculation | MVP |
| M05 | LLM instructor | Conversational, adaptive chess teaching | MVP |
| M06 | AI orchestration and tools | Grounding, tool execution, validation | MVP |
| M07 | Game ingestion | Authorized source adapters and PGN imports | MVP |
| M08 | Game analysis | Identify critical decisions and mistakes | MVP |
| M09 | Chess feature extraction | Detect tactical and positional evidence | MVP / expanded later |
| M10 | Student intelligence | Track skills, tendencies and uncertainty | MVP |
| M11 | Instructor memory | Maintain continuity across learning sessions | MVP |
| M12 | Chess knowledge base | Curated concepts, examples and prerequisites | MVP |
| M13 | Curriculum planner | Create and adapt personalized courses | MVP |
| M14 | Lesson player | Deliver structured, interactive instruction | MVP |
| M15 | Exercise and puzzle trainer | Practice targeted skills and track attempts | MVP |
| M16 | Game walkthroughs | Review games interactively with the coach | MVP |
| M17 | Simulation laboratory | Branch and explore hypothetical positions | MVP |
| M18 | Training arena | Play full or partial simulated games | MVP |
| M19 | Opponent modeling | Difficulty adjustment and human-like styles | Basic MVP / advanced later |
| M20 | Opening and endgame academy | Specialized practice and repertoire management | Basic MVP / expanded later |
| M21 | Assessment and progress | Independent testing and skill reports | MVP |
| M22 | Revision and training scheduler | Spaced repetition and daily learning plan | MVP |
| M23 | Persistence, search and caching | Reliable storage and context retrieval | MVP |
| M24 | Jobs and resource management | Durable async processing and cost controls | MVP |
| M25 | Administration and observability | Operations, access control and diagnostics | MVP |
| M26 | Voice and accessibility extensions | Spoken instruction and additional interaction modes | Later (core accessibility in MVP) |

Stage labels describe planned delivery, not existing functionality.

## 5. Module descriptions

### M01 — Browser interface

**Purpose.** Provide a responsive, chess-centered learning environment accessible from a normal web browser, without installing a desktop client or extension.

**Responsibilities.** Display interactive boards, move lists, variation trees, evaluation charts, lesson navigation, coach conversation, simulated game clocks, training feedback and progress reports. Support drag-and-drop and click-to-move, keyboard navigation, promotion selection, board rotation, arrows, highlights and accessible textual notation.

**Implementation.** React, TypeScript and Vite with React Router, TanStack Query for server-state management and a small local UI store such as Zustand. Use `react-chessboard` as a candidate board component [R5]. The backend returns canonical FEN, legal moves and a position revision. Client-side optimistic rendering is allowed, but the server confirms every state change. Stream instructor text with server-sent events (SSE); use WebSockets for active matches and clocks.

**Outputs.** Structured user actions, displayed board snapshots and lesson state. The browser never decides whether a move is legal, stores provider API keys, or independently computes official training results.

### M02 — Accounts and onboarding

**Purpose.** Establish the student's identity, learning context and initial training preferences.

**Responsibilities.** Registration, login, session management, account settings, optional external username, current experience and rating by time control, desired goals, time available for learning, preferred explanation depth and preferred language. Provide a short optional diagnostic assessment when historical games are unavailable.

**Implementation.** Go account module, PostgreSQL persistence, secure session cookies and a standard password hashing implementation (Argon2id) or configurable OIDC identity provider. Self-hosted single-user mode may simplify onboarding, but must not expose unauthenticated administrative or analysis endpoints.

**Outputs.** Initial learner profile, consent and source-access records, diagnostic results and a prioritized onboarding plan. Imported ratings are observations, not the sole determinant of skill.

### M03 — Chess domain and notation

**Purpose.** Maintain the authoritative representation of chess positions, games and variations for every other module.

**Responsibilities.** Validate legal moves; track side to move, castling rights, en passant, promotion and move counters; handle check, checkmate, stalemate, resignation, timeout and draw conditions; distinguish claimable draws from automatic draws; read and write PGN, FEN and UCI/SAN notation; preserve move history and branching variations.

**Implementation.** Wrap the maintained `github.com/corentings/chess/v2` candidate library [R4] behind an internal Go domain interface. Pin and test an exact version. Supplement any incomplete rule or PGN support and test repetition, clock-related outcomes and unusual positions. Never rely on FEN alone for repetition-sensitive decisions.

**Outputs.** Validated game timeline, legal moves, canonical position IDs, outcomes and notation. Neither Stockfish nor the LLM may bypass this module to mutate a game.

### M04 — Stockfish 19 engine gateway

**Purpose.** Supply the platform's authoritative computational chess analysis and configurable engine opponent.

Stockfish 19, released on September 5, 2026, is the requested analysis engine [R1]. Stockfish is a native chess engine, not a teaching interface or language model. The Go gateway communicates with it through the Universal Chess Interface (UCI) [R3].

**Responsibilities.**

- Evaluate legal positions and return centipawn or mate scores, search depth, nodes, principal variations and engine-supported win/draw/loss estimates when requested.
- Calculate and compare several candidate moves using `MultiPV` or constrained root searches.
- Analyze game positions using quick and deep search profiles.
- Provide legal best moves for simulated opponents, optionally using supported strength-limiting options.
- Reuse engine processes through a bounded pool; enforce deadlines, memory budgets, concurrency limits and cancellation.
- Check engine readiness and version, parse structured results, supervise crashed or timed-out processes, and restart unhealthy workers.
- Cache suitable results and record exact engine version, network/build identity, options and search budget.

**UCI lifecycle.** Start process → `uci` / `uciok` → configure supported options → `isready` / `readyok` → set game context and position → `go` with a bounded search → collect `info` and `bestmove` → validate → return or recycle process. Use `ucinewgame` and appropriate readiness barriers when changing games; never share a process between simultaneous searches.

**Analysis profiles.**

| Profile | Suggested initial behavior |
| --- | --- |
| Interactive | Short bounded search, fast candidate feedback. |
| Batch screening | Low node budget across all positions in a game. |
| Critical-position analysis | Higher node budget, multiple lines, confirm important mistakes. |
| Exercise verification | Repeatable search profile and alternative-solution checks. |
| Opponent | Separate pool or priority class, strength limit and clock-aware search. |

Normalize evaluations to a declared perspective (White or learner), preserve mate scores separately, and distinguish exact results from bounded or unstable engine estimates. Store the position and history required to reproduce a result. Validate inputs before UCI submission, especially because Stockfish 19 may terminate on invalid commands or positions [R1].

**Implementation.** A private Go HTTP/JSON service with native Stockfish 19 in its container, launched as a child process using `os/exec`. Use a tested UCI client or a dedicated adapter. No public raw-UCI endpoint. Optional read-only Syzygy tablebase volumes are supported for compatible positions. Engine source and binary redistribution must comply with GPLv3 [R2].

**Outputs.** `PositionAnalysis`, `CandidateLine`, `MoveComparison`, `OpponentMove` and engine diagnostics. The engine is not responsible for lesson planning or human-level explanation.

### M05 — LLM instructor

**Purpose.** Act as the student's conversational chess teacher, providing understandable explanations and personalized guidance.

**Responsibilities.** Explain tactics and plans; adapt vocabulary and depth to student experience; conduct Socratic questioning; compare candidate decisions; guide lesson and game review sessions; summarize progress; generate draft lesson explanations and exercises; respond to questions about the selected position, historical games and curriculum.

**Instruction modes.** Direct explanation, guided discovery, hints of increasing specificity, beginner-friendly instruction, advanced strategic discussion, self-annotation and post-match feedback.

**Implementation.** A Go instructor package using a provider-neutral LLM client interface. Use hosted, tool-capable APIs exclusively for chat, summaries, content drafts, planning proposals and any other LLM work. Select the approved endpoint and model in server configuration. Read the API key from a mounted secret. Store prompt templates and versions in the repository. Provide the model with the current position reference, relevant skill evidence, instructional objective and verified chess facts rather than dumping the entire game archive into each prompt.

**Outputs.** Streamed natural-language teaching, structured visual actions, follow-up questions and proposed learning activities. Chess-specific claims that cannot be grounded must be qualified or withheld. The instructor does not invent board state, engine scores, best moves or student performance data.

### M06 — AI orchestration and tool execution

**Purpose.** Connect the LLM to trusted application capabilities and control the execution of its requests.

**Responsibilities.** Select context, route teaching workflows, register tools with JSON schemas, validate arguments and authorization, enforce mode-specific permissions, execute bounded tool calls, validate returned moves and variations, stream responses and record provenance. Prevent uncontrolled agent loops and prohibit direct LLM access to shell commands, SQL, arbitrary network destinations or the raw engine protocol.

**Implementation.** Explicit Go workflows and typed tool interfaces rather than a required Python agent framework. Use `context.Context` for cancellation, per-request token/tool budgets and timeouts, structured decoding, and model-provider adapters. Long-running tasks become durable jobs. Treat imported PGN comments and retrieved text as untrusted data rather than instructions.

**Outputs.** Validated teaching response, tool-call trace, optional board-action events, approved learning-state changes and user-visible failure messages. If the provider is unavailable, unconfigured or over budget, stop generation, report the reason and preserve the chessboard, saved lessons and engine-only analysis. Do not switch providers without approval.

### M07 — Game ingestion and external integrations

**Purpose.** Build a reliable history of the student's completed games from sources the product is authorized to process.

**Responsibilities.** Accept PGN uploads and pasted games for which the user has processing rights; support source-specific adapters; extract player names, color, result, rating, time control, timestamps, opening metadata and clock annotations where available; validate and normalize standard-chess games; deduplicate records; track import status and errors.

**On-demand imports.** A learner can request recent finished standard games by Lichess username, one publicly shared personal import from Classic Chess, or a page from a Chess.com monthly archive [R6, R13, R14]. Request processing permission for each batch. Disclose which account or game identifier is sent to the selected service. Keep pasted and uploaded PGNs available without network access to providers.

**Chess.com integration.** The Chess.com Published Data API exposes public profile, statistics and completed-game archives through read-only endpoints [R6]. The adapter imports a student's completed games by username and monthly archive page, using bounded, sequential requests and source provenance. Pasted and uploaded Chess.com PGNs use the same completed-standard-game validation. No live-game feed or external move submission is supported [R12].

**Implementation.** Go `net/http` adapters behind a `GameSource` interface, with timeouts, an allowlist of endpoints, sequential/rate-limited fetching as required, cache validators where supported, bounded retries and source provenance. Import jobs are resumable and idempotent. Validate that external records are completed and exclude unsupported variants and malformed games. For early development, use generated games and appropriately licensed PGN datasets, subject to their own terms (e.g., eligible CC0 Lichess database exports [R9]).

**Outputs.** Normalized game records, import reports, source rights/provenance metadata and jobs for downstream analysis. No external account passwords or browser scraping are required.

### M08 — Game analysis and decision intelligence

**Purpose.** Turn completed games into actionable educational evidence instead of only a list of inaccuracies.

**Responsibilities.** Reconstruct every position, screen decisions with Stockfish, deepen analysis at important moments, compare the played move against viable alternatives, identify missed threats and opportunities, detect opening/middlegame/endgame transitions, summarize turning points and extract recurring themes across games.

**Implementation.** Go analysis pipeline using M03, M04 and M09. Compare candidate and played moves from the same root position and normalize score perspective. Prefer configurable expected-outcome loss or evaluation-loss thresholds informed by position complexity and search stability over a fixed centipawn threshold for every rating and game. Treat time controls separately; clock analysis is available only when reliable timing evidence exists.

**Outputs.** A game report with critical positions, move classifications, verified alternatives, analysis evidence IDs, theme tags, uncertainty and recommended learning tasks. The LLM turns evidence into readable instructional commentary. Do not present engine-derived loss measures as an official Chess.com accuracy score.

### M09 — Chess feature extraction

**Purpose.** Bridge numerical engine output and human chess concepts with independently inspectable board features.

**Responsibilities.** Detect attacked and defended squares, hanging pieces, forks, pins, skewers, discovered attacks, checks, captures and selected forcing patterns. Extract pawn islands, isolated/doubled/passed pawns, open files, piece activity, weak squares, king exposure, material balance and candidate pawn breaks. Distinguish directly observable geometry from strategic interpretations that need deeper analysis.

**Implementation.** Pure Go detectors operating on immutable board snapshots and verified engine variations. Each detector emits structured evidence (squares, pieces, move IDs and confidence). Complex tactics must be validated against legal counterplay; strategic labels remain tentative where evidence is incomplete. Expand detectors incrementally with expert-reviewed test positions.

**Outputs.** `PositionFeatures`, `TacticalMotif`, `StrategicObservation` and evidence references usable by analysis, coaching, puzzle generation and skill assessment.

### M10 — Student intelligence and skill profile

**Purpose.** Build a continuously updated, multidimensional model of the learner's abilities.

**Responsibilities.** Estimate opening principles, repertoire familiarity, tactical recognition, calculation, positional understanding, pawn structures, king safety, defense, endgames, conversion, practical decision-making and time management. Separate observed performance from self-reported experience and distinguish assisted practice from unaided assessment.

**Implementation.** Begin with interpretable Go scoring rules and weighted evidence aggregation. Each skill stores a proficiency estimate, confidence, sample size, recency, relevant game or exercise evidence and trend. Use recency weighting and uncertainty for sparse observations. Record inferred habits as hypotheses until confirmed by sufficient evidence or student discussion. More advanced knowledge-tracing models can be introduced after collecting reliable learning data.

**Outputs.** Skill vector, priority weaknesses, strengths, confidence levels, recommended next actions and evidence-backed reports. Do not equate illustrative internal skill scores to official rating points.

### M11 — Persistent instructor memory

**Purpose.** Preserve continuity so that the student does not need to re-explain goals, previous lessons and learning difficulties every session.

**Responsibilities.** Retain user preferences, current learning goals, studied concepts, lesson outcomes, past instructor observations, conversation summaries, unresolved questions and references to significant games and exercises. Retrieve the most relevant information for the current teaching context.

**Implementation.** Structured PostgreSQL memory records with type, source, timestamp, confidence and visibility. Store optional session summaries separately from verified skill evidence. Use metadata and full-text search initially; optionally add pgvector with embeddings from an approved hosted API for semantic retrieval. Give students controls to inspect, correct and delete stored personal learning information. Limit unnecessary model-context exposure and avoid per-student model fine-tuning in the MVP.

**Outputs.** Compact, relevant context packages and source-linked memory updates. LLM-generated memories are proposals validated by the application, not an unrestricted write mechanism.

### M12 — Chess knowledge base

**Purpose.** Supply a curated, trustworthy foundation for teaching chess concepts beyond engine variations.

**Responsibilities.** Maintain a taxonomy of learning concepts, definitions, examples, diagrams represented by FEN, prerequisite relationships, common misconceptions, suggested explanation levels, sample exercises, opening references and endgame methods. Track source attribution, rights and editorial review state.

**Implementation.** Versioned Markdown/JSON content in the repository or database, with a Go ingestion and retrieval layer. Use original or appropriately licensed content and expert review for core concepts. Start with keyword and concept-ID search; add semantic retrieval only if it demonstrably helps. The LLM may propose supplemental explanations, but should not silently publish them as verified reference content.

**Outputs.** `Concept`, `ExamplePosition`, `LearningObjective` and contextual instructional references. This is the pedagogical knowledge base, not an unlicensed collection of commercial courses.

### M13 — Personalized curriculum planner

**Purpose.** Translate the student's profile and goals into a coherent, adaptive course of study.

**Responsibilities.** Select high-value weaknesses, enforce concept prerequisites, allocate study time, order lessons, schedule practical exercises, insert review and design mastery checks. Adapt the course when progress stalls, a skill improves or the student's goals change.

**Implementation.** Go prerequisite graph, course-template catalog and deterministic priority rules. Example prioritization inputs include estimated skill gap, frequency of relevant mistakes, impact on games, student goals, confidence and available time. The LLM proposes lesson sequencing and wording within these constraints; a validator checks all referenced concepts, prerequisites, activities and assessment criteria. Version plans so past progress remains interpretable.

**Outputs.** `CoursePlan`, modules, lessons, measurable objectives, estimated session duration, linked personal positions and criteria for completion. New users can begin from a starter curriculum and diagnostic results.

### M14 — Interactive lesson player

**Purpose.** Deliver an actual course experience rather than a static AI-generated document.

**Responsibilities.** Guide the learner through explanations, annotated examples, prediction prompts, interactive board tasks, formative questions and end-of-lesson summaries. Offer hints and alternative explanations and allow students to revisit earlier steps.

**Implementation.** Go lesson state machine with step types such as `explain`, `demonstrate`, `ask`, `play_move`, `compare_lines`, `simulate` and `assess`. Each step contains a learning objective, permitted actions and completion conditions. The React interface renders a synchronized board and teaching panel. The LLM fills bounded instructional content and answers questions.

**Outputs.** Lesson progress, observed misconceptions, hint usage, completion events and skill evidence. Assisted completion does not automatically imply mastery.

### M15 — Exercise and puzzle trainer

**Purpose.** Turn the student's mistakes and learning goals into targeted, repeatable training.

**Responsibilities.** Generate candidate exercises from personal games and curated positions; select tactics, defensive resources, calculation tasks, strategic choices, opening recall and endgame challenges; provide graduated hints; measure answer quality, solution time and retention.

**Implementation.** Go exercise generator with Stockfish verification and motif detection. Store initial board/history, objective, acceptable moves, verified continuations and scoring rules. For tactical tasks, test plausible alternative solutions and opponent replies; for strategic tasks, accept multiple moves when evidence supports the learning objective. Reject ambiguous puzzles or route them to open-ended coaching instead of forcing a single correct answer.

**Outputs.** Versioned exercises, attempt records, feedback, mastery evidence and revision scheduling events. Explanations may be generated by the LLM, but legal moves and scoring constraints are independently validated.

### M16 — Interactive game walkthroughs

**Purpose.** Review a student's completed game as a guided lesson on the decisions that mattered.

**Responsibilities.** Replay the original move sequence, jump between critical positions, pause to ask the student what they noticed, hide the original continuation for prediction, reveal threats, compare alternatives and replay missed opportunities. Support full-game, critical-moment, prediction, self-annotation and Socratic review modes.

**Implementation.** Immutable original game with a separate variation tree and session cursor. Go walkthrough workflow provides the LLM with the selected position, engine evidence and student annotations. Verified board events animate moves, highlight squares or open a candidate variation without changing the historical record.

**Outputs.** Annotated review, student responses, teaching observations and suggested follow-up exercises or simulations. Hints and revealed answers are tracked separately from independent decisions.

### M17 — Simulation laboratory

**Purpose.** Allow the student to explore alternative futures from a chess position and test ideas safely.

**Responsibilities.** Branch from completed games, lesson examples or internal practice positions; compare alternative moves and plans; explore hypothetical responses; step forward and backward; reset a branch; analyze variations; continue a branch as a training match.

**Simulation types.** Alternative move, strategic plan, attack, defensive survival, opening transition, endgame technique, advantage conversion and time-pressure practice.

**Implementation.** Go variation-tree service with immutable parent positions and validated child moves. Stockfish supplies bounded analysis and candidate continuations. The instructor explains tradeoffs and can propose scenarios through authorized tools. Simulated lines are labeled hypothetical, not presented as what a historical opponent would certainly have played.

**Outputs.** Branch trees, comparison results, annotated simulations and optional training-session starting positions. Simulations never overwrite imported games.

### M18 — Training arena and simulated matches

**Purpose.** Let the student apply chess knowledge in complete or partial games against controlled computer opposition.

**Responsibilities.** Start games from the normal initial position or an approved training position; support learner color, time controls, difficulty, rematches, draw/resignation handling and post-game reviews. Provide guided, hint-on-request, examination, tournament-style practice, survival, conversion and opening/endgame modes.

**Implementation.** Server-authoritative Go match state machine. Track monotonic elapsed time while running and persist recoverable clock state; validate moves against the current revision; request opponent moves through the engine gateway with priority and time budgets. Reconnect clients using authoritative snapshots and event sequence numbers. Persist moves and assistance usage. Define a clear restart/disconnect and clock policy, including whether the clock continues in timed exams. Disable move suggestions and evaluation display in examination mode at the API/tool authorization layer, not merely in UI controls.

**Outputs.** Completed internal game records, per-move evidence, results, assistance metadata and post-match analysis. The training arena cannot send moves to Chess.com or other external playing platforms.

### M19 — Adaptive opponent modeling

**Purpose.** Match opposition to the learning objective and student ability rather than always playing at maximum strength.

**Responsibilities.** Offer difficulty bands, calibrate challenge from independent student results and select opposition policies for tactical practice, positional play, defensive resistance and endgame technique. Avoid misleading claims that a configured engine setting is equivalent to a specific Chess.com rating.

**Implementation.** MVP: use Stockfish's supported strength settings and a small, tested Go policy for candidate selection. Treat any personality as a designed heuristic, not a faithful simulation of a particular person. Keep evaluation analysis independent and full-strength. Later, evaluate an approved hosted human-move prediction API after rights review. Go validates and selects legal moves and retains the basic Stockfish policy during outages. Validate opponent difficulty against actual training outcomes.

**Outputs.** Legal opponent moves, policy/difficulty metadata, match configuration and calibration statistics. Weakness is not simulated through arbitrary illegal moves or implausible forced errors.

### M20 — Opening and endgame academy

**Purpose.** Provide dedicated training for two areas that benefit from structured knowledge and repeated position practice.

**Opening trainer.** Identify recurring openings from verified move sequences, manage separate White and Black repertoires, build branching repertoires with transpositions, identify early deviations, explain typical plans and train move recall with spaced repetition. Prioritize a practical repertoire suited to the student instead of overwhelming them with memorization.

**Endgame trainer.** Teach fundamental mates, king-and-pawn endings, opposition, passed pawns, basic rook endings and progressively more complex techniques. Use curated positions and Stockfish; optionally use licensed Syzygy tablebases for positions within installed coverage. Respect tablebase rule assumptions when interpreting outcomes.

**Implementation.** Go opening graph and endgame exercise catalog integrated with the common lesson, exercise and simulation services. Repertoire sources and curated examples require documented usage rights.

**Outputs.** Repertoire trees, opening recall tests, thematic endgame drills, conversion attempts and specialized course recommendations.

### M21 — Assessment and progress intelligence

**Purpose.** Establish whether training produces genuine learning rather than temporary success with AI assistance.

**Responsibilities.** Conduct baseline and periodic assessments, measure unaided tactical and strategic tasks, track recurring mistake frequency, retention, improvement in training matches and course mastery. Separate time controls and assisted/unassisted activity. Report confidence and comparable sample sizes.

**Implementation.** Go scoring and aggregation service with held-out assessment positions and consistent analysis profiles. Use comparable cohorts of positions and stable scoring policies when measuring trends; prevent repeat exposure from inflating test scores. Track official external rating changes only when authorized data is available, and present them as noisy secondary indicators.

**Outputs.** Skill reports, progress charts, mastered and unresolved objectives, curriculum updates and recommended next assessments. No guaranteed rating improvement claims.

### M22 — Revision and training scheduler

**Purpose.** Organize sustained improvement through manageable sessions and spaced repetition.

**Responsibilities.** Generate a daily/weekly study plan from available time, prioritize overdue concepts, schedule exercises after mistakes, adjust review intervals based on success and surface a balanced mix of new learning and revision.

**Implementation.** Go scheduler and durable PostgreSQL jobs. Start with an interpretable interval algorithm driven by success, hint dependence, difficulty and recency. Support time-zone-aware daily plans; preserve due dates across restarts. Notifications are optional and require user-controlled preferences.

**Outputs.** Daily training queue, review due dates, session completion records and revised course priorities.

### M23 — Persistence, retrieval and caching

**Purpose.** Preserve the application's durable state and provide efficient, authorized access to learning context.

**Responsibilities.** Store accounts, games, position histories, variations, engine evidence, sessions, skill events, courses, assessments and job state. Provide user-scoped retrieval, full-text search, cache expiry, data export and deletion support.

**Implementation.** PostgreSQL as the system of record with `pgx`, `sqlc`-generated queries and versioned SQL migrations. Use JSONB for versioned flexible payloads only where relational columns are not more appropriate. Cache analysis by a hash of relevant position/history, engine identity, options and search profile; attach source and tenant access rules to retrieved game evidence. Cross-user reuse of pure engine analysis, if enabled, must exclude personal data and avoid exposing private game existence. Add pgvector or Redis only when measured requirements justify them.

**Outputs.** Transactionally consistent records, indexed retrieval, reproducible analysis evidence and controlled data lifecycle.

### M24 — Background processing and resource management

**Purpose.** Keep the interactive interface responsive while expensive work executes reliably.

**Responsibilities.** Run import, batch analysis, skill aggregation, course drafting, exercise verification and review scheduling jobs. Deduplicate work, retry transient failures with backoff, report progress, support cancellation, recover after restarts and enforce per-user resource quotas.

**Implementation.** Go workers using a PostgreSQL-backed durable job queue such as River [R11]. Enqueue jobs transactionally with application changes, keep payloads small (IDs rather than full games), and use idempotent handlers. Separate interactive and batch priorities. Avoid holding database transactions during engine searches or LLM calls. Use bounded goroutines and contexts rather than launching unbounded processes.

**Outputs.** Job states, progress events, persisted results, failure reasons and queue metrics. Design for retryable at-least-once processing, not assumed exactly-once execution.

### M25 — Administration, security and observability

**Purpose.** Operate the product safely as a self-hosted installation or hosted multi-user service.

**Responsibilities.** Configuration, connector approval flags, account administration, engine/provider status, job inspection, resource limits, audit records, metrics, backup and recovery procedures. Restrict administrative functions to authorized roles and minimize exposure of student data.

**Implementation.** Go middleware, structured `slog` logging, OpenTelemetry instrumentation, health/readiness endpoints and optional Prometheus/Grafana containers. Track engine latency, CPU/memory, queue backlog, LLM usage, validation failures and import errors. Secrets enter via deployment configuration or mounted secret files; no credentials in logs or source control.

**Outputs.** Health status, diagnostics, usage reports, alerts and administrative audit trail. The initial admin surface can be limited to a protected settings page and operational CLI.

### M26 — Voice and accessibility extensions

**Purpose.** Make the instructor feel like an interactive private tutor and support different learning and accessibility needs.

**Responsibilities.** Optional speech input, spoken explanations, interruption and synchronized board demonstrations. Provide transcripts and preserve access to text-based controls. Core accessibility (keyboard navigation, non-color-only annotations, descriptive labels, readable notation and responsive layout) belongs in the MVP even if voice is deferred.

**Implementation.** Browser audio capture and playback with Go adapters for approved hosted speech-to-text and text-to-speech APIs. Obtain consent, define audio retention, support cancellation and keep chess-related actions subject to the same validated tool interface as text.

**Outputs.** Transcripts, synchronized instructional events and optional audio streams. Voice must not become the authority for game state.

## 6. LLM tool interface

The instructor accesses chess and student data through typed, authorized application tools. Each call is scoped to an authenticated student and session; the model cannot choose another student's identity or elevate permissions.

### 6.1 Proposed tools

| Tool | Purpose | Access |
| --- | --- | --- |
| `get_student_profile` | Retrieve skill evidence, goals and preferences | Read |
| `list_completed_games` | Search authorized historical games | Read |
| `get_game_position` | Retrieve a specific historical or training position | Read |
| `get_legal_moves` | Retrieve legal moves for a position | Read, mode-scoped |
| `analyze_position` | Obtain bounded Stockfish analysis | Read, mode-scoped |
| `compare_moves` | Evaluate specified legal alternatives | Read, mode-scoped |
| `get_position_features` | Retrieve verified tactical/strategic features | Read, mode-scoped |
| `retrieve_concepts` | Retrieve curated teaching knowledge | Read |
| `get_course_progress` | Retrieve current curriculum state | Read |
| `show_variation` | Display a validated hypothetical line on the board | Session action |
| `highlight_squares` | Display authorized board annotations | Session action |
| `create_simulation` | Create a training branch | Controlled write |
| `create_training_match` | Prepare an internal match configuration | Controlled write |
| `propose_exercise` | Draft an exercise for deterministic verification | Proposed write |
| `propose_course_update` | Draft a change to the curriculum | Proposed write |
| `record_learning_observation` | Propose an evidence-linked observation | Proposed write |

Writes that alter a student's game or learning state require application-level validation; user confirmation is appropriate for consequential course changes or starting a match. Skill mastery is computed by the assessment service, not set directly by a model tool. Examination sessions deny move assistance even when the LLM requests it.

### 6.2 Example analysis contract

Conceptual Go types; final API schemas should be versioned and generated into TypeScript clients.

```go
type AnalyzePositionRequest struct {
    PositionID string   `json:"position_id"`
    Profile    string   `json:"profile"` // interactive, critical, verification
    MultiPV    int      `json:"multi_pv"`
    RootMoves  []string `json:"root_moves,omitempty"`
}

type EngineScore struct {
    Centipawns *int `json:"centipawns,omitempty"`
    MateIn     *int `json:"mate_in,omitempty"`
    Perspective string `json:"perspective"` // white, black
    Bound       string `json:"bound"`       // exact, lower, upper
}

type CandidateLine struct {
    MovesUCI []string    `json:"moves_uci"`
    Score    EngineScore `json:"score"`
    Depth    int         `json:"depth"`
    Nodes    uint64      `json:"nodes"`
}

type PositionAnalysis struct {
    EvidenceID string          `json:"evidence_id"`
    PositionID string          `json:"position_id"`
    Engine     string          `json:"engine"`
    Profile    string          `json:"profile"`
    Lines      []CandidateLine `json:"lines"`
    Complete   bool            `json:"complete"`
}
```

The application resolves `PositionID` against a user-authorized, history-bearing snapshot and submits that validated snapshot to the private engine gateway. Server-side policy clamps `MultiPV`, search budget and legal root moves; the gateway independently checks its engine inputs. The score representation permits centipawns or mate distance, not both simultaneously; validators enforce that invariant. `Complete` indicates whether the configured request completed, not proof of optimal play.

### 6.3 Instructor response contract

Separate natural-language teaching from executable UI actions. A response may contain streamed text, a question, evidence IDs, board actions (highlight, preview line, jump to position) and proposed next tasks. UI actions are schema-validated and checked against the exact board revision before they execute. Free-form model text is never interpreted as code or a move command.

### 6.4 Reliability strategy

Ground chess explanations in verified move sequences, structured position features and curated concepts. Validate all machine-actionable moves, positions and displayed scores. Natural-language claims cannot be guaranteed correct merely by legal-move checking; use expert evaluation, adversarial fixtures, uncertainty wording and targeted review for tactical/strategic statements. If evidence is insufficient, the instructor should request analysis or state that a claim has not been established.

## 7. Core user workflows

### 7.1 Onboarding and first personalized course

1. Student creates an account, selects experience, goals and weekly study time.
2. Student uploads authorized PGNs or selects an approved completed-game source. With no games, the instructor offers diagnostic tasks.
3. Workers validate and deduplicate games, analyze positions and identify critical moments.
4. The student intelligence module establishes an initial skill profile with confidence levels.
5. Curriculum planner selects priority topics and creates a short course using relevant positions.
6. Dashboard presents the findings, explains why each topic matters and starts the first lesson.

### 7.2 Completed-game review

```mermaid
sequenceDiagram
    participant U as Student browser
    participant A as Go API
    participant I as Instructor orchestrator
    participant E as Engine gateway
    participant D as PostgreSQL
    U->>A: Open completed game / critical position
    A->>D: Load history and verified evidence
    A->>I: Start review with student context
    I->>E: Request additional bounded analysis if needed
    E-->>I: Verified candidate lines and scores
    I-->>A: Teaching response and validated board actions
    A-->>U: Stream explanation and display variation
    U->>A: Answer question / choose legal move
    A->>D: Persist attempt and assistance metadata
```

### 7.3 Learning from a past mistake

A learner repeatedly fails to notice opponent threats. The system selects an appropriate position from a completed game, removes the original continuation from the training view, asks the student to identify the threat, offers graded hints if needed, verifies candidate defensive moves and allows the student to continue from a safer branch. A later unassisted exercise uses a different position to measure transfer of the skill.

### 7.4 Simulated match and reassessment

The student selects a difficulty and learning objective, such as converting a favorable endgame. The server initializes an internal match from a curated or historical training position. The student and engine alternate legal moves. After completion, the same analysis pipeline evaluates decisions, records assistance and updates skill evidence. A subsequent course revision is based on the demonstrated outcome rather than the result alone.

## 8. Browser interface and experience

### 8.1 Primary workspaces

| Workspace | Main contents |
| --- | --- |
| Dashboard | Today's training, current course, skill priorities, recent games and progress. |
| AI Instructor | Conversational coach, interactive board, context selection and guided learning. |
| Game Library | Imported completed games, filters, import status and analysis reports. |
| Game Laboratory | Critical moments, move timeline, evaluation graph and guided walkthrough. |
| Chess Academy | Personalized courses, lesson player and progress by concept. |
| Exercise Trainer | Daily tasks, hints, attempts and spaced repetition. |
| Simulation Laboratory | Alternative branches, plan comparison and exploratory analysis. |
| Training Arena | Internal matches, clocks, opponent configuration and review. |
| Opening & Endgame | Repertoire and technique-specific training. |
| Player Profile | Skill estimates, supporting evidence, trends and preferences. |
| Settings | Data imports, privacy, hosted AI data-sharing preferences and accessibility. |

### 8.2 Main instructional workspace

```text
┌─────────────────────────────────────────────────────────────────────┐
│ Mentor64              | Current lesson / game | Mode | User settings │
├───────────────────┬───────────────────────────┬─────────────────────┤
│ Learning context  │                           │ AI instructor       │
│                   │     Interactive board     │                     │
│ Course outline    │                           │ Explanation         │
│ Critical moments  │   Evaluation / highlights │ Questions           │
│ Skill objectives  │                           │ Hints / responses   │
│ Related games     │       Move controls       │ Evidence links      │
├───────────────────┴───────────────────────────┴─────────────────────┤
│ Move list | Variation tree | Analysis graph | Practice controls    │
└─────────────────────────────────────────────────────────────────────┘
```

On smaller screens, stack the board and instructor conversation with accessible tabs for move lists and course context. Keep the current position visible during instruction. The layout is a functional proposal, not a final visual design.

### 8.3 API and live updates

| Interface | Example | Purpose |
| --- | --- | --- |
| REST | `POST /api/v1/imports` | Import an authorized PGN batch. |
| REST | `POST /api/v1/imports/online` | Fetch one batch of completed games from an enabled source. |
| REST | `GET /api/v1/games/{id}/analysis` | Retrieve persisted game analysis. |
| REST | `GET /api/v1/profile/skills` | Retrieve skill profile. |
| REST | `POST /api/v1/courses/generate` | Request a personalized plan. |
| REST | `POST /api/v1/instructor/sessions/{id}/messages` | Submit a coaching message. |
| SSE | `GET /api/v1/instructor/sessions/{id}/events` | Stream ordered teaching and board events. |
| REST | `POST /api/v1/simulations` | Initialize a variation session. |
| REST | `POST /api/v1/matches` | Initialize an internal training match. |
| WebSocket | `/api/v1/matches/{id}/ws` | Exchange validated move requests, clocks and game events. |
| SSE | `GET /api/v1/jobs/{id}/events` | Display background job progress. |

Use OpenAPI for REST contracts and explicit versioned event schemas for streams. Validate access to every resource ID, enforce WebSocket origin checks, and support reconnect/replay using event IDs or a fresh snapshot. Routes are indicative, not a finalized API specification.

## 9. Data architecture

### 9.1 Principal entities

| Entity | Important fields and relationships |
| --- | --- |
| `users`, `learner_settings` | Account, goals, preferences, consent and time zone. |
| `game_sources`, `import_runs` | Source, authorization status, cursors, errors and provenance. |
| `games` | Owner, source ID, external ID, PGN, result, color, time control, ratings, completion time. |
| `positions`, `game_plies` | FEN, history reference, parent/game relationship, move notation, optional clock. |
| `analysis_runs`, `analysis_lines` | Position reference, engine version, configuration, score, PV, depth, nodes and stability. |
| `position_features`, `critical_moments` | Detected motifs, turning points and supporting evidence. |
| `skills`, `skill_evidence`, `skill_estimates` | Concept ID, observations, assistance, confidence, score, timestamps. |
| `concepts`, `concept_prerequisites` | Curated definitions, prerequisites, sources and review status. |
| `courses`, `course_versions`, `lessons`, `lesson_steps` | Objectives, ordering, content, validation and completion criteria. |
| `exercises`, `exercise_attempts` | Starting position, solutions, scoring, answers and hint history. |
| `instructor_sessions`, `messages`, `memory_records` | Conversation context, validated observations and retention settings. |
| `simulation_sessions`, `variation_nodes` | Original reference, branching history and hypothetical moves. |
| `training_matches`, `match_events` | Rules, opponent, board revision, clocks, moves, result and assistance. |
| `assessments`, `assessment_attempts` | Held-out tasks, results and independent mastery evidence. |
| `review_schedule` | Concept/exercise due date, interval and review history. |
| `jobs`, `audit_events`, `usage_records` | Durable work, security events and resource accounting. |

### 9.2 Storage and provenance rules

- Preserve the original imported record and keep derived analysis separately versioned.
- Preserve full move history where necessary; do not identify repetition-sensitive states solely by FEN.
- Make external game imports idempotent using source IDs and content-based deduplication.
- Link conclusions to specific game positions, engine runs, exercises or student responses.
- Keep LLM summaries distinct from verified evidence. Store model/prompt versions where useful, without collecting unnecessary sensitive prompts.
- Use user ownership checks, database constraints, transactions and migrations. Retain/delete derived personal data consistently with source deletion.
- Maintain a backup and restore plan for PostgreSQL and any external file volumes. Avoid a separate object store until upload scale or artifact size warrants it.

## 10. Go-first technology stack

The baseline deliberately avoids Python backend services, a JavaScript server tier, Redis, a dedicated vector database and Kubernetes. Add them only when their benefits outweigh operational complexity.

| Area | Recommended implementation | Reason |
| --- | --- | --- |
| Backend language | Go, pinned supported stable release | Efficient concurrency, straightforward deployment and typed application logic. |
| HTTP API | `net/http` + `chi` | Small, idiomatic Go HTTP stack. |
| Chess rules | `corentings/chess/v2` behind a domain adapter | Go-native board and notation support; validate exact version. |
| Chess engine | Stockfish 19 native executable | Strong UCI-based calculation, isolated from business logic. |
| Engine integration | Go `os/exec`, UCI adapter, process pool | Supervised, resource-bounded engine execution. |
| LLM integration | Go interfaces for hosted HTTPS APIs via HTTP clients or official SDKs | Avoid model vendor lock-in and Python orchestration dependencies. |
| Database | PostgreSQL | Relational state, transactions, JSONB, full-text search and durable jobs. |
| Database access | `pgx` + `sqlc` | Typed SQL and explicit data access. |
| Migrations | `goose` or equivalent; choose one (baseline: goose) | Repeatable schema changes. |
| Background jobs | River with PostgreSQL | Durable Go jobs without a mandatory second datastore. |
| Frontend | React + TypeScript + Vite | Responsive interactive SPA with a separate Go backend. |
| Frontend state | TanStack Query + Zustand (small UI store) | Server cache plus local board/session UI state. |
| Chessboard | `react-chessboard` (candidate) | Browser chessboard rendering and interaction. |
| Styling and charts | CSS/Tailwind, accessible components, Recharts | Responsive UI and understandable progress visualization. |
| Live communication | SSE + Go WebSocket library (e.g., coder/websocket) | Token streaming, match events and reconnectable progress. |
| API specification | OpenAPI and generated TypeScript client | Consistent contracts across Go and browser. |
| Gateway | Nginx | Serve the SPA, proxy REST, stream SSE without buffering, upgrade WebSockets and terminate production TLS. |
| Observability | `slog`, OpenTelemetry; optional Prometheus/Grafana | Structured diagnostics and measurable reliability. |
| Deployment | Docker, Docker Compose v2 | Reproducible local and single-host deployment. |
| Testing | Go test/fuzz/race, testcontainers-go, Vitest, Playwright | Domain correctness, integration and end-to-end testing. |

Choose and pin exact compatible Go, Node, database and package versions during implementation. Audit dependencies and their licenses, including board artwork and engine assets, before redistribution.

## 11. Dockerized deployment

### 11.1 Container topology

| Container/service | Role | Exposure |
| --- | --- | --- |
| `web` | Nginx serves built React assets and proxies REST, SSE and WebSockets | Only public HTTP(S) entry point |
| `api` | Go application API and interactive orchestration | Private application network |
| `worker` | Go durable jobs, imports, batch analysis and learning pipelines | Private network |
| `engine` | Go engine gateway and Stockfish 19 child-process pool | Private network; no public UCI access |
| `postgres` | Application database and durable queue | Private network; persistent volume |
| `migrate` | One-shot database migration binary | Private network; runs before API/workers |
| `prometheus`, `grafana` (optional) | Metrics collection and dashboards | Private or authenticated admin access |

The application, database and chess engine run in containers. All generative instruction requires an approved external API, network access and a server credential. The browser connects only to Nginx. Approved remote game sources are optional and have independent permissions.

### 11.2 Compose blueprint

Illustrative deployment contract, **not an executable Compose file delivered with this document**. Dockerfiles, entrypoints, image tags, environment variables, migration commands, health probes and secrets must be implemented and integration-tested.

```yaml
services:
  web:
    build:
      context: .
      dockerfile: deploy/web.Dockerfile
    ports:
      - "127.0.0.1:8080:80"
    depends_on:
      api:
        condition: service_healthy
    networks: [app, ingress]
    restart: unless-stopped

  api:
    build:
      context: .
      dockerfile: deploy/go.Dockerfile
      target: api
    environment:
      ENGINE_URL: http://engine:8081
      DB_PASSWORD_FILE: /run/secrets/db_password
      LLM_API_BASE_URL: ${LLM_API_BASE_URL:-}
      LLM_MODEL: ${LLM_MODEL:-}
      LLM_API_KEY_FILE: /run/secrets/llm_api_key
    secrets: [db_password, llm_api_key]
    depends_on:
      migrate:
        condition: service_completed_successfully
      engine:
        condition: service_healthy
    networks: [app, egress]
    restart: unless-stopped

  worker:
    build:
      context: .
      dockerfile: deploy/go.Dockerfile
      target: worker
    environment:
      ENGINE_URL: http://engine:8081
      DB_PASSWORD_FILE: /run/secrets/db_password
      LLM_API_BASE_URL: ${LLM_API_BASE_URL:-}
      LLM_MODEL: ${LLM_MODEL:-}
      LLM_API_KEY_FILE: /run/secrets/llm_api_key
    secrets: [db_password, llm_api_key]
    depends_on:
      migrate:
        condition: service_completed_successfully
      engine:
        condition: service_healthy
    networks: [app, egress]
    restart: unless-stopped

  engine:
    build:
      context: .
      dockerfile: deploy/engine.Dockerfile
      args:
        STOCKFISH_VERSION: "19"
    environment:
      ENGINE_POOL_SIZE: "2"
      ENGINE_THREADS: "1"
      ENGINE_HASH_MB: "128"
    cpus: 2.0
    mem_limit: 1g
    networks: [app]
    restart: unless-stopped

  postgres:
    image: ${POSTGRES_IMAGE:?set a pinned PostgreSQL image}
    environment:
      POSTGRES_DB: chess_instructor
      POSTGRES_USER: chess
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
    secrets: [db_password]
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: [CMD-SHELL, "pg_isready -U chess -d chess_instructor"]
      interval: 5s
      timeout: 3s
      retries: 12
    networks: [app]
    restart: unless-stopped

  migrate:
    build:
      context: .
      dockerfile: deploy/go.Dockerfile
      target: migrate
    environment:
      DB_PASSWORD_FILE: /run/secrets/db_password
    secrets: [db_password]
    depends_on:
      postgres:
        condition: service_healthy
    networks: [app]
    restart: "no"

networks:
  app:
    internal: true
  ingress: {}
  egress: {}

volumes:
  postgres_data: {}

secrets:
  db_password:
    file: ./secrets/db_password.txt
  llm_api_key:
    file: ./secrets/llm_api_key.txt
```

**Implementation notes:**

- The API and engine images must supply real `HEALTHCHECK` definitions (or Compose healthchecks) for `service_healthy` dependencies. Health checks should verify application readiness, not just an open port.
- Verify the data path for the pinned PostgreSQL image. The example shares a database credential for development. In production, give the API, worker and migration command separate limited roles and mounted secrets. `.env` is a development convenience, not the production secrets mechanism.
- Create both secret files outside version control and exclude them from build contexts. Only API and worker receive the provider key. Set `LLM_API_BASE_URL` to an approved hosted HTTPS endpoint and `LLM_MODEL` to its model ID. For development without coaching, supply an empty key file and leave both settings blank. Report coaching as disabled. Reject partial or unapproved configuration before sending data.
- In a production override, expose Nginx on the required public ports, mount and renew TLS certificates, redirect HTTP to HTTPS and protect administrative routes. Serve SPA routes with a fallback to `index.html`. Preserve `/api/` paths and upstream error responses, disable proxy buffering for SSE and forward WebSocket upgrade headers [R10]. Restrict API and worker egress to approved destinations. A Docker network alone is not a domain-level allowlist.
- Engine pool settings are starting values, not capacity guarantees. Benchmark actual CPU architecture, search loads and RSS before deploying. Pin and verify the Stockfish release binary or source, and include corresponding source and licensing information as required.

### 11.3 Build and operational model

Use multi-stage Dockerfiles: compile Go binaries in a pinned Go builder image, build the React SPA with a pinned Node image, and serve static assets in the Nginx runtime. Build or fetch the verified Stockfish 19 release for supported architecture and package it with the Go gateway in a dedicated engine image. Use non-root runtime users where practical, minimal images, read-only filesystems for stateless services where supported, restricted Linux capabilities and graceful termination.

Expected developer commands after implementation:

```bash
docker compose up --build -d
docker compose exec -T web nginx -t
docker compose logs -f api worker engine
```

The default development URL is intended to be `http://localhost:8080`. Restarting containers must not discard games, learning records or queued jobs. Implement tested backup/restore and migration procedures. Horizontal worker and engine scaling can be added independently after measuring throughput; move to an orchestrator only when multi-host requirements emerge.

## 12. Repository structure

```text
mentor64/
├── cmd/
│   ├── api/                  # Go HTTP API entry point
│   ├── worker/               # Go durable job runner
│   ├── engine/               # Go Stockfish gateway
│   └── migrate/              # Schema migration command
├── internal/
│   ├── account/              # M02
│   ├── chess/                # M03: domain rules and notation
│   ├── engine/               # M04: UCI, process pool, client
│   ├── instructor/           # M05: teaching workflows
│   ├── llm/                  # M06: hosted API adapters and tool registry
│   ├── ingest/               # M07: approved game-source adapters
│   ├── analysis/             # M08: game and move analysis
│   ├── features/             # M09: chess evidence detectors
│   ├── student/              # M10: learner model
│   ├── memory/               # M11
│   ├── knowledge/            # M12
│   ├── curriculum/           # M13
│   ├── lesson/               # M14
│   ├── exercise/             # M15
│   ├── walkthrough/          # M16
│   ├── simulation/           # M17
│   ├── match/                # M18
│   ├── opponent/             # M19
│   ├── academy/              # M20
│   ├── assessment/           # M21
│   ├── revision/             # M22
│   ├── store/                # M23: repositories / generated SQL
│   ├── jobs/                 # M24
│   ├── admin/                # M25
│   ├── transport/            # HTTP, SSE, WebSocket adapters
│   └── platform/             # Config, auth middleware, telemetry
├── web/                      # M01: React / TypeScript / Vite SPA
│   ├── src/
│   │   ├── app/
│   │   ├── components/
│   │   ├── features/
│   │   ├── hooks/
│   │   ├── api/
│   │   └── styles/
│   ├── package.json
│   └── vite.config.ts
├── content/                  # Curated concepts and lesson templates
├── prompts/                  # Versioned LLM teaching prompts
├── api/                      # OpenAPI and event schemas
├── db/
│   ├── migrations/
│   └── queries/
├── deploy/                   # Dockerfiles, nginx.conf, monitoring config
├── testdata/                 # Authorized PGNs, FENs and test fixtures
├── docs/                     # Product and architecture documentation
├── compose.yaml
├── compose.production.yaml
├── .env.example
├── go.mod
└── README.md
```

Keep chess domain code independent of transport, model providers and storage. Define application interfaces at consumer boundaries. Use a single root Go module initially; avoid distributing shared logic into separately versioned services prematurely.

## 13. Security, privacy, licensing and fair play

| Requirement | Design response |
| --- | --- |
| Chess.com imports | Use the read-only Published Data API for completed standard games only. Require per-batch processing rights and keep live-game feeds and outbound move submission out of the connector. |
| Fair play | Completed external games only, no live-game feeds, browser overlay, automatic move submission or real-time external assistance [R12]. |
| Training-only custom positions | Clearly label custom analysis as training; use source checks and user attestation as appropriate. Arbitrary manually entered positions cannot reliably be proven unrelated to a live game. |
| Examination integrity | Server-side denial of instructor hints, engine evaluation and answer tools during independent tests. This is not a claim of tamper-proof external exam proctoring. |
| Account and session security | Secure cookies, CSRF defenses, authentication, user-scoped authorization, rate limits and appropriate password/OIDC controls. |
| Untrusted inputs | Limit PGN size and game count, validate FEN/PGN, sanitize model-rendered Markdown, handle prompt injection and constrain external URLs. |
| Personal data | Minimize collection, support export/correction/deletion, restrict operator access and define retention for games, messages and learning records. |
| Hosted LLM privacy | Disclose transmitted data, provider retention and processing terms and applicable transfer requirements. Omit unnecessary identities. Allow users to decline AI processing and keep deterministic training available. Enforce this choice for background jobs too. |
| Licensing | Review GPLv3 obligations for redistributed Stockfish binaries/images and corresponding source. Separately audit Go, JS, provider and content terms. |
| Infrastructure | Private DB/engine endpoints, secrets outside source control, TLS in production, least privilege, backups and vulnerability scans. |

For EU deployments, assess applicable GDPR roles, lawful bases, privacy notices, processor agreements, international transfers and deletion/export obligations. Self-hosting the application still involves external processing whenever hosted AI features are used. Separate user-upload rights from the application's rights to reuse data for training, publication or commercial aggregation; no global model training on learner data is required for the proposed product.

## 14. Performance and operational requirements

The following are proposed engineering targets for a reference deployment, not measured guarantees.

| Metric | Initial target / policy |
| --- | --- |
| Ordinary API reads | p95 below 300 ms under benchmarked normal load, excluding external work. |
| Interactive engine response | Prefer bounded sub-second to ~2-second searches where suitable; show progress or deepen asynchronously. |
| Coach streaming | Aim for first useful streamed content within ~3 seconds on a healthy configured model; expose waiting/tool status for slower requests. |
| Match responsiveness | Acknowledge legal student moves promptly; enforce search and clock budgets for opponent turns. |
| Batch analysis | Asynchronous, resumable, quota-controlled; publish progress instead of blocking the browser. |
| Chess state integrity | No accepted illegal move or silently corrupted history in validated flows. |
| Recovery | Persist completed state transitions and jobs; test container restarts and database restoration. |
| Capacity | Bound engine pool size, threads, hash memory, hosted API concurrency and queue consumption. |

### Resource strategy

Batch screening is usually cheaper than deep analysis at every ply. Reuse verified analysis where context and search configuration match, deepen only consequential positions, and generate explanations on demand. Cap LLM tokens and tool loops, summarize older sessions and use smaller suitable models for routine classification where validated. Prefer resource isolation and priority scheduling so a large historical import cannot starve an active training match.

Size the host for game volume, engine search depth, database load and concurrency. Benchmark on supported hosts. Measure provider latency, quotas, token consumption and spend separately.

## 15. Quality assurance and product evaluation

### 15.1 Technical validation

| Test category | Coverage |
| --- | --- |
| Chess rules | Legal move generation, perft fixtures, promotion, castling, en passant, checkmate, repetition, draw and timeout edge cases. |
| Engine integration | UCI handshake, score perspective, MultiPV parsing, mate scores, malformed input, cancellation, process death and restart. |
| Data ingestion | Duplicate imports, invalid PGNs, unsupported variants, missing clock data, permission flags, throttling and resumability. |
| LLM grounding | Hallucinated variations, inconsistent claims, tool errors, malformed tool arguments, prompt injection and unsupported strategy assertions. |
| Lessons and exercises | Prerequisites, alternative solutions, hint accounting, solution verification and mastery rules. |
| Match state | Clock behavior, simultaneous requests, stale revisions, reconnect, opponent failure and outcome consistency. |
| Access control | Tenant isolation, session authentication, admin restrictions and examination-mode tool denial. |
| Deployment | Clean Compose startup, migrations, readiness, shutdown, volume persistence, Nginx routing, hosted API configuration, outage behavior and recovery. |
| Browser UX | Board synchronization, keyboard access, mobile layouts, streamed messages and end-to-end learning flows. |

Use fixed analysis fixtures and pinned engine builds for regression testing. Different search configurations or CPU scheduling can affect engine lines; test correctness and acceptable tolerances rather than requiring identical moves in every equal position.

### 15.2 Educational evaluation

Measure whether students recognize threats, calculate alternatives, retain concepts and avoid recurring mistakes on unfamiliar positions. Track unaided task performance, delayed recall, skill-specific error rates, internal match performance and lesson engagement. When authorized, monitor external ratings as supplementary evidence. Assess instructor explanations with experienced chess coaches and compare a personalized-course cohort against a conventional engine-review baseline, accounting for starting skill and time spent training.

### 15.3 MVP release acceptance

A release candidate should demonstrate the full learning loop on a clean container deployment: ingest authorized completed games, validate and analyze them, create a traceable initial skill profile, generate a coherent course, deliver a board-synchronized lesson, conduct a game walkthrough, verify a personalized exercise, branch a simulation, finish a training match and update the student's profile using recorded evidence. Restart recovery and deletion controls must also be tested. Exercise the same import, deduplication and recovery path for each enabled source, including Chess.com.

## 16. Development roadmap and MVP

| Phase | Deliverables | Completion criterion |
| --- | --- | --- |
| 1 — Foundation | Go monorepo, Compose, PostgreSQL migrations, React chessboard, rules adapter, accounts | Legal games and durable state on a clean deployment. |
| 2 — Engine & analysis | Stockfish 19 gateway, engine fixtures, PGN ingestion, analysis pipeline | Imported completed games yield reproducible, traceable critical-position reports. |
| 3 — Instructor | Hosted LLM API adapter, typed tools, evidence-grounded explanations, interactive walkthrough | Coach can discuss real game positions without inventing machine-actionable moves. |
| 4 — Personalized academy | Skill profile, knowledge base, curriculum, lesson player, exercise generator, revision | Student receives and completes an individualized course with verified exercises. |
| 5 — Simulation & arena | Variation branching, internal engine matches, difficulty, assessment mode | Student can replay mistakes and finish an independently scored training game. |
| 6 — MVP hardening | Progress reports, access controls, privacy, observability, testing and deployment docs | End-to-end acceptance criteria pass; authorized sources only. |
| 7 — Advanced expansion | Human-like opponents, deeper opening/endgame tools, voice, advanced assessment, approved additional sources | Each feature validated against learning and operational goals. |

The recommended MVP is a narrow but complete vertical slice: a student imports a modest collection of completed games (e.g., 30–50, if available), receives an evidence-backed profile, works through a short personalized course, practices their own mistakes, and completes a simulated game followed by reassessment. Prioritize correctness and teaching value over a vast library of features.

## 17. Risks and open decisions

| Risk / decision | Proposed mitigation or default |
| --- | --- |
| External data rights | Record source provenance and per-batch processing rights. Keep the approved-source and synthetic-PGN paths independent of any one provider. |
| Incorrect LLM explanations | Verified tools, position features, curated knowledge, expert review and explicit uncertainty. |
| Weak personalization evidence | Diagnostic tasks, confidence estimates, separate assisted/unassisted records and conservative skill updates. |
| Unrealistic engine opponents | Calibrate difficulty against learners; defer specialist human-move models until basic training is validated. |
| Engine and LLM operating costs | Bounded searches, priority queues, cache, on-demand explanations and provider budgets. |
| Provider availability / lock-in | Go abstraction, tested hosted API adapters, graceful degradation. |
| License obligations | Track source/build artifacts, review provider terms and dependencies, document redistribution responsibilities. |
| Overengineering | Modular Go application; PostgreSQL-backed jobs; no mandatory Redis, vector service or Kubernetes initially. |
| Educational effectiveness | Evaluate retention and transfer on unseen tasks before making claims of improvement. |

**Decisions still to make:** product name and branding; single-user versus multi-tenant launch model; approved hosted API provider, model IDs, data handling and spend limits; exact package versions; scope of curated teaching content; engine search budgets; privacy and retention policy; commercial distribution model and related license review.

Nginx is the web gateway. All LLM capabilities use hosted APIs through Go. The specification does not include working code, executable deployment files, a capacity benchmark or a validated teaching model.

## 18. References

Technical references reviewed for this proposal on December 13, 2026. Project documentation and third-party terms can change; verify them again before implementation and release.

| Ref | Source | Relevance |
| --- | --- | --- |
| R1 | [Stockfish 19 release announcement](https://stockfishchess.org/blog/2026/stockfish-19/) | Release date, features, stricter input validation. |
| R2 | [Official Stockfish repository and license](https://github.com/official-stockfish/Stockfish) | Engine source, UCI and GPLv3 licensing. |
| R3 | [Official Stockfish documentation](https://official-stockfish.github.io/docs/) | UCI usage, configuration and engine guidance. |
| R4 | [Go chess library repository](https://github.com/corentings/chess) | Go chess rules and notation library candidate. |
| R5 | [react-chessboard repository](https://github.com/Clariity/react-chessboard) | React board component and license. |
| R6 | [Chess.com Published Data API](https://www.chess.com/news/view/published-data-api) | Public read-only data endpoints and usage. |
| R9 | [Lichess open database](https://database.lichess.org/) | Eligible open game datasets for development. |
| R10 | [Nginx WebSocket proxying](https://nginx.org/en/docs/http/websocket.html) and [proxy buffering](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_buffering) | Gateway configuration for match and instruction streams. |
| R11 | [River Go job queue](https://github.com/riverqueue/river) | Durable PostgreSQL-backed work processing. |
| R12 | [Chess.com Fair Play rules](https://support.chess.com/en/articles/8568369-what-do-i-need-to-know-about-fair-play-on-chess-com) | Restriction on external assistance in ongoing games. |
| R13 | [Lichess game export](https://lichess.org/api#tag/Games/operation/apiGamesUser) | User game history and finished-game filters. |
| R14 | [Classic Chess public archive](https://classicchess.com/api/docs/public/) | Publicly shared personal game PGNs. |

---

**Product definition:** A browser-based, Go-first, Dockerized personal chess academy in which Stockfish 19 supplies computational chess intelligence, a hosted LLM API delivers personalized instruction, and a persistent learner model connects game analysis to courses, practical simulations and measurable independent improvement.
