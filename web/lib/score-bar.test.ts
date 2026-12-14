import { describe, expect, it } from "vitest"
import { scoreBar, scoreBarMax, zoneBarAria } from "./score-bar"

const scores = [0, 9, 10, 19, 20, 60, 100]
const thresholds: Array<[number, number]> = [
  [5, 10],
  [10, 20],
  [30, 60],
]

// round keeps percentage assertions readable.
const round = (value: number) => Math.round(value * 1e6) / 1e6

describe("scoreBarMax", () => {
  it("uses twice the phishing threshold when the score is lower", () => {
    expect(scoreBarMax(0, 20)).toBe(40)
    expect(scoreBarMax(19, 20)).toBe(40)
  })

  it("leaves room above a high score", () => {
    expect(scoreBarMax(60, 20)).toBe(70)
    expect(scoreBarMax(100, 60)).toBe(120)
  })

  it("never returns zero for a zero threshold", () => {
    expect(scoreBarMax(0, 0)).toBe(10)
  })
})

describe.each(thresholds)("scoreBar with thresholds %i/%i", (suspicious, phishing) => {
  it.each(scores)("keeps the zones contiguous for score %i", (score) => {
    const model = scoreBar(score, suspicious, phishing)
    const total = model.zones.reduce((sum, zone) => sum + zone.widthPct, 0)
    expect(round(total)).toBe(100)
    expect(model.zones[0].from).toBe(0)
    expect(model.zones[0].to).toBe(suspicious)
    expect(model.zones[1].from).toBe(suspicious)
    expect(model.zones[1].to).toBe(phishing)
    expect(model.zones[2].from).toBe(phishing)
    expect(model.zones[2].to).toBe(model.max)
  })

  it.each(scores)("places the marker for score %i", (score) => {
    const model = scoreBar(score, suspicious, phishing)
    expect(model.markerPct).toBeGreaterThanOrEqual(0)
    expect(model.markerPct).toBeLessThanOrEqual(100)
    expect(round(model.markerPct)).toBe(round((score / model.max) * 100))
    expect(model.max).toBe(Math.max(phishing * 2, score + 10))
  })
})

describe("zone widths", () => {
  it("splits a 10/20 axis at 25 and 50 percent", () => {
    const model = scoreBar(0, 10, 20)
    expect(model.max).toBe(40)
    expect(model.zones.map((zone) => round(zone.widthPct))).toEqual([25, 25, 50])
    expect(model.markerPct).toBe(0)
    expect(model.markerAlign).toBe("start")
  })

  it("keeps a 60 score below the axis end", () => {
    const model = scoreBar(60, 10, 20)
    expect(model.max).toBe(70)
    expect(round(model.markerPct)).toBe(round((60 / 70) * 100))
    expect(model.markerAlign).toBe("center")
  })

  it("orders the zones safe, suspicious, phishing", () => {
    const model = scoreBar(95, 30, 60)
    expect(model.zones.map((zone) => zone.tone)).toEqual([
      "safe",
      "suspicious",
      "phishing",
    ])
  })
})

describe("marker alignment", () => {
  it("anchors the chip at the start for a zero score", () => {
    expect(scoreBar(0, 10, 20).markerAlign).toBe("start")
  })

  it("anchors the chip at the end near the axis maximum", () => {
    const model = scoreBar(200, 10, 20)
    expect(model.max).toBe(210)
    expect(model.markerPct).toBeGreaterThan(92)
    expect(model.markerAlign).toBe("end")
  })
})

describe("zoneBarAria", () => {
  it("lists every zone band", () => {
    const model = scoreBar(20, 10, 20)
    expect(zoneBarAria(model, 20)).toBe(
      "Skor 20 pada skala 0 sampai 40. Zona: Aman 0 sampai 10, Mencurigakan 10 sampai 20, Phishing 20 sampai 40.",
    )
  })
})
