# Ringkasan hasil phishscan

Dibangkitkan otomatis oleh `phishscan report` dari `data/eval/*.json`. Jangan disunting manual; jalankan ulang perintah untuk memperbarui.

Positif = phishing. Strict memakai `threshold_phishing`, lenient memakai `threshold_suspicious`.
Interval yang ditampilkan adalah Wilson 95%. Tanda `-` berarti berkas run itu dibuat
sebelum interval ditambahkan, jadi batasnya tidak tersimpan.

## Daftar run

| Run | Split | Config | Disabled |
|---|---|---|---|
| baseline-v1-2k-test | test | v1 - thr 30/60 | - |
| baseline-v1-2k-tune | tune | v1 host_path thr 30/60 | - |
| baseline-v1-test | test | v1 - thr 30/60 | - |
| baseline-v1-tune | tune | v1 - thr 30/60 | - |
| final-test-baseline-v1 | test | v1 host_path thr 30/60 | - |
| final-test-final-v2 | test | v3 host thr 10/20 | - |
| final-test-final-v2-nohttps | test | v3 host thr 10/20 | F08 |
| final-test-tuned-v1 | test | v2 host_path thr 5/10 | - |
| final-v2 | tune | v3 host thr 10/20 | - |
| final-v2-nohttps | tune | v3 host thr 10/20 | F08 |
| repro-baseline-v1 | tune | v1 host_path thr 30/60 | - |
| tuned-v1 | tune | v2 host_path thr 5/10 | - |
| tuned-v1-nohttps | tune | v2 host_path thr 5/10 | F08 |
| tuned-v2 | tune | v2 host thr 5/10 | - |
| tuned-v2-nohttps | tune | v2 host thr 5/10 | F08 |

## Metrik strict

| Run | TP | FP | TN | FN | Precision | Recall | F1 | FPR |
|---|---|---|---|---|---|---|---|---|
| baseline-v1-2k-test | 0 | 0 | 1016 | 1000 | - | - | 0.0000 | - |
| baseline-v1-2k-tune | 0 | 0 | 1016 | 1000 | - | 0.0000 [0.0000, 0.0038] | 0.0000 | 0.0000 [0.0000, 0.0038] |
| baseline-v1-test | 0 | 0 | 266 | 250 | - | - | 0.0000 | - |
| baseline-v1-tune | 0 | 0 | 266 | 250 | - | - | 0.0000 | - |
| final-test-baseline-v1 | 0 | 0 | 1016 | 1000 | - | 0.0000 [0.0000, 0.0038] | 0.0000 | 0.0000 [0.0000, 0.0038] |
| final-test-final-v2 | 112 | 0 | 1016 | 888 | 1.0000 [0.9668, 1.0000] | 0.1120 [0.0939, 0.1331] | 0.2014 | 0.0000 [0.0000, 0.0038] |
| final-test-final-v2-nohttps | 24 | 0 | 1016 | 976 | 1.0000 [0.8620, 1.0000] | 0.0240 [0.0162, 0.0355] | 0.0469 | 0.0000 [0.0000, 0.0038] |
| final-test-tuned-v1 | 663 | 20 | 996 | 337 | 0.9707 [0.9552, 0.9810] | 0.6630 [0.6331, 0.6916] | 0.7879 | 0.0197 [0.0128, 0.0302] |
| final-v2 | 125 | 0 | 1016 | 875 | 1.0000 [0.9702, 1.0000] | 0.1250 [0.1059, 0.1469] | 0.2222 | 0.0000 [0.0000, 0.0038] |
| final-v2-nohttps | 23 | 0 | 1016 | 977 | 1.0000 [0.8569, 1.0000] | 0.0230 [0.0154, 0.0343] | 0.0450 | 0.0000 [0.0000, 0.0038] |
| repro-baseline-v1 | 0 | 0 | 1016 | 1000 | - | - | 0.0000 | - |
| tuned-v1 | 687 | 18 | 998 | 313 | 0.9745 [0.9600, 0.9838] | 0.6870 [0.6576, 0.7150] | 0.8059 | 0.0177 [0.0112, 0.0278] |
| tuned-v1-nohttps | 294 | 18 | 998 | 706 | 0.9423 [0.9107, 0.9632] | 0.2940 [0.2666, 0.3230] | 0.4482 | 0.0177 [0.0112, 0.0278] |
| tuned-v2 | 678 | 5 | 1011 | 322 | 0.9927 [0.9830, 0.9969] | 0.6780 [0.6484, 0.7062] | 0.8057 | 0.0049 [0.0021, 0.0115] |
| tuned-v2-nohttps | 282 | 5 | 1011 | 718 | 0.9826 [0.9599, 0.9925] | 0.2820 [0.2550, 0.3107] | 0.4382 | 0.0049 [0.0021, 0.0115] |

