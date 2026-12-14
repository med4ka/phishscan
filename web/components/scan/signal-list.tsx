import { groupFindings } from "@/lib/format"
import type { Finding } from "@/lib/types"
import { cn } from "@/lib/utils"

// SignalRow is one feature line with weight and evidence.
function SignalRow({ finding, muted }: { finding: Finding; muted?: boolean }) {
  return (
    <li
      className={cn(
        "grid grid-cols-[3.25rem_1fr_auto] items-start gap-x-3 gap-y-1 border-t border-border/70 px-1 py-2.5 first:border-t-0",
        muted && "text-muted-foreground",
      )}
    >
      <span className="font-mono text-xs text-muted-foreground">{finding.id}</span>
      <div className="min-w-0">
        <p className={cn("text-sm font-medium", muted && "font-normal")}>
          {finding.name}
        </p>
        {finding.triggered && finding.evidence ? (
          <p className="mt-0.5 text-xs text-muted-foreground">{finding.evidence}</p>
        ) : null}
      </div>
      <span className="font-mono text-xs whitespace-nowrap">
        +{finding.weight}
      </span>
    </li>
  )
}

// SignalList shows triggered signals first and folds the rest away.
export function SignalList({ findings }: { findings: Finding[] }) {
  const groups = groupFindings(findings)

  return (
    <section
      aria-labelledby="sinyal"
      className="rounded-xl bg-card px-4 py-4 ring-1 ring-foreground/10"
    >
      <div className="flex items-baseline justify-between gap-3">
        <h2
          id="sinyal"
          className="text-[0.7rem] font-medium tracking-[0.14em] text-muted-foreground uppercase"
        >
          Sinyal terpicu
        </h2>
        <span className="font-mono text-xs text-muted-foreground">
          {groups.triggered.length} dari {findings.length} fitur
        </span>
      </div>

      {groups.triggered.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">
          Tidak ada fitur yang terpicu untuk URL ini.
        </p>
      ) : (
        <ul className="mt-2">
          {groups.triggered.map((finding) => (
            <SignalRow key={finding.id} finding={finding} />
          ))}
        </ul>
      )}

      {groups.inactive.length > 0 ? (
        <details className="group mt-3 border-t border-border pt-2">
          <summary className="cursor-pointer rounded-sm text-xs text-muted-foreground marker:text-muted-foreground hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring">
            Tidak terpicu ({groups.inactive.length})
          </summary>
          <ul className="mt-1">
            {groups.inactive.map((finding) => (
              <SignalRow key={finding.id} finding={finding} muted />
            ))}
          </ul>
        </details>
      ) : null}

      {groups.disabled.length > 0 ? (
        <div className="mt-3 border-t border-border pt-2">
          <p className="text-xs text-muted-foreground">
            Dinonaktifkan ({groups.disabled.length})
          </p>
          <ul className="mt-1">
            {groups.disabled.map((finding) => (
              <li
                key={finding.id}
                className="flex items-center justify-between gap-3 py-1 text-xs text-muted-foreground"
              >
                <span>
                  <span className="mr-2 font-mono">{finding.id}</span>
                  {finding.name}
                </span>
                <span className="rounded-sm border border-border px-1.5 py-0.5">
                  Dinonaktifkan
                </span>
              </li>
            ))}
          </ul>
        </div>
      ) : null}
    </section>
  )
}
