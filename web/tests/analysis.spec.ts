import { test, expect } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { AxeBuilder } from "@axe-core/playwright";

const pgn =
  '[Event "Review"]\n[White "Learner"]\n[Black "Opponent"]\n[Result "0-1"]\n\n1. f3 e5 2. g4 Qh4# 0-1';
test("import, inspect a critical position and reopen the saved report", async ({
  page,
}, info) => {
  const touch = info.project.name.endsWith("touch");
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  const access = async () => {
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
    const result = await new AxeBuilder({ page }).analyze();
    expect(
      result.violations
        .filter((v) => ["serious", "critical"].includes(v.impact ?? ""))
        .map((v) => [v.id, v.nodes.map((n) => n.target)]),
    ).toEqual([]);
  };
  async function activate(text: string) {
    const target = page.getByText(text, { exact: true });
    if (touch) await target.tap();
    else await target.press("Enter");
  }
  await page.goto("/");
  const icon = await page.locator('link[rel="icon"]').getAttribute("href");
  expect(icon).toMatch(/^\/assets\/favicon-.*\.svg$/);
  const favicon = await page.request.get(icon ?? "");
  expect(favicon.headers()["content-type"]).toContain("image/svg+xml");
  expect(await favicon.text()).toContain("<svg");
  await activate("Create an account");
  await page
    .getByLabel("Username")
    .fill("a" + randomUUID().replaceAll("-", "").slice(0, 20));
  await page.getByLabel("Password").fill(randomUUID());
  await activate("Create account");
  await activate("Games");
  await expect(
    page.getByRole("heading", { name: "Completed games" }),
  ).toBeVisible();
  await access();
  const sources = page.getByLabel("Game source");
  if (
    process.env.REHEARSAL_HTTPS_PORT ||
    process.env.ONLINE_IMPORTS === "false"
  ) {
    await expect(sources).toHaveCount(0);
  } else {
    await expect(sources).toBeVisible();
    await expect(sources.locator('option[value="chesscom"]')).toBeEnabled();
    await sources.selectOption("lichess");
    await expect(page.getByLabel("Lichess username")).toBeVisible();
    await access();
    await sources.selectOption("classic");
    await expect(page.getByPlaceholder("username/game-slug")).toBeVisible();
    await access();
    await sources.selectOption("pgn");
  }
  await page.getByLabel("Your name in the PGN").fill("Learner");
  if (touch)
    await page.getByLabel("Open PGN file").setInputFiles({
      name: "test.pgn",
      mimeType: "text/plain",
      buffer: Buffer.from(pgn),
    });
  else await page.getByLabel("PGN text").fill(pgn);
  await expect(page.getByLabel("PGN text")).toHaveValue(pgn);
  await page.getByRole("checkbox").press("Space");
  await activate("Import PGN");
  await page
    .getByText("Full analysis", { exact: true })
    .waitFor({ timeout: 30000 });
  await activate("Full analysis");
  await expect(page.getByText("Analysis complete · 4/4")).toBeVisible({
    timeout: 30000,
  });
  await activate("g4 · Critical");
  await expect(page.getByText("Before 2. g4")).toBeVisible();
  await expect(page.locator('[data-square="g2"]')).toHaveAttribute(
    "aria-label",
    "g2 White pawn",
  );
  await expect(page.getByText("Verified alternative")).toBeVisible();
  await expect(page.locator(".pv").first()).toHaveText("g2g4 d8h4");
  await access();
  await page.screenshot({
    path: info.outputPath("analysis.png"),
    fullPage: true,
  });
  await activate("Next");
  await expect(page.getByText("Before 2... Qh4#")).toBeVisible();
  await page.reload();
  await expect(page.getByText("Ply 4 of 4")).toBeVisible();
  await activate("Try this position");
  await expect(page.getByText("Black’s second move")).toBeVisible();
  await expect(page.getByText(/Qh4#/)).toHaveCount(0);
  await activate("Full analysis");
  await expect(page.getByText("Ply 4 of 4")).toBeVisible();
  await activate("Previous");
  await activate("Flip board");
  await expect(page.locator(".square").first()).toHaveAttribute(
    "data-square",
    "h1",
  );
  await activate("← Game library");
  await expect(page.getByText("Learner vs Opponent")).toBeVisible();
  await activate("Today");
  await page.getByLabel("Time for this session").selectOption("5");
  await expect(page.getByText("About 5 min")).toBeVisible();
  for (const id of ["king-safety", "open-white"]) {
    await activate("Choose another");
    await expect(
      page.getByRole("link", { name: "Try an example" }),
    ).toHaveAttribute("href", "/examples/" + id);
  }
  await activate("Choose another");
  await expect(page.getByText("Review a game", { exact: true })).toBeVisible();
  await activate("Choose another");
  await activate("Try one move");
  await expect(page.getByText("White’s second move")).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Hint", exact: true }),
  ).toBeInViewport({ ratio: 1 });
  await expect(
    page.getByRole("button", { name: "Show what happened" }),
  ).toBeInViewport({ ratio: 1 });
  await page.screenshot({ path: info.outputPath("guided.png") });
  await expect(page.getByText("g2g4")).toHaveCount(0);
  for (const name of ["g2", "g3"]) {
    const square = page.locator('[data-square="' + name + '"]');
    if (touch) await square.tap();
    else await square.press("Enter");
  }
  await expect(page.getByText("Your prediction · g2g3")).toBeVisible();
  await activate("Today");
  await activate("Continue review");
  await expect(page.getByText("Your prediction · g2g3")).toBeVisible();
  await activate("Show what happened");
  await expect(page.getByRole("button", { name: "Qh4#" })).toBeVisible();
  await activate("Qh4#");
  await expect(page.getByText("Played in the game · Qh4#")).toBeVisible();
  await activate("Compare");
  await expect(page.getByText(/This alternative avoids/)).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Practice this idea" }),
  ).toHaveAttribute("href", /^\/academy\?practice=king-safety&source=.+/);
  await activate("My notes");
  await page.getByLabel("Entry type").selectOption("summary");
  await page.getByLabel("Topic").selectOption("king safety");
  await page.getByLabel("Private note").fill("Watch the diagonal");
  await activate("Save note");
  await expect(page.getByText("Note saved")).toBeVisible();
  await access();
  await page.reload();
  await expect(page.getByText("Your prediction · g2g3")).toBeVisible();
  await expect(page.getByText("Saved evidence · 2 assists")).toBeVisible();
  await activate("My notes");
  await expect(page.getByLabel("Entry type")).toHaveValue("summary");
  await expect(page.getByLabel("Private note")).toHaveValue(
    "Watch the diagonal",
  );
  await activate("Delete note");
  await expect(page.getByText("Note deleted")).toBeVisible();
  await activate("Progress");
  await activate("See evidence (1)");
  await expect(page.getByText("White move 2")).toBeVisible();
  await access();
  await activate("Today");
  await activate("Continue review");
  await activate("More help");
  await activate("Is it the only move?");
  await expect(page.getByText(/does not prove a unique/)).toBeVisible();
  await activate("Full analysis");
  await expect(page.getByText("Before 2. g4")).toBeVisible();
  await activate("Explore variation");
  await expect(page.getByText("Hypothetical play")).toBeVisible();
  for (const name of ["g2", "g3"]) {
    const square = page.locator('[data-square="' + name + '"]');
    if (touch) await square.tap();
    else await square.press("Enter");
  }
  await expect(page.getByText("Black to move")).toBeVisible();
  await activate("Calculate a continuation");
  await expect(page.getByText(/Possible line/)).toBeVisible();
  await access();
  await activate("Undo");
  await expect(page.getByRole("link", { name: "g2g3" })).toBeVisible();
  await activate("Play this position");
  await activate("Confirm and start match");
  await expect(page.getByText("Your turn")).toBeVisible();
  for (const name of ["g2", "g3"]) {
    const square = page.locator('[data-square="' + name + '"]');
    if (touch) await square.tap();
    else await square.press("Enter");
  }
  await expect(page.getByText(/Moves played · [34]/)).toBeVisible();
  await page.reload();
  await expect(page.getByText("Moves played · 4")).toBeVisible();
  await activate("Today");
  await activate("Resume match");
  await expect(page.getByText("Moves played · 4")).toBeVisible();
  await expect(page.getByText("Your turn")).toBeVisible();
  await access();
  await activate("Resign match");
  await activate("Confirm resignation");
  await expect(page.getByText("Result · 0-1")).toBeVisible();
  await expect(page.getByText("Post-game review")).toBeVisible({
    timeout: 15000,
  });
  await activate("Games");
  await expect(page.getByText("Computer matches")).toBeVisible();
  const finished = page.getByRole("link", { name: /White vs easy/ });
  if (touch) await finished.tap();
  else await finished.press("Enter");
  await expect(
    page.getByRole("heading", { name: "Post-game review" }),
  ).toBeVisible({ timeout: 15000 });
  await activate("Play from here");
  await expect(page.getByText("Hypothetical play")).toBeVisible();
  await expect(page.getByText("Play this position")).toBeVisible();
  await page.goto("/");
  const academy = page.getByRole("link", { name: /^Academy/ });
  if (touch) await academy.tap();
  else await academy.press("Enter");
  await expect(page.getByText("Optional diagnostic")).toBeVisible();
  await activate("Create my plan");
  await expect(page.getByText(/Lesson 1 of \d+ · explain/)).toBeVisible();
  await expect(page.getByText("Look for checks before moving")).toBeVisible();
  await access();
  await activate("Continue");
  await expect(page.getByText(/Lesson 1 of \d+ · demonstrate/)).toBeVisible();
  await page.reload();
  await expect(page.getByText(/Lesson 1 of \d+ · demonstrate/)).toBeVisible();
  await activate("Progress");
  await expect(page.getByText(/1 observation/)).toBeVisible();
  await expect(page.getByText(/low confidence/)).toBeVisible();
  await access();
  expect(errors).toEqual([]);
});

