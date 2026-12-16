import type { Metadata } from "next"
import { RulesClient } from "@/components/rules/rules-client"

export const metadata: Metadata = {
  title: "Rules — phishscan",
  description:
    "Bobot fitur, ambang, brand, TLD berisiko, dan kata pancingan yang dipakai engine.",
}

export default function Page() {
  return (
    <div className="space-y-6">
      <header className="max-w-2xl">
        <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">Rules</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Isi konfigurasi yang dipakai engine: ambang, bobot tiap fitur, brand, TLD, dan kata
          pancingan. Semua nilai berasal dari file config, bukan dari kode.
        </p>
      </header>
      <RulesClient />
    </div>
  )
}
