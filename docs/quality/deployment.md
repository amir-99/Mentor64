# Nginx, Docker and Compose

[Gate rules](README.md) · [Compose blueprint](../PRODUCT_DESCRIPTION.md#112-compose-blueprint) · [Operations](operations.md)

## Image and topology review

Use pinned multi-stage builds for Go and Vite. Serve the built assets from a pinned Nginx image with `deploy/nginx.conf`. Keep dependencies, toolchains and secret files out of runtime layers. Use a minimal engine image with the verified binary. Run without root where possible, restrict capabilities, bound CPU and memory and document writable paths for otherwise read-only containers.

Publish only `web`. Bind development to loopback on port 8080. Keep API, worker, engine, migration and PostgreSQL on private service addresses. Restrict outbound access for API and worker to approved destinations. Keep PostgreSQL data on a volume appropriate to the pinned major. Gate migration on database health and application startup on migration success. Use a real handshake for engine readiness. Report provider degradation separately from core readiness.

Distribute [Compose secrets](https://docs.docker.com/compose/how-tos/use-secrets/) per service. Mount the hosted API key only for API and worker. Use distinct least-privilege application and migration roles in production. Exclude secrets from the build context and repository. Use a blank key file for AI-disabled development. No provider credential may appear in a public build argument or browser setting.

## Nginx routing contract

Keep REST and stream paths intact to the Go upstream. Order locations so the SPA fallback cannot intercept API errors or override more specific stream routes. Cover both job and instructor event paths. Supply appropriate forwarded host and scheme from trusted configuration. Strip untrusted forwarded identity headers.

| Route | Required configuration | Probe through web |
| --- | --- | --- |
| SPA and assets | Use [try_files](https://nginx.org/en/docs/http/ngx_http_core_module.html#try_files) with an index fallback for client routes. Cache fingerprinted assets separately. | Refresh a course deep link successfully. Missing static assets return 404. |
| REST under `/api/` | Preserve URI and status. Set explicit body limits and upstream timeouts. Disable shared caching of private responses. | Verify JSON success, 401, 404 and 413. No HTML fallback or cross-account cache hits. |
| SSE routes ending in `/events` | Set [proxy_buffering](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_buffering) off. Disable caching and response compression for event streams. Flush in Go and keep heartbeats below the read timeout. | Emit one event and hold the next until the client acknowledges receipt in the test harness. First event arrives before stream completion. Reconnect and verify order. |
| Match routes ending in `/ws` | Use HTTP/1.1 upstream with explicit [Upgrade and Connection handling](https://nginx.org/en/docs/http/websocket.html). Set the read timeout above the heartbeat interval. | Valid session gets 101 and exchanges a move. Foreign origin is denied. Stay connected across two idle heartbeat intervals. |
| Production ingress | Redirect HTTP to HTTPS. Mount certificate and key, validate hostname and chain, document renewal and reload. Restrict admin routes. | Check redirect, TLS, unauthorized admin denial and renewal rehearsal with a test certificate. |

## Passing gate

Use an isolated Compose project with disposable fixtures and the candidate images. These commands apply once deployment files exist.

```sh
docker compose config --quiet
docker compose -f compose.yaml -f compose.production.yaml config --quiet
docker compose up --build -d
docker compose ps -a
docker compose exec -T web nginx -t
```

Require valid configuration and a successful one-shot migration. Wait for readiness within the declared startup deadline before probing. Inspect published ports, mounts and secret recipients in both rendered configurations. Repeat the probes against the production override in staging. Recreate API and worker and confirm Nginx reaches the replacement upstream. Restart with the existing volume and compare committed game, job and learning records. Block on any failed probe, missing persisted record, public internal port or unexpected outbound call.
