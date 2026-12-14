import { CircleAlert } from "lucide-react"
import { LabelIcon } from "@/components/label-icon"
import { TONES, labelInfo, scoreScale } from "@/lib/format"
import type { ScanResponse } from "@/lib/types"
import { cn } from "@/lib/utils"

// ScoreBar plots the score on a 0..max(thr*3, score) axis with threshold ticks.
function ScoreBar({
  score,
  suspicious,
  phishing,
}: {
  score: number
  suspicious: number
  phishing: number
}) {
  const max = scoreScale(score, phishing)
  const position = (value: number) => `${Math.min(100, (value / max) * 100)}%`

  return (
    <div className="mt-4">
      <div
        className="relative h-2.5 w-full overflow-hidden rounded-full bg-foreground/10"
        role="img"
        aria-label={`Skor ${score} dari ${max}, ambang mencurigakan ${suspicious}, ambang phishing ${phishing}`}
      >
        <div
          className="absolute inset-y-0 left-0 rounded-full bg-foreground/25"
          style={{ width: position(score) }}
        />
      </div>
      <div className="relative mt-1 h-5">
        {[
          { value: suspicious, text: "curiga" },
          { value: phishing, text: "phishing" },
        ].map((tick) => (
          <span
            key={tick.text}
            className="absolute flex -translate-x-1/2 flex-col items-center text-[0.65rem] text-muted-foreground"
            style={{ left: position(tick.value) }}
          >
            <span className="h-1.5 w-px bg-border" aria-hidden="true" />
            <span className="font-mono">{tick.value}</span>
            <span>{tick.text}</span>
          </span>
        ))}
        <span className="absolute right-0 flex flex-col items-end text-[0.65rem] text-muted-foreground">
          <span className="h-1.5 w-px bg-border" aria-hidden="true" />
          <span className="font-mono">{max}</span>
        </span>
      </div>
    </div>
  )
}

// VerdictCard is the bold verdict band with score, thresholds, and explanation.
export function VerdictCard({ data }: { data: ScanResponse }) {
  const info = labelInfo(data.result.label)
  const tone = TONES[info.tone]

  return (
    <section
      aria-labelledby="vonis"
      className={cn("rounded-xl border px-4 py-4 sm:px-5", tone.border, tone.surface)}
    >
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex items-start gap-2.5">
          <LabelIcon name={info.icon} className={cn("mt-0.5 size-6", tone.text)} />
          <div>
            <h2 className="text-[0.7rem] font-medium tracking-[0.14em] text-muted-foreground uppercase">
              Vonis
            </h2>
            <p className={cn("text-2xl leading-tight font-semibold", tone.text)}>
              {info.text}
            </p>
            <p className="mt-0.5 max-w-md text-xs text-muted-foreground">
              {info.meaning}
            </p>
          </div>
        </div>
        <div className="text-right">
          <p className={cn("font-mono text-3xl leading-none font-semibold", tone.text)}>
            {data.result.score}
          </p>
          <p className="mt-1 font-mono text-[0.7rem] text-muted-foreground">
            skor · config {data.config.name} v{data.config.version}
          </p>
        </div>
      </div>

      <ScoreBar
        score={data.result.score}
        suspicious={data.config.threshold_suspicious}
        phishing={data.config.threshold_phishing}
      />

      <p className="mt-2 text-xs text-foreground/80">
        Mencurigakan = ada sinyal lemah; Phishing = dua sinyal atau lebih.
      </p>
    </section>
  )
}

// SafetyWarning is the permanent caveat under every verdict.
export function SafetyWarning() {
  return (
    <p className="flex items-start gap-2 rounded-lg border border-border bg-card px-3 py-2 text-xs text-muted-foreground">
      <CircleAlert className="mt-0.5 size-3.5 shrink-0" aria-hidden="true" />
      Skor 0 bukan jaminan aman: heuristik URL tidak melihat isi halaman.
    </p>
  )
}
