import type { Tone } from "./format"

// ScoreZone is one coloured band of the segmented score bar.
export interface ScoreZone {
  tone: Tone
  label: string
  from: number
  to: number
  widthPct: number
}

// MarkerAlign keeps the score chip inside the bar at both ends.
export type MarkerAlign = "start" | "center" | "end"

// ScoreBarModel is everything the bar needs, computed without touching the DOM.
export interface ScoreBarModel {
  max: number
  zones: ScoreZone[]
  markerPct: number
  markerAlign: MarkerAlign
}

// scoreBarMax is the axis maximum: twice the phishing threshold or score + 10.
export function scoreBarMax(score: number, thresholdPhishing: number): number {
  return Math.max(thresholdPhishing * 2, score + 10, 1)
}

// clampPct folds a value into the 0..100 range.
function clampPct(value: number): number {
  return Math.min(100, Math.max(0, value))
}

// scoreBar splits 0..max into safe, suspicious, and phishing zones.
export function scoreBar(
  score: number,
  thresholdSuspicious: number,
  thresholdPhishing: number,
): ScoreBarModel {
  const max = scoreBarMax(score, thresholdPhishing)
  const pct = (value: number) => clampPct((value / max) * 100)
  const safeTo = Math.min(thresholdSuspicious, max)
  const suspiciousTo = Math.min(thresholdPhishing, max)
  const markerPct = pct(score)
  return {
    max,
    zones: [
      {
        tone: "safe",
        label: "Aman",
        from: 0,
        to: safeTo,
        widthPct: pct(safeTo),
      },
      {
        tone: "suspicious",
        label: "Mencurigakan",
        from: safeTo,
        to: suspiciousTo,
        widthPct: pct(suspiciousTo) - pct(safeTo),
      },
      {
        tone: "phishing",
        label: "Phishing",
        from: suspiciousTo,
        to: max,
        widthPct: 100 - pct(suspiciousTo),
      },
    ],
    markerPct,
    markerAlign: markerPct < 8 ? "start" : markerPct > 92 ? "end" : "center",
  }
}

// zoneBarAria describes the whole bar for screen readers.
export function zoneBarAria(model: ScoreBarModel, score: number): string {
  const bands = model.zones
    .map((zone) => `${zone.label} ${zone.from} sampai ${zone.to}`)
    .join(", ")
  return `Skor ${score} pada skala 0 sampai ${model.max}. Zona: ${bands}.`
}
