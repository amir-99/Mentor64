// Use only with a disposable production override and a trusted test certificate.
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { randomUUID } from "node:crypto";
import { setTimeout as delay } from "node:timers/promises";
import http from "node:http";
const origin = process.env.WEB_ORIGIN;
assert.match(origin, /^https:\/\/127\.0\.0\.1:[0-9]+$/);
const compose = (...args) =>
  execFileSync("docker", ["compose", ...args], { encoding: "utf8" });
const config = JSON.parse(compose("config", "--format", "json"));
const services = config.services;
assert.deepEqual(
  Object.keys(services).filter((k) => services[k].ports?.length),
  ["web"],
);
assert.ok(services.web.ports.every((p) => p.host_ip === "127.0.0.1"));
for (const name of ["api", "worker", "migrate", "postgres", "engine"]) {
  const s = services[name];
  assert.ok(Object.keys(s.networks).every((n) => config.networks[n].internal));
  if (name === "engine") continue;
  const secrets = s.secrets.map((k) => k.source);
  assert.deepEqual(
    secrets.sort(),
    name === "postgres"
      ? ["db_password", "migration_password", "runtime_password"]
      : name === "migrate"
        ? ["migration_password"]
        : ["runtime_password"],
  );
}
const redirect = await new Promise((resolve, reject) => {
  http
    .get(
      {
        hostname: "127.0.0.1",
        port: process.env.HTTP_PORT,
        path: "/courses/demo?q=1",
        headers: { host: "untrusted.invalid" },
      },
      (r) => {
        r.resume();
        resolve(r);
      },
    )
    .on("error", reject);
});
assert.equal(redirect.statusCode, 308);
assert.equal(redirect.headers.location, origin + "/courses/demo?q=1");
const start = performance.now();
while (true) {
  try {
    const r = await fetch(origin + "/api/ready");
    if (r.ok && (await r.json()).status === "ready") break;
  } catch (e) {
    if (performance.now() - start > 60000) throw e;
  }
  assert.ok(performance.now() - start < 60000);
  await delay(1000);
}
assert.match(await (await fetch(origin + "/courses/demo")).text(), /id="root"/);
for (const [path, status] of [
  ["/assets/missing.js", 404],
  ["/api/v1/session", 401],
  ["/api/v1/unknown", 404],
  ["/api/v1/admin/status", 403],
]) {
  const res = await fetch(origin + path);
  assert.equal(res.status, status, path);
  if (path.includes("/api/") && status !== 403)
    assert.ok((await res.json()).code);
}
const large = await fetch(origin + "/api/v1/login", {
  method: "POST",
  body: "x".repeat(9000),
});
assert.equal(large.status, 413);
assert.equal((await large.json()).code, "too_large");
const creds = {
  username: "s" + randomUUID().slice(0, 8),
  password: randomUUID(),
};
const reg = await fetch(origin + "/api/v1/register", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify(creds),
});
assert.equal(reg.status, 200);
const cookie = reg.headers.get("set-cookie");
for (const flag of ["Secure", "HttpOnly", "SameSite=Strict"])
  assert.ok(cookie.includes(flag));
const headers = { cookie: cookie.split(";")[0] };
const me = await fetch(origin + "/api/v1/session", { headers });
assert.equal(me.headers.get("cache-control"), "no-store");
const user = await me.json();
assert.equal(user.username, creds.username);
const roles = compose(
  "exec",
  "-T",
  "postgres",
  "psql",
  "-U",
  "chess",
  "-d",
  "chess_instructor",
  "-Atc",
  "select rolname,rolsuper,rolcreatedb,has_schema_privilege(rolname,'public','CREATE') from pg_roles where rolname like 'mentor_%' order by 1",
);
assert.equal(roles.trim(), "mentor_migration|f|f|t\nmentor_runtime|f|f|f");
const erase = await fetch(origin + "/api/v1/account/erase", {
  method: "POST",
  headers: {
    ...headers,
    "X-CSRF-Token": user.csrf,
    "Content-Type": "application/json",
  },
  body: JSON.stringify({
    commandId: randomUUID(),
    revision: user.revision,
    password: creds.password,
    confirm: true,
  }),
});
assert.equal(erase.status, 200);
assert.equal(
  (await fetch(origin + "/api/v1/session", { headers })).status,
  401,
);
console.log(
  "TLS, redirect, topology, roles, secret recipients, deep links, status codes, secure session and erasure passed.",
);
