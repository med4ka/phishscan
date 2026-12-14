"use client"

import { useState } from "react"
import { ChevronDown } from "lucide-react"
import {
  COLLAPSE_AT,
  urlAnatomy,
  urlBadges,
  urlStats,
  urlText,
  type UrlSliceKind,
} from "@/lib/format"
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

// UrlAnatomy shows the full URL as colour-coded slices plus structure chips.
export function UrlAnatomy({ parsed }: { parsed: ParsedURL }) {
  const [expanded, setExpanded] = useState(false)
  const slices = urlAnatomy(parsed)
  const badges = urlBadges(parsed)
  const stats = urlStats(parsed)
  const collapsible = [...urlText(parsed)].length > COLLAPSE_AT
  const folded = collapsible && !expanded

  return (
    <section
      aria-labelledby="anatomi-url"
      className="rounded-xl border border-border bg-card px-4 py-4"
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
            <span className="text-xs text-muted-foreground">tanpa penanda struktural</span>
          ) : (
            badges.map((badge) => (
              <span
                key={badge}
                className="rounded-sm border border-phishing/40 bg-phishing-surface px-2 py-0.5 text-xs font-medium text-phishing"
              >
                {badge}
              </span>
            ))
          )}
        </div>
      </div>

      <p
        className={cn(
          "mt-3 font-mono text-[0.95rem] leading-relaxed sm:text-base",
          "[overflow-wrap:anywhere] break-words",
          folded && "line-clamp-3",
        )}
      >
        {slices.map((slice, index) => (
          <span key={`${slice.kind}-${index}`} className={sliceClass[slice.kind]}>
            {slice.text}
          </span>
        ))}
      </p>

      {collapsible ? (
        <button
          type="button"
          onClick={() => setExpanded((value) => !value)}
          aria-expanded={expanded}
          className="mt-2 inline-flex items-center gap-1 rounded-sm text-xs font-medium text-muted-foreground hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
        >
          <ChevronDown
            className={cn("size-3.5 transition-transform duration-200", expanded && "rotate-180")}
            aria-hidden="true"
          />
          {expanded ? "Ringkas" : "Tampilkan lengkap"}
        </button>
      ) : null}

      <ul className="mt-3 flex flex-wrap gap-1.5">
        <li className="rounded-sm border border-border bg-muted px-2 py-0.5 text-xs text-muted-foreground">
          panjang <span className="font-mono text-foreground">{stats.length}</span> karakter
        </li>
        <li className="rounded-sm border border-border bg-muted px-2 py-0.5 text-xs text-muted-foreground">
          <span className="font-mono text-foreground">{stats.pathSegments}</span> segmen path
        </li>
        <li className="rounded-sm border border-border bg-muted px-2 py-0.5 text-xs text-muted-foreground">
          query <span className="font-mono text-foreground">{stats.hasQuery ? "ada" : "tidak ada"}</span>
        </li>
      </ul>

      <dl className="mt-4 grid grid-cols-2 gap-x-4 gap-y-2 border-t border-border pt-3 text-xs sm:grid-cols-4">
        <div>
          <dt className="text-muted-foreground">Host</dt>
          <dd className="font-mono [overflow-wrap:anywhere]">
            {parsed.host_unicode || parsed.host}
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Domain terdaftar</dt>
          <dd className="font-mono [overflow-wrap:anywhere]">
            {parsed.registered_domain || "—"}
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">TLD</dt>
          <dd className="font-mono">{parsed.tld || "—"}</dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Subdomain</dt>
          <dd className="font-mono [overflow-wrap:anywhere]">
            {parsed.subdomains.length > 0 ? parsed.subdomains.join(".") : "—"}
          </dd>
        </div>
      </dl>

      <ul className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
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