test("independent play closes help in another tab until the terminal event", async ({
  page,
  context,
}, info) => {
  let opened = 0;
  page.on("websocket", () => {
    opened++;
  });
  await page.goto("/");
  await page.getByText("Create an account", { exact: true }).click();
  await page
    .getByLabel("Username")
    .fill("i" + randomUUID().replaceAll("-", "").slice(0, 20));
  await page.getByLabel("Password").fill(randomUUID());
  await page.getByText("Create account", { exact: true }).click();
  await page.getByRole("link", { name: /Play the computer/ }).click();
  const other = await context.newPage();
  await other.goto("/progress");
  await expect(other.getByText("Skill evidence")).toBeVisible();
  await page.getByLabel("Mode").selectOption("exam");
  await page.getByRole("button", { name: "Confirm and start match" }).click();
  for (const tab of [page, other]) {
    await expect(tab.getByText("Your turn")).toBeVisible();
    await expect(tab.getByRole("link", { name: "Games" })).toHaveCount(0);
    await expect(tab.getByText("Skill evidence")).toHaveCount(0);
  }
  expect((await other.request.get("/api/v1/profile/skills")).status()).toBe(
    403,
  );
  if (
    info.project.name === "chromium-keyboard" &&
    process.env.REHEARSAL_HTTPS_PORT
  ) {
    test.setTimeout(65000);
    // Observe two 15-second heartbeat intervals on the original connection.
    await page.waitForTimeout(32000);
    expect(opened).toBe(1);
  }
  for (const name of ["e2", "e4"]) {
    const square = page.locator('[data-square="' + name + '"]');
    if (info.project.name.endsWith("touch")) await square.tap();
    else await square.press("Enter");
  }
  await expect(page.getByText("Moves played · 2")).toBeVisible();
  await page.reload();
  await expect(page.getByText("Moves played · 2")).toBeVisible();
  await page.getByRole("button", { name: "Resign match" }).click();
  await page.getByRole("button", { name: "Confirm resignation" }).click();
  await expect(page.getByText("Result · 0-1")).toBeVisible();
  await expect(page.getByText("Post-game review")).toBeVisible({
    timeout: 15000,
  });
  expect((await other.request.get("/api/v1/profile/skills")).status()).toBe(
    200,
  );
});
