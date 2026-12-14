"use client";

import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { GitCompareArrows, ScanLine } from "lucide-react";
import { ApiError, api } from "@/lib/api";
import type { ConfigSummary, ScanResponse } from "@/lib/types";
import {
  addHistory,
  getHistoryServerSnapshot,
  getHistorySnapshot,
  subscribeHistory,
} from "@/lib/history";
import { withScheme } from "@/lib/format";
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
import { HistoryPanel } from "./history-panel";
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

  async function runCompare() {
    const value = url.trim();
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

  const historyPanel = (
    <HistoryPanel
      history={history}
      onPick={(entry) => {
        setUrl(entry.url);
        setConfig(entry.config);
        inputRef.current?.focus();
      }}
    />
  );

  return (
    <div className="space-y-5">
      <section
        aria-labelledby="form-scan"
        className="rounded-xl border border-border bg-card px-4 py-5 sm:px-5"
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
              className="mb-1.5 block text-xs font-medium tracking-[0.14em] text-muted-foreground uppercase"
            >
              URL yang diperiksa
            </label>
            <div className="flex flex-col gap-2 sm:flex-row">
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
                className="h-12 rounded-lg sm:flex-1 bg-background px-3 font-mono text-sm sm:text-base"
              />
              <Button
                type="submit"
                disabled={loading !== null}
                className="h-12 shrink-0 px-5"
              >
                <ScanLine data-icon="inline-start" />
                {loading === "scan" ? "Memeriksa…" : "Scan"}
              </Button>
            </div>
            <p id="url-hint" className="mt-1.5 text-xs text-muted-foreground">
              Teks URL saja; server tidak membuka halaman apa pun.
            </p>
          </div>

          <div className="flex flex-wrap items-end gap-x-4 gap-y-3">
            <div>
              <span
                id="config-label"
                className="mb-1.5 block text-xs font-medium tracking-[0.14em] text-muted-foreground uppercase"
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
                    "rounded-sm border px-1.5 py-0.5 font-mono text-xs tracking-wide uppercase",
                    current.frozen
                      ? "border-border text-muted-foreground"
                      : "border-suspicious-border bg-suspicious-surface text-suspicious",
                  )}
                >
                  {current.frozen ? "beku" : "user"}
                </span>
              </div>
              <p className="mt-1.5 font-mono text-xs text-muted-foreground">
                ambang {current.threshold_suspicious} / {current.threshold_phishing}
              </p>
            </div>

            <Button
              type="button"
              variant="outline"
              disabled={loading !== null}
              onClick={() => void runCompare()}
              className="h-9 px-4 sm:ml-auto"
            >
              <GitCompareArrows data-icon="inline-start" />
              {loading === "compare" ? "Membandingkan…" : "Bandingkan konfigurasi"}
            </Button>
          </div>
        </form>

        <div className="mt-4 border-t border-border pt-3">
          <p className="text-xs text-muted-foreground">Coba contoh:</p>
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
                  className="max-w-[16rem] truncate rounded-md border border-border bg-background px-2 py-1 font-mono text-xs text-muted-foreground transition-colors hover:border-foreground/30 hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
                >
                  {example.url.replace(/^https?:\/\//, "")}
                </button>
              </li>
            ))}
          </ul>
        </div>
      </section>

      <div aria-live="polite" aria-busy={loading !== null} className="space-y-3">
        {loading ? <ScanSkeleton /> : null}

        {!loading && error ? (
          <Alert variant="destructive" className="bg-card">
            <AlertTitle>Permintaan gagal</AlertTitle>
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        ) : null}

        {!loading && data ? (
          <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1.05fr)_minmax(0,0.95fr)]">
            <div className="fade-rise min-w-0 space-y-4">
              <VerdictCard
                data={data}
                onRescanScheme={rescanScheme}
                busy={loading !== null}
              />
              <SignalList findings={data.result.findings} />
              <SafetyWarning />
            </div>
            <div className="fade-rise min-w-0 space-y-4">
              <UrlAnatomy parsed={data.parsed} />
              {historyPanel}
            </div>
          </div>
        ) : null}

        {!loading && compare ? (
          <div className="fade-rise min-w-0 space-y-4">
            <CompareTable rows={compare} />
          </div>
        ) : null}

        {!loading && !data && !compare ? historyPanel : null}
      </div>
    </div>
  );
}
