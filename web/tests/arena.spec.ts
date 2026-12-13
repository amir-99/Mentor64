import { test, expect } from "@playwright/test";
import { randomUUID } from "node:crypto";

test("local arena connects, receives the opening reply and resumes with a new connection ID", async ({
  page,
  baseURL,
}) => {
  const origin = new URL(baseURL!);
  // The other journeys cover the numeric HTTP origin. HTTPS stays exact.
  if (origin.protocol === "http:") origin.hostname = "localhost";
  const ids: string[] = [];
  page.on("websocket", (socket) =>
    ids.push(new URL(socket.url()).searchParams.get("attempt") ?? ""),
  );
  const user = "local" + randomUUID().replaceAll("-", "").slice(0, 14);
  const password = randomUUID();
  const messages: string[] = [];
  page.on("console", (event) => {
    if (event.text().startsWith("arena.")) messages.push(event.text());
  });
  await page.goto(origin.href);
  const click = async (name: string) =>
    page.getByRole("button", { name, exact: true }).click();
  await click("Create an account");
  await page.getByLabel("Username").fill(user);
  await page.getByLabel("Password").fill(password);
  await click("Create account");
  await page.getByRole("link", { name: /Play the computer/ }).click();
  await page.getByLabel("Your color").selectOption("b");
  await click("Confirm and start match");
  await expect(page.getByText("Moves played · 1")).toBeVisible({
    timeout: 10000,
  });
  await expect(page.getByText("Your turn")).toBeVisible();
  await page.reload();
  await expect(page.getByText("Moves played · 1")).toBeVisible();
  await click("Resign match");
  await click("Confirm resignation");
  await expect(page.getByText("Result · 1-0")).toBeVisible();
  await expect(page.getByText("Post-game review")).toBeVisible({
    timeout: 15000,
  });
  expect(ids).toHaveLength(2);
  expect(ids[0]).not.toBe(ids[1]);
  for (const id of ids) expect(id).toMatch(/^[a-f0-9-]{36}$/);
  const logs = messages.join("\n");
  for (const event of [
    "arena.create",
    "arena.connect",
    "arena.open",
    "arena.snapshot",
    "arena.command",
  ])
    expect(logs).toContain(event);
  for (const secret of [user, password, "csrf.", "fen:", "uci:"])
    expect(logs).not.toContain(secret);
});