## Metrik lenient

| Run | TP | FP | TN | FN | Precision | Recall | F1 | FPR |
|---|---|---|---|---|---|---|---|---|
| baseline-v1-2k-test | 17 | 0 | 1016 | 983 | - | - | 0.0334 | - |
| baseline-v1-2k-tune | 14 | 0 | 1016 | 986 | 1.0000 [0.7847, 1.0000] | 0.0140 [0.0084, 0.0234] | 0.0276 | 0.0000 [0.0000, 0.0038] |
| baseline-v1-test | 6 | 0 | 266 | 244 | - | - | 0.0469 | - |
| baseline-v1-tune | 3 | 0 | 266 | 247 | - | - | 0.0237 | - |
| final-test-baseline-v1 | 17 | 0 | 1016 | 983 | 1.0000 [0.8157, 1.0000] | 0.0170 [0.0106, 0.0271] | 0.0334 | 0.0000 [0.0000, 0.0038] |
| final-test-final-v2 | 657 | 8 | 1008 | 343 | 0.9880 [0.9764, 0.9939] | 0.6570 [0.6270, 0.6858] | 0.7892 | 0.0079 [0.0040, 0.0155] |
| final-test-final-v2-nohttps | 254 | 8 | 1008 | 746 | 0.9695 [0.9409, 0.9844] | 0.2540 [0.2280, 0.2819] | 0.4025 | 0.0079 [0.0040, 0.0155] |
| final-test-tuned-v1 | 663 | 20 | 996 | 337 | 0.9707 [0.9552, 0.9810] | 0.6630 [0.6331, 0.6916] | 0.7879 | 0.0197 [0.0128, 0.0302] |
| final-v2 | 678 | 5 | 1011 | 322 | 0.9927 [0.9830, 0.9969] | 0.6780 [0.6484, 0.7062] | 0.8057 | 0.0049 [0.0021, 0.0115] |
| final-v2-nohttps | 282 | 5 | 1011 | 718 | 0.9826 [0.9599, 0.9925] | 0.2820 [0.2550, 0.3107] | 0.4382 | 0.0049 [0.0021, 0.0115] |
| repro-baseline-v1 | 14 | 0 | 1016 | 986 | - | - | 0.0276 | - |
| tuned-v1 | 687 | 18 | 998 | 313 | 0.9745 [0.9600, 0.9838] | 0.6870 [0.6576, 0.7150] | 0.8059 | 0.0177 [0.0112, 0.0278] |
| tuned-v1-nohttps | 294 | 18 | 998 | 706 | 0.9423 [0.9107, 0.9632] | 0.2940 [0.2666, 0.3230] | 0.4482 | 0.0177 [0.0112, 0.0278] |
| tuned-v2 | 678 | 5 | 1011 | 322 | 0.9927 [0.9830, 0.9969] | 0.6780 [0.6484, 0.7062] | 0.8057 | 0.0049 [0.0021, 0.0115] |
| tuned-v2-nohttps | 282 | 5 | 1011 | 718 | 0.9826 [0.9599, 0.9925] | 0.2820 [0.2550, 0.3107] | 0.4382 | 0.0049 [0.0021, 0.0115] |

## Irisan per source

