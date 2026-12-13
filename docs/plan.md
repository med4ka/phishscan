# plan.md — Proyek UAS: Deteksi Phishing Berbasis Heuristik

## 1. Identitas
- **Judul (draft):** Implementasi Deteksi Website Phishing Berbasis Analisis Heuristik URL dan Domain dengan Studi Kasus Brand Indonesia
- **Modul acuan:** Modul 4 EH (Social Engineering Attacks)
- **Modul pendukung:** Modul 3 EH (OSINT/WHOIS/DNS), Modul 9 EH (Reporting), Modul 1 CE, Modul 4 CE, Modul 24 CE
- **Output:** produk berjalan (engine + dashboard) + laporan, didemokan langsung ke dosen
- **Deadline:** TODO isi tanggal UAS dan jadwal demo

## 2. Masalah dan Tujuan (draft, dirapikan di laporan)
**Rumusan masalah**
1. Fitur URL/domain apa yang paling efektif membedakan phishing dari situs sah tanpa machine learning?
2. Seberapa akurat detektor heuristik pada dataset berlabel, dan bagaimana dampak tuning bobot/threshold?
3. Apakah daftar brand Indonesia meningkatkan deteksi phishing yang meniru brand lokal?

**Tujuan**
1. Merancang dan mengimplementasikan detektor heuristik yang menghasilkan skor beserta alasan yang bisa dijelaskan.
2. Mengevaluasi performa (accuracy, precision, recall, F1, FPR) sebelum dan sesudah tuning.
3. Menyediakan dashboard untuk memindai URL, melihat riwayat, dan hasil evaluasi.

## 3. Pembeda (untuk poin 1 tugas)
- Heuristik **explainable** (setiap skor disertai alasan), bukan black-box ML.
- Daftar **brand Indonesia** (bank, e-wallet, e-commerce, pemerintah, kampus) untuk deteksi typosquatting.
- Evaluasi **train/test split** supaya tuning tidak overfit.
- Dashboard ringan untuk analis/pengguna awam.
> TODO setelah SLR: tulis pembeda spesifik terhadap tiap paper di tabel.

## 4. Scope
**In scope:** analisis URL sebagai teks, fitur leksikal, typosquatting, blacklist lokal, evaluasi dataset, dashboard.
**Out of scope:** membuka/host halaman phishing, analisis konten HTML, ML, browser extension.
**Stretch (hanya kalau waktu sisa):** umur domain via WHOIS, cek ke feed PhishTank/OpenPhish.

## 5. Fitur Detektor (v1)
| ID | Fitur | Bobot awal |
|---|---|---|
| F01 | Host berupa IP address | 25 |
| F02 | Ada simbol `@` di URL | 20 |
| F03 | Subdomain berlebihan (>3 level) | 15 |
| F04 | Kata pancingan (login, verify, secure, update, akun) | 10 |
| F05 | Typosquatting brand (Levenshtein ≤ 2 ke brand, bukan domain resmi) | 30 |
| F06 | Brand muncul di subdomain/path tapi domain terdaftar bukan resmi | 30 |
| F07 | TLD berisiko (.xyz .top .icu dst.) | 10 |
| F08 | Tanpa HTTPS | 10 |
| F09 | URL sangat panjang / banyak tanda `-` | 5 |
| F10 | Ada di blacklist lokal | 100 |
Skor = jumlah bobot fitur terpicu, di-clamp 0–100.
Label: `<30` Aman, `30–59` Curiga, `≥60` Phishing (threshold bisa diatur).

## 6. Metodologi Evaluasi
1. Dataset: ±500 phishing (PhishTank/OpenPhish/Kaggle/UCI) + ±500 sah (Tranco + domain Indonesia).
2. Bagi 50% tuning set, 50% test set (tetap, seed dicatat).
3. **Baseline:** bobot awal di atas, ukur di test set.
4. **Tuning:** ubah bobot/threshold memakai tuning set saja.
5. **Final:** ukur lagi di test set. Laporkan confusion matrix, precision, recall, F1, FPR.
6. Analisis error: 10 contoh false positive dan false negative beserta penyebab.

## 7. Pemetaan ke Struktur Laporan (9 poin tugas)
| Poin tugas | Isi |
|---|---|
| 1 Latar belakang | Masalah phishing + pembeda vs ≥5 paper 2022–2026, sitasi APA |
| 2 Tabel SLR | nama, tahun, sinta/internasional, jurnal, judul, fokus, tool, framework, metodologi, fitur/algoritma, dataset, kinerja, pengujian |
| 3 Rumusan masalah | Bagian 2 |
| 4 Tujuan | Bagian 2 |
| 5 Teori penunjang | Phishing, social engineering, anatomi URL, typosquatting, Levenshtein, metrik evaluasi |
| 6 Implementasi | Arsitektur, fitur, skoring, dashboard (lihat design.md) |
| 7 Hasil | Baseline vs tuning, confusion matrix, analisis error, demo |
| 8 Kesimpulan | Jawab tiap rumusan masalah + keterbatasan |
| 9 Daftar pustaka | APA |

## 8. Fase Kerja
| Fase | Isi | Output |
|---|---|---|
| 0 | Kunci judul, diskusi dosen | Judul fix |
| 1 | SLR: cari ≥5 paper, isi tabel | Tabel SLR + Bab 1–2 |
| 2 | Engine Go: parser URL + 10 fitur + unit test | CLI scan jalan |
| 3 | Dataset + evaluator + tuning | Angka baseline dan final |
| 4 | API + dashboard | Demo end-to-end |
| 5 | Laporan final, latihan demo | Laporan + skenario demo |
