# review-p5.md — Review dan Hardening Engine

Tanggal: 2026-12-13
Sasaran: `engine/` dan `cmd/cli/` (server/ dan web/ tidak disentuh).
Mode: review + hardening. Tidak ada perubahan bobot, threshold, keyword, TLD, atau brand.

## Ringkasan

- Fuzz 30 detik (`go test -fuzz=FuzzAnalyze -fuzztime=30s ./engine`) dijalankan beberapa kali: 305.959 eksekusi pada kode sebelum perbaikan, 480.078 dan 379.086 eksekusi pada kode sesudah perbaikan; 0 panic, 0 pelanggaran invarian di semua run.
- 7 bug diperbaiki (1 high backslash, 1 high deteksi skema, 1 med panjang, 1 med karakter kontrol, 1 med IP IDN, 1 med host percent-escape + karakter terlarang, 1 low HostUnicode kosong).
- 8 temuan dicatat tetapi sengaja TIDAK diperbaiki (alasan di tiap poin).

Angka di bawah diukur, bukan diperkirakan, dengan probe sementara terhadap commit `d9fbc5e` (sebelum) dan `HEAD` (sesudah). Probe sudah dihapus.

## Temuan dan status

| # | Severity | Status | Ringkas |
|---|----------|--------|---------|
| 1 | high | fixed | Backslash di authority membuat Parse error |
| 2 | high | fixed | Input berskema tanpa `//` jadi host bernama "http" |
| 3 | med | fixed | Input > 8192 byte diproses penuh (lambat, alokasi besar) |
| 4 | med | fixed | Tab/newline di tengah URL membuat Parse error |
| 5 | med | fixed | IP hasil konversi IDN tidak ditandai `IsIPHost` |
| 6 | med | fixed | `%2e` di host membuat Parse error |
| 7 | low | fixed | `HostUnicode` kosong untuk `xn--` |
| 8 | med | not fixed | Bentuk IP pendek/oktal (`0x7f.1`, `127.1`, `0177.0.0.1`) tidak terdeteksi F01 |
| 9 | low | not fixed | Host dengan label kosong (`a..b.com`) diterima, fitur domain dilewati |
| 10 | low | not fixed | Port di luar 0–65535 diterima (`http://evil.com:99999`) |
| 11 | low | not fixed | Brand hanya di query tidak terdeteksi (batas F04/F06) |
| 12 | low | not fixed | `//host/path` tanpa skema tetap error (tidak ada base URL) |
| 13 | low | not fixed | NUL dan kontrol lain selain tab/CR/LF tetap error (pilihan (c)) |
| 14 | low | not fixed | `%00`/`%0a` di path di-decode url.Parse jadi byte kontrol; path invalid UTF-8 diterima |
| 15 | low | not fixed | Input tanpa skema tapi ber-userinfo (`user:pass@host`) ditolak sebagai skema tak dikenal |

---

## 1. Backslash di authority — HIGH — FIXED

- Input: `http://evil.com\@bca.co.id`, `http://bca.co.id\@evil.com`, `http://evil.com\\bca.co.id`
- Aktual: `Parse` error (`net/url: invalid userinfo` / `invalid character "\" in host name`), jadi `Analyze` error dan URL tidak pernah dinilai.
- Seharusnya: browser memperlakukan `\` sebagai `/` pada skema special, sehingga `http://evil.com\@bca.co.id` → host `evil.com`, path `/@bca.co.id`.
- Penyebab: `engine/parse.go:Parse`, tidak ada normalisasi backslash sebelum `url.Parse`.
- Dampak: penyerang bisa memakai backslash agar URL yang dibuka browser tidak pernah dianalisis engine (fail terbuka ke "tidak bisa dipindai", bukan "safe", tapi tetap lolos deteksi).
- Perbaikan: `normalizeAuthoritySlashes` mengganti backslash di authority menjadi `/` sebelum `url.Parse`. Hasil: `http://evil.com\@bca.co.id` → Host=`evil.com`, Path=`/@bca.co.id`, skor 40 `suspicious`.

## 2. Deteksi skema memakai `strings.Contains(trimmed, "://")` — HIGH — FIXED

