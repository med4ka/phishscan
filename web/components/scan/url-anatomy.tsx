import { urlAnatomy, urlBadges, type UrlSliceKind } from "@/lib/format"
import type { ParsedURL } from "@/lib/types"
import { cn } from "@/lib/utils"

const sliceClass: Record<UrlSliceKind, string> = {
  scheme: "text-scheme",
  separator: "text-muted-foreground/70",
  userinfo: "rounded-[2px] bg-phishing/10 text-phishing",
  host: "font-semibold text-host",
  port: "text-muted-foreground",
  path: "text-path",
  query: "text-muted-foreground",
}

const legend: Array<{ kind: UrlSliceKind; label: string }> = [
  { kind: "scheme", label: "skema" },
  { kind: "host", label: "host" },
  { kind: "path", label: "path" },
]

// UrlAnatomy shows the scanned URL as colour-coded slices plus structural badges.
export function UrlAnatomy({ parsed }: { parsed: ParsedURL }) {
  const slices = urlAnatomy(parsed)
  const badges = urlBadges(parsed)

  return (
    <section
      aria-labelledby="anatomi-url"
      className="rounded-xl bg-card px-4 py-4 ring-1 ring-foreground/10"
    >
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h2
          id="anatomi-url"
          className="text-[0.7rem] font-medium tracking-[0.14em] text-muted-foreground uppercase"
        >
          Anatomi URL
        </h2>
        <div className="flex flex-wrap gap-1.5">
          {badges.length === 0 ? (
            <span className="text-xs text-muted-foreground">
              tanpa penanda struktural
            </span>
          ) : (
            badges.map((badge) => (
              <span
                key={badge}
                className="rounded-sm border border-phishing/40 bg-phishing-surface px-2 py-0.5 text-[0.7rem] font-medium text-phishing"
              >
                {badge}
              </span>
            ))
          )}
        </div>
      </div>

      <p className="mt-3 font-mono text-[0.95rem] leading-relaxed break-all sm:text-base">
        {slices.map((slice, index) => (
          <span key={`${slice.kind}-${index}`} className={sliceClass[slice.kind]}>
            {slice.text}
          </span>
        ))}
      </p>

      <dl className="mt-4 grid grid-cols-2 gap-x-4 gap-y-2 border-t border-border pt-3 text-xs sm:grid-cols-4">
        <div>
          <dt className="text-muted-foreground">Host</dt>
          <dd className="font-mono break-all">{parsed.host_unicode || parsed.host}</dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Domain terdaftar</dt>
          <dd className="font-mono break-all">{parsed.registered_domain || "—"}</dd>
        </div>
        <div>
          <dt className="text-muted-foreground">TLD</dt>
          <dd className="font-mono">{parsed.tld || "—"}</dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Subdomain</dt>
          <dd className="font-mono break-all">
            {parsed.subdomains.length > 0 ? parsed.subdomains.join(".") : "—"}
          </dd>
        </div>
      </dl>

      <ul className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-[0.7rem] text-muted-foreground">
        {legend.map((item) => (
          <li key={item.kind} className="flex items-center gap-1.5">
            <span
              className={cn(
                "inline-block size-2 rounded-[2px]",
                item.kind === "scheme" && "bg-scheme",
                item.kind === "host" && "bg-host",
                item.kind === "path" && "bg-path",
              )}
            />
            {item.label}
          </li>
        ))}
      </ul>
    </section>
  )
}
