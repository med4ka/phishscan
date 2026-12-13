# phishscan

Detektor phishing berbasis heuristik URL. Engine murni (tanpa jaringan) di
`engine/`, dites lewat unit test, dan dipakai bersama oleh CLI, API, dan dashboard.

## Struktur

```
engine/    # parser URL + (nanti) fitur F01-F10 dan scorer
cmd/cli/   # CLI: phishscan parse <url>
server/    # HTTP API (belum diisi)
web/       # dashboard Next.js (belum diisi)
data/      # dataset, brands.json, tld_risky.json
docs/      # plan.md, design.md, rules.md, progress.md
```

## Build

```sh
go build ./...
```

## Test

```sh
go test ./...
go test -race ./...
```

## Jalankan CLI

```sh
go run ./cmd/cli parse "http://google.com@evil.com"
```

Mencetak `engine.ParsedURL` sebagai JSON ber-indent. Field penting:

- `host` — punycode, lowercase, tanpa trailing dot
- `host_unicode` — bentuk yang bisa dibaca manusia
- `is_ip_host` — true untuk host IPv4/IPv6 literal
- `registered_domain` / `tld` — dari public suffix list; `tld` adalah public
  suffix (mis. `co.id`, `xyz`), kosong untuk IP atau `localhost`
- `subdomains` — label di kiri registered domain, urut kiri ke kanan
- `has_at` — true bila ada userinfo / `@` sebelum host
- `scheme_added` — true bila skema `http://` disintesis oleh parser

Contoh:

```sh
$ go run ./cmd/cli parse "http://google.com@evil.com"
{
  "raw": "http://google.com@evil.com",
  "scheme": "http",
  "scheme_added": false,
  "userinfo": "google.com",
  "host": "evil.com",
  "host_unicode": "evil.com",
  "is_ip_host": false,
  "registered_domain": "evil.com",
  "tld": "com",
  "subdomains": null,
  "path": "",
  "has_at": true
}
```
