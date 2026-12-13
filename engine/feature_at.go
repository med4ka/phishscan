package engine

import (
	"fmt"
	"strings"
)

// featureF02 flags a "@" userinfo segment that can hide a fake domain before the real host.
var featureF02 = Feature{
	ID:   "F02",
	Name: "Ada simbol @ di URL",
	Eval: evalF02,
}

// evalF02 returns a Finding when the URL carries userinfo before the host.
func evalF02(p ParsedURL, _ Config) Finding {
	if !p.HasAt {
		return Finding{}
	}

	if p.UserInfo == "" {
		return Finding{Triggered: true, Evidence: fmt.Sprintf(
			"URL memuat simbol '@' sebelum host %s, trik untuk menyelipkan teks menyesatkan di depan host asli.",
			p.Host)}
	}

	if strings.Contains(p.UserInfo, ".") {
		return Finding{Triggered: true, Evidence: fmt.Sprintf(
			"Userinfo %q tampak seperti nama domain padahal host yang benar-benar diakses adalah %s; ini teknik menyamar yang umum dipakai URL phishing.",
			p.UserInfo, p.Host)}
	}

	return Finding{Triggered: true, Evidence: fmt.Sprintf(
		"URL memuat userinfo %q sebelum simbol '@'; host yang benar-benar diakses adalah %s.",
		p.UserInfo, p.Host)}
}