| Run | Source | Sintetis | Baris | strict TP/FP/TN/FN | lenient TP/FP/TN/FN |
|---|---|---|---|---|---|
| baseline-v1-2k-test | manual | false | 16 | 0/0/16/0 | 0/0/16/0 |
| baseline-v1-2k-test | manual-synthetic | true | 15 | 11/0/0/4 | 15/0/0/0 |
| baseline-v1-2k-test | src | false | 2000 | 0/0/1000/1000 | 17/0/1000/983 |
| baseline-v1-2k-tune | manual | false | 16 | 0/0/16/0 | 0/0/16/0 |
| baseline-v1-2k-tune | manual-synthetic | true | 16 | 10/0/0/6 | 16/0/0/0 |
| baseline-v1-2k-tune | src | false | 2000 | 0/0/1000/1000 | 14/0/1000/986 |
| baseline-v1-test | manual | false | 16 | 0/0/16/0 | 0/0/16/0 |
| baseline-v1-test | manual-synthetic | true | 15 | 12/0/0/3 | 15/0/0/0 |
| baseline-v1-test | src | false | 500 | 0/0/250/250 | 6/0/250/244 |
| baseline-v1-tune | manual | false | 16 | 0/0/16/0 | 0/0/16/0 |
| baseline-v1-tune | manual-synthetic | true | 16 | 9/0/0/7 | 16/0/0/0 |
| baseline-v1-tune | src | false | 500 | 0/0/250/250 | 3/0/250/247 |
| final-test-baseline-v1 | manual | false | 16 | 0/0/16/0 | 0/0/16/0 |
| final-test-baseline-v1 | manual-synthetic | true | 15 | 11/0/0/4 | 15/0/0/0 |
| final-test-baseline-v1 | src | false | 2000 | 0/0/1000/1000 | 17/0/1000/983 |
| final-test-final-v2 | manual | false | 16 | 0/0/16/0 | 0/3/13/0 |
| final-test-final-v2 | manual-synthetic | true | 15 | 15/0/0/0 | 15/0/0/0 |
| final-test-final-v2 | src | false | 2000 | 112/0/1000/888 | 657/5/995/343 |
| final-test-final-v2-nohttps | manual | false | 16 | 0/0/16/0 | 0/3/13/0 |
| final-test-final-v2-nohttps | manual-synthetic | true | 15 | 15/0/0/0 | 15/0/0/0 |
| final-test-final-v2-nohttps | src | false | 2000 | 24/0/1000/976 | 254/5/995/746 |
| final-test-tuned-v1 | manual | false | 16 | 0/15/1/0 | 0/15/1/0 |
| final-test-tuned-v1 | manual-synthetic | true | 15 | 15/0/0/0 | 15/0/0/0 |
| final-test-tuned-v1 | src | false | 2000 | 663/5/995/337 | 663/5/995/337 |
| final-v2 | manual | false | 16 | 0/0/16/0 | 0/3/13/0 |
| final-v2 | manual-synthetic | true | 16 | 16/0/0/0 | 16/0/0/0 |
| final-v2 | src | false | 2000 | 125/0/1000/875 | 678/2/998/322 |
| final-v2-nohttps | manual | false | 16 | 0/0/16/0 | 0/3/13/0 |
| final-v2-nohttps | manual-synthetic | true | 16 | 16/0/0/0 | 16/0/0/0 |
| final-v2-nohttps | src | false | 2000 | 23/0/1000/977 | 282/2/998/718 |
| repro-baseline-v1 | manual | false | 16 | 0/0/16/0 | 0/0/16/0 |
| repro-baseline-v1 | manual-synthetic | true | 16 | 10/0/0/6 | 16/0/0/0 |
| repro-baseline-v1 | src | false | 2000 | 0/0/1000/1000 | 14/0/1000/986 |
| tuned-v1 | manual | false | 16 | 0/16/0/0 | 0/16/0/0 |
| tuned-v1 | manual-synthetic | true | 16 | 16/0/0/0 | 16/0/0/0 |
| tuned-v1 | src | false | 2000 | 687/2/998/313 | 687/2/998/313 |
| tuned-v1-nohttps | manual | false | 16 | 0/16/0/0 | 0/16/0/0 |
| tuned-v1-nohttps | manual-synthetic | true | 16 | 16/0/0/0 | 16/0/0/0 |
| tuned-v1-nohttps | src | false | 2000 | 294/2/998/706 | 294/2/998/706 |
| tuned-v2 | manual | false | 16 | 0/3/13/0 | 0/3/13/0 |
| tuned-v2 | manual-synthetic | true | 16 | 16/0/0/0 | 16/0/0/0 |
| tuned-v2 | src | false | 2000 | 678/2/998/322 | 678/2/998/322 |
| tuned-v2-nohttps | manual | false | 16 | 0/3/13/0 | 0/3/13/0 |
| tuned-v2-nohttps | manual-synthetic | true | 16 | 16/0/0/0 | 16/0/0/0 |
| tuned-v2-nohttps | src | false | 2000 | 282/2/998/718 | 282/2/998/718 |

