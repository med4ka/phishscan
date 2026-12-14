import type { Metadata } from "next"
import { ScanClient } from "@/components/scan/scan-client"

export const metadata: Metadata = {
  title: "Scan — phishscan",
  description: "Periksa satu URL dengan heuristik F01–F10 dan lihat alasan tiap sinyal.",
}

export default function Page() {
  return (
    <div className="space-y-6">
      <header className="max-w-2xl">
        <p className="font-mono text-[0.7rem] tracking-[0.18em] text-muted-foreground uppercase">
          Alat ukur 01
        </p>
        <h1 className="mt-1 text-3xl font-semibold tracking-tight sm:text-4xl">
          Periksa satu URL
        </h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Heuristik F01–F10 memberi skor dan label, lalu menjelaskan sinyal mana
          yang terpicu. Semua analisis hanya pada teks URL.
        </p>
      </header>
      <ScanClient />
    </div>
  )
}
