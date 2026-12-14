import { describe, expect, it } from "vitest"
import {
  LABELS,
  TONES,
  adviceFor,
  formatInterval,
  formatPercent,
  groupFindings,
  isFindingDisabled,
  labelInfo,
  levelExplanation,
  scoreScale,
  signalHeadline,
  urlAnatomy,
  urlBadges,
  urlStats,
  urlText,
  withScheme,
} from "./format"
import type { Finding, ScanResponse } from "./types"
import bcaPhish from "./fixtures/scan-bca-phish.json"
import bcaReal from "./fixtures/scan-bca-real.json"
import atTrick from "./fixtures/scan-at-trick.json"
import noScheme from "./fixtures/scan-no-scheme.json"
import longNoScheme from "./fixtures/scan-long-no-scheme.json"
import ipHost from "./fixtures/scan-ip.json"

const phish = bcaPhish as ScanResponse
const real = bcaReal as ScanResponse
const trick = atTrick as ScanResponse
const added = noScheme as ScanResponse
const long = longNoScheme as ScanResponse
const ip = ipHost as ScanResponse

const disabledFinding: Finding = {
  id: "F08",
  name: "Tanpa HTTPS",
  triggered: false,
  weight: 0,
  evidence: "Fitur dinonaktifkan di konfigurasi.",
}

describe("formatPercent", () => {
  it("uses an Indonesian decimal comma", () => {
    expect(formatPercent(0.8059)).toBe("80,6%")
    expect(formatPercent(0)).toBe("0,0%")
    expect(formatPercent(1)).toBe("100,0%")
  })

  it("honours the digit count", () => {
    expect(formatPercent(0.0177, 2)).toBe("1,77%")
    expect(formatPercent(0.0177, 0)).toBe("2%")
  })

  it("renders a dash for non-finite input", () => {
    expect(formatPercent(Number.NaN)).toBe("—")
  })
})

describe("formatInterval", () => {
  it("renders estimate with low and high bounds", () => {
    expect(
      formatInterval({ estimate: 0.687, low: 0.6484, high: 0.7062 }),
    ).toBe("68,7% (64,8–70,6)")
  })

  it("keeps a zero-width interval readable", () => {
    expect(formatInterval({ estimate: 0, low: 0, high: 0.0038 })).toBe(
      "0,0% (0,0–0,4)",
    )
  })
})

describe("labelInfo", () => {
  it("maps every label to text, tone, and icon", () => {
    expect(labelInfo("safe")).toMatchObject({
      text: "Aman",
      tone: "safe",
      icon: "shield-check",
    })
    expect(labelInfo("suspicious")).toMatchObject({
      text: "Mencurigakan",
      tone: "suspicious",
      icon: "triangle-alert",
    })
    expect(labelInfo("phishing")).toMatchObject({
      text: "Phishing",
      tone: "phishing",
      icon: "shield-x",
    })
  })

  it("has a colour family for every tone", () => {
    for (const info of Object.values(LABELS)) {
      expect(TONES[info.tone].text).toContain(`text-${info.tone}`)
      expect(TONES[info.tone].bar).toContain("bg-")
    }
  })
})

describe("levelExplanation", () => {
  it("states the three bands from the config thresholds", () => {
    expect(levelExplanation(10, 20)).toBe(
      "Aman: skor di bawah 10. Mencurigakan: skor 10 sampai 19. Phishing: skor 20 ke atas.",
    )
  })

  it("follows other thresholds without hardcoded numbers", () => {
    expect(levelExplanation(5, 10)).toBe(
      "Aman: skor di bawah 5. Mencurigakan: skor 5 sampai 9. Phishing: skor 10 ke atas.",
    )
    expect(levelExplanation(30, 60)).toBe(
      "Aman: skor di bawah 30. Mencurigakan: skor 30 sampai 59. Phishing: skor 60 ke atas.",
    )
  })

  it("uses the thresholds echoed by a real scan response", () => {
    expect(levelExplanation(real.config.threshold_suspicious, real.config.threshold_phishing)).toContain(
      `di bawah ${real.config.threshold_suspicious}`,
    )
  })
})

describe("adviceFor", () => {
  it("maps each label to its own next step", () => {
    expect(adviceFor("safe")).toBe(
      "Tidak ada sinyal terdeteksi. Ini bukan jaminan: heuristik tidak melihat isi halaman.",
    )
    expect(adviceFor("suspicious")).toBe(
      "Verifikasi alamat lewat sumber resmi sebelum memasukkan data apa pun.",
    )
    expect(adviceFor("phishing")).toBe(
      "Jangan memasukkan kata sandi atau data pribadi; hindari tautan ini.",
    )
  })

  it("never repeats the threshold explanation", () => {
    for (const label of ["safe", "suspicious", "phishing"] as const) {
      expect(adviceFor(label)).not.toContain("sampai")
    }
  })
})