## Statistik per fitur

Berlaku untuk: baseline-v1-2k-test, final-test-baseline-v1, final-test-tuned-v1

| Fitur | phishing | legit | precision | coverage |
|---|---|---|---|---|
| F01 | 4 | 0 | 1.0000 | 0.0040 |
| F02 | 0 | 0 | 0.0000 | 0.0000 |
| F03 | 9 | 0 | 1.0000 | 0.0090 |
| F04 | 48 | 20 | 0.7059 | 0.0480 |
| F05 | 0 | 0 | 0.0000 | 0.0000 |
| F06 | 8 | 0 | 1.0000 | 0.0080 |
| F07 | 81 | 0 | 1.0000 | 0.0810 |
| F08 | 501 | 0 | 1.0000 | 0.5010 |
| F09 | 142 | 0 | 1.0000 | 0.1420 |
| F10 | 0 | 0 | 0.0000 | 0.0000 |

Berlaku untuk: baseline-v1-2k-tune, repro-baseline-v1, tuned-v1

| Fitur | phishing | legit | precision | coverage |
|---|---|---|---|---|
| F01 | 6 | 0 | 1.0000 | 0.0060 |
| F02 | 0 | 0 | 0.0000 | 0.0000 |
| F03 | 8 | 0 | 1.0000 | 0.0080 |
| F04 | 68 | 17 | 0.8000 | 0.0680 |
| F05 | 0 | 0 | 0.0000 | 0.0000 |
| F06 | 5 | 0 | 1.0000 | 0.0050 |
| F07 | 84 | 1 | 0.9882 | 0.0840 |
| F08 | 511 | 0 | 1.0000 | 0.5110 |
| F09 | 162 | 0 | 1.0000 | 0.1620 |
| F10 | 0 | 0 | 0.0000 | 0.0000 |

Berlaku untuk: baseline-v1-test

| Fitur | phishing | legit | precision | coverage |
|---|---|---|---|---|
| F01 | 2 | 0 | 1.0000 | 0.0080 |
| F02 | 0 | 0 | 0.0000 | 0.0000 |
| F03 | 2 | 0 | 1.0000 | 0.0080 |
| F04 | 16 | 15 | 0.5161 | 0.0640 |
| F05 | 0 | 0 | 0.0000 | 0.0000 |
| F06 | 3 | 0 | 1.0000 | 0.0120 |
| F07 | 15 | 0 | 1.0000 | 0.0600 |
| F08 | 134 | 0 | 1.0000 | 0.5360 |
| F09 | 30 | 0 | 1.0000 | 0.1200 |
| F10 | 0 | 0 | 0.0000 | 0.0000 |

Berlaku untuk: baseline-v1-tune

| Fitur | phishing | legit | precision | coverage |
|---|---|---|---|---|
| F01 | 2 | 0 | 1.0000 | 0.0080 |
| F02 | 0 | 0 | 0.0000 | 0.0000 |
| F03 | 2 | 0 | 1.0000 | 0.0080 |
| F04 | 11 | 16 | 0.4074 | 0.0440 |
| F05 | 0 | 0 | 0.0000 | 0.0000 |
| F06 | 1 | 0 | 1.0000 | 0.0040 |
| F07 | 21 | 0 | 1.0000 | 0.0840 |
| F08 | 120 | 0 | 1.0000 | 0.4800 |
| F09 | 33 | 0 | 1.0000 | 0.1320 |
| F10 | 0 | 0 | 0.0000 | 0.0000 |

