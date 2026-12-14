import { CircleAlert, Info } from "lucide-react"
import { LabelIcon } from "@/components/label-icon"
import { Button } from "@/components/ui/button"
import { TONES, adviceFor, labelInfo, levelExplanation } from "@/lib/format"
import type { ScanResponse } from "@/lib/types"
import { cn } from "@/lib/utils"
import { SegmentedScoreBar } from "./score-bar"

// SchemeNotice explains a synthesized scheme and offers explicit re-scans.
function SchemeNotice({
  onRescan,
  busy,
}: {
  onRescan: (scheme: "http" | "https") => void
  busy: boolean
}) {
  return (
    <div className="mt-3 rounded-lg border border-info-border bg-info-surface px-3 py-2.5">
      <p className="flex items-center gap-1.5 text-xs font-medium text-info">
        <Info className="size-3.5 shrink-0" aria-hidden="true" />
        Skema tidak ditulis
      </p>
      <p className="mt-1 text-xs text-muted-foreground">
        Sinyal HTTP/HTTPS tidak dihitung karena skema tidak ditulis; hasil bisa lebih
        rendah daripada URL lengkap.
      </p>
      <div className="mt-2 flex flex-wrap gap-2">
        <Button
          type="button"
          size="sm"
          variant="outline"
          disabled={busy}
          onClick={() => onRescan("http")}
        >
          Scan sebagai http://
        </Button>
        <Button
          type="button"
          size="sm"
          variant="outline"
          disabled={busy}
          onClick={() => onRescan("https")}
        >
          Scan sebagai https://
        </Button>
      </div>
    </div>
  )
}

// VerdictCard is the verdict band with score, advice, and zone bar.
export function VerdictCard({
  data,
  onRescanScheme,
  busy = false,
}: {
  data: ScanResponse
  onRescanScheme?: (scheme: "http" | "https") => void
  busy?: boolean
}) {
  const info = labelInfo(data.result.label)
  const tone = TONES[info.tone]
  const suspicious = data.config.threshold_suspicious
  const phishing = data.config.threshold_phishing

  return (
    <section
      aria-labelledby="hasil-analisis"
      className={cn("rounded-xl border px-4 py-4 sm:px-5", tone.border, tone.surface)}
    >
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex items-start gap-2.5">
          <LabelIcon name={info.icon} className={cn("mt-0.5 size-6", tone.text)} />
          <div>
            <h2
              id="hasil-analisis"
              className="text-xs font-medium tracking-[0.14em] text-muted-foreground uppercase"
            >
              Hasil analisis
            </h2>
            <p className={cn("text-2xl leading-tight font-semibold", tone.text)}>
              {info.text}
            </p>
          </div>
        </div>
        <div className="text-right">
          <p className={cn("font-mono text-3xl leading-none font-semibold", tone.text)}>
            {data.result.score}
          </p>
          <p className="mt-1 font-mono text-xs text-muted-foreground">
            skor · config {data.config.name} v{data.config.version}
          </p>
        </div>
      </div>

      {data.parsed.scheme_added && onRescanScheme ? (
        <SchemeNotice onRescan={onRescanScheme} busy={busy} />
      ) : null}

      <p className="mt-3 text-sm text-foreground/90">{adviceFor(data.result.label)}</p>

      <SegmentedScoreBar score={data.result.score} suspicious={suspicious} phishing={phishing} />

      <p className="mt-2 text-xs text-muted-foreground">
        {levelExplanation(suspicious, phishing)}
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
