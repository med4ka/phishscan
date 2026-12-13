package engine

import "sort"

// Feature adalah satu heuristik terdaftar. Kontrak evaluasinya seragam
// (rules.md B.2): terima ParsedURL + Config, kembalikan satu Finding.
type Feature struct {
	ID   string
	Name string
	Eval func(ParsedURL, Config) Finding
}

// Features adalah registry fitur. Urutan deklarasi tidak penting:
// RunFeatures selalu mengurutkan hasil berdasarkan ID.
//
// Fitur ditambahkan bertahap; F07-F10 belum diimplementasikan.
var Features = []Feature{
	featureF01,
	featureF02,
	featureF03,
	featureF04,
	featureF05,
	featureF06,
}

// RunFeatures menjalankan semua fitur terdaftar dan mengembalikan tepat satu
// Finding per fitur, urut berdasarkan ID, termasuk yang tidak terpicu.
//
// Finding.Weight selalu diisi bobot yang berlaku dari cfg (bukan 0 saat tidak
// terpicu), supaya dashboard dan evaluasi bisa membedakan "bobot 0" dari
// "tidak terpicu".
func RunFeatures(p ParsedURL, cfg Config) []Finding {
	return runFeatures(Features, p, cfg)
}

func runFeatures(features []Feature, p ParsedURL, cfg Config) []Finding {
	ordered := make([]Feature, len(features))
	copy(ordered, features)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].ID < ordered[j].ID })

	findings := make([]Finding, 0, len(ordered))
	for _, f := range ordered {
		// Bobot diambil dari config di satu tempat, jadi fitur tidak perlu
		// (dan tidak boleh) meng-hardcode bobotnya sendiri.
		finding := f.Eval(p, cfg)
		finding.ID = f.ID
		finding.Name = f.Name
		finding.Weight = cfg.weightFor(f.ID)
		findings = append(findings, finding)
	}
	return findings
}
