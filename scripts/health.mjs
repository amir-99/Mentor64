// Operator-only one-shot probe. Run every 30 seconds from the Compose host.
import { execFileSync } from "node:child_process";
import { statSync } from "node:fs";
const run = (...args) =>
  execFileSync("docker", args, {
    encoding: "utf8",
    stdio: ["ignore", "pipe", "ignore"],
    timeout: 10000,
  }).trim();
const compose = (...args) => run("compose", ...args);
const warnings = [];
const result = { owner: "on-call operator", intervalSeconds: 30, warnings };
const query = `SELECT json_build_object(
 'oldestSeconds',coalesce((SELECT extract(epoch from now()-min(scheduled_at))::integer FROM river_job WHERE state IN ('available','retryable','scheduled') AND scheduled_at<now()),0),
 'retries',(SELECT count(*) FROM river_job WHERE state='retryable'),
 'stalled',(SELECT count(*) FROM river_job WHERE state='running' AND attempted_at<now()-interval '16 minutes'),
 'uncertain',(SELECT count(*) FROM provider_usage WHERE state='uncertain' OR (state='reserved' AND created_at<now()-interval '90 seconds')),
 'tokens',(SELECT coalesce(sum(input_tokens+output_tokens),0) FROM provider_usage),
 'reservedAndSpentMicros',(SELECT coalesce(sum(micros),0) FROM provider_usage)
)`;
try {
  const metrics = JSON.parse(
    compose(
      "exec",
      "-T",
      "postgres",
      "psql",
      "-X",
      "-U",
      "chess",
      "-d",
      "chess_instructor",
      "-Atc",
      query,
    ),
  );
  Object.assign(result, metrics);
  if (metrics.oldestSeconds > 60 || metrics.stalled || metrics.retries >= 5)
    warnings.push("queue");
  if (metrics.uncertain) warnings.push("provider");
} catch {
  warnings.push("database");
}
for (const service of ["engine", "api", "worker", "web"]) {
  try {
    const id = compose("ps", "-aq", service);
    const state = run(
      "inspect",
      "-f",
      "{{.State.Status}} {{if .State.Health}}{{.State.Health.Status}}{{end}}",
      id,
    );
    if (!["running", "running healthy"].includes(state)) warnings.push(service);
  } catch {
    warnings.push(service);
  }
}
try {
  const age = Math.floor(
    (Date.now() - statSync(process.env.CHECKPOINT_FILE).mtimeMs) / 1000,
  );
  result.backupAgeSeconds = age;
  if (age < 0 || age > 900) warnings.push("checkpoint");
} catch {
  warnings.push("checkpoint");
}
console.log(JSON.stringify(result));
if (warnings.length) process.exitCode = 1;
