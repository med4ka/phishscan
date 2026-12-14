# web — dashboard phishscan

Next.js App Router + TypeScript + Tailwind + shadcn/ui.

```powershell
npm install
npm run dev     # http://localhost:3000
```

Butuh API Go di `http://127.0.0.1:8080`; dari root repo jalankan
`.\scripts\dev.ps1` untuk menyalakan API dan dashboard sekaligus.
`next.config.ts` mem-proxy `/api/:path*` ke `API_URL` (default
`http://127.0.0.1:8080`).

```powershell
npm run lint
npm run build
npm test        # vitest
```

`lib/fixtures/` berisi respons API asli yang dipakai unit test.
