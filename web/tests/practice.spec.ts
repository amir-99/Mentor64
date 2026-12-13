import { test, expect } from "@playwright/test";
import { AxeBuilder } from "@axe-core/playwright";
import { randomUUID } from "node:crypto";

test("saved practice through the gateway", async ({ page }, info) => {
  const touch = info.project.name.endsWith("touch");
  const username = "p" + randomUUID().replaceAll("-", "").slice(0, 20);
  const password = randomUUID();
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  const access = async () => {
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
    const findings = (
      await new AxeBuilder({ page }).analyze()
    ).violations.filter((v) =>
      ["serious", "critical"].includes(v.impact ?? ""),
    );
    expect(findings.map((v) => [v.id, v.nodes.map((n) => n.target)])).toEqual(
      [],
    );
  };
  const button = (name: string) =>
    page.getByRole("button", { name, exact: true });
  const square = (sq: string) => page.locator('[data-square="' + sq + '"]');
  async function activate(name: string) {
    if (touch) await button(name).tap();
    else await button(name).press("Enter");
  }
  await page.goto("/courses/intro");
  await expect(page).toHaveTitle("Practice · Mentor64");
  await expect(page.getByRole("link", { name: "Mentor64" })).toHaveAttribute(
    "href",
    "/",
  );
  await activate("Create an account");
  await access();
  const credentials = async () => {
    await page.getByLabel("Username").fill(username);
    await page.getByLabel("Password").fill(password);
  };
  await credentials();
  await activate("Create account");
  await expect(
    page.getByRole("link", { name: "Practice", exact: true }),
  ).toBeInViewport();
  await access();
  const practice = page.getByRole("button", { name: /Practice both sides/ });
  if (touch) await practice.tap();
  else await practice.press("Enter");
  await expect(page.getByText("White to move")).toBeVisible();
  await access();
  await page.screenshot({ path: info.outputPath("board.png"), fullPage: true });
  await activate("↻ Flip board");
  await expect(page.locator(".square").first()).toHaveAttribute(
    "data-square",
    "h1",
  );
  await activate("↻ Flip board");
  let focused = "e2";
  if (!touch) await square(focused).focus();
  const choose = async (sq: string) => {
    if (touch) {
      await square(sq).tap();
      return;
    }
    const x = sq.charCodeAt(0) - focused.charCodeAt(0);
    const y = Number(sq[1]) - Number(focused[1]);
    for (let i = 0; i < Math.abs(x); i++)
      await page.keyboard.press(x > 0 ? "ArrowRight" : "ArrowLeft");
    for (let i = 0; i < Math.abs(y); i++)
      await page.keyboard.press(y > 0 ? "ArrowUp" : "ArrowDown");
    await expect(square(sq)).toBeFocused();
    await page.keyboard.press("Enter");
    focused = sq;
  };
  await choose("e2");
  await choose("e5");
  await expect(page.getByText(/Illegal move/)).toBeVisible();
  for (const [from, to, san] of [
    ["f2", "f3", "f3"],
    ["e7", "e5", "e5"],
    ["g2", "g4", "g4"],
    ["d8", "h4", "Qh4#"],
  ]) {
    await choose(from);
    await choose(to);
    await expect(
      page.getByRole("cell", { name: san, exact: true }),
    ).toBeVisible();
  }
  await expect(page.getByText(/Black wins · Checkmate/)).toBeVisible();
  await page.reload();
  await expect(page.getByText(/Black wins · Checkmate/)).toBeVisible();
  await page.getByRole("link", { name: "Settings" }).press("Enter");
  await page.getByLabel("Training goal").fill("King safety");
  await access();
  await activate("Save settings");
  await page.getByText("View last board").click();
  await expect(page.getByText(/Black wins · Checkmate/)).toBeVisible();
  await activate("Sign out");
  await credentials();
  await activate("Sign in");
  await page.getByText("View last board").click();
  await expect(page.getByText(/Black wins · Checkmate/)).toBeVisible();
  await activate("+ New game");
  await expect(page.getByText("White to move")).toBeVisible();
  if (!touch) {
    await square("e2").dragTo(square("e4"));
    await expect(page.getByRole("cell", { name: "e4" })).toBeVisible();
    const gamePath = "/api/v1" + new URL(page.url()).pathname;
    const session = await (await page.request.get("/api/v1/session")).json();
    const res = await page.request.post(gamePath + "/moves", {
      headers: { "X-CSRF-Token": session.csrf },
      data: {
        revision: 1,
        commandId: randomUUID(),
        action: "move",
        uci: "e7e5",
      },
    });
    expect(res.status()).toBe(200);
    await square("c7").click();
    await square("c5").click();
    await expect(page.getByText(/saved position changed/)).toBeVisible();
    await expect(page.getByRole("cell", { name: "e5" })).toBeVisible();
    await expect(square("c7")).toHaveAccessibleName("c7 Black pawn");
  }
  await activate("+ New game");
  await expect(page.getByText("White to move")).toBeVisible();
  for (const [i, uci] of [
    "h2h4",
    "a7a5",
    "h4h5",
    "a5a4",
    "h5h6",
    "a4a3",
    "h6g7",
    "a3b2",
  ].entries()) {
    const src = square(uci.slice(0, 2)),
      dst = square(uci.slice(2));
    if (touch) {
      await src.tap();
      await dst.tap();
    } else {
      await src.click();
      await dst.click();
    }
    await expect(
      page.getByText(i % 2 ? "White to move" : "Black to move"),
    ).toBeVisible();
  }
  await square("g7").press("Enter");
  await square("h8").press("Enter");
  await expect(page.getByRole("dialog")).toBeVisible();
  await activate("knight");
  await expect(square("h8")).toHaveAccessibleName("h8 White knight");
  await page.reload();
  await expect(square("h8")).toHaveAccessibleName("h8 White knight");
  await page.getByRole("link", { name: "Settings" }).click();
  const saved = page.waitForEvent("download");
  await page.getByRole("link", { name: /Download my data/ }).click();
  const file = await saved;
  expect(file.suggestedFilename()).toBe("mentor64.json");
  const content = await (
    await import("node:fs/promises")
  ).readFile(await file.path(), "utf8");
  expect(content).not.toContain(password);
  expect(content).not.toContain("password_hash");
  expect(JSON.parse(content)).toMatchObject({ username, version: 1 });
  await page.getByText("Delete my account").press("Enter");
  await access();
  await page.getByLabel("Current password").fill(password);
  await page.getByLabel(/deletion is permanent/).check();
  await activate("Permanently delete account");
  await expect(button("Create an account")).toBeVisible();
  expect((await page.request.get("/api/v1/account/export")).status()).toBe(401);
  expect(errors).toEqual([]);
});
