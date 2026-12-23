# Web scaffold

Part of issue #218. Currently provides an HTTP server, health check,
configuration loading, and graceful shutdown.

An opt-in leaderboard preview renders sample, empty, and error states.
An opt-in leaderboard page fetches data from the leaderboardstat HTTP API.

## Run locally

From the repository root:

```bash
WEB__WEB__ENABLED=true go run ./cmd/web serve
```

Health endpoint:

http://localhost:8085/v1/health-check

Expected response:

```json
{ "status": "ok" }
```

Press Ctrl+C to stop the server.

## Leaderboard preview

Run from the repository root:

```bash
go run ./cmd/web serve --preview
```

Open http://localhost:8085/preview.

Use the page links to inspect the sample table, empty state, and error state.
The preview uses sample data and is disabled by default.

Templates are embedded in the binary. Restart the web process after editing them.

The RTL templates use the variable [Vazirmatn 33.003](https://github.com/rastikerdar/vazirmatn/tree/v33.003)
font, bundled with the server under the [SIL Open Font License](fonts/OFL.txt).
The browser caches the local WOFF2 file by version. Change the filename
and update both the template preload URL and the `@font-face` source when upgrading it.

## API-backed leaderboard

Start leaderboardstat and its dependencies, then enable the web service and leaderboard:

```bash
WEB__WEB__ENABLED=true WEB__WEB__LEADERBOARD=true go run ./cmd/web serve
```

Open http://localhost:8085/leaderboard?project_id=1028435569.

`project_id` is the numeric GitHub repository ID.
The page displays up to 10 rows, or an empty or error state.
The page is disabled by default.

Configure `leaderboard_api.base_url` and `leaderboard_api.timeout`
in YAML. Environment overrides are also supported:

```bash
WEB__WEB__ENABLED=true WEB__WEB__LEADERBOARD=true \
  WEB__LEADERBOARD_API__BASE_URL=http://127.0.0.1:8081 go run ./cmd/web serve
```

The refresh button updates the leaderboard using htmx.
htmx 2.0.11 is loaded from jsDelivr with an integrity check.

Both tables accept an optional `public_profile` on a row. The current stats
endpoint supplies numeric IDs only. The proposed profile field needs a
privacy-aware producer before real Rankr scores can show names.
Only `privacy_mode: real` with a matching `github_id` and a valid
`github_username` enables the GitHub link and remote avatar. Other profile
objects render anonymously. Never resolve a legacy numeric ID against GitHub.

## Project page (#239)

Use a Rankr project UUID linked to a public GitHub repository. For local
testing, include these exact routes in each service's `http_server.public_paths`
before starting the services on separate ports:

- project (8084) — `/v1/projects/public/:id`
- leaderboardstat (8081) — `/v1/leaderboard/public/:project_id`
- leaderboardscoring (8087) — `/v1/projects/:id/recent-scores`

For a local run, override leaderboardscoring's HTTP port since its default
conflicts with leaderboardstat. In the scoring service's YAML, set:

```yaml
http_server:
  host: "127.0.0.1"
  port: 8087
  public_paths: ["/v1/projects/:id/recent-scores"]
project_api:
  base_url: "http://127.0.0.1:8084"
  timeout: 5s
  public_score_repos:
    "9a0a1c5c-38c2-4717-b250-54515830b35f": 5001
```

Replace the fixture pair with a verified project UUID and GitHub repository
ID approved for publishing its score history. The scoring route requires a
project API URL and a nonempty map. It also checks current public visibility.

Set `web.enabled` and `web.project` to true. The project page defaults to off
and works independently of the standalone `web.leaderboard` route.

```bash
WEB__WEB__ENABLED=true WEB__WEB__PROJECT=true go run ./cmd/web serve
```

Open `http://localhost:8085/projects/<project-uuid>`. The page uses
`project_api` to resolve the repository owner, provider, status and numeric
GitHub ID. It uses `leaderboard_api` for the top ten daily scores and the
total number of contributors on that day's leaderboard.

The `scoring_api` section in the web config enables the ten latest scored
events for this repository, ordered by event time (UTC) across all days.
Voided events are excluded. If scoring is unavailable, the leaderboard
remains visible. Omit `scoring_api` to run without the feed.

## Configuration

The default file is deploy/web/development/config.yml.
Set CONFIG_PATH to use another YAML file.

Set `web.enabled` to start the HTTP server and `web.leaderboard` to expose
`/leaderboard`. Both default to off. To enable both in YAML, add:

```yaml
web:
  enabled: true
  leaderboard: true
```

For local use, `--preview` and `--leaderboard` also start the server when
`web.enabled` is unset. An explicit `web.enabled: false` disables the server
even with either switch. `--leaderboard=false` disables the API-backed route
when the server is enabled.

Environment variables override YAML values. For example, in Git Bash:

```bash
WEB__WEB__ENABLED=true WEB__HTTP_SERVER__PORT=8086 go run ./cmd/web serve
```

The health endpoint then uses port 8086.

## Checks

```bash
make check
```

Without Make, in Git Bash:

```bash
CGO_ENABLED=1 bash scripts/check.sh
```

Race tests require a working C compiler on PATH.
