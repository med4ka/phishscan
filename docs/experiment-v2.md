# Eksperimen v2 — F04 hanya memeriksa host

Aturan keputusan dideklarasikan lebih dulu di akhir `docs/error-analysis-v1.md`:
v2 lebih baik jika FPR strict CV tune **lebih rendah** dari tuned-v1 dan F1 strict CV tune
**>= F1 tuned-v1 - 0.01** (yaitu >= 0.7955).

Perubahan yang diuji: `keyword_scope = "host"` pada F04 (kata kunci hanya dicocokkan di
host, bukan path). Tidak ada fitur, bobot, daftar kata kunci, TLD, atau brand lain yang
diubah. Hanya split **tune** yang dipakai; split test tidak dibaca.

## Konfigurasi yang dibandingkan

| Config | Dasar | Perubahan |
|---|---|---|
| `baseline-v1-2k` | `baseline-v1` (embedded default) | tidak ada (acuan beku) |
| `tuned-v1` | default | bobot + threshold hasil tuning v1 |
| `tuned-v1-nohttps` | `tuned-v1` | F08 dimatikan saat tuning |
| `tuned-v2` | `data/configs/base-v2.json` | F04 `keyword_scope = "host"` + bobot/threshold hasil tuning |
| `tuned-v2-nohttps` | `base-v2.json` | F04 host scope, F08 dimatikan saat tuning |

Semua tuning: `--max-fpr 0.02 --seed 42 --folds 5`, 2016 baris tune, dataset sha256
`a924c34e78d8…`.

## CV tune (strict, 5-fold)

| Config | F1 (mean ± std) | Recall | FPR |
|---|---|---|---|
| baseline-v1-2k | n/a (tidak dituning) | n/a | n/a |
| tuned-v1 | 0.8055 ± 0.0214 | 0.6870 ± 0.0291 | 0.0177 ± 0.0066 |
| tuned-v1-nohttps | 0.4463 ± 0.0334 | 0.2930 ± 0.0284 | 0.0177 ± 0.0066 |
| **tuned-v2** | **0.8054 ± 0.0189** | **0.6780 ± 0.0275** | **0.0049 ± 0.0054** |
| tuned-v2-nohttps | 0.4363 ± 0.0326 | 0.2810 ± 0.0275 | 0.0049 ± 0.0054 |

## Metrik akhir di split tune (seluruh 2016 baris)

| Config | strict TP/FP/TN/FN | strict F1 | strict FPR | lenient TP/FP/TN/FN | lenient F1 |
|---|---|---|---|---|---|
| baseline-v1-2k | 0/0/1016/1000 | 0.0000 | 0.0000 | 14/0/1016/986 | 0.0276 |
| tuned-v1 | 687/18/998/313 | 0.8059 | 0.0177 | 687/18/998/313 | 0.8059 |
| tuned-v1-nohttps | 294/18/998/706 | 0.4482 | 0.0177 | 294/18/998/706 | 0.4482 |
| **tuned-v2** | **678/5/1011/322** | **0.8057** | **0.0049** | **678/5/1011/322** | **0.8057** |
| tuned-v2-nohttps | 282/5/1011/718 | 0.4382 | 0.0049 | 282/5/1011/718 | 0.4382 |

Lenient identik dengan strict pada config hasil tuning karena `threshold_suspicious = 5`
dan setiap URL di dataset memicu minimal satu fitur; hanya baseline yang berbeda.

## Kontribusi F04 (strict, split tune)

| Config | TP yang memicu F04 | FP yang memicu F04 | Total FP |
|---|---|---|---|
| baseline-v1-2k | 0 | 0 | 0 |
| tuned-v1 | 68 | 17 | 18 |
| tuned-v1-nohttps | 68 | 17 | 18 |
| **tuned-v2** | **36** | **4** | **5** |
| tuned-v2-nohttps | 36 | 4 | 5 |

Catatan: 25 TP tuned-v1 tertangkap **hanya** oleh F04 (lihat `docs/error-analysis-v1.md`).
Pada v2 angka itu turun, sehingga recall turun 0.009 (0.6870 -> 0.6780) sementara FP turun
dari 18 menjadi 5.

## Ablasi tuned-v2 (tune, strict)

| Fitur | F1 tanpa fitur | dF1 | dRecall | dFPR |
|---|---|---|---|---|
| F01 | 0.8057 | 0.0000 | 0.0000 | 0.0000 |
| F02 | 0.8057 | 0.0000 | 0.0000 | 0.0000 |
| F03 | 0.8021 | -0.0036 | -0.0050 | 0.0000 |
| F04 | 0.7962 | -0.0095 | -0.0160 | -0.0039 |
| F05 | 0.8057 | 0.0000 | 0.0000 | 0.0000 |
| F06 | 0.8043 | -0.0014 | -0.0020 | 0.0000 |
| F07 | 0.7947 | -0.0110 | -0.0160 | -0.0010 |
| F08 | 0.4370 | -0.3687 | -0.3970 | 0.0000 |
| F09 | 0.7140 | -0.0917 | -0.1200 | 0.0000 |

F04 masih berguna di v2 (dF1 -0.0095) tetapi dampaknya pada FP turun drastis:
F04 kini hanya menyumbang 4 dari 5 FP, bukan 17 dari 18.

## Keputusan

Syarat yang dideklarasikan sebelumnya:

1. FPR(v2) = 0.0049 < FPR(v1) = 0.0177 -> **terpenuhi**.
2. F1(v2) = 0.8054 >= F1(v1) - 0.01 = 0.7955 -> **terpenuhi**.

**Hasil: v2 dipakai.** Config `data/configs/tuned-v2.json` (F04 `keyword_scope = "host"`)
menggantikan `tuned-v1.json` sebagai config kandidat untuk evaluasi final. Penurunan recall
0.009 dibayar dengan penurunan FP 18 -> 5 dan FPR CV 0.0177 -> 0.0049.

Yang **tidak** berubah: config default embedded (`engine/default_config.json`) tetap
`keyword_scope = "host_path"`, sehingga `baseline-v1` dan `tuned-v1` tetap reproducible.
Eksperimen ini ditandai dengan tag `logic-v2`.
