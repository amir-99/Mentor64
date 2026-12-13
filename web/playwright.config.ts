import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "tests",
  timeout: 45000,
  workers: 1,
  use: {
    baseURL: "http://127.0.0.1:" + (process.env.WEB_PORT ?? "8080"),
    trace: "retain-on-failure",
  },
  projects: ["chromium", "firefox"].flatMap((browser) =>
    [false, true].map((mobile) => ({
      name: browser + (mobile ? "-touch" : "-keyboard"),
      use: {
        browserName:
          browser === "firefox" ? ("firefox" as const) : ("chromium" as const),
        viewport: mobile
          ? { width: 360, height: 800 }
          : { width: 1440, height: 900 },
        hasTouch: mobile,
      },
    })),
  ),
});
