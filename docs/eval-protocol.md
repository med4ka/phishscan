# Protokol evaluasi final

Dokumen ini ditulis **sebelum** evaluasi split test dijalankan. Tujuannya mengunci aturan
supaya angka test tidak dipakai untuk memilih config. Dataset: `data/dataset.csv` (build 2k,
sha256 `a924c34e78d8…`). Split tune 2016 baris, split test tidak dibaca sampai Bagian 3.

## 1. Config yang dievaluasi di split test

Semua config di bawah dilaporkan apa adanya; tidak ada yang dipilih berdasarkan hasil test.

| Nama run | Config | Asal |
|---|---|---|
| `final-test-baseline-v1` | config default embedded | tag `baseline-v1` |
| `final-test-tuned-v1` | `data/configs/tuned-v1.json` | tag `tuned-v1` |
| `final-test-final-v2` | `data/configs/final-v2.json` | Bagian 2 (atau `tuned-v2` bila ditolak) |
| `final-test-final-v2-nohttps` | `data/configs/final-v2-nohttps.json` | Bagian 2 |

## 2. Pembentukan final-v2

Dasar: bobot `tuned-v2` (`F01=0 F02=0 F03=10 F04=10 F05=0 F06=10 F07=10 F08=10 F09=10 F10=100`,
`keyword_scope="host"`, threshold 5/10).

Aturan pemulihan: setiap fitur yang terpicu pada **kurang dari 10 baris** di split tune
(phishing + sah, metrik utama, diambil dari `data/eval/baseline-v1-2k-tune.json` kolom
`by_feature`) bobotnya dikembalikan ke nilai default engine, karena tidak ada bukti data.

Jumlah pemicu di tune (dari `by_feature`):

| Fitur | Pemicu phishing | Pemicu sah | Total | < 10? | Bobot tuned-v2 | Bobot default | Bobot final-v2 |
|---|---|---|---|---|---|---|---|
| F01 | 6 | 0 | 6 | ya | 0 | 25 | 25 |
| F02 | 0 | 0 | 0 | ya | 0 | 20 | 20 |
| F03 | 8 | 0 | 8 | ya | 10 | 15 | 15 |
| F04 | 68 | 17 | 85 | tidak | 10 | 10 | 10 |
| F05 | 0 | 0 | 0 | ya | 0 | 30 | 30 |
| F06 | 5 | 0 | 5 | ya | 10 | 30 | 30 |
| F07 | 84 | 1 | 85 | tidak | 10 | 10 | 10 |
| F08 | 511 | 0 | 511 | tidak | 10 | 10 | 10 |
| F09 | 162 | 0 | 162 | tidak | 10 | 5 | 10 |
| F10 | 0 | 0 | 0 | ya | 100 | 100 | 100 |

Selain bobot, `final-v2` memakai `keyword_scope = "host"`, `threshold_suspicious = 10`,
`threshold_phishing = 20`, `version = 3`.

`final-v2-nohttps` dibentuk dari `tuned-v2-nohttps`
(`F01=10 F02=0 F03=10 F04=10 F05=0 F06=10 F07=10 F08=0 F09=10 F10=100`, `disabled=["F08"]`)
dengan aturan pemulihan yang sama: F01, F02, F03, F05, F06, F10 kembali ke bobot default;
F08 tetap masuk `Disabled`. Keyword scope `"host"`, threshold 10/20, version 3.

## 3. Syarat kelayakan final-v2

`final-v2` diterima jika, pada split tune mode **lenient**:

1. F1(final-v2) >= F1(tuned-v2) - 0.005, dan
2. FPR(final-v2) <= FPR(tuned-v2) + 0.002.

Jika tidak terpenuhi, `final-v2` ditolak dan `tuned-v2` dipakai apa adanya sebagai config
final. Pembanding diambil dari `data/eval/tuned-v2.json` (split tune, tanpa `--final`).

## 4. Pembekuan

Setelah evaluasi split test dijalankan (Bagian 3), config, fitur, dan dataset dibeku. Daftar
error test hanya dipakai untuk deskripsi di laporan, bukan untuk mengubah bobot, threshold,
fitur, atau daftar apa pun.

## 5. Sampel sintetis

Sampel sintetis tidak boleh dipakai untuk membentuk atau mengubah fitur/daftar brand
(sirkular). Sampel sintetis dilaporkan hanya sebagai irisan terpisah (`by_slice`, source
`manual-synthetic`), bukan bagian metrik utama.

## Keputusan

Diambil dari evaluasi split tune (tanpa `--final`) setelah `final-v2` dibentuk.

| Config | TP | FP | TN | FN | F1 (lenient) | FPR (lenient) |
|---|---|---|---|---|---|---|
| tuned-v2 (pembanding) | 678 | 5 | 1011 | 322 | 0.8057 | 0.0049 |
| final-v2 | 678 | 5 | 1011 | 322 | 0.8057 | 0.0049 |

Syarat kelayakan:

1. F1 0.8057 >= 0.8057 - 0.005 = 0.8007 → **lulus**.
2. FPR 0.0049 <= 0.0049 + 0.002 = 0.0069 → **lulus**.

**final-v2 diterima** dan dipakai sebagai config final. Bobot yang dipulihkan (F01, F02, F03,
F05, F06) tidak menurunkan F1 maupun menaikkan FPR di split tune; threshold 10/20 menjaga
presisi strict. `final-v2-nohttps` dilaporkan sebagai varian tanpa fitur F08 (lenient F1 0.4382).

Split test tetap tidak dibaca pada tahap ini.
