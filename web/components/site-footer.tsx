// SiteFooter is the fixed disclaimer under every page.
export function SiteFooter() {
  return (
    <footer className="border-t border-border/80">
      <div className="mx-auto flex w-full max-w-5xl flex-col gap-1 px-4 py-5 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between sm:px-6">
        <p>Analisis hanya terhadap teks URL; tidak ada halaman yang dibuka.</p>
        <p className="font-mono text-[0.7rem] tracking-wide">
          heuristik deterministik · tanpa jaringan
        </p>
      </div>
    </footer>
  );
}
