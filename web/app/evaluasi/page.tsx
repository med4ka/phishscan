import type { Metadata } from "next"
import { EvalClient } from "@/components/eval/eval-client"

export const metadata: Metadata = {
  title: "Evaluasi — phishscan",
  description:
    "Hasil evaluasi per run pada split tune dan test, lengkap dengan interval kepercayaan.",
}

export default function Page() {
  return (
    <div className="space-y-6">
      <header className="max-w-2xl">
        <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">Evaluasi</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Angka per run pada split tune dan test. Pilih satu baris untuk melihat metrik, slice,
          ablasi, dan kesalahannya.
        </p>
      </header>
      <EvalClient />
    </div>
  )
}
