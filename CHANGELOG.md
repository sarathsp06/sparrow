# Changelog

What changed in each Sparrow release, written for people deciding whether to
upgrade. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and versions follow [Semantic Versioning](https://semver.org/). What counts as a
breaking change is defined in the
[compatibility policy](https://sarathsp06.github.io/sparrow/reference/compatibility/).

From v1.0.0 on, each release's section is also its release note on
[GitHub Releases](https://github.com/sarathsp06/sparrow/releases). The full
commit list for a release is linked from its heading.

**Upgrading** lists what you must do when moving to that version. Releases
without it upgrade in place: replace the binary or image and restart; database
migrations run on startup.

## [Unreleased]

### Upgrading

- Event types stored with an `event_schema` that does not compile (for example an invalid `pattern` regex or a `$ref` that points nowhere) now refuse every `PATCH .../event-types/{name}` that keeps that schema, including description, metadata and `active` changes, with 400. Send a schema that compiles in the same `PATCH` to fix the type. Pushes to such a type were already flagged `schema_valid: false`, and `:import` already refused a bundle containing it.

### Fixed

- `POST /v1/event-types` and `PATCH /v1/event-types/{name}` reject an `event_schema` that does not compile with 400, as documented, the same check `POST /v1/event-types:import` already made. Before, the schema was saved, every push to the type came back `schema_valid: false` with an "invalid event schema" warning, and the server's own export could no longer be imported.

## [v1.5.0] - 2026-12-30

### Upgrading

- An event's `ttl_seconds` is now a deadline counted from the push (from `scheduled_at` for a scheduled event), as described under Changed. Nothing is sent after it, even when fan-out runs late or a paused delivery is retried after the deadline. If you relied on an event with a TTL being sent after a long fan-out delay or after a pause, give it a longer TTL. Events without `ttl_seconds` are unaffected.
- Programs that embed Sparrow and serve several tenants with `server.WithTenant`: access tokens and invites created before this release were all stored in the default tenant, whatever tenant created them, so they now work only on requests for the default tenant. Create them again on their tenant. Self-hosted servers have one tenant and need to do nothing.

### Added

- `GET /v1/capabilities` reports the server `version` (already in `GET /health`). The console shows it at the bottom of the sidebar, with the UI's own build version when the two differ.
- Re-pushing an event (`POST /v1/events/{id}:repush`, and starting a re-push job) accepts an optional `ttl_seconds`, which gives the copy a new deadline counted from the re-push (0 for none). Without it, the copy keeps the original event's deadline.
- Deliveries and event occurrences show their deadline as `expires_at` (absent without a TTL); the console shows it on the event and delivery pages.

### Changed

- `ttl_seconds` counts from the push, not from fan-out: a fan-out delayed by a restart, an outage or a busy queue no longer restarts the TTL. Retrying a paused delivery (by hand, or with **Retry paused deliveries** after a resume) keeps the event's deadline, and the delivery expires instead of being sent once that has passed. Retrying a failed or expired delivery still ignores the TTL. A re-push of an event past its deadline is refused (409, or skipped and counted as failed in a re-push job) unless it gives a new `ttl_seconds`. ([#118](https://github.com/sarathsp06/sparrow/issues/118))

### Fixed

- Tenant isolation for access tokens. `POST /v1/tokens` and `POST /v1/invites` now store the tenant the request runs as, and `/v1` and `/portal/api/` refuse a token on a request for another tenant (401, as for an unknown token). Before, a consumer token minted on one tenant opened another tenant's portal API, and the same `external_id` on two tenants returned one token. `external_id` is now per tenant, and token and invite lists, revocation and cancelling see only the request's tenant. `SPARROW_API_KEY` still works for every tenant.
- Built with Go 1.27.5 and `golang.org/x/net` v0.64.0. Go 1.27.4 fixed a `net/http` vulnerability (GO-2026-6859) where a race on request headers with `MaxBytesReader` could crash an HTTP/1 server. Go 1.27.5 and the `x/net` update fix six more advisories in `net/http` (HTTP/2), `encoding/json` and `mime/multipart` that `govulncheck` reports as reachable from the server and the delivery client: GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051, GO-2026-7052.
- The `linux/arm64` image `ghcr.io/sarathsp06/sparrow` now contains an arm64 server. Before, it was labelled arm64 but held the amd64 binary, so arm64 hosts ran it under emulation or could not start it. The same applied to images built locally from the `Dockerfile` on arm64 hosts.

### Removed

- The Recipe Workbench on the docs site, and the template editor's **Open in Workbench** link to it. The editor already renders the template live, and `sparrow use <recipe> --dry-run` shows what a recipe would send. The old URL, which earlier consoles still link to, now goes to [Recipes](https://sarathsp06.github.io/sparrow/satellites/recipes/).

## [v1.4.0] - 2026-11-07

### Upgrading

- New webhooks retry failed deliveries for about three days instead of about seven minutes: `max_retries` now defaults to 13 (was 3). Existing webhooks keep the `max_retries` they were saved with. To give an existing webhook the new window, set `http_config.max_retries` to 13 with `PATCH .../webhooks/{webhook_id}`. Clients that create webhooks without `max_retries` and expect failures to settle within minutes should send `max_retries: 3`.
- Satellites (the `sparrow` CLI, recipes, `sparrow-sources`, `sparrow-sinks`) are no longer covered by the [compatibility policy](https://sarathsp06.github.io/sparrow/reference/compatibility/) or the security scope: they are helper tools outside the core, and their commands, flags, config and Go packages can change in any release. Pin the version you use.
- `sparrow-sources` library: `sources.Pusher.PushEvent` takes an `idempotencyKey string` after `labels`. Implementations add the parameter; callers of `Client.PushEvent` pass `""` for none.

### Fixed

- `sparrow-sources` records a replayed webhook once. A captured, correctly signed GitHub delivery could be replayed to push the same event again, or under another `X-GitHub-Event`, since GitHub signs only the body. Stripe and GitHub pushes, and any custom source built on `sources.Handle`, now send the body's SHA-256 as the event's idempotency key, so a byte-identical body is one Sparrow event while it is retained.

### Changed

- Failed deliveries retry for days by default, like hosted webhook senders: 13 retries with the 60 s base land after about 1, 2, 4 ... 1024 minutes and then 24 hours twice, so a receiver that is down over a weekend gets its deliveries once it is back. `max_retries` now accepts up to 20 (was 10). The UI shows how long a webhook's settings keep retrying. See [the default schedule](https://sarathsp06.github.io/sparrow/reference/error-classification/#default-schedule).

- Delivery retries are jittered: each backoff delay (`retry_backoff_seconds * 2^(N-1)`, capped at 24 hours) is shortened by a random 0-20%, so when a receiver comes back after an outage the deliveries that failed together no longer all retry in the same instant. No retry waits longer than before.

## [v1.3.1] - 2026-11-04

### Upgrading

- `GET .../webhooks/{webhook_id}/health` now returns attempt counts, as documented: `total_deliveries`, `successful_deliveries` and `failed_deliveries` count every attempt (retries included), and `success_rate` is over attempts. Dashboards or alerts built on these fields will see higher counts and, for webhooks that needed retries, a lower success rate that now matches the health label.
- `sparrow stats` text output changed (`attempts:`, `success rate: N% of attempts`, `in flight:`). Scripts should read `sparrow stats -o json`, whose fields are unchanged.

### Changed

- The consumer portal can edit an endpoint's URL and description (Edit, next to Pause).
- The consumer portal labels its counters as delivery attempts (successful attempts, failed attempts, attempt success rate) and explains that retries count. They used to read "Delivered" and "Failed", which looked like failed deliveries when a delivery had only needed retries. The health badge's tooltip now says what Healthy, Degraded and Unhealthy mean, and the Attempts column reads "1 of 4".

### Fixed

- Retrying a delivery that is waiting out its retry backoff now sends it right away: its scheduled retry is cancelled and replaced in the same transaction. Since v1.3.0 such a retry was refused with 409 ("still in flight"), and bulk retries skipped it. A delivery being sent at that moment, or still pending, is still refused.
- The consumer portal offers Retry on retrying and paused deliveries too, and refreshes the list shortly after a retry so the new attempt shows.
- `GET .../webhooks/{webhook_id}/health` counts attempts, as its documentation always said and as the health label does: `total_deliveries`, `successful_deliveries`, `failed_deliveries` and `success_rate` counted distinct deliveries instead, so a webhook whose deliveries all succeeded after retries showed a 100% success rate next to a Degraded label. A delivery that succeeded on its 3rd try now counts as 1 successful and 2 failed attempts.
- `GET .../webhooks/{webhook_id}/health` reported zero attempts until the health evaluator's first pass over a webhook (up to `SPARROW_HEALTH_EVAL_INTERVAL` after its first delivery). The counts are read live, so they now show from the first attempt.
- `sparrow stats`, the MCP `get_stats` tool, the console's health dashboard and webhook page label these counts as attempts (they were labeled as deliveries), and `sparrow stats` shows pending as deliveries in flight.

## [v1.3.0] - 2026-11-03

### Upgrading

- `secret_headers` names are saved and returned in canonical form: a header created as `x-api-key` is listed as `X-Api-Key` (webhooks saved earlier keep their spelling until their secret headers are next changed). What is sent on the wire is unchanged. A request that sends the same secret header twice in different case now gets a 400 instead of one of the values at random.
- Moving a webhook to another host with `PATCH ... {"url": ...}` returns 400 while it has secret headers, unless the same request sends `secret_headers` with a value (or `""`) for each of them.
- A separately hosted UI calling a server without `SPARROW_API_KEY` from a non-localhost origin must now be listed in `SPARROW_CORS_ALLOWED_ORIGINS`.
- A delivery whose receiver answers with more than 64 KB of response headers now fails with `server response headers exceeded 65536 bytes` (Go's default allowed 10 MB).
- A push whose payload breaks the event schema in many places returns at most 100 `warnings`, then `... and N more schema warnings`.

### Added

- Scheduled events: `POST /v1/consumers/{consumer}/events` accepts an optional `scheduled_at` (RFC 3339). The occurrence is stored immediately but fans out to subscriptions only at that time; `ttl_seconds` counts from then, times more than one year ahead are refused (400), and a past time delivers immediately. Occurrence responses and the UI show the scheduled time, and event retention never deletes an event before it has fired.

### Security

- Event type schemas no longer fetch a remote `$ref`. The JSON Schema library fetched `http(s)` references by default, outside the delivery network policy and without a size limit, so saving, importing or validating a schema could make Sparrow request any URL, including cloud metadata, and report the result. Local references (`#/$defs/...`) still work.
- Generating an event type's sample payload is bounded: `minLength`/`minItems` and the other size keywords are capped (4096 characters, 100 items), and generation stops after 10,000 values. A schema such as `{"minLength": 100000000000}` used to crash the server out of memory.
- Changing a webhook's `url` to another origin (scheme, host or port) now requires every existing secret header to be set again or removed in the same request. Before, anyone allowed to edit the URL, portal consumers included, could send a webhook's secret headers to their own server.
- A delivery redirected to another scheme, host or port no longer carries the webhook's `headers` and `secret_headers`, only Sparrow's own headers and the signature. Go removes only `Authorization` and `Cookie` on such redirects.
- `docs_url` (AI template drafting) is fetched from public addresses only, even with `SPARROW_ALLOW_PRIVATE_NETWORKS=true`. The prompt endpoint returns the page text, so it could read internal pages.
- Without `SPARROW_API_KEY`, and with `SPARROW_CORS_ALLOWED_ORIGINS` unset outside production, CORS now allows only `localhost` and loopback origins instead of every origin. Any website a browser on the network visited could otherwise use the open API, for example to create a token.
- Importing event types renders the subscription template pre-checks before its transaction, so slow templates no longer hold database locks for the length of the import.
- A template could crash the server: `append` wrote into a list another list already shared, so `{{$x := append (list 1 2) 3}}{{$y := append $x $x}}{{$z := append $x $y}}{{print $y}}` built a list containing itself, and printing it overflowed the stack, which Go cannot recover from. A template test, or one saved template on every delivery, took the process down.
- `trim` with a long non-ASCII cutset kept a CPU core busy for tens of seconds after the 5 second render timeout, holding a render slot; it now runs in linear time with the same results.
- A receiver's status line and headers are limited to 64 KB, and error text from a receiver is stored up to 1 KB on the delivery, its health event and `delivery_failed`. A receiver could write a 10 MB status line into each of them on every retry.
- `golang.org/x/net` v0.62.0 fixes GO-2026-6860 (quadratic time parsing HTML with many text nodes). Sparrow parses HTML only when AI template drafting turns a fetched documentation page into text.
- Web UI: built with SvelteKit 3.1, which fixes GHSA-27mw-82g8-phjj (XSS through a `cache-control` header on prerendered pages) and GHSA-pfhg-q3qv-9q6r (open redirect through enhanced form actions). Sparrow's UI uses neither feature, so it was not exposed; the upgrade clears the advisories for scanners.

### Fixed

- An event matching more than 5,461 subscriptions fanned out to none: the deliveries went into one statement over Postgres's 65,535 parameter limit, so the fan-out failed on every attempt after the push had returned 201. Deliveries are now inserted 1,000 at a time in the same transaction. There is no cap on how many subscriptions one event reaches; [How it works](https://sarathsp06.github.io/sparrow/getting-started/how-it-works/#key-design-decisions) now says so.
- Header names are case-insensitive everywhere: `secret_headers` are saved under their canonical names (`x-api-key` becomes `X-Api-Key`), a PATCH matches existing ones in any case, and a header sent twice in different case is a 400. At delivery a subscription header or secret header now always overrides the webhook header of the same name, whatever its case; before, which one was sent depended on map order.
- When every template render slot was busy, deliveries returned an error and used up a retry attempt. They now wait one to two seconds and try again without spending an attempt. A delivery with a TTL still expires on time; one without waits as long as the engine stays busy.
- A `consumer` or `idempotency_key` over 255 characters on push, and a re-push or retry filter matching more than 10,000 items, return a 400 that names the limit instead of a 500.
- The push and API docs now say request bodies are limited to 1 MiB (5 MiB for event-type import); `SPARROW_MAX_BODY_BYTES` does not raise it.
- After a crash (OOM, `SIGKILL`, lost node), deliveries and fan-outs that were running are retried after 7 minutes instead of River's default of an hour. Set the window with `SPARROW_QUEUE_RESCUE_AFTER`; it must be longer than the 5 minute longest delivery request.
- Queue workers no longer log an ERROR per job run for tenants held at their `WithTenantLimits` fan-out/delivery cap: River adds a numeric `snoozes` counter to job metadata on every snooze, which broke the trace-context read. Tracing was unaffected; the logs were pure noise.
- Embedded Sparrow (`server` package): cancelling the context passed to `Start` no longer hard-stops River mid-delivery (which could double-send on restart) — stopping is `Shutdown`'s job, which drains gracefully. `New` now releases its OpenTelemetry providers when a later setup step fails, errors when `WithTenantLimits` declares queues without a limits function (previously a silent no-op), and a repeated `Start` no longer leaks a second CRL refresh listener.

## [v1.2.0] - 2026-10-26

### Added

- `SPARROW_PORTAL_RETRY` (default `true`) controls whether consumers can retry their own deliveries from the portal. With `false` the portal API refuses retries (403), `GET /v1/capabilities` reports `portal.retry: false`, and the portal shows its Retry buttons disabled; consumers still see every delivery.
- `deploy/portal/`: a Docker Compose stack with Sparrow on a private network and a Caddy proxy that exposes only the portal, plus a seed script. A starting point for hosting the portal, and a way to test it locally.

### Changed

- Portal tokens are refused for event re-push (`events:rePush`, re-push jobs and the `prepare_repush` snapshot), like pushing events. Re-push stays available with the master key and tenant-wide tokens.

### Fixed

- A webhook with health state but no delivery attempts in the last 24 hours had its health summary dropped and logged an ERROR on every health request (the summary query scanned NULL error counts). Quiet webhooks now report a summary with zero counts.
- Portal: adding or editing a subscription no longer leaves the portal for console pages. Behind a proxy that forwards only `/portal`, those pages failed to load deliveries, health and access (`Unexpected token '<'`). Subscription pages now live under `/portal/webhooks/...` and saving returns to the portal.
- Web UI: stale async replies no longer overwrite newer state — template
  preview renders, portal webhook switches, and delivery-list live refresh
  each ignore out-of-date responses; background pollers no longer overlap,
  pause while the tab is hidden, and surface poll failures instead of
  freezing the progress bar.
- Web UI: the bundled `fast-uri` (used by the JSON editor's schema validation) is updated to 3.1.9 for GHSA-w74x-v6f9-j3xg, GHSA-xhq7-xmqj-769h, GHSA-wjr9-j795-jxcr and GHSA-333x-w4r6-6crp (URI scheme, host and path spoofing).
- Docs: the portal guide's Caddy example answered 404 to every request (Caddy runs `respond` before `reverse_proxy`); it now uses `handle` blocks and forwards `POST /invite/redeem` so consumer invite links work through the proxy. The untested nginx and Express examples were removed; the Caddy example is the one `deploy/portal/` runs.

### Upgrading

- Portal tokens can no longer re-push events: `POST /portal/api/events:rePush`, `/portal/api/repush-jobs/*` and `GET /portal/api/events?prepare_repush` now answer 403. The portal UI never offered re-push; re-push from the admin side (`/v1`) instead.
- If a proxy exposes the portal, forward everything under `/portal/` (not only `/portal` and `/portal/api/`), so a reload on a portal subscription page works. The Caddy example in the portal guide shows the new rule.

## [v1.1.0] - 2026-10-21

### Upgrading

- Deliveries now check receivers' intermediate certificates against their CRLs (`SPARROW_TLS_REVOCATION=soft` by default), which needs outbound access to the CAs' CRL servers through the same network policy as deliveries. Without it, `soft` lets deliveries through and `GET /v1/tls/crls` shows the download errors. Receivers whose certificates chain through a revoked intermediate, including the roughly 30,000 eMudhra customers still on the compromised G3 intermediates, now fail with `tls_error` until they get a new certificate.

### Added

- Every delivery carries `X-Sparrow-Event-Type`, `X-Sparrow-Event-Version` and `X-Sparrow-Subscription-ID`, so a receiver can route on headers even when a transform reshapes the body. Custom headers can't override them.
- `POST /v1/consumers/{consumer}/subscriptions/{subscription_id}:sendTestEvent` sends `event_name` (the subscription's event, or any event for a catch-all subscription) to the subscription: one signed delivery to its webhook of the event type's sample or an optional `payload`, rendered through the subscription's transform. It returns the receiver's status, latency and error class. It uses the real delivery path (signing, SSRF protection, timeouts), adds `X-Sparrow-Test: true`, records no delivery and never affects health or auto-disable. Limited to one per webhook every 2 seconds on each server. Portal tokens can call it for their own webhooks.
- A **Test** tab on the webhook page and in the consumer portal sends a test event per subscription, with the sample or a payload you edit, and shows the receiver's status, latency and error class.

### Changed

- The quickstart and the Register webhook page now point to [Testhooks](https://testhooks.vercel.app/), an open-source webhook inspector, for watching test deliveries.

### Security

- Deliveries and the OpenAI-compatible AI provider refuse a TLS server whose certificate chain contains one of the eMudhra intermediate keys compromised in October 2026 ([Mozilla bug 2083449](https://bugzilla.mozilla.org/show_bug.cgi?id=2083449)), including the copies Sectigo cross-signed. Go checks no revocation lists, so the revoked certificates would otherwise still verify. The check matches that flaw (EC private keys below 256), not weak keys in general. Such a delivery fails with `tls_error` and is not retried. Webhooks with `verify_ssl=false` are unaffected. The check ships as a stdlib-only module, `github.com/sarathsp06/sparrow/pkg/safetransport` (`safetransport.New()` for a ready `http.Transport`, `TLSConfig()` to build your own), for other Go programs that make outbound TLS calls.
- Deliveries check every intermediate in a receiver's TLS chain against its issuer's CRL, which Go doesn't do on its own (`SPARROW_TLS_REVOCATION`: `soft` by default, `hard`, or `off`). CRLs are cached per instance: downloaded the first time a chain needs one, refreshed in the background by the next delivery once older than `SPARROW_CRL_MAX_AGE` (default `6h`), and on demand on every instance with `POST /v1/tls/crls:refresh`; `GET /v1/tls/crls` shows the cache. Nothing runs on a schedule. CRL downloads go through the delivery network policy, and the chain is checked from the root down so a CRL address written by a revoked CA is never fetched. `safetransport.NewRevocationChecker` offers the same check to other Go programs.
- Built with Go 1.27.3, which fixes a `crypto/x509` certificate verification vulnerability (GO-2026-6809) reachable through outbound HTTPS deliveries.
- Webhook destinations are now also refused when they are IPv6 addresses carrying a restricted IPv4 address in IPv4-compatible (`::/96`), IPv4-translated (`::ffff:0:0:0/96`) or Teredo (`2001::/32`) form, and in the reserved ranges `100::/64`, `2001:2::/48`, `2001:db8::/32` and `fec0::/10`. A stock Linux host cannot route these forms to the embedded address, so this is hardening rather than a fix for a reachable bypass.
- The server is built with `google.golang.org/grpc` v1.84.0 (fixes a server panic on requests without an authority or `Host` header, GO-2026-6443). The OTLP gRPC exporters use it.
- The Docker image's base images are pinned by digest, so a rebuilt release tag uses the same bases.

### Fixed

- A pushed event is stored and queued for delivery in one transaction. A crash in between could leave an event stored but never delivered, and a retry with the same idempotency key was then answered as a duplicate. Batch re-push has the same fix.
- Retrying a delivery that is still in flight (pending or retrying) no longer queues a second job and delivers it twice. Retry-all now covers only failed and paused deliveries, and a delivery's reset and its new job commit together.
- A delivery whose subscription was deleted is now failed instead of being sent without its transform, headers or pause. A transient error reading the subscription is retried.
- Waiting for a template execution slot under load no longer counts toward the 5-second render timeout. Valid templates could fail permanently with "possible infinite loop" when many deliveries rendered at once.
- A `Retry-After` header with a huge number of seconds (e.g. `18446744074`) no longer overflows into a sub-second retry; it is capped at 15 minutes like any value over the limit.

## [v1.0.1] - 2026-10-17

### Added

- The server listens on `PORT` when `SPARROW_HTTP_PORT` is not set.
- `SPARROW_QUEUE_DB_MAX_CONNS` (default `50`) and `SPARROW_DB_MAX_CONNS` (default `25`) size the Postgres connection pools, which were fixed.

## [v1.0.0] - 2026-10-16

Sparrow 1.0 is the first release covered by the
[compatibility policy](https://sarathsp06.github.io/sparrow/reference/compatibility/):
the `/v1` REST API, environment variables, CLI flags, webhook envelope and
signatures, template functions, migrations and Go libraries stay compatible
across 1.x releases. The project also meets the
[OpenSSF Best Practices](https://www.bestpractices.dev/projects/15538) passing
criteria.

### Upgrading

- From v0.14.0 this is an ordinary deploy: replace the binary or image and
  restart. From an older 0.x release, read the
  [upgrading to 1.0 guide](https://sarathsp06.github.io/sparrow/deployment/upgrading-to-1-0/)
  and the Upgrading notes of every release you skip below.
- Pin the image to `ghcr.io/sarathsp06/sparrow:1.0.0` rather than `latest`.
- Saving a subscription or webhook with a `transform_template` that does not
  parse now fails with a 400. Stored templates are not re-checked until you
  next save them.
- New event type names must be lowercase dotted parts (`a-z`, `0-9`, `_`,
  `-`). Existing names keep working.

### Added

- `testTemplate` can render a template against a payload you pass in, not only
  the event type's sample.
- The subscription form shows what each event delivers before you subscribe.
- `sparrow mcp` gains event type tools.
- Docs map common tasks across the UI, CLI and MCP server.
- GitHub private vulnerability reporting, alongside email (see
  [SECURITY.md](https://github.com/sarathsp06/sparrow/blob/main/SECURITY.md)).

### Fixed

- A `transform_template` that does not parse is rejected when saved instead of
  failing every delivery later.

### Security

- CI runs gosec and fails on govulncheck findings; Dependabot keeps Go, npm,
  GitHub Actions and Docker dependencies current.
- The documentation site moved to Astro 7, clearing its critical and high npm
  advisories.
- Release binaries are reproducible: built with `-trimpath` and file times set
  from the commit, so rebuilding a tag gives byte-identical binaries.

## [v0.14.0] - 2026-10-15

The 1.0 readiness release: it settles the API and configuration contract and
fixes several correctness issues in the delivery queue.

### Upgrading

- Read the [upgrading to 1.0 guide](https://sarathsp06.github.io/sparrow/deployment/upgrading-to-1-0/)
  before upgrading; it lists every renamed field and environment variable.
- Draft with AI is now enabled only by `SPARROW_AI_ENABLED=true`. Setting a
  provider key alone no longer turns it on.
- An empty value or `-` for any `SPARROW_*` variable now means "unset", so the
  default applies.
- The server refuses to start in production with the all-zeros encryption key.
  Generate a real keyring before upgrading.
- Go library users: `pkg/crypto`, `pkg/storage` and `pkg/errors` moved to
  `internal/` and are no longer importable; `pkg/template` names lost their
  package-name stutter.

### Added

- `--version` on `sparrow-server`, `sparrow-sinks` and `sparrow-sources`.
- `sparrow-server --migrate` applies migrations and exits, for running them as a
  separate deploy step.
- CLI: `sparrow recipes show` and `validate`; richer `sparrow mcp` tools.
- A compatibility policy defining what 1.0 promises to keep stable.

### Fixed

- Event fan-out is idempotent and atomic: a retried fan-out job no longer
  creates duplicate deliveries.
- Delivery statuses stay accurate when a transient error interrupts an attempt.
- Long deliveries and batch jobs are no longer cut off by the job timeout.
- Delivery attempts and batch jobs are scoped to their consumer in the API.
- Graceful shutdown is bounded, and `/health` (liveness) is separate from
  `/ready` (readiness).
- Templates are limited in the work they can do, not only in output size.

## [v0.13.0] - 2026-10-14

### Added

- `sparrow-sinks` and `sparrow-sources` can be imported as Go libraries.
- One delivery table across the UI, with webhook names and attempt history.
- `SECURITY.md` with the vulnerability reporting contact.

### Fixed

- The server binary in release archives is named `sparrow-server`.
- A top-level `rate_limit_rps` on a webhook is honoured.
- `registerWebhook` returns the stored webhook.
- `max_retries: 0` means exactly one delivery attempt.
- The UI never stores the master key when the token exchange fails, and the API
  console's copy-as-curl escapes single quotes.
- `cmd/migrate` no longer logs `DATABASE_URL`, which contains the password.
- Templates reject `range` over integer literals and deep `range` nesting.

### Changed

- Built with Go 1.27.2. Removed the unused `sparrow_active_webhooks` metric and
  a number of unused internal helpers.

## [v0.12.1] - 2026-10-11

### Added

- `sparrow mcp`: an MCP server so AI agents can inspect webhooks, deliveries and
  recipes, with paging and filters on `list_deliveries`.

## [v0.12.0] - 2026-10-10

Queries no longer scan unbounded history, so large installations stay fast.

### Upgrading

- Webhook deletes are now soft: deleted webhooks keep their delivery history.
- Delivery health and statistics come from running counters kept by the
  health evaluation job instead of queries over all past deliveries.

### Added

- `SPARROW_LOG_LEVEL` (`debug`, `info`, `warn`, `error`).
- `make bench-sql`: a reproducible SQL benchmark on generated data.

## [v0.11.0] - 2026-10-09

### Upgrading

- Delivery and event lists are cursor-paged: pass `next_cursor` back as
  `cursor`. `offset` is no longer accepted and the responses no longer include
  `total_count`.

### Added

- Event filter on delivery lists and inline rename in the UI.

### Fixed

- Rate-limit waits are measured on the database clock, so clock skew between
  instances no longer distorts them.

## [v0.10.3] - 2026-10-09

### Added

- Choose HMAC or HMAC + Ed25519 signing per webhook in the UI, with a link to
  the signature verification guide.

### Fixed

- AI template drafts have their own timeout instead of the 30-second write
  timeout.

## [v0.10.2] - 2026-10-09

### Changed

- AI template drafting uses a three-part prompt with per-destination guidance,
  which produces better drafts.

## [v0.10.1] - 2026-10-09

### Fixed

- AI drafting works with OpenAI-compatible servers that reject `temperature`.

## [v0.10.0] - 2026-10-08

### Changed

- Sparrow's own alert events (`sparrow.*`) belong to the reserved `_sparrow`
  consumer, and list pages filter by consumer.

## [v0.9.0] - 2026-10-07

A performance release: delivery throughput is no longer capped by per-webhook
row contention.

### Added

- Configurable worker pools and queue fetch cooldown (`SPARROW_EVENT_WORKERS`,
  `SPARROW_WEBHOOK_WORKERS`, `SPARROW_QUEUE_FETCH_COOLDOWN`).
- A `curl | sh` install script for the CLI that also updates in place.
- End-to-end benchmark modes in `cmd/benchmark`.

### Changed

- Webhook health is derived by a periodic job instead of on every delivery.

### Fixed

- Periodic cleanup jobs run every interval, not once a day.
- Delivery connections are kept alive across requests.

## [v0.8.2] - 2026-10-06

### Added

- Choose which signals (traces, metrics, logs) are exported over OTLP.

## [v0.8.1] - 2026-10-05

### Changed

- Multi-architecture Docker images cross-compile instead of building under
  emulation, cutting the image build from about 20 minutes. The images
  themselves are unchanged.

## [v0.8.0] - 2026-10-05

### Changed

- The recipe workbench takes the transform template as its input.

## [v0.7.1] - 2026-10-05

### Added

- Infer an event type's schema from events that were already pushed.

## [v0.7.0] - 2026-10-04

### Added

- Failing webhooks are disabled automatically (`SPARROW_AUTO_DISABLE_AFTER`).
- Paused webhooks hold their deliveries instead of dropping them; resuming
  reports how many are waiting.
- Prometheus metrics at `/metrics`.

## [v0.6.2] - 2026-10-02

### Upgrading

- Event type definitions are versioned and can no longer be deleted.
  Incompatible schema changes need an explicit opt-in.
- A template that fails to render now fails the delivery visibly instead of
  falling back silently; fallback is a per-subscription opt-in.

### Added

- AI-drafted transform templates, a full-screen template editor and saved
  template versions.
- Webhooks can require a payload transform.
- Pause and resume a single subscription.
- Export and import event type bundles (API, CLI and UI).
- OTLP export over gRPC via `OTEL_EXPORTER_OTLP_PROTOCOL`.

### Fixed

- Abandoned bulk-action snapshots are purged hourly.

## [v0.6.1] - 2026-09-28

### Upgrading

- Access tokens: the `idempotency_key` field is renamed `external_id`.

## [v0.6.0] - 2026-09-28

### Upgrading

- Consumer portal links are now revocable consumer-scoped access tokens:
  create one with `POST /v1/tokens` (the response includes `portal_path`) and
  revoke it with `DELETE /v1/tokens/{id}`. Portal links issued by earlier
  versions stop working; issue new ones.
- The server never injects `SPARROW_API_KEY` into the UI. Users sign in when
  prompted instead.

### Added

- Signature verification samples in nine languages; access tokens expire by
  default.

## [v0.5.17] - 2026-09-27

### Fixed

- Safer webhook config updates, an explicit TLS verification opt-out, and
  secrets redacted from logged URLs.

## [v0.5.16] - 2026-09-27

### Added

- Per-person access tokens and invite links (API, CLI and UI), including
  one-time links that sign a browser into the UI.
- `pkg/access`, a reusable Go library for tokens and invites.

## [v0.5.15] - 2026-09-26

### Added

- The UI can be hosted separately from the server.

### Fixed

- Cross-origin requests are blocked in production unless
  `CORS_ALLOWED_ORIGINS` allows them.
- `make run` and `make migrate` work without extra setup.

## [v0.5.14] - 2026-09-25

### Added

- Wider editor pages with full-screen editing in the UI.

### Fixed

- `_sparrow` health and delivery-failure events are always pushed.

## [v0.5.13] - 2026-09-23

Documentation site changes only.

## [v0.5.12] - 2026-09-23

### Upgrading

- The SendGrid alert bootstrap environment variables are removed. Register an
  alert webhook under the `_sparrow` consumer instead (see the alerts docs).

## [v0.5.11] - 2026-09-22

### Added

- The `sparrow` CLI ships with the built-in recipes.

### Fixed

- Smaller Docker image.

## [v0.5.10] - 2026-09-21

### Added

- The Recipe Workbench for building and testing recipe templates, including an
  email composer.

### Fixed

- Missing system-event alert subscriptions are recreated at startup.

## [v0.5.9] - 2026-09-18

Documentation changes only.

## [v0.5.8] - 2026-09-18

### Fixed

- Simpler editing of secret headers.

## [v0.5.7] - 2026-09-18

### Upgrading

- The encryption keyring must be configured; the server no longer starts
  without it.

### Added

- Recipes are served by the API, and portal setup supports branding.

### Changed

- Railway and Helm deployment files are removed; use Docker Compose or the
  container image.

## [v0.5.3] – [v0.5.6] - 2026-09-16 to 2026-09-17

Superseded by v0.5.7, which contains the same changes: the consumer portal API
moved behind `/portal/api`, recipes served from the API, and a required
encryption keyring.

## [v0.5.2] - 2026-09-16

Documentation changes only.

## [v0.5.1] - 2026-09-16

### Added

- The consumer portal: consumers manage their own webhooks with scoped,
  expiring access tokens.
- Start registering a webhook from a shipped recipe in the UI.

## [v0.5.0] - 2026-09-16

### Added

- Event retention via `SPARROW_EVENT_RETENTION_DAYS`.

## [v0.4.1] - 2026-09-16

### Added

- An API console drawer in the UI with copy-as-curl.
- The Ed25519 signing public key is shown on the webhook page.
- An optional `consumer` filter on global list endpoints.
- Push Test Event payloads are validated against the schema.

### Fixed

- Every delivery attempt is counted, not only final outcomes.
- The event edit pages no longer crash under the Content Security Policy.

### Removed

- The pre-envelope-encryption decryption fallback. Envelope encryption is the
  only supported secret format.

## [v0.4.0] - 2026-09-15

### Added

- Sparrow emits its own health and failure events, with optional email alerts.

## [v0.3.0] - 2026-09-14

### Upgrading

- "Namespace" is renamed "consumer" throughout the API, CLI and UI.
- `sparrow-sources`: `event_prefix` is renamed `sparrow_event_prefix`, and
  each provider's webhook path is configurable (default
  `/webhooks/stripe` and `/webhooks/github`).

### Added

- `error_category` filter on delivery lists.
- A Twilio recipe and encrypted secret headers.
- The CLI is a separate Go module built with cobra.

## [v0.2.5] - 2026-09-13

### Added

- Satellites: the `sparrow` CLI, destination recipes, `sparrow-sources` and
  `sparrow-sinks` (including an OTLP log sink).

### Fixed

- In-flight retries respect a paused webhook.

## [v0.2.4] - 2026-09-12

### Fixed

- Subscriptions without label filters no longer store `null`.

## [v0.2.3] - 2026-09-12

### Fixed

- Per-webhook `retry_backoff_seconds` is honoured.

## [v0.2.2] - 2026-09-11

### Changed

- The web UI uses a light theme.

## [v0.2.1] - 2026-09-10

### Added

- The Ed25519 public key is returned on webhook registration.

### Fixed

- Delivery statistics for events with no deliveries.

## [v0.2.0] - 2026-08-30

### Upgrading

- The Connect-RPC/gRPC API is replaced by a REST API with an OpenAPI 3.1 spec.
  Clients must move to the REST endpoints under `/v1`.

### Fixed

- Delivery fails closed when a webhook secret cannot be decrypted.
- Internal errors are no longer leaked in API responses.

## [v0.1.14] - 2026-06-23

Internal refactoring only.

## [v0.1.13] - 2026-06-22

### Added

- Dual-signature webhooks with automatically generated signing secrets.

## [v0.1.12] - 2026-06-01

Documentation and test changes only.

## [v0.1.11] - 2026-05-04

Documentation site changes only.

## [v0.1.10] - 2026-05-01

### Added

- Ed25519 asymmetric webhook signing alongside HMAC.

## [v0.1.8] – [v0.1.9] - 2026-04-13 to 2026-04-28

Documentation changes only.

## [v0.1.7] - 2026-04-12

### Added

- Per-webhook rate limiting; HTTP 429 responses are retried.

## [v0.1.5] – [v0.1.6] - 2026-04-10

Documentation and refactoring only.

## [v0.1.4] - 2026-04-10

### Upgrading

- `SPARROW_ENCRYPTION_KEY` is required; the server no longer generates a
  temporary key that was lost on restart.

## [v0.1.3] - 2026-04-09

### Added

- Idempotency keys on pushed events to detect duplicates.

## [v0.1.2] - 2026-04-09

### Added

- An event detail page.

### Fixed

- Retried deliveries get a fresh 24-hour expiry.

## [v0.1.1] - 2026-04-08

### Fixed

- The encryption key is no longer stored in the database.
- Masked secrets are no longer saved back on webhook update.
- Health metrics cover the full 24-hour window.

## [v0.1.0] - 2026-04-07

First release: webhook registration and subscriptions, signed delivery with
retries, payload transforms, soft schema validation, bulk re-push and retry,
and the embedded web UI.

[Unreleased]: https://github.com/sarathsp06/sparrow/compare/v1.5.0...HEAD
[v1.5.0]: https://github.com/sarathsp06/sparrow/compare/v1.4.0...v1.5.0
[v1.4.0]: https://github.com/sarathsp06/sparrow/compare/v1.3.1...v1.4.0
[v1.3.1]: https://github.com/sarathsp06/sparrow/compare/v1.3.0...v1.3.1
[v1.3.0]: https://github.com/sarathsp06/sparrow/compare/v1.2.0...v1.3.0
[v1.2.0]: https://github.com/sarathsp06/sparrow/compare/v1.1.0...v1.2.0
[v1.1.0]: https://github.com/sarathsp06/sparrow/compare/v1.0.1...v1.1.0
[v1.0.1]: https://github.com/sarathsp06/sparrow/compare/v1.0.0...v1.0.1
[v1.0.0]: https://github.com/sarathsp06/sparrow/compare/v0.14.0...v1.0.0
[v0.14.0]: https://github.com/sarathsp06/sparrow/compare/v0.13.0...v0.14.0
[v0.13.0]: https://github.com/sarathsp06/sparrow/compare/v0.12.1...v0.13.0
[v0.12.1]: https://github.com/sarathsp06/sparrow/compare/v0.12.0...v0.12.1
[v0.12.0]: https://github.com/sarathsp06/sparrow/compare/v0.11.0...v0.12.0
[v0.11.0]: https://github.com/sarathsp06/sparrow/compare/v0.10.3...v0.11.0
[v0.10.3]: https://github.com/sarathsp06/sparrow/compare/v0.10.2...v0.10.3
[v0.10.2]: https://github.com/sarathsp06/sparrow/compare/v0.10.1...v0.10.2
[v0.10.1]: https://github.com/sarathsp06/sparrow/compare/v0.10.0...v0.10.1
[v0.10.0]: https://github.com/sarathsp06/sparrow/compare/v0.9.0...v0.10.0
[v0.9.0]: https://github.com/sarathsp06/sparrow/compare/v0.8.2...v0.9.0
[v0.8.2]: https://github.com/sarathsp06/sparrow/compare/v0.8.1...v0.8.2
[v0.8.1]: https://github.com/sarathsp06/sparrow/compare/v0.8.0...v0.8.1
[v0.8.0]: https://github.com/sarathsp06/sparrow/compare/v0.7.1...v0.8.0
[v0.7.1]: https://github.com/sarathsp06/sparrow/compare/v0.7.0...v0.7.1
[v0.7.0]: https://github.com/sarathsp06/sparrow/compare/v0.6.2...v0.7.0
[v0.6.2]: https://github.com/sarathsp06/sparrow/compare/v0.6.1...v0.6.2
[v0.6.1]: https://github.com/sarathsp06/sparrow/compare/v0.6.0...v0.6.1
[v0.6.0]: https://github.com/sarathsp06/sparrow/compare/v0.5.17...v0.6.0
[v0.5.17]: https://github.com/sarathsp06/sparrow/compare/v0.5.16...v0.5.17
[v0.5.16]: https://github.com/sarathsp06/sparrow/compare/v0.5.15...v0.5.16
[v0.5.15]: https://github.com/sarathsp06/sparrow/compare/v0.5.14...v0.5.15
[v0.5.14]: https://github.com/sarathsp06/sparrow/compare/v0.5.13...v0.5.14
[v0.5.13]: https://github.com/sarathsp06/sparrow/compare/v0.5.12...v0.5.13
[v0.5.12]: https://github.com/sarathsp06/sparrow/compare/v0.5.11...v0.5.12
[v0.5.11]: https://github.com/sarathsp06/sparrow/compare/v0.5.10...v0.5.11
[v0.5.10]: https://github.com/sarathsp06/sparrow/compare/v0.5.9...v0.5.10
[v0.5.9]: https://github.com/sarathsp06/sparrow/compare/v0.5.8...v0.5.9
[v0.5.8]: https://github.com/sarathsp06/sparrow/compare/v0.5.7...v0.5.8
[v0.5.7]: https://github.com/sarathsp06/sparrow/compare/v0.5.2...v0.5.7
[v0.5.3]: https://github.com/sarathsp06/sparrow/compare/v0.5.2...v0.5.3
[v0.5.6]: https://github.com/sarathsp06/sparrow/compare/v0.5.2...v0.5.6
[v0.5.2]: https://github.com/sarathsp06/sparrow/compare/v0.5.1...v0.5.2
[v0.5.1]: https://github.com/sarathsp06/sparrow/compare/v0.5.0...v0.5.1
[v0.5.0]: https://github.com/sarathsp06/sparrow/compare/v0.4.1...v0.5.0
[v0.4.1]: https://github.com/sarathsp06/sparrow/compare/v0.4.0...v0.4.1
[v0.4.0]: https://github.com/sarathsp06/sparrow/compare/v0.3.0...v0.4.0
[v0.3.0]: https://github.com/sarathsp06/sparrow/compare/v0.2.5...v0.3.0
[v0.2.5]: https://github.com/sarathsp06/sparrow/compare/v0.2.4...v0.2.5
[v0.2.4]: https://github.com/sarathsp06/sparrow/compare/v0.2.3...v0.2.4
[v0.2.3]: https://github.com/sarathsp06/sparrow/compare/v0.2.2...v0.2.3
[v0.2.2]: https://github.com/sarathsp06/sparrow/compare/v0.2.1...v0.2.2
[v0.2.1]: https://github.com/sarathsp06/sparrow/compare/v0.2.0...v0.2.1
[v0.2.0]: https://github.com/sarathsp06/sparrow/compare/v0.1.14...v0.2.0
[v0.1.14]: https://github.com/sarathsp06/sparrow/compare/v0.1.13...v0.1.14
[v0.1.13]: https://github.com/sarathsp06/sparrow/compare/v0.1.12...v0.1.13
[v0.1.12]: https://github.com/sarathsp06/sparrow/compare/v0.1.11...v0.1.12
[v0.1.11]: https://github.com/sarathsp06/sparrow/compare/v0.1.10...v0.1.11
[v0.1.10]: https://github.com/sarathsp06/sparrow/compare/v0.1.9...v0.1.10
[v0.1.8]: https://github.com/sarathsp06/sparrow/compare/v0.1.7...v0.1.8
[v0.1.9]: https://github.com/sarathsp06/sparrow/compare/v0.1.7...v0.1.9
[v0.1.7]: https://github.com/sarathsp06/sparrow/compare/v0.1.6...v0.1.7
[v0.1.5]: https://github.com/sarathsp06/sparrow/compare/v0.1.4...v0.1.5
[v0.1.6]: https://github.com/sarathsp06/sparrow/compare/v0.1.4...v0.1.6
[v0.1.4]: https://github.com/sarathsp06/sparrow/compare/v0.1.3...v0.1.4
[v0.1.3]: https://github.com/sarathsp06/sparrow/compare/v0.1.2...v0.1.3
[v0.1.2]: https://github.com/sarathsp06/sparrow/compare/v0.1.1...v0.1.2
[v0.1.1]: https://github.com/sarathsp06/sparrow/compare/v0.1.0...v0.1.1
[v0.1.0]: https://github.com/sarathsp06/sparrow/releases/tag/v0.1.0
