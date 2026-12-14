import type { Finding, Interval, Label, ParsedURL } from "./types"

// Tone is the visual family for a verdict.
export type Tone = "safe" | "suspicious" | "phishing"

// LabelIcon names the lucide icon used for a verdict.
export type LabelIcon = "shield-check" | "triangle-alert" | "shield-x"

// LabelInfo is the display data for one verdict label.
export interface LabelInfo {
  text: string
  tone: Tone
  icon: LabelIcon
  meaning: string
}

// LABELS maps each engine label to Indonesian text, tone, icon, and meaning.
export const LABELS: Record<Label, LabelInfo> = {
  safe: {
    text: "Aman",
    tone: "safe",
    icon: "shield-check",
    meaning: "Tidak ada sinyal kuat yang terpicu.",
  },
  suspicious: {
    text: "Mencurigakan",
    tone: "suspicious",
    icon: "triangle-alert",
    meaning: "Ada sinyal lemah; periksa daftar sinyal di bawah.",
  },
  phishing: {
    text: "Phishing",
    tone: "phishing",
    icon: "shield-x",
    meaning: "Dua sinyal atau lebih terpicu pada URL ini.",
  },
}

// TONES maps a tone to its Tailwind colour classes.
export const TONES: Record<
  Tone,
  { text: string; surface: string; border: string; bar: string }
> = {
  safe: {
    text: "text-safe",
    surface: "bg-safe-surface",
    border: "border-safe/45",
    bar: "bg-safe",
  },
  suspicious: {
    text: "text-suspicious",
    surface: "bg-suspicious-surface",
    border: "border-suspicious/45",
    bar: "bg-suspicious",
  },
  phishing: {
    text: "text-phishing",
    surface: "bg-phishing-surface",
    border: "border-phishing/45",
    bar: "bg-phishing",
  },
}

// labelInfo returns the display data for a verdict label.
export function labelInfo(label: Label): LabelInfo {
  return LABELS[label] ?? LABELS.safe
}

// formatPercent renders a 0..1 ratio as a percentage with an Indonesian comma.
export function formatPercent(value: number, digits = 1): string {
  if (!Number.isFinite(value)) return "—"
  return `${(value * 100).toFixed(digits).replace(".", ",")}%`
}

// formatInterval renders a Wilson interval as "estimate (low–high)".
export function formatInterval(interval: Interval): string {
  const low = formatPercent(interval.low, 1).replace("%", "")
  const high = formatPercent(interval.high, 1).replace("%", "")
  return `${formatPercent(interval.estimate)} (${low}–${high})`
}

// disabledEvidence is the exact text the engine writes for a disabled feature.
const disabledEvidence = "Fitur dinonaktifkan di konfigurasi."

// isFindingDisabled reports whether a finding comes from a disabled feature.
export function isFindingDisabled(finding: Finding): boolean {
  return !finding.triggered && finding.weight === 0 && finding.evidence === disabledEvidence
}

// FindingGroups splits findings into triggered, inactive, and disabled buckets.
export interface FindingGroups {
  triggered: Finding[]
  inactive: Finding[]
  disabled: Finding[]
}

// groupFindings splits findings and sorts each bucket by weight then ID.
export function groupFindings(findings: Finding[]): FindingGroups {
  const byWeight = (a: Finding, b: Finding) =>
    b.weight - a.weight || a.id.localeCompare(b.id)
  return {
    triggered: findings.filter((f) => f.triggered).sort(byWeight),
    inactive: findings
      .filter((f) => !f.triggered && !isFindingDisabled(f))
      .sort(byWeight),
    disabled: findings.filter(isFindingDisabled).sort(byWeight),
  }
}

// UrlSliceKind is the anatomy segment a URL piece belongs to.
export type UrlSliceKind =
  | "scheme"
  | "userinfo"
  | "host"
  | "port"
  | "path"
  | "query"
  | "separator"

// UrlSlice is one coloured piece of the displayed URL.
export interface UrlSlice {
  kind: UrlSliceKind
  text: string
}

// urlAnatomy splits a parsed URL into display slices that rebuild the raw text.
export function urlAnatomy(parsed: ParsedURL): UrlSlice[] {
  const slices: UrlSlice[] = [
    { kind: "scheme", text: parsed.scheme },
    { kind: "separator", text: "://" },
  ]
  if (parsed.userinfo) {
    slices.push({ kind: "userinfo", text: parsed.userinfo })
    slices.push({ kind: "separator", text: "@" })
  }
  slices.push({ kind: "host", text: parsed.host_unicode || parsed.host })
  if (parsed.port) {
    slices.push({ kind: "separator", text: ":" })
    slices.push({ kind: "port", text: parsed.port })
  }
  if (parsed.path) {
    slices.push({ kind: "path", text: parsed.path })
  }
  if (parsed.query) {
    slices.push({ kind: "separator", text: "?" })
    slices.push({ kind: "query", text: parsed.query })
  }
  return slices
}

// urlBadges lists the structural warnings worth flagging next to the URL.
export function urlBadges(parsed: ParsedURL): string[] {
  const badges: string[] = []
  if (parsed.is_ip_host) badges.push("host IP")
  if (parsed.has_at) badges.push("mengandung @")
  if (parsed.scheme_added) badges.push("skema ditambahkan")
  return badges
}

// scoreScale returns the score axis maximum: threshold times three or the score.
export function scoreScale(score: number, thresholdPhishing: number): number {
  return Math.max(thresholdPhishing * 3, score)
}
