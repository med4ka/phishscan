import type { ScanResponse } from "@/lib/types"
import { labelInfo } from "@/lib/format"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"

// CompareRow is one config's verdict for the same URL.
export interface CompareRow {
  config: string
  score: number
  label: string
  triggered: string[]
}

// toCompareRow flattens a scan response into a table row.
export function toCompareRow(data: ScanResponse): CompareRow {
  return {
    config: data.config.name,
    score: data.result.score,
    label: data.result.label,
    triggered: data.result.findings
      .filter((finding) => finding.triggered)
      .map((finding) => finding.id),
  }
}

// CompareTable lists the same URL scored by several configs.
export function CompareTable({ rows }: { rows: CompareRow[] }) {
  return (
    <section
      aria-labelledby="banding"
      className="rounded-xl bg-card px-4 py-4 ring-1 ring-foreground/10"
    >
      <h2
        id="banding"
        className="text-[0.7rem] font-medium tracking-[0.14em] text-muted-foreground uppercase"
      >
        Perbandingan konfigurasi
      </h2>
      <p className="mt-1 text-xs text-muted-foreground">
        URL yang sama dinilai tiga config beku, dijalankan bersamaan.
      </p>
      <Table className="mt-3">
        <TableHeader>
          <TableRow>
            <TableHead>Config</TableHead>
            <TableHead className="text-right">Skor</TableHead>
            <TableHead>Label</TableHead>
            <TableHead>Sinyal terpicu</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.map((row) => (
            <TableRow key={row.config}>
              <TableCell className="font-mono text-xs">{row.config}</TableCell>
              <TableCell className="text-right font-mono text-xs">{row.score}</TableCell>
              <TableCell className="text-xs">
                {labelInfo(row.label as ScanResponse["result"]["label"]).text}
              </TableCell>
              <TableCell className="font-mono text-xs text-muted-foreground">
                {row.triggered.length > 0 ? row.triggered.join(" ") : "—"}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </section>
  )
}
