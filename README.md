# phishscan

Detektor phishing berbasis heuristik URL. Engine murni (tanpa jaringan) di
`engine/`, dites lewat unit test, dan dipakai bersama oleh CLI, API, dan dashboard.

## Struktur

```
engine/    # parser URL + (nanti) fitur F01-F10 dan scorer
cmd/cli/   # CLI: phishscan parse <url>
cmd/server/ # entry point HTTP API
server/    # HTTP API (state = file JSON di data/, tanpa database)
web/       # dashboard Next.js (App Router, TypeScript, Tailwind)
data/      # dataset, brands.json, tld_risky.json
docs/      # plan.md, design.md, rules.md, progress.md
```

## Build

```sh
go build ./...
```

## Test

```sh
go test ./...
go test -race ./...
```

## Jalankan CLI

```sh
go run ./cmd/cli parse "http://google.com@evil.com"
go run ./cmd/cli features "http://google.com@evil.com/login"
```

`parse` mencetak `engine.ParsedURL` sebagai JSON ber-indent. `features`
menjalankan semua fitur terdaftar dengan config default dan mencetak
`[]Finding` (satu Finding per fitur, termasuk yang tidak terpicu).

Field penting `ParsedURL`:

- `host` — punycode, lowercase, tanpa trailing dot
- `host_unicode` — bentuk yang bisa dibaca manusia
- `is_ip_host` — true untuk host IPv4/IPv6 literal
- `registered_domain` / `tld` — dari public suffix list; `tld` adalah public
  suffix (mis. `co.id`, `xyz`), kosong untuk IP atau `localhost`
- `subdomains` — label di kiri registered domain, urut kiri ke kanan
- `has_at` — true bila ada userinfo / `@` sebelum host
- `scheme_added` — true bila skema `http://` disintesis oleh parser

Contoh:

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

Dashboard Next.js ada di `web/` dan memanggil API lewat rewrite `/api/:path*`,
jadi browser hanya bicara ke origin yang sama (tanpa CORS).

```powershell
.\scripts\dev.ps1          # build + jalankan API, lalu `npm run dev` di web/
```

Skrip menjalankan server Go (`--data-dir data`) dan Next.js bersamaan; Ctrl+C
menghentikan keduanya. Buka http://localhost:3000.

Manual, dua terminal:

```sh
go run ./cmd/server --addr 127.0.0.1:8080 --data-dir data
cd web && npm install && npm run dev
```

`web/next.config.ts` mengarahkan `/api/:path*` ke `API_URL` (default
`http://127.0.0.1:8080`). Di `web/`: `npm run lint`, `npm run build`,
`npm test` (vitest).

## Server API

```sh
go run ./cmd/server --addr 127.0.0.1:8080 --data-dir data --allow-origin http://localhost:3000
```

Flag: `--addr` (default `127.0.0.1:8080`), `--data-dir` (default `data`),
`--allow-origin` (default `http://localhost:3000`, satu-satunya origin yang
mendapat header CORS).

Server tidak pernah melakukan permintaan keluar dan tidak pernah membuka URL
yang dianalisis; semua state dibaca dari file JSON di `data/` (tanpa database).

Endpoint:

| Method | Path | Keterangan |
|---|---|---|
| GET | `/api/health` | `{"status":"ok"}` |
| POST | `/api/scan` | body `{url, config}` atau `{url, config_inline}`; default `final-v2` |
| GET | `/api/configs` | daftar config: `name, version, frozen, disabled, threshold_*, keyword_scope` |
| GET | `/api/configs/{name}` | config penuh + `frozen` |
| POST | `/api/configs` | body `{name, config}`; disimpan ke `data/configs/user/<name>.json` |
| GET | `/api/eval/runs` | daftar run evaluasi (metrik strict+lenient + CI) |
| GET | `/api/eval/runs/{name}` | laporan run penuh |
| GET | `/api/eval/search/{name}` | `*.search.json` (404 bila tidak ada) |
| GET | `/api/eval/ablation/{name}` | `*.ablation.json` (404 bila tidak ada) |
| GET | `/api/eval/runs/{name}/errors` | `errors.csv` split tune, maks 200 baris; split test -> 403 |
| POST | `/api/eval/tune` | body `{config}` atau `{config_inline}`; hitung metrik split tune tanpa menulis file |
| GET | `/api/dataset/meta` | isi `data/dataset.meta.json` |

Contoh:

```sh
curl -s 127.0.0.1:8080/api/health
curl -s -X POST 127.0.0.1:8080/api/scan \
  -d '{"url":"http://bca-verifikasi-akun.xyz/login"}'
curl -s 127.0.0.1:8080/api/configs
curl -s -X POST 127.0.0.1:8080/api/eval/tune -d '{"config":"final-v2"}'
```

Semua kesalahan dijawab JSON `{"error":"pesan"}` dengan status yang sesuai
(400 body/nama/config tidak valid, 403 daftar error split test, 404 tidak ada,
409 nama config sudah dipakai, 413 body > 8 KiB).

`POST /api/eval/tune` sengaja mengabaikan `"split":"test"` dan selalu memakai
baris tune (`synthetic=false`). Dataset dibaca sekali saat request pertama lalu
dipakai ulang. Di mesin pengembangan: 2.032 baris tune sekitar 0,09-0,12 detik
per panggilan, dan satu lintasan penuh 4.063 baris (semua split) sekitar 0,2
detik (`go test -bench BenchmarkComputeAll ./eval/`).

## Config

Semua bobot, ambang subdomain, dan kata pancingan ada di
`engine/default_config.json` (di-embed ke binary). `engine.DefaultConfig()`
memuat baseline; `engine.LoadConfig(path)` memuat file lain dengan validasi
yang sama (bobot 0-100, `threshold_suspicious < threshold_phishing`, keyword
lowercase non-kosong).