describe("urlAnatomy", () => {
  it("rebuilds the raw phishing URL from its slices", () => {
    const slices = urlAnatomy(phish.parsed)
    expect(slices.map((slice) => slice.text).join("")).toBe(phish.parsed.raw)
    expect(slices).toContainEqual({ kind: "host", text: "bca-verifikasi-akun.xyz" })
    expect(slices).toContainEqual({ kind: "path", text: "/login" })
  })

  it("keeps userinfo and the @ separator visible", () => {
    const slices = urlAnatomy(trick.parsed)
    expect(slices.map((slice) => slice.text).join("")).toBe(trick.parsed.raw)
    expect(slices).toContainEqual({ kind: "userinfo", text: "google.com" })
    expect(slices.filter((slice) => slice.text === "@")).toHaveLength(1)
  })

  it("adds a synthesized scheme for a bare host", () => {
    const slices = urlAnatomy(added.parsed)
    expect(slices[0]).toEqual({ kind: "scheme", text: "http" })
    expect(slices.map((slice) => slice.text).join("")).toBe(
      `http://${added.parsed.raw}`,
    )
  })

  it("shows port and query when present", () => {
    const slices = urlAnatomy({
      ...real.parsed,
      raw: "https://www.bca.co.id:8443/login?next=/home",
      port: "8443",
      path: "/login",
      query: "next=/home",
    })
    expect(slices.map((slice) => slice.text).join("")).toBe(
      "https://www.bca.co.id:8443/login?next=/home",
    )
    expect(slices).toContainEqual({ kind: "port", text: "8443" })
    expect(slices).toContainEqual({ kind: "query", text: "next=/home" })
  })
})

describe("urlBadges", () => {
  it("flags an IP host", () => {
    expect(urlBadges(ip.parsed)).toContain("host IP")
  })

  it("flags @ in the URL", () => {
    expect(urlBadges(trick.parsed)).toEqual(["mengandung @"])
  })

  it("flags a synthesized scheme", () => {
    expect(urlBadges(added.parsed)).toEqual(["skema ditambahkan"])
  })

  it("returns nothing for a clean official URL", () => {
    expect(urlBadges(real.parsed)).toEqual([])
  })
})

describe("urlText and urlStats", () => {
  it("rebuilds the displayed text including a synthesized scheme", () => {
    expect(urlText(added.parsed)).toBe(`http://${added.parsed.raw}`)
    expect(urlText(phish.parsed)).toBe(phish.parsed.raw)
  })

  it("reports length, path segments, and query presence", () => {
    expect(urlStats(phish.parsed)).toEqual({
      length: phish.parsed.raw.length,
      pathSegments: 1,
      hasQuery: false,
    })
    expect(urlStats(long.parsed)).toEqual({
      length: `http://${long.parsed.raw}`.length,
      pathSegments: 6,
      hasQuery: false,
    })
  })

  it("counts a query when the URL has one", () => {
    const stats = urlStats({ ...real.parsed, query: "next=/home" })
    expect(stats.hasQuery).toBe(true)
  })
})

describe("withScheme", () => {
  it("prefixes a bare URL", () => {
    expect(withScheme("tokopedia.com/login", "https")).toBe("https://tokopedia.com/login")
  })

  it("replaces an existing scheme instead of stacking it", () => {
    expect(withScheme("http://tokopedia.com/login", "https")).toBe(
      "https://tokopedia.com/login",
    )
    expect(withScheme("HTTP://tokopedia.com/login", "http")).toBe(
      "http://tokopedia.com/login",
    )
  })

  it("trims surrounding spaces", () => {
    expect(withScheme("  contoh.co.id/x  ", "http")).toBe("http://contoh.co.id/x")
  })
})

describe("signalHeadline", () => {
  it("counts triggered checks against the enabled total", () => {
    expect(signalHeadline(phish.result.findings)).toBe(
      "Sinyal terpicu: 4 dari 10 pemeriksaan",
    )
  })

  it("reports disabled features separately", () => {
    expect(signalHeadline([...phish.result.findings, disabledFinding])).toBe(
      "Sinyal terpicu: 4 dari 10 pemeriksaan (1 dinonaktifkan)",
    )
  })

  it("reports zero triggers without a disabled note", () => {
    expect(signalHeadline(real.result.findings)).toBe(
      "Sinyal terpicu: 0 dari 10 pemeriksaan",
    )
  })
})

describe("findings helpers", () => {
  it("sorts triggered findings by weight descending", () => {
    const groups = groupFindings(phish.result.findings)
    expect(groups.triggered.map((f) => f.id)).toEqual(["F06", "F04", "F07", "F08"])
  })

  it("keeps disabled features out of the triggered and inactive lists", () => {
    const groups = groupFindings([...phish.result.findings, disabledFinding])
    expect(isFindingDisabled(disabledFinding)).toBe(true)
    expect(groups.disabled.map((f) => f.id)).toEqual(["F08"])
    expect(groups.inactive).not.toContainEqual(disabledFinding)
  })

  it("does not treat an enabled untriggered feature as disabled", () => {
    const untriggered = phish.result.findings.find((f) => f.id === "F01")
    expect(untriggered).toBeDefined()
    expect(isFindingDisabled(untriggered as Finding)).toBe(false)
    const groups = groupFindings(phish.result.findings)
    expect(groups.inactive.map((f) => f.id)).toContain("F01")
    expect(groups.inactive).toHaveLength(6)
  })
})

describe("scoreScale", () => {
  it("uses three times the phishing threshold by default", () => {
    expect(scoreScale(0, 20)).toBe(60)
    expect(scoreScale(35, 20)).toBe(60)
  })

  it("grows when the score passes the default axis", () => {
    expect(scoreScale(80, 20)).toBe(80)
  })
})
