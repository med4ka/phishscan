# rules.md — Aturan Proyek (untuk saya dan untuk AI coding tool)

## A. Etika dan Keamanan
1. URL hanya dianalisis sebagai **teks**. Jangan buka, fetch, atau host halaman phishing.
2. Tidak membuat halaman phishing atau kit phishing, termasuk "untuk demo".
3. Sampel sintetis (mis. `bca-verifikasi-akun.xyz`) hanya string, wajib ditandai `synthetic=true` dan disebut di laporan.
4. Dataset dikutip sumbernya. Tidak ada data pribadi.
5. Kalau ada fetch eksternal (WHOIS/feed), lewat satu modul terpisah, ada timeout dan rate limit, dan bisa dimatikan.

## B. Rekayasa
1. **Engine murni dan deterministik:** input URL string, output hasil. Tanpa jaringan di jalur utama.
2. Setiap fitur = satu fungsi kecil dengan kontrak sama: `func(ParsedURL, Config) Finding`.
3. Setiap `Finding` wajib punya: `id`, `triggered`, `weight`, `evidence` (teks alasan manusiawi).
4. Bobot, threshold, daftar brand, daftar TLD ada di **config/JSON**, bukan hardcode.
5. Tiap fitur punya unit test: minimal 3 kasus terpicu, 3 kasus tidak.
6. Parsing URL pakai library standar + public suffix list (mis. `golang.org/x/net/publicsuffix`), jangan regex buatan sendiri untuk menentukan registered domain.
7. Kasus tepi wajib diuji: URL tanpa skema, IDN/punycode, port, userinfo (`@`), huruf besar, trailing dot.
8. Evaluasi reproducible: seed split dicatat, satu perintah menghasilkan angka yang sama.
9. Jangan tuning memakai test set. Test set hanya dilihat untuk angka final.

## C. Struktur Repo (monorepo)
```
phishscan/
  engine/        # Go: parser, fitur, scorer (package murni)
  cmd/cli/       # phishscan <url>, phishscan eval
  server/        # Go: HTTP API + SQLite
  web/           # Next.js dashboard
  data/          # dataset, brands.json, tld_risky.json (jangan commit file besar)
  docs/          # plan.md progress.md rules.md design.md, laporan
```

## D. Git
- Commit kecil dan bermakna: `feat(engine): add typosquatting feature F05`.
- Branch `main` selalu bisa jalan. Fitur baru di branch `feat/...`.
- Jangan commit dataset mentah besar; simpan skrip unduh + checksum.

## E. Aturan untuk AI Coding Tool
Saat meminta bantuan kode, prompt wajib memuat: tujuan, input/output, kontrak fungsi, kasus tepi, test yang diminta, dan batasan (lihat bagian A dan B). Aturan tambahan:
- Jangan menambah dependency tanpa alasan. Sebut dulu alternatifnya.
- Jangan ubah kontrak `Finding`/`Result` tanpa diminta.
- Tulis test dulu atau bersamaan, bukan sesudahnya.
- Jangan membuat kode yang melakukan request ke URL yang dianalisis.
- Jelaskan trade-off singkat di akhir, saya mau belajar, bukan cuma salin.

## F. Definition of Done (per fitur)
- [ ] Kode + unit test lulus
- [ ] Bobot dan alasan ada di config/evidence
- [ ] Tercermin di dashboard (alasan tampil)
- [ ] Dicatat di progress.md

## G. Verifikasi Wajib
Sebelum commit, jalankan dan pastikan lulus:
```sh
go build ./...
go vet ./...
go test ./...
```
`-race` opsional; di Windows butuh CGO (`CGO_ENABLED=1` + gcc).

## H. Code comments
- Comments are written in English only.
- Every func, type, and const/var block gets ONE doc comment line that starts with its name and says what it is or does, e.g. `// Parse splits a raw URL into a ParsedURL.` or `// Feature is one detection rule with a stable ID.`
- One line only (max ~100 chars). No multi-line blocks, no tutorials, no narrating obvious code.
- Inline comments only for a non-obvious "why", one line.
- In tests: at most one line per test function; use descriptive table-case names instead of comments.
- Runtime strings (`Finding.Evidence`, CLI output, user-facing error messages) stay in Indonesian. They are data, not comments. Do not translate or edit them.

## I. Baseline
Feature logic is frozen at tag baseline-v1. Any change to feature logic, weights, keywords, TLDs, brands, or thresholds requires an explicit instruction and a new tag.

## J. Skill yang relevan untuk project ini

Panggil lewat tool `skill` saat tugasnya cocok; `@skill` tetap menang.

| tugas | skill |
| --- | --- |
| engine Go: fitur, parser, scorer, kontrak `Finding`/`Result` | `golang-design-patterns` |
| kode Go yang menyentuh input, auth, path, jaringan, rahasia | `golang-security` |
| endpoint baru, perubahan bentuk JSON API | `api-and-interface-design` |
| audit keamanan, hardening, dependency | `security-and-hardening` |
| perilaku baru, perbaikan bug, membuktikan angka evaluasi | `test-driven-development` |
| bug aneh, regresi, evaluasi yang angkanya berubah sendiri | `diagnosing-bugs` |
| perubahan yang menyentuh lebih dari satu file (engine + server + web) | `planning-and-task-breakdown` + `incremental-implementation` |
| halaman dashboard: layout, tipografi, state kosong/error/loading | `frontend-design` + `anti-ui-slop` |
| review aksesibilitas, kontras, fokus, audit UX | `web-design-guidelines` |
| perubahan skema/query Postgres (kalau nanti pindah dari JSON) | `supabase-postgres-best-practices` |
| spek fitur baru sebelum menulis kode | `spec-driven-development` |
| merapikan prosa laporan/README | `humanizer` |

