"use client";

import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { GitCompareArrows, History, ScanLine } from "lucide-react";
import { ApiError, api } from "@/lib/api";
import type { ConfigSummary, ScanResponse } from "@/lib/types";
import {
  addHistory,
  getHistoryServerSnapshot,
  getHistorySnapshot,
  subscribeHistory,
} from "@/lib/history";
import { labelInfo, withScheme } from "@/lib/format";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { CompareTable, toCompareRow, type CompareRow } from "./compare-table";
import { SignalList } from "./signal-list";
import { UrlAnatomy } from "./url-anatomy";
import { SafetyWarning, VerdictCard } from "./verdict-card";
import { cn } from "@/lib/utils";

const defaultConfig: ConfigSummary = {
  name: "final-v2",
  version: 3,
  frozen: true,
  disabled: [],
  threshold_suspicious: 10,
  threshold_phishing: 20,
  keyword_scope: "host",
};

const compareConfigs = ["baseline-v1", "tuned-v1", "final-v2"];

const examples: Array<{ url: string; note: string }> = [
  { url: "https://www.bca.co.id/", note: "BCA resmi" },
  { url: "https://www.tokopedia.com/", note: "Tokopedia resmi" },
  { url: "https://www.google.com/", note: "Google resmi" },
  { url: "http://bca-verifikasi-akun.xyz/login", note: "BCA palsu, sintetis" },
  { url: "http://tokopedla.com/login", note: "typo Tokopedia, sintetis" },
  { url: "http://google.com@evil.com/login", note: "trik @, sintetis" },
  { url: "http://192.168.1.5/login", note: "host IP" },
  { url: "http://bni-secure-login.top/verifikasi", note: "TLD berisiko, sintetis" },
  { url: "https://shopee-promo-hadiah.cyou/claim", note: "promo palsu, sintetis" },
  { url: "tokopedia.com/login", note: "tanpa skema" },
];

// errorMessage turns any thrown value into a readable Indonesian sentence.
function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message;
  return "Terjadi kesalahan tak terduga. Coba lagi.";
}

// ScanSkeleton is the loading placeholder for the result area.
function ScanSkeleton() {
  return (
    <div className="space-y-3" aria-hidden="true">
      <Skeleton className="h-40 w-full rounded-xl" />
      <Skeleton className="h-36 w-full rounded-xl" />
      <Skeleton className="h-24 w-full rounded-xl" />
    </div>
  );
}