- Input: `http:/bca.co.id`, `http:bca.co.id`, `http:/bca-verifikasi-akun.xyz/login`, `mailto:a@b.com`, `data:text/html,x`, `javascript:alert(1)`, `chrome://settings`, `tel:+6281234`, `about:blank`
- Aktual (diukur pada `d9fbc5e`):
  - `http:/bca-verifikasi-akun.xyz/login` → Host=`http`, `TLD=""`, skor 10, label `safe` (false negative besar: URL phishing dinilai aman).
  - `http:bca.co.id` → error `invalid port ":bca.co.id" after host` (karena `http://http:bca.co.id`).
  - `mailto:a@b.com` → Host=`b.com`, userinfo `mailto:a`, F02 terpicu (false positive), skor 20 `safe`.
  - `data:`/`javascript:`/`tel:`/`about:` → error `invalid port` (kebetulan, bukan karena penolakan skema).
  - `chrome://settings` → Host=`settings`, skor 0 `safe` (false negative: skema non-web lolos).
- Seharusnya: `http:/x` dan `http:x` dinormalkan browser menjadi `http://x` (skema special mengabaikan jumlah slash); skema non-web ditolak secara konsisten.
- Penyebab: `engine/parse.go:Parse` memakai `strings.Contains(trimmed, "://")` sebagai penentu ada/tidaknya skema.
- Perbaikan: `splitScheme` mendeteksi skema sesuai grammar RFC 3986 dan membedakannya dari `host:port` (sisa diawali digit lalu habis/`/`/`?`/`#` = port, bukan skema). Skema selain http/https/ftp → `ErrUnsupportedScheme`; skema special menormalkan jumlah slash/backslash di depan.

## 3. Batas panjang input — MED — FIXED

- Input: URL 10.000 byte, 100 KB, dan 1 MB.
- Aktual (diukur pada `d9fbc5e`): diproses penuh, host sepanjang input ikut masuk `ParsedURL`. `Parse` 10 KB = 0 ms, 100 KB = 1,2 ms, 1 MB = 15 ms. `Analyze` 10 KB = 13 ms, 100 KB = 69 ms, 1 MB = 722 ms. Tidak panic, tapi satu input bisa menahan CPU ~0,7 detik.
- Seharusnya: input di atas 8192 byte ditolak cepat dengan `ErrURLTooLong`.
- Penyebab: `engine/parse.go:Parse` tidak punya batas ukuran.
- Perbaikan: cek `len(raw) > maxURLBytes` (8192) sebelum pekerjaan lain. Ketiga ukuran di atas sekarang ditolak dalam 0 ms.

## 4. Karakter kontrol di tengah URL — MED — FIXED (pilihan (c))

- Input: `http://evil.com/a\tb`, `http://evil.com/a\nb`, `http://evil.com/a\x00b`, `http://evil.com\t@bca.co.id`
- Aktual (diukur pada `d9fbc5e`): semuanya `Parse` error `invalid control character in URL`, termasuk tab dan newline yang browser buang.
- Seharusnya: tab, CR, dan LF dibuang seperti browser (URL standard), sehingga `http://evil.com\t@bca.co.id` dianalisis sebagai `http://evil.com@bca.co.id` (host `bca.co.id`, F02 terpicu).
- Penyebab: `engine/parse.go:Parse` menyerahkan input mentah ke `url.Parse`.
- Perbaikan: `stripLineBreaks` membuang `\t`, `\r`, `\n`; kontrol lain (termasuk NUL) → `ErrControlChar`. Alasan pemisahan ada di bagian Keputusan.

## 5. IP hasil konversi IDN tidak ditandai IP — MED — FIXED

- Input: `http://１２７.0.0.1` (angka fullwidth)
- Aktual: Host=`127.0.0.1` tetapi `IsIPHost=false`, `TLD=""`; F01 tidak terpicu; skor 10 `safe`. Browser membuka 127.0.0.1.
- Seharusnya: `IsIPHost=true` dan F01 terpicu.
- Penyebab: `engine/parse.go:Parse` memanggil `net.ParseIP` sebelum konversi IDNA, lalu tidak memeriksa ulang hasil ASCII.
- Perbaikan: konversi IDNA dulu, lalu satu pemeriksaan `net.ParseIP` pada host final.