Berlaku untuk: final-test-final-v2

| Fitur | phishing | legit | precision | coverage |
|---|---|---|---|---|
| F01 | 4 | 0 | 1.0000 | 0.0040 |
| F02 | 0 | 0 | 0.0000 | 0.0000 |
| F03 | 9 | 0 | 1.0000 | 0.0090 |
| F04 | 26 | 8 | 0.7647 | 0.0260 |
| F05 | 0 | 0 | 0.0000 | 0.0000 |
| F06 | 8 | 0 | 1.0000 | 0.0080 |
| F07 | 81 | 0 | 1.0000 | 0.0810 |
| F08 | 501 | 0 | 1.0000 | 0.5010 |
| F09 | 142 | 0 | 1.0000 | 0.1420 |
| F10 | 0 | 0 | 0.0000 | 0.0000 |

Berlaku untuk: final-test-final-v2-nohttps

| Fitur | phishing | legit | precision | coverage |
|---|---|---|---|---|
| F01 | 4 | 0 | 1.0000 | 0.0040 |
| F02 | 0 | 0 | 0.0000 | 0.0000 |
| F03 | 9 | 0 | 1.0000 | 0.0090 |
| F04 | 26 | 8 | 0.7647 | 0.0260 |
| F05 | 0 | 0 | 0.0000 | 0.0000 |
| F06 | 8 | 0 | 1.0000 | 0.0080 |
| F07 | 81 | 0 | 1.0000 | 0.0810 |
| F08 | 0 | 0 | 0.0000 | 0.0000 |
| F09 | 142 | 0 | 1.0000 | 0.1420 |
| F10 | 0 | 0 | 0.0000 | 0.0000 |

Berlaku untuk: final-v2, tuned-v2

| Fitur | phishing | legit | precision | coverage |
|---|---|---|---|---|
| F01 | 6 | 0 | 1.0000 | 0.0060 |
| F02 | 0 | 0 | 0.0000 | 0.0000 |
| F03 | 8 | 0 | 1.0000 | 0.0080 |
| F04 | 36 | 4 | 0.9000 | 0.0360 |
| F05 | 0 | 0 | 0.0000 | 0.0000 |
| F06 | 5 | 0 | 1.0000 | 0.0050 |
| F07 | 84 | 1 | 0.9882 | 0.0840 |
| F08 | 511 | 0 | 1.0000 | 0.5110 |
| F09 | 162 | 0 | 1.0000 | 0.1620 |
| F10 | 0 | 0 | 0.0000 | 0.0000 |

Berlaku untuk: final-v2-nohttps, tuned-v2-nohttps

| Fitur | phishing | legit | precision | coverage |
|---|---|---|---|---|
| F01 | 6 | 0 | 1.0000 | 0.0060 |
| F02 | 0 | 0 | 0.0000 | 0.0000 |
| F03 | 8 | 0 | 1.0000 | 0.0080 |
| F04 | 36 | 4 | 0.9000 | 0.0360 |
| F05 | 0 | 0 | 0.0000 | 0.0000 |
| F06 | 5 | 0 | 1.0000 | 0.0050 |
| F07 | 84 | 1 | 0.9882 | 0.0840 |
| F08 | 0 | 0 | 0.0000 | 0.0000 |
| F09 | 162 | 0 | 1.0000 | 0.1620 |
| F10 | 0 | 0 | 0.0000 | 0.0000 |

Berlaku untuk: tuned-v1-nohttps

