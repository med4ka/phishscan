# progress.md — Status Proyek

Terakhir diperbarui: 2026-12-14
Fase aktif: **0 (kunci judul)**

## Fase 0 — Persiapan
- [ ] Kirim judul + Modul 4 EH ke pemegang list topik
- [ ] Cek kemiripan dengan judul Nayla Taqiyya (Modul 4 EH)
- [ ] Diskusi pengerucutan dengan dosen
- [ ] Isi deadline UAS dan jadwal demo di plan.md

## Fase 1 — SLR dan Laporan Awal
- [ ] Cari ≥5 paper 2022–2026 (campur SINTA 1–4 dan internasional IEEE/ACM/Scopus)
- [ ] Isi tabel SLR
- [ ] Tulis Bab latar belakang (sitasi APA)
- [ ] Rapikan rumusan masalah dan tujuan
- [ ] Tulis teori penunjang

## Fase 2 — Engine (Go)
- [x] Init repo, struktur folder, go.mod
- [x] Parser URL (host, registered domain, subdomain, TLD, path)
- [x] Fitur F01–F10
- [x] Daftar brand Indonesia + domain resmi (brands.json)
- [x] Scorer: jumlah bobot, clamp 0–100, label safe/suspicious/phishing, Analyze
- [x] Levenshtein + unit test
- [x] CLI: `phishscan <url>` keluar JSON
- [x] Review parser + hardening (`docs/review-p5.md`)
- [x] Fuzz test `FuzzAnalyze` (30 detik bersih)
- [x] Baseline heuristik dibekukan di tag `baseline-v1`

## Fase 3 — Dataset dan Evaluasi
- [x] Unduh dan bersihkan dataset phishing + legit
- [x] Buat sampel sintetis brand Indonesia (teks saja), tandai sebagai sintetis
- [x] Split tuning/test (seed dicatat)
- [x] Evaluator: confusion matrix + metrik
- [x] Jalankan baseline
- [x] Tuning bobot/threshold di tuning set (tag `tuned-v1`, lihat `data/configs/` dan `data/eval/*.search.json`)
- [x] Analisis error F04 (`docs/error-analysis-v1.md`) + eksperimen v2 `keyword_scope = "host"` (tag `logic-v2`, `docs/experiment-v2.md`)
- [x] Protokol evaluasi final + interval Wilson 95% (`docs/eval-protocol.md`)
- [x] Config `final-v2` dan `final-v2-nohttps` (aturan pemulihan fitur <10 pemicu)
- [x] Jalankan final di test set sekali (tag `eval-final`, `data/eval/final-test-*.json`)
- [x] Ringkasan hasil otomatis (`phishscan report` -> `docs/results-summary.md`)
- [ ] Analisis error (10 FP, 10 FN)

## Fase 4 — API dan Dashboard
- [x] API server Go, state dari file JSON di `data/` (SQLite dibatalkan)
- [x] Endpoint scan, config (daftar/detail/simpan), eval (runs, detail, errors, live tune)
- [x] Unit test `httptest` untuk semua endpoint + CORS + batas body
- [x] Halaman Scan (verdict jelas, bar tiga zona, anatomi URL, riwayat; dicek 360/390/768/1280 px, terang/gelap, kontras teks >=4.5:1)
- [ ] Halaman Riwayat
- [x] Halaman Evaluasi (daftar 15 run + filter split, detail metrik + interval, per sumber, per fitur, ablasi, pencarian bobot, kesalahan split tune)
- [x] Halaman Rules (ambang, bobot F01-F10, 37 brand, 17 TLD, 14 kata pancingan, blacklist)
- [ ] Seed data demo

## Fase 5 — Penutup
- [ ] Laporan lengkap (9 poin)
- [ ] Skenario demo + 10 URL contoh siap pakai
- [ ] Latihan demo + rencana cadangan (screenshot kalau error)
- [ ] Final check: README, cara menjalankan

## Keputusan
- 2026-12-11: pilih topik detektor phishing (bukan TLS/Linux hardening). Modul acuan Modul 4 EH.
- 2026-12-13: dataset sumber = PhiUSIIL (UCI 967). Kolom `URL`, kolom `label`; `0` = phishing, `1` = sah, diverifikasi dengan membaca 10 URL per kelas.
- 2026-12-14: `final-v2` diterima (F1 lenient 0.8057 vs tuned-v2 0.8057, FPR 0.0049 vs 0.0049) dan dipakai sebagai config final; keputusan tertulis di `docs/eval-protocol.md` sebelum split test dibaca.
- 2026-12-15: SQLite dibatalkan; API server membaca dan menulis file JSON di `data/` (`data/configs/` beku, `data/configs/user/` untuk config baru, `data/eval/` read-only).

## Blocker / Pertanyaan
- Deadline UAS belum diketahui
- Modul EH lain yang lebih pas? (sudah cek: Modul 4 EH paling pas)
