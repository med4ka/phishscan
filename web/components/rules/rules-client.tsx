"use client"

import { useEffect, useState } from "react"
import { ApiError, api } from "@/lib/api"
import type { ConfigDetail, ConfigSummary } from "@/lib/types"
import { FEATURE_NAMES, FEATURE_ORDER } from "@/lib/features"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"

// RulesSection wraps one titled block of the rules page.
function RulesSection({
  id,
  title,
  description,
  children,
}: {
  id: string
  title: string
  description?: string
  children: React.ReactNode
}) {
  return (
    <section aria-labelledby={id} className="rounded-xl bg-card px-4 py-4 ring-1 ring-foreground/10">
      <h2 id={id} className="text-xs font-medium tracking-[0.14em] text-muted-foreground uppercase">
        {title}
      </h2>
      {description ? <p className="mt-1 text-xs text-muted-foreground">{description}</p> : null}
      <div className="mt-3">{children}</div>
    </section>
  )
}

// Chips renders a list of short values as monospace pills.
function Chips({ items }: { items: string[] }) {
  if (items.length === 0) {
    return <p className="text-xs text-muted-foreground">Kosong.</p>
  }
  return (
    <ul className="flex flex-wrap gap-1.5">
      {items.map((item) => (
        <li
          key={item}
          className="rounded-md border border-border bg-background px-2 py-1 font-mono text-xs text-muted-foreground"
        >
          {item}
        </li>
      ))}
    </ul>
  )
}

// ConfigState is the loaded config plus the name it belongs to.
interface ConfigState {
  name: string
  detail: ConfigDetail | null
  error: string | null
}

// RulesClient shows the active config: thresholds, feature weights, brands, and lists.
export function RulesClient() {
  const [configs, setConfigs] = useState<ConfigSummary[]>([])
  const [name, setName] = useState("final-v2")
  const [state, setState] = useState<ConfigState>({ name: "", detail: null, error: null })

  useEffect(() => {
    let active = true
    api
      .configs()
      .then((list) => {
        if (active) setConfigs(list)
      })
      .catch(() => {
        // The select falls back to the built-in default name.
      })
    return () => {
      active = false
    }
  }, [])

  useEffect(() => {
    let active = true
    api
      .config(name)
      .then((result) => {
        if (active) setState({ name, detail: result, error: null })
      })
      .catch((caught: unknown) => {
        if (active) {
          setState({
            name,
            detail: null,
            error: caught instanceof ApiError ? caught.message : "Gagal memuat konfigurasi.",
          })
        }
      })
    return () => {
      active = false
    }
  }, [name])

  const configOptions = configs.length > 0 ? configs.map((item) => item.name) : [name]
  const loading = state.name !== name
  const detail = loading ? null : state.detail
  const error = loading ? null : state.error
  const config = detail?.config
  const disabled = new Set(config?.disabled ?? [])

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <label
            htmlFor="rules-config"
            className="mb-1.5 block text-xs font-medium tracking-[0.14em] text-muted-foreground uppercase"
          >
            Konfigurasi
          </label>
          <Select value={name} onValueChange={(value) => setName(value ?? "final-v2")}>
            <SelectTrigger id="rules-config" className="h-9 w-64 bg-background font-mono">
              <SelectValue>{(value) => value ?? name}</SelectValue>
            </SelectTrigger>
            <SelectContent>
              {configOptions.map((option) => (
                <SelectItem key={option} value={option}>
                  {option}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        {detail ? (
          <Badge variant={detail.frozen ? "outline" : "secondary"}>
            {detail.frozen ? "beku" : "user"}
          </Badge>
        ) : null}
      </div>

      {error ? (
        <Alert variant="destructive" className="bg-card">
          <AlertTitle>Gagal memuat rules</AlertTitle>
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      ) : null}

      {loading ? (
        <div className="space-y-3" aria-hidden="true">
          <Skeleton className="h-24 w-full rounded-xl" />
          <Skeleton className="h-64 w-full rounded-xl" />
          <Skeleton className="h-40 w-full rounded-xl" />
        </div>
      ) : null}

      {!loading && config ? (
        <>
          <RulesSection
            id="rules-ringkasan"
            title="Ringkasan"
            description="Ambang dan cakupan kata pancingan untuk konfigurasi ini."
          >
            <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
              <div>
                <dt className="text-xs text-muted-foreground">Versi</dt>
                <dd className="font-mono text-sm">v{config.version}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Ambang mencurigakan</dt>
                <dd className="font-mono text-sm">{config.threshold_suspicious}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Ambang phishing</dt>
                <dd className="font-mono text-sm">{config.threshold_phishing}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Cakupan keyword</dt>
                <dd className="font-mono text-sm">{config.keyword_scope}</dd>
              </div>
            </dl>
          </RulesSection>

          <RulesSection
            id="rules-fitur"
            title="Fitur dan bobot"
            description="Setiap fitur memberi bobot bila terpicu. Fitur nonaktif dilewati dan bobotnya nol."
          >
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>ID</TableHead>
                  <TableHead>Nama</TableHead>
                  <TableHead className="text-right">Bobot</TableHead>
                  <TableHead>Status</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {FEATURE_ORDER.map((id) => (
                  <TableRow key={id}>
                    <TableCell className="font-mono text-xs">{id}</TableCell>
                    <TableCell className="text-sm">{FEATURE_NAMES[id]}</TableCell>
                    <TableCell className="text-right font-mono text-xs">
                      {config.weights[id] ?? "—"}
                    </TableCell>
                    <TableCell className="text-xs">
                      {disabled.has(id) ? (
                        <Badge variant="outline">nonaktif</Badge>
                      ) : (
                        <span className="text-muted-foreground">aktif</span>
                      )}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </RulesSection>

          <RulesSection
            id="rules-brands"
            title={`Brand (${config.brands?.length ?? 0})`}
            description="Nama brand yang dipantau untuk peniruan domain."
          >
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Nama</TableHead>
                  <TableHead>Kategori</TableHead>
                  <TableHead>Alias</TableHead>
                  <TableHead>Domain resmi</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {(config.brands ?? []).map((brand) => (
                  <TableRow key={brand.name}>
                    <TableCell className="text-sm font-medium">{brand.name}</TableCell>
                    <TableCell className="text-xs text-muted-foreground">{brand.category}</TableCell>
                    <TableCell className="font-mono text-xs text-muted-foreground">
                      {brand.aliases.join(", ") || "—"}
                    </TableCell>
                    <TableCell className="font-mono text-xs text-muted-foreground">
                      {brand.official_domains.join(", ") || "—"}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </RulesSection>

          <RulesSection
            id="rules-tld"
            title={`TLD berisiko (${config.risky_tlds.length})`}
            description="TLD yang memberi sinyal tambahan saat muncul di host."
          >
            <Chips items={config.risky_tlds} />
          </RulesSection>

          <RulesSection
            id="rules-keyword"
            title={`Kata pancingan (${config.phishing_keywords.length})`}
            description="Kata yang sering muncul di halaman phishing."
          >
            <Chips items={config.phishing_keywords} />
          </RulesSection>

          <RulesSection
            id="rules-blacklist"
            title={`Blacklist domain (${config.blacklist.length})`}
            description="Domain yang langsung memberi bobot penuh."
          >
            <Chips items={config.blacklist} />
          </RulesSection>
        </>
      ) : null}
    </div>
  )
}
