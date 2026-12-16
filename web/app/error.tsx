"use client"

import { CircleAlert } from "lucide-react"
import { Button } from "@/components/ui/button"

// Error renders the app-router fallback when a page throws during render.
export default function Error({
  reset,
}: {
  error: Error & { digest?: string }
  reset: () => void
}) {
  return (
    <section className="mx-auto max-w-lg space-y-4 py-16 text-center">
      <CircleAlert className="mx-auto size-8 text-phishing" aria-hidden="true" />
      <h1 className="text-2xl font-semibold tracking-tight">Terjadi kesalahan</h1>
      <p className="text-sm text-muted-foreground">
        Halaman ini gagal ditampilkan. Coba muat ulang; kalau masih gagal, periksa apakah server
        API berjalan.
      </p>
      <Button type="button" variant="outline" onClick={reset}>
        Coba lagi
      </Button>
    </section>
  )
}
