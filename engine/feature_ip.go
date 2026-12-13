package engine

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

// featureF01 mendeteksi host yang berupa alamat IP, baik literal dotted-quad
// maupun bentuk alternatif yang tetap di-resolve browser sebagai IP:
// desimal 32-bit (3232235777) dan heksadesimal (0x7f000001).
var featureF01 = Feature{
	ID:   "F01",
	Name: "Host berupa IP address",
	Eval: evalF01,
}

func evalF01(p ParsedURL, _ Config) Finding {
	if p.IsIPHost {
		return Finding{Triggered: true, Evidence: fmt.Sprintf(
			"Host %s adalah alamat IP literal, bukan nama domain.", p.Host)}
	}

	if ip, ok := parseNumericHost(p.Host); ok {
		return Finding{Triggered: true, Evidence: fmt.Sprintf(
			"Host %s adalah representasi numerik dari alamat IP %s, bukan nama domain.",
			p.Host, ip)}
	}

	return Finding{}
}

// parseNumericHost mengubah host berbentuk bilangan bulat (desimal atau
// heksadesimal berawalan 0x) menjadi alamat IPv4. Bentuk ini legal di browser
// dan sering dipakai untuk menyamarkan tujuan.
func parseNumericHost(host string) (net.IP, bool) {
	if host == "" {
		return nil, false
	}

	base := 10
	digits := host
	if strings.HasPrefix(host, "0x") || strings.HasPrefix(host, "0X") {
		base = 16
		digits = host[2:]
		if digits == "" {
			return nil, false
		}
	}

	// Batasi panjang input agar nilai yang jelas di luar 32-bit tidak perlu
	// di-parse sama sekali (10 digit desimal / 8 digit heksadesimal).
	maxLen := 10
	if base == 16 {
		maxLen = 8
	}
	if len(digits) > maxLen {
		return nil, false
	}
	for _, r := range digits {
		switch {
		case r >= '0' && r <= '9':
		case base == 16 && r >= 'a' && r <= 'f':
		case base == 16 && r >= 'A' && r <= 'F':
		default:
			return nil, false
		}
	}

	v, err := strconv.ParseUint(digits, base, 32)
	if err != nil {
		return nil, false
	}

	ip := net.IPv4(byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
	return ip, true
}
