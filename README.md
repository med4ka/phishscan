# phishscan

Detektor phishing berbasis heuristik URL. Engine murni (tanpa jaringan) di `engine/`, dites
lewat unit test, dan dipakai bersama oleh CLI, API, dan dashboard.

[![ci](https://github.com/med4ka/phishscan/actions/workflows/ci.yml/badge.svg)](https://github.com/med4ka/phishscan/actions/workflows/ci.yml)

| Scan | Evaluasi |
|---|---|
| ![Halaman scan](docs/screenshots/scan.png) | ![Halaman evaluasi](docs/screenshots/evaluasi.png) |

| Rules |
|---|
| ![Halaman rules](docs/screenshots/rules.png) |

## Hasil pada split test (2016 baris: 1000 phishing, 1016 sah)

Positif = phishing. **Strict** memakai `threshold_phishing` (20), **lenient** memakai
`threshold_suspicious` (10). Interval adalah Wilson 95%.

| Config | F1 strict | Precision | Recall | F1 lenient | FPR lenient |
|---|---|---|---|---|---|
| baseline-v1 (default engine) | 0.000 | — | 0.000 | 0.033 | 0.0000 |
| tuned-v1 (hasil pencarian bobot) | 0.788 | 0.971 | 0.663 | 0.788 | 0.0197 |
| **final-v2 (dipakai)** | 0.201 | **1.000** | 0.112 | **0.789** | **0.0079** |

`final-v2` sengaja konservatif di ambang strict: **0 false positive dari 1016 URL sah**,
dengan konsekuensi recall rendah di ambang itu. Di ambang lenient, F1 0.789 dengan FPR 0.79%
dan precision 0.988. Split test dibaca **sekali** setelah `docs/eval-protocol.md` ditulis;
angka di atas tidak dipakai untuk memilih config.

## Jalankan

Butuh Go 1.25+ dan Node 24+.

```powershell
.\scripts\dev.ps1          # build API Go, lalu `npm run dev` di web/
```

Skrip menjalankan server Go (`--data-dir data`) dan Next.js bersamaan; Ctrl+C menghentikan
keduanya. Buka http://localhost:3000.

Manual, dua terminal:

```sh
go run ./cmd/server --addr 127.0.0.1:8080 --data-dir data
cd web && npm install && npm run dev
```

Kalau port 8080 sudah dipakai proses lain, ganti `--addr` dan set `API_URL` untuk `web/`.

`web/next.config.ts` mengarahkan `/api/:path*` ke `API_URL` (default `http://127.0.0.1:8080`).
Di `web/`: `npm run lint`, `npm run build`, `npm test` (vitest).

## Struktur

```
engine/     # Go: parser URL, fitur F01-F10, scorer (package murni)
cmd/cli/    # CLI: phishscan parse|features|eval|tune|report
cmd/server/ # entry point HTTP API
server/     # HTTP API (state = file JSON di data/, tanpa database)
web/        # dashboard Next.js: Scan, Evaluasi, Rules
dataset/    # builder dataset dari sumber mentah
eval/       # confusion matrix, interval Wilson, ablasi, pencarian bobot
data/       # dataset, config beku, hasil evaluasi
docs/       # plan, design, rules, eval-protocol, results-summary
```

## Build dan test

```sh
go build ./...
go vet ./...
go test ./...
```

```sh
cd web && npm ci && npm run lint && npm test && npm run build
```

`-race` opsional; di Windows butuh CGO (`CGO_ENABLED=1` + gcc).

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

Tiga halaman, semuanya membaca dari API yang sama:

| Halaman | Isi |
|---|---|
| `/` | Form scan, verdict dengan bar tiga zona, anatomi URL, sinyal terpicu beserta alasannya, perbandingan config, riwayat 10 scan terakhir (localStorage) |
| `/evaluasi` | 15 run evaluasi dengan filter split; detail berisi metrik + interval, per sumber data, per fitur, ablasi, ringkasan pencarian bobot, dan daftar kesalahan split tune |
| `/rules` | Isi config aktif: ambang, bobot F01-F10, 37 brand, 17 TLD berisiko, 14 kata pancingan, blacklist |

Tema mengikuti `prefers-color-scheme`, ukuran sudah dicek di 390 px dan 1280 px, dan animasi
dimatikan saat `prefers-reduced-motion`.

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

## Batasan

- **Hanya teks URL.** Halaman tidak pernah dibuka, jadi phishing yang memakai
  domain sah (mis. halaman isian di layanan resmi) tidak terlihat.
- **Tidak ada reputasi jaringan.** Tanpa WHOIS, tanpa daftar hitam daring, tanpa
  umur domain; `F10` hanya memakai daftar statis di config.
- **Angka berasal dari PhiUSIIL (UCI 967) + 16 URL manual + 15 sampel sintetis.**
  Sampel sintetis tidak dipakai membentuk fitur, hanya dilaporkan sebagai irisan
  terpisah.
- **Ambang strict sangat konservatif** (`threshold_phishing = 20`, skor maksimum
  efektif 100 dari `F10`), jadi recall strict rendah. Untuk triase awal pakai
  label lenient.
- Skor 0 bukan jaminan aman.

## Etika

URL hanya dianalisis sebagai teks. Tidak ada halaman phishing yang dibuat,
dibuka, atau di-host; sampel sintetis hanya string dan ditandai `synthetic`.
Aturan lengkap ada di `AGENTS.md`.
