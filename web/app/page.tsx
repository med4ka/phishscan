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
        <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
          Periksa URL
        </h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Analisis heuristik pada teks URL. Tidak ada halaman yang dibuka.
        </p>
      </header>
      <ScanClient />
    </div>
  )
}
