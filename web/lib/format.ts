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
}

// LABELS maps each engine label to Indonesian text, tone, and icon.
export const LABELS: Record<Label, LabelInfo> = {
  safe: { text: "Aman", tone: "safe", icon: "shield-check" },
  suspicious: { text: "Mencurigakan", tone: "suspicious", icon: "triangle-alert" },
  phishing: { text: "Phishing", tone: "phishing", icon: "shield-x" },
}

// ADVICE is the single next-step sentence shown under each verdict.
const ADVICE: Record<Label, string> = {
  safe: "Tidak ada sinyal terdeteksi. Ini bukan jaminan: heuristik tidak melihat isi halaman.",
  suspicious:
    "Verifikasi alamat lewat sumber resmi sebelum memasukkan data apa pun.",
  phishing:
    "Jangan memasukkan kata sandi atau data pribadi; hindari tautan ini.",
}

// adviceFor returns the next-step sentence for a verdict label.
export function adviceFor(label: Label): string {
  return ADVICE[label] ?? ADVICE.safe
}

// levelExplanation states the score bands derived from the config thresholds.
export function levelExplanation(
  thresholdSuspicious: number,
  thresholdPhishing: number,
): string {
  const s = thresholdSuspicious
  const p = thresholdPhishing
  return `Aman: skor di bawah ${s}. Mencurigakan: skor ${s} sampai ${p - 1}. Phishing: skor ${p} ke atas.`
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

// signalHeadline counts triggered checks against the enabled total.
export function signalHeadline(findings: Finding[]): string {
  const groups = groupFindings(findings)
  const enabled = groups.triggered.length + groups.inactive.length
  const disabled =
    groups.disabled.length > 0 ? ` (${groups.disabled.length} dinonaktifkan)` : ""
  return `Sinyal terpicu: ${groups.triggered.length} dari ${enabled} pemeriksaan${disabled}`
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

// urlText rebuilds the displayed URL text from its slices.
export function urlText(parsed: ParsedURL): string {
  return urlAnatomy(parsed)
    .map((slice) => slice.text)
    .join("")
}

// UrlStats is the length and structure summary shown with the anatomy.
export interface UrlStats {
  length: number
  pathSegments: number
  hasQuery: boolean
}

// urlStats counts characters, path segments, and query presence.
export function urlStats(parsed: ParsedURL): UrlStats {
  return {
    length: [...urlText(parsed)].length,
    pathSegments: parsed.path.split("/").filter(Boolean).length,
    hasQuery: Boolean(parsed.query),
  }
}

// COLLAPSE_AT is the URL length above which the anatomy starts folded.
export const COLLAPSE_AT = 120

// withScheme prefixes a scheme-less URL with an explicit http or https.
export function withScheme(raw: string, scheme: "http" | "https"): string {
  return `${scheme}://${raw.trim().replace(/^[a-z][a-z0-9+.-]*:\/\//i, "")}`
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