| Fitur | phishing | legit | precision | coverage |
|---|---|---|---|---|
| F01 | 6 | 0 | 1.0000 | 0.0060 |
| F02 | 0 | 0 | 0.0000 | 0.0000 |
| F03 | 8 | 0 | 1.0000 | 0.0080 |
| F04 | 68 | 17 | 0.8000 | 0.0680 |
| F05 | 0 | 0 | 0.0000 | 0.0000 |
| F06 | 5 | 0 | 1.0000 | 0.0050 |
| F07 | 84 | 1 | 0.9882 | 0.0840 |
| F08 | 0 | 0 | 0.0000 | 0.0000 |
| F09 | 162 | 0 | 1.0000 | 0.1620 |
| F10 | 0 | 0 | 0.0000 | 0.0000 |

## Histogram skor

| Run | 0-9 | 10-19 | 20-29 | 30-39 | 40-49 | 50-59 | 60-69 | 70-79 | 80-89 | 90-100 |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline-v1-2k-test (phishing) | 441 | 468 | 74 | 12 | 2 | 3 | 0 | 0 | 0 | 0 |
| baseline-v1-2k-test (legit) | 996 | 20 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| baseline-v1-2k-tune (phishing) | 421 | 481 | 84 | 4 | 6 | 4 | 0 | 0 | 0 | 0 |
| baseline-v1-2k-tune (legit) | 998 | 18 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| baseline-v1-test (phishing) | 102 | 126 | 16 | 1 | 3 | 2 | 0 | 0 | 0 | 0 |
| baseline-v1-test (legit) | 251 | 15 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| baseline-v1-tune (phishing) | 116 | 112 | 19 | 0 | 2 | 1 | 0 | 0 | 0 | 0 |
| baseline-v1-tune (legit) | 250 | 16 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| final-test-baseline-v1 (phishing) | 441 | 468 | 74 | 12 | 2 | 3 | 0 | 0 | 0 | 0 |
| final-test-baseline-v1 (legit) | 996 | 20 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| final-test-final-v2 (phishing) | 343 | 545 | 95 | 12 | 5 | 0 | 0 | 0 | 0 | 0 |
| final-test-final-v2 (legit) | 1008 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| final-test-final-v2-nohttps (phishing) | 746 | 230 | 12 | 12 | 0 | 0 | 0 | 0 | 0 | 0 |
| final-test-final-v2-nohttps (legit) | 1008 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| final-test-tuned-v1 (phishing) | 337 | 550 | 100 | 13 | 0 | 0 | 0 | 0 | 0 | 0 |
| final-test-tuned-v1 (legit) | 996 | 20 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| final-v2 (phishing) | 322 | 553 | 110 | 5 | 10 | 0 | 0 | 0 | 0 | 0 |
| final-v2 (legit) | 1011 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| final-v2-nohttps (phishing) | 718 | 259 | 11 | 12 | 0 | 0 | 0 | 0 | 0 | 0 |
| final-v2-nohttps (legit) | 1011 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| repro-baseline-v1 (phishing) | 421 | 481 | 84 | 4 | 6 | 4 | 0 | 0 | 0 | 0 |
| repro-baseline-v1 (legit) | 998 | 18 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| tuned-v1 (phishing) | 313 | 550 | 125 | 10 | 2 | 0 | 0 | 0 | 0 | 0 |
| tuned-v1 (legit) | 998 | 18 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| tuned-v1-nohttps (phishing) | 706 | 261 | 27 | 6 | 0 | 0 | 0 | 0 | 0 | 0 |
| tuned-v1-nohttps (legit) | 998 | 18 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| tuned-v2 (phishing) | 322 | 556 | 118 | 2 | 2 | 0 | 0 | 0 | 0 | 0 |
| tuned-v2 (legit) | 1011 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| tuned-v2-nohttps (phishing) | 718 | 265 | 15 | 2 | 0 | 0 | 0 | 0 | 0 | 0 |
| tuned-v2-nohttps (legit) | 1011 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

## Hasil tuning cross-validation

### tuned-v1

Seed 42, 5 fold, 20 restart, max FPR 0.0200, 2016 baris tune.

