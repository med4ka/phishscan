import { cn } from "@/lib/utils"
import { scoreBar, zoneBarAria, type MarkerAlign } from "@/lib/score-bar"

// zoneClass fills each zone with its semantic colour and readable ink.
const zoneClass = {
  safe: "bg-safe-zone text-safe-ink",
  suspicious: "bg-suspicious-zone text-suspicious-ink",
  phishing: "bg-phishing-zone text-phishing-ink",
} as const

// markerClass colours the score chip by the zone it lands in.
const markerClass = {
  safe: "border-safe/50 bg-card text-safe",
  suspicious: "border-suspicious/50 bg-card text-suspicious",
  phishing: "border-phishing/50 bg-card text-phishing",
} as const

// alignClass keeps the chip inside the bar at both ends.
const alignClass: Record<MarkerAlign, string> = {
  start: "translate-x-0",
  center: "-translate-x-1/2",
  end: "-translate-x-full",
}

// SegmentedScoreBar draws the three config zones with a score marker on top.
export function SegmentedScoreBar({
  score,
  suspicious,
  phishing,
}: {
  score: number
  suspicious: number
  phishing: number
}) {
  const model = scoreBar(score, suspicious, phishing)
  const current =
    model.zones.find((zone) => score >= zone.from && score < zone.to) ??
    model.zones[model.zones.length - 1]

  return (
    <div className="mt-4">
      <div className="relative pt-7" role="img" aria-label={zoneBarAria(model, score)}>
        <div className="flex h-9 w-full overflow-hidden rounded-md">
          {model.zones.map((zone) => (
            <div
              key={zone.tone}
              className={cn(
                "@container flex items-center justify-center overflow-hidden",
                zoneClass[zone.tone],
              )}
              style={{ width: `${zone.widthPct}%` }}
            >
              <span className="hidden px-1 text-[0.7rem] font-medium whitespace-nowrap @min-[6rem]:inline">
                {zone.label}
              </span>
              <span className="hidden px-1 text-[0.7rem] font-medium whitespace-nowrap @min-[2.4rem]:inline @min-[6rem]:hidden">
                {zone.label === "Mencurigakan" ? "Curiga" : zone.label}
              </span>
            </div>
          ))}
        </div>

        <div
          className="pointer-events-none absolute inset-y-0 top-0"
          style={{ left: `${model.markerPct}%` }}
        >
          <span
            className={cn(
              "absolute top-0 rounded-sm border px-1.5 py-0.5 font-mono text-[0.7rem] leading-none font-semibold whitespace-nowrap",
              markerClass[current.tone],
              alignClass[model.markerAlign],
            )}
          >
            {score}
          </span>
          <span className="absolute inset-y-0 left-0 w-px bg-foreground/50" aria-hidden="true" />
        </div>
      </div>

      <div className="mt-1 flex justify-between font-mono text-xs text-muted-foreground">
        <span>0</span>
        <span>{model.max}</span>
      </div>
    </div>
  )
}
