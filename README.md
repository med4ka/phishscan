# phishscan

URL phishing heuristics in Go. The engine is pure and offline: it takes a URL
as text and returns a score, a label, and the reason for every signal. The same
engine backs the CLI, the HTTP API, and the dashboard.

[![ci](https://github.com/med4ka/phishscan/actions/workflows/ci.yml/badge.svg)](https://github.com/med4ka/phishscan/actions/workflows/ci.yml)

| Scan | Evaluasi |
| --- | --- |
| ![Scan page](docs/screenshots/scan.png) | ![Evaluation page](docs/screenshots/evaluasi.png) |

| Rules |
| --- |
| ![Rules page](docs/screenshots/rules.png) |

## Results on the test split (2016 rows: 1000 phishing, 1016 legitimate)

Positive class is phishing. **Strict** uses `threshold_phishing` (20), **lenient**
uses `threshold_suspicious` (10). Brackets are 95% Wilson intervals.

| Config | F1 strict | Precision | Recall | F1 lenient | FPR lenient |
| --- | --- | --- | --- | --- | --- |
| baseline-v1 (engine defaults) | 0.000 | — | 0.000 | 0.033 | 0.0000 |
| tuned-v1 (weight search) | 0.788 | 0.971 | 0.663 | 0.788 | 0.0197 |
| **final-v2 (shipped)** | 0.201 | **1.000** | 0.112 | **0.789** | **0.0079** |

`final-v2` is deliberately conservative at the strict threshold: **zero false
positives across 1016 legitimate URLs**, at the cost of low recall there. At the
lenient threshold it reaches F1 0.789 with a 0.79% false-positive rate and 0.988
precision. The test split was read once, after the evaluation protocol was
written down; these numbers were not used to choose the config.

## Run it

Requires Go 1.25+ and Node 24+.

```powershell
.\scripts\dev.ps1          # build the Go API, then `npm run dev` in web/
```

The script starts the Go server (`--data-dir data`) and Next.js together; Ctrl+C
stops both. Open http://localhost:3000.

By hand, in two terminals:

```sh
go run ./cmd/server --addr 127.0.0.1:8080 --data-dir data
cd web && npm install && npm run dev
```

If port 8080 is already taken, change `--addr` and set `API_URL` for `web/`.
`web/next.config.ts` rewrites `/api/:path*` to `API_URL` (default
`http://127.0.0.1:8080`), so the browser only talks to its own origin and no CORS
is involved.

## Repository layout

```
engine/     # Go: URL parser, features F01-F10, scorer (pure package)
cmd/cli/    # CLI: phishscan parse|features|eval|tune|report
cmd/server/ # HTTP API entry point
server/     # HTTP API, state read from JSON files in data/ (no database)
web/        # Next.js dashboard: Scan, Evaluasi, Rules
dataset/    # dataset builder over raw sources
eval/       # confusion matrix, Wilson intervals, ablation, weight search
data/       # dataset, frozen configs, evaluation output
```

## Build and test

```sh
go build ./...
go vet ./...
go test ./...
```

```sh
cd web && npm ci && npm run lint && npm test && npm run build
```

`-race` is optional; on Windows it needs CGO (`CGO_ENABLED=1` plus gcc).

## CLI

```sh
go run ./cmd/cli parse "http://google.com@evil.com"
go run ./cmd/cli features "http://google.com@evil.com/login"
```

`parse` prints `engine.ParsedURL` as indented JSON. `features` runs every
registered feature with the default config and prints `[]Finding`, one entry per
feature including the ones that did not trigger.

Fields worth knowing on `ParsedURL`:

- `host` — punycode, lowercase, no trailing dot
- `host_unicode` — the human-readable form
- `is_ip_host` — true for IPv4/IPv6 literals
- `registered_domain` / `tld` — from the public suffix list; `tld` is the public
  suffix (for example `co.id`, `xyz`), empty for an IP or `localhost`
- `subdomains` — labels left of the registered domain, left to right
- `has_at` — true when userinfo or `@` appears before the host
- `scheme_added` — true when the parser synthesized `http://`

```sh
$ go run ./cmd/cli parse "http://google.com@evil.com"
{
  "raw": "http://google.com@evil.com",
  "scheme": "http",
  "scheme_added": false,
  "userinfo": "google.com",
  "host": "evil.com",
  "host_unicode": "evil.com",
  "is_ip_host": false,
  "registered_domain": "evil.com",
  "tld": "com",
  "subdomains": [],
  "path": "",
  "has_at": true
}
```

## Dashboard

Three pages, all reading from the same API:

| Page | Contents |
| --- | --- |
| `/` | Scan form, verdict with a three-zone bar, URL anatomy, triggered signals with their reasons, a three-config comparison, and the last 10 scans from localStorage |
| `/evaluasi` | 15 evaluation runs with a split filter; the detail view shows metrics with intervals, per-source slices, per-feature stats, ablation deltas, the weight-search summary, and the tune-split error list |
| `/rules` | The active config: thresholds, F01-F10 weights, 37 brands, 17 risky TLDs, 14 keywords, and the domain blacklist |

The theme follows `prefers-color-scheme`, the layout was checked at 390 px and
1280 px, and animation is disabled under `prefers-reduced-motion`.

## HTTP API

```sh
go run ./cmd/server --addr 127.0.0.1:8080 --data-dir data --allow-origin http://localhost:3000
```

Flags: `--addr` (default `127.0.0.1:8080`), `--data-dir` (default `data`),
`--allow-origin` (default `http://localhost:3000`, the only origin that receives
CORS headers).

The server never makes an outbound request and never opens the URL it analyses;
all state comes from JSON files in `data/`.

| Method | Path | Notes |
| --- | --- | --- |
| GET | `/api/health` | `{"status":"ok"}` |
| POST | `/api/scan` | body `{url, config}` or `{url, config_inline}`; defaults to `final-v2` |
| GET | `/api/configs` | config list: `name, version, frozen, disabled, threshold_*, keyword_scope` |
| GET | `/api/configs/{name}` | full config plus `frozen` |
| POST | `/api/configs` | body `{name, config}`; written to `data/configs/user/<name>.json` |
| GET | `/api/eval/runs` | evaluation runs with strict and lenient metrics plus intervals |
| GET | `/api/eval/runs/{name}` | full report for one run |
| GET | `/api/eval/search/{name}` | the run's `*.search.json` (404 when absent) |
| GET | `/api/eval/ablation/{name}` | the run's `*.ablation.json` (404 when absent) |
| GET | `/api/eval/runs/{name}/errors` | `errors.csv` from the tune split, at most 200 rows; test split returns 403 |
| POST | `/api/eval/tune` | body `{config}` or `{config_inline}`; scores the tune split without writing files |
| GET | `/api/dataset/meta` | contents of `data/dataset.meta.json` |

```sh
curl -s 127.0.0.1:8080/api/health
curl -s -X POST 127.0.0.1:8080/api/scan \
  -d '{"url":"http://bca-verifikasi-akun.xyz/login"}'
curl -s 127.0.0.1:8080/api/configs
curl -s -X POST 127.0.0.1:8080/api/eval/tune -d '{"config":"final-v2"}'
```

Every failure is JSON `{"error":"..."}` with a matching status: 400 for an
invalid body, name, or config; 403 for reading the test-split error list; 404 for
a missing resource; 409 for a config name already in use; 413 for a body over
8 KiB.

`POST /api/eval/tune` ignores `"split":"test"` and always scores tune rows
(`synthetic=false`). The dataset is read once on the first request and reused.
On the development machine, 2032 tune rows take 0.09-0.12 s per call, and a full
4063-row pass takes about 0.2 s (`go test -bench BenchmarkComputeAll ./eval/`).

## Config

Weights, thresholds, subdomain limits, and keywords live in
`engine/default_config.json`, embedded into the binary.
`engine.DefaultConfig()` returns that baseline; `engine.LoadConfig(path)` loads
another file with the same validation (weights 0-100,
`threshold_suspicious < threshold_phishing`, keywords lowercase and non-empty).

## Limits

- **Text only.** The page is never fetched, so phishing hosted on a legitimate
  domain (a form on a real provider) stays invisible.
- **No network reputation.** No WHOIS, no live blocklists, no domain age; `F10`
  only matches the static list in the config.
- **The numbers come from PhiUSIIL (UCI 967) plus 16 hand-checked URLs and 15
  synthetic samples.** Synthetic samples never shape a feature; they are reported
  as a separate slice.
- **The strict threshold is very conservative** (`threshold_phishing = 20`,
  effective maximum 100 from `F10`), so strict recall is low. Use the lenient
  label for triage.
- A score of 0 is not proof of safety.

## Ethics

A URL is only ever analysed as text. No phishing page is created, opened, or
hosted; synthetic samples are strings and are marked `synthetic`. The engine
never resolves or requests the URL it scores.