| Fold | Baris latih | Baris validasi | Threshold | F1 | Recall | FPR |
|---|---|---|---|---|---|---|
| 1 | 1612 | 404 | 5/10 | 0.7988 | 0.6850 | 0.0294 |
| 2 | 1613 | 403 | 5/10 | 0.8300 | 0.7200 | 0.0148 |
| 3 | 1613 | 403 | 5/10 | 0.8266 | 0.7150 | 0.0148 |
| 4 | 1613 | 403 | 5/10 | 0.8012 | 0.6750 | 0.0099 |
| 5 | 1613 | 403 | 5/10 | 0.7711 | 0.6400 | 0.0197 |

CV: F1 0.8055 +/- 0.0214, recall 0.6870 +/- 0.0291, FPR 0.0177 +/- 0.0066.

| Model | TP | FP | TN | FN | Precision | Recall | F1 | FPR |
|---|---|---|---|---|---|---|---|---|
| baseline | 0 | 0 | 1016 | 1000 | 0.0000 | 0.0000 | 0.0000 | 0.0000 |
| tuned | 687 | 18 | 998 | 313 | 0.9745 | 0.6870 | 0.8059 | 0.0177 |

Bobot akhir: suspicious 5, phishing 10, layak true.

### tuned-v1-nohttps

Seed 42, 5 fold, 20 restart, max FPR 0.0200, 2016 baris tune.

| Fold | Baris latih | Baris validasi | Threshold | F1 | Recall | FPR |
|---|---|---|---|---|---|---|
| 1 | 1612 | 404 | 5/10 | 0.4569 | 0.3050 | 0.0294 |
| 2 | 1613 | 403 | 5/10 | 0.5018 | 0.3400 | 0.0148 |
| 3 | 1613 | 403 | 5/10 | 0.4324 | 0.2800 | 0.0148 |
| 4 | 1613 | 403 | 5/10 | 0.4402 | 0.2850 | 0.0099 |
| 5 | 1613 | 403 | 5/10 | 0.4000 | 0.2550 | 0.0197 |

CV: F1 0.4463 +/- 0.0334, recall 0.2930 +/- 0.0284, FPR 0.0177 +/- 0.0066.

| Model | TP | FP | TN | FN | Precision | Recall | F1 | FPR |
|---|---|---|---|---|---|---|---|---|
| baseline | 0 | 0 | 1016 | 1000 | 0.0000 | 0.0000 | 0.0000 | 0.0000 |
| tuned | 294 | 18 | 998 | 706 | 0.9423 | 0.2940 | 0.4482 | 0.0177 |

Bobot akhir: suspicious 5, phishing 10, layak true.

### tuned-v2

Seed 42, 5 fold, 20 restart, max FPR 0.0200, 2016 baris tune.

| Fold | Baris latih | Baris validasi | Threshold | F1 | Recall | FPR |
|---|---|---|---|---|---|---|
| 1 | 1612 | 404 | 5/10 | 0.7988 | 0.6750 | 0.0147 |
| 2 | 1613 | 403 | 5/10 | 0.8246 | 0.7050 | 0.0049 |
| 3 | 1613 | 403 | 5/10 | 0.8280 | 0.7100 | 0.0049 |
| 4 | 1613 | 403 | 5/10 | 0.7988 | 0.6650 | 0.0000 |
| 5 | 1613 | 403 | 5/10 | 0.7768 | 0.6350 | 0.0000 |

CV: F1 0.8054 +/- 0.0189, recall 0.6780 +/- 0.0275, FPR 0.0049 +/- 0.0054.

| Model | TP | FP | TN | FN | Precision | Recall | F1 | FPR |
|---|---|---|---|---|---|---|---|---|
| baseline | 0 | 0 | 1016 | 1000 | 0.0000 | 0.0000 | 0.0000 | 0.0000 |
| tuned | 678 | 5 | 1011 | 322 | 0.9927 | 0.6780 | 0.8057 | 0.0049 |

Bobot akhir: suspicious 5, phishing 10, layak true.

### tuned-v2-nohttps

Seed 42, 5 fold, 20 restart, max FPR 0.0200, 2016 baris tune.

