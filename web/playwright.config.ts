import { defineConfig } from "@playwright/test";

const tlsPort = process.env.REHEARSAL_HTTPS_PORT;
if (tlsPort && !/^[0-9]{1,5}$/.test(tlsPort))
  throw Error("Invalid local HTTPS port");
const baseURL = tlsPort
  ? "https://127.0.0.1:" + tlsPort
  : "http://127.0.0.1:" + (process.env.WEB_PORT ?? "8080");
export default defineConfig({
  testDir: "tests",
  timeout: 45000,
  workers: 1,
  use: {
    baseURL,
    ignoreHTTPSErrors: Boolean(tlsPort),
    trace: tlsPort ? "on" : "retain-on-failure",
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