## 6. Percent-escape di host — MED — FIXED

- Input: `http://bca.co.id%2eevil.com`
- Aktual: `Parse` error `invalid URL escape "%2e"`; URL yang dibuka browser sebagai `bca.co.id.evil.com` tidak dianalisis.
- Seharusnya: host di-decode seperti browser, lalu F06/F07 berjalan.
- Penyebab: `url.Parse` menolak `%` di host; `engine/parse.go:Parse` tidak men-decode host.
- Perbaikan: `decodeHostEscapes` men-decode percent-escape pada host saja (userinfo tidak disentuh), dan hanya bila hasilnya tidak memuat karakter struktural (`/`, `?`, `#`, `@`, `:`, `\`), spasi, atau byte kontrol. Bila hasilnya meragukan, input dibiarkan apa adanya sehingga `url.Parse` tetap error (fail closed). Ditambah `hasForbiddenHostByte` untuk menolak host yang masih memuat karakter terlarang domain (`%`, spasi, `<`, `>`, `"`, `` ` ``, `{`, `}`, `|`, `^`, `\`) setelah decode. Hasil: `http://bca.co.id%2eevil.com` → Host=`bca.co.id.evil.com`, skor 40; `http://evil.com%25.com/` dan `http://evil.com%2525.com/` → error `invalid host`.

## 7. `HostUnicode` kosong — LOW — FIXED

- Input: `http://xn--`
- Aktual: `Host="xn--"`, `HostUnicode=""`. F04 mencocokkan keyword ke string kosong.
- Seharusnya: `HostUnicode` minimal sama dengan `Host` bila decoding gagal/kosong.
- Penyebab: `engine/parse.go:decodeUnicode` hanya fallback saat error, tidak saat hasil kosong.
- Perbaikan: fallback ke host bila hasil `ToUnicode` kosong.

## 8. Bentuk IP pendek/oktal tidak terdeteksi — MED — NOT FIXED

- Input: `http://0x7f.1`, `http://127.1`, `http://0177.0.0.1`, `http://1.2.3.4.5`
- Aktual: bukan `IsIPHost`, bukan bentuk integer penuh; F01 tidak terpicu (skor 10 `safe`).
- Seharusnya: browser (inet_aton) membuka `0x7f.1`, `127.1`, `0177.0.0.1` sebagai 127.0.0.1.
- Alasan tidak diperbaiki: ini perilaku **fitur F01**, bukan parser. Menambah inet_aton mengubah himpunan host yang dipicu F01 dan harus diputuskan bersama tuning (setelah baseline). Dicatat di sini agar tidak hilang.

## 9. Host dengan label kosong diterima — LOW — NOT FIXED

- Input: `http://a..b.com`, `http://.com`, `http://bca-verifikasi-akun..xyz/login`
- Aktual: `publicsuffix` gagal → `TLD=""`, `RegisteredDomain` = seluruh host; F05/F06/F07/F10 dilewati (butuh `TLD != ""`). Skor rendah.
- Seharusnya: browser tidak bisa membuka host dengan label kosong (tidak resolve).
- Alasan tidak diperbaiki: host seperti ini tidak dapat didaftarkan dan tidak resolve, jadi bukan jalur bypass nyata; menolaknya mengubah kontrak Parse untuk input yang sebelumnya menghasilkan `safe`, dan bukan inti hardening ini.

## 10. Port di luar rentang — LOW — NOT FIXED

- Input: `http://evil.com:99999`
- Aktual: `Port="99999"` diterima; browser menolak port > 65535.
- Alasan tidak diperbaiki: tidak ada fitur yang memakai `Port`, jadi tidak ada dampak skor. Validasi rentang port adalah perbaikan kosmetik yang menambah permukaan error baru.

## 11. Brand hanya di query — LOW — NOT FIXED

- Input: `http://evil.com/?u=http://bca.co.id`
- Aktual: skor 10 (`F08`), brand di query tidak terlihat oleh F04/F06.
- Alasan tidak diperbaiki: kontrak F04 (host+path) dan F06 (domain/subdomain/path) sudah dibekukan untuk baseline; memperluas ke query adalah perubahan fitur.

## 12. `//host/path` tanpa skema — LOW — NOT FIXED

- Input: `//bca.co.id/login`
- Aktual: `ErrMissingHost` (tidak ada base URL untuk menyelesaikan skema relatif).
- Seharusnya: browser memakai skema halaman induk. Engine hanya menerima satu string tanpa base, jadi menebak `http` akan mengarang fakta.
- Alasan tidak diperbaiki: hasilnya error (fail closed), bukan `safe`.
- Catatan: karena perbaikan #2, input `//host` kini **tidak** lagi salah dianggap skema; ia tetap error karena tanpa base.

## 13. Kontrol selain tab/CR/LF — LOW — NOT FIXED (pilihan (c))

- Input: `http://evil.com/a\x00b`
- Aktual: `ErrControlChar`.
- Alasan: lihat bagian Keputusan (c). Browser mem-percent-encode NUL di path tetapi menolaknya di host, sehingga tidak ada satu host yang bisa direproduksi dengan jujur; error lebih baik daripada mengarang URL.

## 14. Byte kontrol di path hasil percent-decode — LOW — NOT FIXED

- Input: `http://evil.com/%00`, `http://evil.com/x\xffy`, `http://evil.com/a/%2e%2e/b`
- Aktual: `Parse` sukses dengan `Path="/\x00"` (NUL hasil decode), path berisi byte non-UTF-8 `\xff`, dan `%2e%2e` tetap `.`/`..` (tidak dinormalkan browser).
- Seharusnya: `ParsedURL.Path` idealnya tidak berisi byte kontrol mentah, dan dot-segment idealnya sudah diselesaikan seperti browser.
- Alasan tidak diperbaiki: path hanya dipakai sebagai substring pencarian keyword F04/F06; menormalkannya mengubah hasil pencocokan keyword (bisa menambah maupun mengurangi temuan), jadi itu perubahan fitur, bukan hardening parser. Dicatat sebagai utang teknis.

## 15. Input tanpa skema ber-userinfo ditolak sebagai skema — LOW — NOT FIXED

- Input: `user:pass@bca.co.id`, `bca.co.id:80@evil.com`
- Aktual: `ErrUnsupportedScheme` dengan skema `user`/`bca.co.id`. Browser memperlakukannya sebagai `http://user:pass@bca.co.id` (host `bca.co.id`) dan `http://bca.co.id:80@evil.com` (host `evil.com`).
- Seharusnya: host userinfo dikenali tanpa skema eksplisit.
- Alasan tidak diperbaiki: membedakan `user:pass@host` dari `mailto:a@b.com` butuh registry skema; tanpa itu, `mailto:` akan kembali jadi false positive F02. Memilih error untuk keduanya tetap fail closed (bukan `safe`), jadi tidak ada bypass. Kalau nanti dibutuhkan, tambahkan daftar skema non-web yang eksplisit di config.

---

## Nilai nil, panic, dan loop panjang

- Tidak ada panic yang ditemukan fuzz 30 detik (305.959 eksekusi sebelum perbaikan; 480.078 dan 379.086 sesudah) maupun probe manual.
- `Subdomains` selalu non-nil dari `Parse` (`splitDomain` menginisialisasi `[]string{}`); `Parse` yang error mengembalikan `ParsedURL{}` dan `Analyze` meneruskan error, jadi `Result` tidak pernah keluar dengan `Subdomains` nil. Fuzz juga menguji ini per eksekusi.
- `formatBrandEvidence` mengindeks `parts[0]` hanya saat `len(hits) > 0`; aman.
- `matchBlacklist` memakai `len(p.Host) > len(entry)` sebelum memotong string; aman. `entry == ""` juga sudah ditolak lebih awal.
- `parseNumericHost` membatasi panjang digit (10 desimal / 8 hex) sebelum `ParseUint`, jadi tidak ada loop atau alokasi tak terbatas; `net.IPv4` selalu mengembalikan 16-byte slice non-nil.
- Loop panjang: satu-satunya biaya kuadratik adalah `EditDistance` di F05, dan jumlah kandidat dibatasi label host; setelah batas 8192 byte, biaya maksimum terbatas. 1 MB yang sebelumnya butuh 722 ms di `Analyze` sekarang ditolak sebelum parsing.

## Keputusan wajib

- **(a) Backslash**: untuk http/https/ftp, `\` di authority diubah menjadi `/` sebelum parsing, seperti browser. `http://evil.com\@bca.co.id` → Host=`evil.com`, path `/@bca.co.id`.
- **(b) Batas panjang**: input > 8192 byte → `ErrURLTooLong` tanpa parsing, tanpa panic.
- **(c) Karakter kontrol**: tab, CR, LF dibuang (sesuai URL standard dan perilaku browser); kontrol lain (NUL, 0x01–0x1F sisa, DEL) → `ErrControlChar`. Alasan: tab/newline punya satu tafsir yang sama di semua browser sehingga membuangnya menambah cakupan deteksi tanpa mengarang; NUL dan kontrol lain tidak punya tafsir host yang konsisten (path di-encode, host ditolak), jadi error lebih jujur daripada menebak.
- **(d) Skema**: hanya http, https, dan ftp yang diproses. Skema eksplisit lain (`javascript:`, `data:`, `mailto:`, `tel:`, `about:`, `chrome:`, `file:`) → `ErrUnsupportedScheme`. Alasan: fitur memodelkan URL web (host + path + public suffix); memproses `mailto:` dengan heuristik web menghasilkan false positive (F02 pada `mailto:a@b.com`), sedangkan membiarkannya lolos sebagai `safe` menyesatkan. Error konsisten lebih baik. Deteksi skema juga membedakan `host:port` (sisa setelah titik dua diawali digit) dari skema.

## Verifikasi setelah perbaikan

Perintah: `go build ./...`, `go vet ./...`, `go test ./...` semua hijau. Fuzz `-fuzztime=30s`: 480.078 dan 379.086 eksekusi pada run terpisah, 0 panic.

| Input | Sebelum | Sesudah |
|-------|---------|---------|
| `http://evil.com\@bca.co.id` | error `invalid userinfo` | Host=`evil.com`, skor 40 `suspicious` (F06, F08) |
| `http://evil.com\bca.co.id` | error `invalid character "\" in host name` | Host=`evil.com`, Path=`/bca.co.id`, skor 40 |
| `http://bca.co.id\@evil.com` | error `invalid userinfo` | Host=`bca.co.id`, Path=`/@evil.com`, skor 10 `safe` |
| `http:/bca-verifikasi-akun.xyz/login` | Host=`http`, skor 10 `safe` | Host=`bca-verifikasi-akun.xyz`, skor 60 `phishing` (F04, F06, F07, F08) |
| `http:bca.co.id` | error `invalid port` | Host=`bca.co.id`, skor 10 `safe` (F08) |
| `mailto:a@b.com` | Host=`b.com`, F02, skor 20 `safe` | `ErrUnsupportedScheme` |
| `chrome://settings` | Host=`settings`, skor 0 `safe` | `ErrUnsupportedScheme` |
| `http://evil.com/a\tb` | error `invalid control character` | Host=`evil.com`, Path=`/ab`, skor 10 |
| `http://evil.com\t@bca.co.id` | error `invalid control character` | Host=`bca.co.id`, userinfo `evil.com`, F02 |
| `http://evil.com/a\x00b` | error `invalid control character` | `ErrControlChar` (0x00, byte 17) |
| `http://bca.co.id%2eevil.com` | error `invalid URL escape "%2e"` | Host=`bca.co.id.evil.com`, skor 40 `suspicious` |
| `http://１２７.0.0.1` | Host=`127.0.0.1`, `IsIPHost=false`, skor 10 | `IsIPHost=true`, skor 35 `suspicious` (F01, F08) |
| `http://xn--` | `HostUnicode=""` | `HostUnicode="xn--"` |
| URL 1 MB | `Parse` 15 ms, `Analyze` 722 ms | `ErrURLTooLong` dalam 0 ms |

Golden expectations tidak berubah:

- `https://www.bca.co.id` → 0 `safe`, tanpa finding.
- `http://bca-verifikasi-akun.xyz/login` → 60 `phishing`, F04+F06+F07+F08.
- `http://192.168.1.5/login` → 45 `suspicious`, F01+F04+F08.
- `http://google.com@evil.com/login` → 40 `suspicious`, F02+F04+F08.