| Fold | Baris latih | Baris validasi | Threshold | F1 | Recall | FPR |
|---|---|---|---|---|---|---|
| 1 | 1612 | 404 | 5/10 | 0.4444 | 0.2900 | 0.0147 |
| 2 | 1613 | 403 | 5/10 | 0.4887 | 0.3250 | 0.0049 |
| 3 | 1613 | 403 | 5/10 | 0.4297 | 0.2750 | 0.0049 |
| 4 | 1613 | 403 | 5/10 | 0.4314 | 0.2750 | 0.0000 |
| 5 | 1613 | 403 | 5/10 | 0.3871 | 0.2400 | 0.0000 |

CV: F1 0.4363 +/- 0.0326, recall 0.2810 +/- 0.0275, FPR 0.0049 +/- 0.0054.

| Model | TP | FP | TN | FN | Precision | Recall | F1 | FPR |
|---|---|---|---|---|---|---|---|---|
| baseline | 0 | 0 | 1016 | 1000 | 0.0000 | 0.0000 | 0.0000 | 0.0000 |
| tuned | 282 | 5 | 1011 | 718 | 0.9826 | 0.2820 | 0.4382 | 0.0049 |

Bobot akhir: suspicious 5, phishing 10, layak true.

## Ablasi fitur

### tuned-v1

Config penuh: F1 0.8059, recall 0.6870, FPR 0.0177.

| Fitur | TP | FP | TN | FN | F1 | dF1 | dRecall | dFPR |
|---|---|---|---|---|---|---|---|---|
| F01 | 687 | 18 | 998 | 313 | 0.8059 | +0.0000 | +0.0000 | +0.0000 |
| F02 | 687 | 18 | 998 | 313 | 0.8059 | +0.0000 | +0.0000 | +0.0000 |
| F03 | 682 | 18 | 998 | 318 | 0.8024 | -0.0035 | -0.0050 | +0.0000 |
| F04 | 662 | 1 | 1015 | 338 | 0.7962 | -0.0097 | -0.0250 | -0.0167 |
| F05 | 687 | 18 | 998 | 313 | 0.8059 | +0.0000 | +0.0000 | +0.0000 |
| F06 | 685 | 18 | 998 | 315 | 0.8045 | -0.0014 | -0.0020 | +0.0000 |
| F07 | 671 | 17 | 999 | 329 | 0.7950 | -0.0109 | -0.0160 | -0.0010 |
| F08 | 293 | 18 | 998 | 707 | 0.4470 | -0.3589 | -0.3940 | +0.0000 |
| F09 | 579 | 18 | 998 | 421 | 0.7251 | -0.0808 | -0.1080 | +0.0000 |

### tuned-v2

Config penuh: F1 0.8057, recall 0.6780, FPR 0.0049.

| Fitur | TP | FP | TN | FN | F1 | dF1 | dRecall | dFPR |
|---|---|---|---|---|---|---|---|---|
| F01 | 678 | 5 | 1011 | 322 | 0.8057 | +0.0000 | +0.0000 | +0.0000 |
| F02 | 678 | 5 | 1011 | 322 | 0.8057 | +0.0000 | +0.0000 | +0.0000 |
| F03 | 673 | 5 | 1011 | 327 | 0.8021 | -0.0036 | -0.0050 | +0.0000 |
| F04 | 662 | 1 | 1015 | 338 | 0.7962 | -0.0095 | -0.0160 | -0.0039 |
| F05 | 678 | 5 | 1011 | 322 | 0.8057 | +0.0000 | +0.0000 | +0.0000 |
| F06 | 676 | 5 | 1011 | 324 | 0.8043 | -0.0014 | -0.0020 | +0.0000 |
| F07 | 662 | 4 | 1012 | 338 | 0.7947 | -0.0110 | -0.0160 | -0.0010 |
| F08 | 281 | 5 | 1011 | 719 | 0.4370 | -0.3687 | -0.3970 | +0.0000 |
| F09 | 558 | 5 | 1011 | 442 | 0.7140 | -0.0917 | -0.1200 | +0.0000 |
