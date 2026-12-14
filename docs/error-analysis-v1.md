# Analisis Error F04 — tuned-v1 (split tune)

Sumber: `data/eval/tuned-v1.errors.csv` (dibuat oleh `eval --split tune` dengan
`data/configs/tuned-v1.json`). Hanya split **tune**, baris sintetis dikeluarkan,
dataset `data/dataset.csv` sha256 `a924c34e78d8…`. Tidak ada baris split test yang dibaca.

Konfigurasi tuned-v1: semua bobot fitur terpicu = 10, `threshold_phishing = 10`,
`threshold_suspicious = 5`. Artinya satu fitur saja sudah cukup menjadi prediksi phishing.

## Ringkasan confusion (strict)

| | nilai |
|---|---|
| TP | 687 |
| FP | 18 |
| TN | 998 |
| FN | 313 |

## False positive dan F04

Dari 18 FP:

- 17 FP memicu **F04 saja** (`features=F04`, skor 10). Tidak ada kombinasi multi-fitur
  pada FP; F04 sendirian sudah mencapai threshold 10.
- 1 FP memicu F07 saja (`https://www.milesmcbain.xyz`, TLD `.xyz`), bukan F04.

Jadi 17/18 FP disebabkan F04, dan semuanya karena satu fitur = satu prediksi.

## 15 contoh URL FP yang memicu F04

| # | URL | Kata kunci | Lokasi |
|---|---|---|---|
| 1 | `https://accounts.google.com/signin/v2/identifier` | account, signin | host, path |
| 2 | `https://github.com/login` | login | path |
| 3 | `https://ibank.klikbca.com/` | bank | host (substring "ibank") |
| 4 | `https://login.microsoftonline.com/common/oauth2/authorize` | login | host |
| 5 | `https://www.bukalapak.com/login` | login | path |
| 6 | `https://www.cimbniaga.co.id/id/personal/verifikasi` | verifikasi | path |
| 7 | `https://www.lazada.co.id/customer/account/login` | account, login | path |
| 8 | `https://www.lazada.co.id/promo/` | promo | path |
| 9 | `https://www.netflix.com/login` | login | path |
| 10 | `https://www.paypal.com/signin` | signin | path |
| 11 | `https://www.pln.co.id/pelanggan/akun` | akun | path |
| 12 | `https://www.tiket.com/login` | login | path |
| 13 | `https://www.tokopedia.com/login` | login | path |
| 14 | `https://www.tokopedia.com/promo` | promo | path |
| 15 | `https://www.traveloka.com/en-id/login` | login | path |

Dua FP F04 lainnya: `https://www.uinjkt.ac.id/id/login` (login di path) dan
`https://www.tokyogirlsupdate.com` (update di host).

## True positive yang hanya tertangkap karena F04

- 25 dari 687 TP punya tepat satu fitur terpicu, yaitu **F04** (skor 10 = threshold).
  Tanpa F04, 25 TP ini akan menjadi FN.
- Contoh: `https://account-zimbrarecovery.firebaseapp.com/`,
  `https://office-login-1289a.firebaseapp.com/`,
  `https://myaccount-login-security.org/cb`,
  `https://onlineboitepostale.000webhostapp.com/client/login.php`.
- Sisa TP lain tetap tertangkap lewat fitur lain (skor >= 20), jadi F04 bukan satu-satunya
  penyebab TP.

## Pengelompokan penyebab FP F04

| Kelompok | Jumlah | Contoh |
|---|---|---|
| Kata login/signin/account di path halaman sah | 10 | github, netflix, paypal, tokopedia, traveloka, uinjkt |
| Kata promo di path halaman sah | 2 | lazada `/promo/`, tokopedia `/promo` |
| Kata verifikasi di path halaman sah | 1 | cimbniaga `/personal/verifikasi` |
| Kata akun di path halaman sah | 1 | pln `/pelanggan/akun` |
| Kata bank di nama domain sah | 1 | `ibank.klikbca.com` |
| Kata login di subdomain resmi | 1 | `login.microsoftonline.com` |
| Kata update di nama domain sah | 1 | `tokyogirlsupdate.com` |
| **Total FP F04** | **17** | |

Pola utama: F04 mencocokkan kata kunci di **path** halaman resmi (14/17), sisanya
kata kunci sebagai **substring di host** yang sah (3/17).

## KEPUTUSAN YANG DIDEKLARASIKAN SEBELUM HASIL v2

v2 (F04 hanya memeriksa host, `keyword_scope = "host"`) dianggap **lebih baik** jika
pada CV tune:

1. FPR (strict) tuned-v2 **lebih rendah** daripada tuned-v1, dan
2. F1 (strict) tuned-v2 **>= F1 tuned-v1 - 0.01**.

Baseline pembanding dari `data/eval/tuned-v1.search.json`:
FPR mean = 0.0177, F1 mean = 0.8055, sehingga syarat F1 menjadi **>= 0.7955**.

Jika kedua syarat terpenuhi, v2 dipakai. Jika tidak, v1 tetap dipakai dan v2 dilaporkan
sebagai eksperimen negatif. Keputusan ini tidak boleh diubah setelah hasil v2 terlihat.
