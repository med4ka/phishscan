# design.md — Desain Sistem dan Dashboard

## 1. Arsitektur
```
         ┌────────────┐   HTTP/JSON    ┌───────────────┐
Browser ─▶  Next.js    ├───────────────▶  Go server     │
         │ Dashboard   │                │ (API)         │
         └────────────┘                └──────┬────────┘
                                              │ import
                                      ┌───────▼────────┐      ┌──────────┐
                                      │ engine (Go pkg)│◀─────│ config/  │
                                      │ parse→features │      │ brands,  │
                                      │ →score→label   │      │ weights  │
                                      └───────┬────────┘      └──────────┘
                                              │
                                      ┌───────▼────────┐
                                      │ SQLite         │
                                      └────────────────┘
CLI (cmd/cli) memakai engine yang sama untuk scan dan eval batch.
```
Prinsip: **satu engine, tiga antarmuka** (CLI, API, dashboard). Logika deteksi hanya ada di `engine/`.

## 2. Alur Scan
```
URL string
  → normalisasi (tambah skema bila tiada, lowercase host, punycode)
  → ParsedURL {scheme, userinfo, host, registered_domain, subdomains[], tld, path, query}
  → jalankan F01..F10 → []Finding
  → score = clamp(sum(weight terpicu), 0, 100)
  → label via threshold
  → Result {score, label, findings[], config_version}
  → simpan ke DB (scans, scan_findings)
```

## 3. Kontrak Data
```go
type Finding struct {
  ID        string  // "F05"
  Name      string  // "Typosquatting brand"
  Triggered bool
  Weight    int     // bobot yang berlaku
  Evidence  string  // "bcaa.co.id mirip 'bca' (jarak 1), domain resmi: bca.co.id"
}
type Result struct {
  URL       string
  Score     int
  Label     string // safe | suspicious | phishing
  Findings  []Finding
  ConfigVer int
}
```

## 4. Skema Database (SQLite)
| Tabel | Kolom utama |
|---|---|
| scans | id, url, score, label, config_id, created_at |
| scan_findings | id, scan_id, feature_id, triggered, weight, evidence |
| rule_configs | id, name, weights_json, threshold_suspicious, threshold_phishing, created_at, is_active |
| datasets | id, name, source, created_at |
| dataset_items | id, dataset_id, url, label (phishing/legit), synthetic, split (tune/test) |
| eval_runs | id, dataset_id, config_id, split, tp, fp, tn, fn, accuracy, precision, recall, f1, fpr, created_at |
| eval_errors | id, run_id, url, expected, predicted, score, top_findings_json |

## 5. API
| Method | Path | Fungsi |
|---|---|---|
| POST | /api/scan | body `{url}` → Result |
| GET | /api/scans?limit&label | riwayat |
| GET | /api/scans/:id | detail + findings |
| GET | /api/rules | config aktif |
| PUT | /api/rules | simpan config baru (versi baru) |
| POST | /api/eval/run | `{dataset_id, config_id, split}` → eval_run |
| GET | /api/eval/runs | daftar run |
| GET | /api/eval/runs/:id | metrik + confusion matrix + error |
| GET | /api/stats | ringkasan untuk halaman utama |

## 6. Dashboard (Next.js)
Halaman:
1. **Scan (`/`)** — fokus demo.
2. **Riwayat (`/history`)**
3. **Evaluasi (`/eval`)**
4. **Rules (`/rules`)**

### 6.1 Scan
```
┌──────────────────────────────────────────────┐
│ [ https://bcaa-verifikasi.xyz/login      ] [Scan] │
├──────────────────────────────────────────────┤
│  SKOR 85 / 100        ▓▓▓▓▓▓▓▓▓░  PHISHING   │
├──────────────────────────────────────────────┤
│ Alasan (diurutkan bobot):                     │
│  ● +30 Typosquatting: mirip "bca" (jarak 1)  │
│  ● +30 Brand di domain tidak resmi            │
│  ● +10 TLD berisiko (.xyz)                    │
│  ● +10 Kata pancingan: verifikasi, login      │
│  ● +5  Tanpa HTTPS                            │
│ Tidak terpicu: IP host, simbol @, blacklist … │
├──────────────────────────────────────────────┤
│ Anatomi URL: [https][bcaa-verifikasi][.xyz]… │
└──────────────────────────────────────────────┘
```
Komponen: `UrlForm`, `ScoreGauge`, `LabelBadge`, `FindingList`, `UrlAnatomy`.
Tombol "contoh URL" (10 URL demo siap klik).

### 6.2 Riwayat
Tabel: waktu, URL, skor, label, filter label, klik → detail. Kartu atas: total scan, % phishing.

### 6.3 Evaluasi
- Pilih dataset + config + split → **Run**.
- Kartu metrik: accuracy, precision, recall, F1, FPR.
- Confusion matrix 2x2.
- **Bandingkan baseline vs tuned** (dua kolom, selisih diberi warna).
- Tabel error: URL, harapan vs prediksi, fitur penyebab (untuk analisis FP/FN di laporan).
- Tombol ekspor CSV/PNG untuk bahan laporan.

### 6.4 Rules
Tabel fitur: ID, nama, bobot (input), aktif (toggle). Slider threshold. Tombol "Simpan sebagai versi baru". Daftar versi config. Tombol "Evaluasi dengan config ini" lompat ke halaman Evaluasi.

## 7. Keputusan Desain (bahan bab Implementasi)
| Keputusan | Pilihan | Alasan | Trade-off |
|---|---|---|---|
| Deteksi | Heuristik berbobot | Bisa dijelaskan, tanpa dataset besar | Akurasi di bawah ML, bobot butuh tuning |
| Engine | Package Go murni | Mudah di-test, dipakai CLI dan API | Perlu disiplin memisahkan I/O |
| Storage | SQLite | Nol setup, cukup untuk demo | Tidak untuk multi-user berat |
| Config | Versioned di DB | Evaluasi bisa dibandingkan antar versi | Sedikit lebih kompleks |
| Evaluasi | Split tuning/test | Hindari overfit | Data efektif lebih sedikit |
| Jaringan | Tidak ada di jalur utama | Deterministik, aman, cepat | Tanpa fitur umur domain di v1 |

## 8. Pengujian
- Unit test per fitur (≥3 positif, ≥3 negatif).
- Golden test: 20 URL dengan skor/label yang dibekukan.
- Test API: scan valid, URL kosong, URL malformed.
- Evaluasi: hasil sama untuk seed yang sama.

## 9. Skenario Demo (±5 menit)
1. Scan URL sah (`https://www.bca.co.id`) → Aman, 0 alasan.
2. Scan `http://bca-verifikasi-akun.xyz/login` → Phishing + alasan.
3. Scan `http://192.168.1.5/login` dan `google.com@evil.com`.
4. Buka Evaluasi: tunjukkan baseline vs tuned, confusion matrix.
5. Buka Rules: ubah satu bobot, scan ulang, tunjukkan skor berubah.
6. Tutup dengan analisis error dan keterbatasan.