// ScanClient is the interactive scan form, verdict, comparison, and history.
export function ScanClient() {
  const [url, setUrl] = useState("");
  const [config, setConfig] = useState(defaultConfig.name);
  const [configs, setConfigs] = useState<ConfigSummary[]>([]);
  const [data, setData] = useState<ScanResponse | null>(null);
  const [compare, setCompare] = useState<CompareRow[] | null>(null);
  const [loading, setLoading] = useState<"scan" | "compare" | null>(null);
  const [error, setError] = useState<string | null>(null);
  const history = useSyncExternalStore(
    subscribeHistory,
    getHistorySnapshot,
    getHistoryServerSnapshot,
  );
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    let active = true;
    api
      .configs()
      .then((list) => {
        if (active) setConfigs(list);
      })
      .catch(() => {
        // The select falls back to the built-in final-v2 default.
      });
    return () => {
      active = false;
    };
  }, []);

  const current =
    configs.find((item) => item.name === config) ?? { ...defaultConfig, name: config };

  function remember(next: ScanResponse) {
    addHistory({
      url: next.result.url,
      config: next.config.name,
      label: next.result.label,
      score: next.result.score,
      at: Date.now(),
    });
  }

  async function scan(target: string, configName: string) {
    const value = target.trim();
    if (!value) {
      setError("Masukkan URL dulu, lalu tekan Scan.");
      inputRef.current?.focus();
      return;
    }
    setLoading("scan");
    setError(null);
    setCompare(null);
    try {
      const result = await api.scan(value, configName);
      setData(result);
      remember(result);
    } catch (caught) {
      setData(null);
      setError(errorMessage(caught));
    } finally {
      setLoading(null);
    }
  }

  // rescanScheme refills the input with an explicit scheme and scans at once.
  function rescanScheme(scheme: "http" | "https") {
    const target = withScheme(data?.parsed.raw ?? url, scheme);
    setUrl(target);
    void scan(target, config);
  }

  async function runCompare() {    const value = url.trim();
    if (!value) {
      setError("Masukkan URL dulu, lalu bandingkan.");
      inputRef.current?.focus();
      return;
    }
    setLoading("compare");
    setError(null);
    setData(null);
    setCompare(null);
    try {
      const settled = await Promise.allSettled(
        compareConfigs.map((name) => api.scan(value, name)),
      );
      const ok = settled
        .filter((item) => item.status === "fulfilled")
        .map((item) => toCompareRow(item.value));
      const failed = settled.filter((item) => item.status === "rejected");
      if (ok.length === 0) {
        throw failed[0]?.reason ?? new Error("tidak ada config yang berhasil");
      }
      setCompare(ok);
      if (failed.length > 0) {
        setError(
          `${failed.length} config gagal dijalankan: ${errorMessage(failed[0].reason)}`,
        );
      }
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setLoading(null);
    }
  }

  return (
    <div className="space-y-6">
      <section
        aria-labelledby="form-scan"
        className="rounded-xl bg-card px-4 py-5 ring-1 ring-foreground/10 sm:px-5"
      >
        <h2 id="form-scan" className="sr-only">
          Form scan URL
        </h2>
        <form
          className="space-y-3"
          onSubmit={(event) => {
            event.preventDefault();
            void scan(url, config);
          }}
        >
          <div>
            <label
              htmlFor="url"
              className="mb-1.5 block text-[0.7rem] font-medium tracking-[0.14em] text-muted-foreground uppercase"
            >
              URL yang diperiksa
            </label>
            <Input
              ref={inputRef}
              id="url"
              name="url"
              type="text"
              inputMode="url"
              autoComplete="off"
              spellCheck={false}
              placeholder="https://contoh.co.id/login"
              value={url}
              onChange={(event) => setUrl(event.target.value)}
              aria-describedby="url-hint"
              aria-invalid={error ? true : undefined}
              className="h-11 rounded-lg bg-background px-3 font-mono text-sm sm:text-base"
            />
            <p id="url-hint" className="mt-1.5 text-xs text-muted-foreground">
              Teks URL saja; server tidak membuka halaman apa pun.
            </p>
          </div>

          <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
            <div>
              <span
                id="config-label"
                className="mb-1.5 block text-[0.7rem] font-medium tracking-[0.14em] text-muted-foreground uppercase"
              >
                Konfigurasi
              </span>
              <div className="flex items-center gap-2">
                <Select
                  value={config}
                  onValueChange={(value) => setConfig(value ?? defaultConfig.name)}
                >
                  <SelectTrigger
                    aria-labelledby="config-label"
                    className="h-9 w-full min-w-40 bg-background font-mono sm:w-52"
                  >
                    <SelectValue>{(value) => value ?? config}</SelectValue>
                  </SelectTrigger>
                  <SelectContent>
                    {(configs.length > 0 ? configs : [defaultConfig]).map((item) => (
                      <SelectItem key={item.name} value={item.name}>
                        {item.name} · v{item.version}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <span
                  className={cn(
                    "rounded-sm border px-1.5 py-0.5 font-mono text-[0.65rem] tracking-wide uppercase",
                    current.frozen
                      ? "border-border text-muted-foreground"
                      : "border-suspicious/40 bg-suspicious-surface text-suspicious",
                  )}
                >
                  {current.frozen ? "beku" : "user"}
                </span>
              </div>
              <p className="mt-1.5 font-mono text-[0.7rem] text-muted-foreground">
                ambang {current.threshold_suspicious} / {current.threshold_phishing}
              </p>
            </div>

            <div className="flex flex-wrap gap-2 sm:ml-auto">
              <Button type="submit" disabled={loading !== null} className="h-9 px-4">
                <ScanLine data-icon="inline-start" />
                {loading === "scan" ? "Memeriksa…" : "Scan"}
              </Button>
              <Button
                type="button"
                variant="outline"
                disabled={loading !== null}
                onClick={() => void runCompare()}
                className="h-9 px-4"
              >
                <GitCompareArrows data-icon="inline-start" />
                {loading === "compare" ? "Membandingkan…" : "Bandingkan konfigurasi"}
              </Button>
            </div>
          </div>
        </form>

        <div className="mt-4 border-t border-border pt-3">
          <p className="text-[0.7rem] font-medium tracking-[0.14em] text-muted-foreground uppercase">
            Contoh URL
          </p>
          <ul className="mt-2 flex flex-wrap gap-1.5">
            {examples.map((example) => (
              <li key={example.url}>
                <button
                  type="button"
                  title={`${example.url} — ${example.note}`}
                  onClick={() => {
                    setUrl(example.url);
                    void scan(example.url, config);
                  }}
                  className="max-w-[16rem] truncate rounded-md border border-border bg-background px-2 py-1 font-mono text-[0.7rem] text-muted-foreground transition-colors hover:border-foreground/30 hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
                >
                  {example.url.replace(/^https?:\/\//, "")}
                </button>
              </li>
            ))}
          </ul>
        </div>
      </section>

      <SafetyWarning />

      <div aria-live="polite" aria-busy={loading !== null} className="space-y-3">
        {loading ? <ScanSkeleton /> : null}

        {!loading && error ? (
          <Alert variant="destructive" className="bg-card">
            <AlertTitle>Permintaan gagal</AlertTitle>
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        ) : null}

        {!loading && data ? (
          <>
            <VerdictCard
              data={data}
              onRescanScheme={rescanScheme}
              busy={loading !== null}
            />
            <UrlAnatomy parsed={data.parsed} />
            <SignalList findings={data.result.findings} />
          </>
        ) : null}

        {!loading && compare ? <CompareTable rows={compare} /> : null}
      </div>

      <section
        aria-labelledby="riwayat"
        className="rounded-xl bg-card px-4 py-4 ring-1 ring-foreground/10"
      >
        <div className="flex items-center gap-2">
          <History className="size-4 text-muted-foreground" aria-hidden="true" />
          <h2
            id="riwayat"
            className="text-[0.7rem] font-medium tracking-[0.14em] text-muted-foreground uppercase"
          >
            Riwayat terakhir
          </h2>
        </div>
        <p className="mt-1 text-xs text-muted-foreground">
          Tersimpan di peramban ini saja, maksimal 10 scan.
        </p>
        {history.length === 0 ? (
          <p className="mt-3 text-sm text-muted-foreground">Belum ada scan.</p>
        ) : (
          <ul className="mt-2 divide-y divide-border">
            {history.map((entry) => {
              const info = labelInfo(entry.label);
              return (
                <li key={`${entry.url}-${entry.config}-${entry.at}`}>
                  <button
                    type="button"
                    onClick={() => {
                      setUrl(entry.url);
                      setConfig(entry.config);
                      inputRef.current?.focus();
                    }}
                    className="flex w-full items-center gap-3 py-2 text-left hover:bg-muted/40 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
                    title={`Isi form dengan ${entry.url}`}
                  >
                    <span
                      className={cn(
                        "shrink-0 rounded-sm px-1.5 py-0.5 text-[0.65rem]",
                        info.tone === "safe" && "bg-safe-surface text-safe",
                        info.tone === "suspicious" &&
                          "bg-suspicious-surface text-suspicious",
                        info.tone === "phishing" && "bg-phishing-surface text-phishing",
                      )}
                    >
                      {info.text}
                    </span>
                    <span className="min-w-0 flex-1 truncate font-mono text-xs">
                      {entry.url}
                    </span>
                    <span className="shrink-0 font-mono text-[0.7rem] text-muted-foreground">
                      {entry.config} · {entry.score}
                    </span>
                  </button>
                </li>
              );
            })}
          </ul>
        )}
      </section>
    </div>
  );
}
