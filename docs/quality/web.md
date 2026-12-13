# React, TypeScript and Vite

[Gate rules](README.md) · [Wire contracts](contracts.md)

## Code review

- Enable strict TypeScript. Parse external values from `unknown`, use generated API types and exhaustive event handling. Avoid unchecked assertions, implicit `any` and suppressed type errors.
- Use React Router for workspace navigation and TanStack Query for snapshots. Include owner, resource and mode in cache identity. Clear private data and close streams on logout, account or mode change. Keep Zustand limited to transient UI such as orientation, selection and panel state.
- Derive the board, move list, chart and instructor cursor from the same authoritative position. Roll back rejected optimistic moves. Render server clocks as estimates until the next event. Keep subscriptions cancellable with cleanup on unmount.
- Wrap the board dependency behind a component with keyboard, click, touch and drag paths. Provide textual notation, visible focus, named squares, keyboard promotion, non-color cues and a table alternative for Recharts. Use shared responsive CSS or Tailwind tokens.
- Treat generated text and PGN comments as untrusted. Disable raw HTML or sanitize with an allowlist. Prevent executable links and remote image tracking. Keep provider credentials and direct provider calls out of Vite and browser storage.

## Pull request gate

Define these package scripts under `web/` with pinned ESLint, TypeScript, Vitest, Vite and Playwright. Run against a clean lockfile install.

```sh
npm ci
npm run lint -- --max-warnings=0
npm run typecheck
npm run test:coverage
npm run build
npm run test:e2e
```

Require zero lint warnings, type errors, failed tests, unhandled rejections and uncaught browser errors. Use Vitest with all eligible source files included, even unimported modules. Require **≥80% statements and ≥75% branches**. Publish coverage, failed browser traces and the production bundle scan.

## Browser gate

| Exercise | Pass condition |
| --- | --- |
| State | Loading, empty, denial, offline, timeout, retry and stale responses all have tested UI states. A late prior-user response never renders. |
| Input | Drag, click, touch and keyboard produce identical move requests. Illegal and out-of-order moves leave no stale pieces or annotations. |
| Layout | Test 360 × 800 and 1440 × 900 in Chromium and a second browser engine. No clipped controls or horizontal page scroll. Current position remains available during instruction. |
| Accessibility | Complete the phase journey without a pointer. Verify focus after dialogs, announced move/result and readable chart data. Require zero serious or critical automated accessibility findings on each changed screen. |
| Streaming | Disconnect and resume through Nginx. Each event applies once. An exam displays zero assistance, including after back navigation or switching tabs. |

Run the full available journey in Playwright. Retain a keyboard review checklist alongside automated results.
