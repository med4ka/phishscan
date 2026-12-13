# data/

## Sumber dataset

| File | Sumber | Keterangan |
|---|---|---|
| `raw/PhiUSIIL_Phishing_URL_Dataset.csv` | PhiUSIIL Phishing URL Dataset, UCI Machine Learning Repository (dataset 967), <https://archive.ics.uci.edu/dataset/967/phiusiil+phishing+url+dataset> | 235.795 URL berlabel; kolom `URL`, `label`; `label=0` = phishing, `label=1` = sah (diverifikasi dari 10 sampel per kelas) |
| `manual.csv` | disusun sendiri | domain sah populer + brand Indonesia, dan sampel phishing sintetis yang ditandai `synthetic=true` |

File `raw/` tidak di-commit (lihat `.gitignore`); SHA-256 tiap input tercatat di `dataset.meta.json`.
Dataset hanya berisi URL sebagai teks: tidak ada halaman yang dibuka atau di-host.
