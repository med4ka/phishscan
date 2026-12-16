"use client"

import { useEffect, useMemo, useState } from "react"
import { ApiError, api } from "@/lib/api"
import type {
  AblationReport,
  DatasetMeta,
  ErrorRow,
  EvalReport,
  RunSummary,
  SearchReport,
} from "@/lib/types"
import { formatInterval, formatPercent } from "@/lib/format"
import { featureName } from "@/lib/features"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { cn } from "@/lib/utils"

type SplitFilter = "all" | "tune" | "test"

interface RunDetail {
  report: EvalReport
  ablation: AblationReport | null
  search: SearchReport | null
  errors: ErrorRow[] | null
}

// Section wraps one titled block of the evaluation page.
function Section({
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

// MetricCard shows one headline number with its label.
function MetricCard({
  label,
  value,
  hint,
}: {
  label: string
  value: string
  hint?: string
}) {
  return (
    <div className="rounded-lg border border-border bg-background px-3 py-2">
      <p className="text-xs text-muted-foreground">{label}</p>
      <p className="font-mono text-lg leading-tight font-semibold">{value}</p>
      {hint ? <p className="mt-0.5 font-mono text-[0.7rem] text-muted-foreground">{hint}</p> : null}
    </div>
  )
}

// SplitBadge marks a run as tune or test.
function SplitBadge({ split }: { split: string }) {
  return (
    <Badge variant={split === "test" ? "secondary" : "outline"} className="font-mono text-[0.7rem]">
      {split}
    </Badge>
  )
}

// EvalClient lists every evaluation run and opens one run's full report.
export function EvalClient() {
  const [runs, setRuns] = useState<RunSummary[] | null>(null)
  const [meta, setMeta] = useState<DatasetMeta | null>(null)
  const [listError, setListError] = useState<string | null>(null)
  const [split, setSplit] = useState<SplitFilter>("all")
  const [selected, setSelected] = useState<string | null>(null)
  const [detailState, setDetailState] = useState<{
    key: string | null
    detail: RunDetail | null
    error: string | null
  }>({ key: null, detail: null, error: null })
  const [showAllErrors, setShowAllErrors] = useState(false)

  useEffect(() => {
    let active = true
    Promise.all([api.evalRuns(), api.datasetMeta().catch(() => null)])
      .then(([list, datasetMeta]) => {
        if (!active) return
        setRuns(list)
        setMeta(datasetMeta)
      })
      .catch((caught: unknown) => {
        if (!active) return
        setListError(
          caught instanceof ApiError ? caught.message : "Gagal memuat daftar evaluasi.",
        )
      })
    return () => {
      active = false
    }
  }, [])

  useEffect(() => {
    if (!selected) return
    let active = true
    const run = runs?.find((item) => item.name === selected)
    const extras = [
      run?.has_ablation ? api.evalAblation(selected).catch(() => null) : Promise.resolve(null),
      run?.has_search ? api.evalSearch(selected).catch(() => null) : Promise.resolve(null),
      run?.split === "tune" ? api.evalErrors(selected).catch(() => null) : Promise.resolve(null),
    ] as const

    Promise.all([api.evalRun(selected), ...extras])
      .then(([report, ablation, search, errors]) => {
        if (active) {
          setDetailState({
            key: selected,
            detail: { report, ablation, search, errors },
            error: null,
          })
        }
      })
      .catch((caught: unknown) => {
        if (active) {
          setDetailState({
            key: selected,
            detail: null,
            error: caught instanceof ApiError ? caught.message : "Gagal memuat laporan evaluasi.",
          })
        }
      })
    return () => {
      active = false
    }
  }, [selected, runs])

  const detailLoading = selected !== null && detailState.key !== selected
  const detail = detailState.key === selected ? detailState.detail : null
  const detailError = detailState.key === selected ? detailState.error : null
  const errorRows = detail?.errors
    ? showAllErrors
      ? detail.errors
      : detail.errors.slice(0, 10)
    : []

  // openRun selects a run and folds the error list back to its short form.
  function openRun(name: string) {
    setSelected(name)
    setShowAllErrors(false)
  }

  const visible = useMemo(() => {
    if (!runs) return []
    return split === "all" ? runs : runs.filter((run) => run.split === split)
  }, [runs, split])

  const counts = useMemo(() => {
    const all = runs ?? []
    return {
      all: all.length,
      tune: all.filter((run) => run.split === "tune").length,
      test: all.filter((run) => run.split === "test").length,
    }
  }, [runs])

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div role="group" aria-label="Filter split" className="flex items-center gap-1 rounded-lg border border-border bg-card p-1">
          {(["all", "tune", "test"] as const).map((value) => (
            <button
              key={value}
              type="button"
              aria-pressed={split === value}
              onClick={() => setSplit(value)}
              className={cn(
                "rounded-md px-2.5 py-1 font-mono text-xs transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring",
                split === value
                  ? "bg-foreground text-background"
                  : "text-muted-foreground hover:text-foreground",
              )}
            >
              {value === "all" ? "semua" : value} ({counts[value]})
            </button>
          ))}
        </div>
        {meta ? (
          <p className="font-mono text-xs text-muted-foreground">
            dataset seed {meta.seed} · {meta.counts.reduce((sum, row) => sum + row.rows, 0)} baris
          </p>
        ) : null}
      </div>

      {listError ? (
        <Alert variant="destructive" className="bg-card">
          <AlertTitle>Gagal memuat evaluasi</AlertTitle>
          <AlertDescription>{listError}</AlertDescription>
        </Alert>
      ) : null}

      {!runs && !listError ? (
        <div className="space-y-3" aria-hidden="true">
          <Skeleton className="h-64 w-full rounded-xl" />
        </div>
      ) : null}

      {runs ? (
        <Section
          id="eval-daftar"
          title={`Daftar run (${visible.length})`}
          description="Pilih satu baris untuk melihat laporan lengkapnya."
        >
          {visible.length === 0 ? (
            <p className="text-sm text-muted-foreground">Tidak ada run untuk filter ini.</p>
          ) : (
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Nama</TableHead>
                    <TableHead>Split</TableHead>
                    <TableHead>Config</TableHead>
                    <TableHead className="text-right">F1 strict</TableHead>
                    <TableHead className="text-right">F1 lenient</TableHead>
                    <TableHead className="text-right">Recall</TableHead>
                    <TableHead className="text-right">FPR</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {visible.map((run) => {
                    const active = selected === run.name
                    return (
                      <TableRow
                        key={run.name}
                        className={cn("cursor-pointer", active && "bg-accent")}
                        onClick={() => openRun(run.name)}
                        aria-selected={active}
                      >
                        <TableCell className="font-mono text-xs">
                          <button
                            type="button"
                            onClick={(event) => {
                              event.stopPropagation()
                              openRun(run.name)
                            }}
                            className="text-left underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
                          >
                            {run.name}
                          </button>
                        </TableCell>
                        <TableCell>
                          <SplitBadge split={run.split} />
                        </TableCell>
                        <TableCell className="font-mono text-xs text-muted-foreground">
                          {run.config_name}
                        </TableCell>
                        <TableCell className="text-right font-mono text-xs">
                          {run.strict.f1.toFixed(3)}
                        </TableCell>
                        <TableCell className="text-right font-mono text-xs">
                          {run.lenient.f1.toFixed(3)}
                        </TableCell>
                        <TableCell className="text-right font-mono text-xs">
                          {run.strict.recall.toFixed(3)}
                        </TableCell>
                        <TableCell className="text-right font-mono text-xs">
                          {run.strict.fpr.toFixed(4)}
                        </TableCell>
                      </TableRow>
                    )
                  })}
                </TableBody>
              </Table>
            </div>
          )}
        </Section>
      ) : null}

      {detailLoading ? (
        <div className="space-y-3" aria-hidden="true">
          <Skeleton className="h-28 w-full rounded-xl" />
          <Skeleton className="h-48 w-full rounded-xl" />
        </div>
      ) : null}

      {detailError ? (
        <Alert variant="destructive" className="bg-card">
          <AlertTitle>Gagal memuat run</AlertTitle>
          <AlertDescription>{detailError}</AlertDescription>
        </Alert>
      ) : null}

      {detail ? (
        <>
          <Section
            id="eval-metrik"
            title={`Metrik ${detail.report.name}`}
            description={`split ${detail.report.split} · config ${detail.report.config.name ?? "?"} v${detail.report.config.version}`}
          >
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
              <MetricCard
                label="F1 strict"
                value={detail.report.metrics.strict.f1.toFixed(3)}
                hint={formatInterval(detail.report.metrics.strict.ci.precision)}
              />
              <MetricCard
                label="Precision"
                value={detail.report.metrics.strict.precision.toFixed(3)}
              />
              <MetricCard
                label="Recall"
                value={detail.report.metrics.strict.recall.toFixed(3)}
                hint={formatInterval(detail.report.metrics.strict.ci.recall)}
              />
              <MetricCard
                label="FPR"
                value={detail.report.metrics.strict.fpr.toFixed(4)}
                hint={formatInterval(detail.report.metrics.strict.ci.fpr)}
              />
            </div>
            <p className="mt-2 font-mono text-xs text-muted-foreground">
              TP {detail.report.metrics.strict.tp} · FP {detail.report.metrics.strict.fp} · TN{" "}
              {detail.report.metrics.strict.tn} · FN {detail.report.metrics.strict.fn} · unparseable{" "}
              {detail.report.unparseable}
            </p>
          </Section>

          <Section id="eval-slice" title="Per sumber data">
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Sumber</TableHead>
                    <TableHead className="text-right">Baris</TableHead>
                    <TableHead className="text-right">TP strict</TableHead>
                    <TableHead className="text-right">FP strict</TableHead>
                    <TableHead className="text-right">TP lenient</TableHead>
                    <TableHead className="text-right">FP lenient</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {detail.report.by_slice.map((slice) => (
                    <TableRow key={`${slice.source}-${slice.synthetic}`}>
                      <TableCell className="text-sm">
                        {slice.source}
                        {slice.synthetic ? (
                          <span className="ml-1.5 text-xs text-muted-foreground">(sintetis)</span>
                        ) : null}
                      </TableCell>
                      <TableCell className="text-right font-mono text-xs">{slice.rows}</TableCell>
                      <TableCell className="text-right font-mono text-xs">{slice.strict.tp}</TableCell>
                      <TableCell className="text-right font-mono text-xs">{slice.strict.fp}</TableCell>
                      <TableCell className="text-right font-mono text-xs">{slice.lenient.tp}</TableCell>
                      <TableCell className="text-right font-mono text-xs">{slice.lenient.fp}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          </Section>

          <Section id="eval-fitur" title="Per fitur" description="Kontribusi tiap fitur pada run ini.">
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>ID</TableHead>
                    <TableHead>Nama</TableHead>
                    <TableHead className="text-right">Phishing</TableHead>
                    <TableHead className="text-right">Legit</TableHead>
                    <TableHead className="text-right">Precision</TableHead>
                    <TableHead className="text-right">Coverage</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {detail.report.by_feature.map((row) => (
                    <TableRow key={row.id}>
                      <TableCell className="font-mono text-xs">{row.id}</TableCell>
                      <TableCell className="text-sm">{featureName(row.id)}</TableCell>
                      <TableCell className="text-right font-mono text-xs">{row.phishing}</TableCell>
                      <TableCell className="text-right font-mono text-xs">{row.legit}</TableCell>
                      <TableCell className="text-right font-mono text-xs">
                        {row.precision.toFixed(3)}
                      </TableCell>
                      <TableCell className="text-right font-mono text-xs">
                        {formatPercent(row.coverage, 1)}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          </Section>

          {detail.ablation ? (
            <Section
              id="eval-ablation"
              title="Ablasi"
              description="Selisih metrik saat satu fitur dimatikan."
            >
              <div className="overflow-x-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>ID</TableHead>
                      <TableHead>Nama</TableHead>
                      <TableHead className="text-right">ΔF1</TableHead>
                      <TableHead className="text-right">ΔRecall</TableHead>
                      <TableHead className="text-right">ΔFPR</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {detail.ablation.rows.map((row) => (
                      <TableRow key={row.id}>
                        <TableCell className="font-mono text-xs">{row.id}</TableCell>
                        <TableCell className="text-sm">{featureName(row.id)}</TableCell>
                        <TableCell className="text-right font-mono text-xs">
                          {row.delta_f1.toFixed(3)}
                        </TableCell>
                        <TableCell className="text-right font-mono text-xs">
                          {row.delta_recall.toFixed(3)}
                        </TableCell>
                        <TableCell className="text-right font-mono text-xs">
                          {row.delta_fpr.toFixed(4)}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            </Section>
          ) : null}

          {detail.search ? (
            <Section
              id="eval-search"
              title="Pencarian bobot"
              description={`${detail.search.folds} fold · seed ${detail.search.seed} · ${detail.search.restarts} restart`}
            >
              <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                <div>
                  <dt className="text-xs text-muted-foreground">F1 rata-rata</dt>
                  <dd className="font-mono text-sm">
                    {detail.search.cv_summary.f1_mean.toFixed(4)} ± {detail.search.cv_summary.f1_std.toFixed(4)}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">Recall rata-rata</dt>
                  <dd className="font-mono text-sm">
                    {detail.search.cv_summary.recall_mean.toFixed(4)} ± {detail.search.cv_summary.recall_std.toFixed(4)}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">FPR rata-rata</dt>
                  <dd className="font-mono text-sm">
                    {detail.search.cv_summary.fpr_mean.toFixed(4)} ± {detail.search.cv_summary.fpr_std.toFixed(4)}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">Feasible</dt>
                  <dd className="font-mono text-sm">{detail.search.final.feasible ? "ya" : "tidak"}</dd>
                </div>
              </dl>
            </Section>
          ) : null}

          {detail.errors ? (
            <Section
              id="eval-errors"
              title={`Kesalahan (${detail.errors.length} baris, split tune)`}
              description="Maksimal 200 baris pertama dari errors.csv."
            >
              <div className="overflow-x-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>URL</TableHead>
                      <TableHead>Label</TableHead>
                      <TableHead className="text-right">Skor</TableHead>
                      <TableHead>Fitur</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {errorRows.map((row, index) => (
                      <TableRow key={`${row.url}-${index}`}>
                        <TableCell className="max-w-[22rem] truncate font-mono text-xs" title={row.url}>
                          {row.url}
                        </TableCell>
                        <TableCell className="text-xs">{row.label}</TableCell>
                        <TableCell className="text-right font-mono text-xs">{row.score}</TableCell>
                        <TableCell className="font-mono text-xs text-muted-foreground">
                          {row.features || "—"}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
              {detail.errors.length > 10 ? (
                <button
                  type="button"
                  onClick={() => setShowAllErrors((value) => !value)}
                  className="mt-3 rounded-md border border-border px-3 py-1.5 text-xs font-medium transition-colors hover:bg-accent focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
                >
                  {showAllErrors
                    ? "Tampilkan lebih sedikit"
                    : `Tampilkan semua (${detail.errors.length})`}
                </button>
              ) : null}
            </Section>
          ) : null}
        </>
      ) : null}
    </div>
  )
}
