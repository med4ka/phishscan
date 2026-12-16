import Link from "next/link"

// NotFound renders the app-router 404 page.
export default function NotFound() {
  return (
    <section className="mx-auto max-w-lg space-y-4 py-16 text-center">
      <p className="font-mono text-sm text-muted-foreground">404</p>
      <h1 className="text-2xl font-semibold tracking-tight">Halaman tidak ditemukan</h1>
      <p className="text-sm text-muted-foreground">
        Alamat ini tidak ada di phishscan. Kembali ke halaman scan untuk memeriksa URL.
      </p>
      <Link
        href="/"
        className="inline-flex h-9 items-center rounded-md border border-border px-4 text-sm font-medium transition-colors hover:bg-accent focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
      >
        Ke halaman scan
      </Link>
    </section>
  )
}
