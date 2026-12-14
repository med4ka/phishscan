"use client";

import { History, Trash2 } from "lucide-react";
import { clearHistory, type HistoryEntry } from "@/lib/history";
import { TONES, labelInfo } from "@/lib/format";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

// HistoryPanel lists recent local scans and can empty them.
export function HistoryPanel({
  history,
  onPick,
}: {
  history: HistoryEntry[];
  onPick: (entry: HistoryEntry) => void;
}) {
  return (
    <section
      aria-labelledby="riwayat"
      className="rounded-xl border border-border bg-card px-4 py-4"
    >
      <div className="flex items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <History className="size-4 text-muted-foreground" aria-hidden="true" />
          <h2
            id="riwayat"
            className="text-xs font-medium tracking-[0.14em] text-muted-foreground uppercase"
          >
            Riwayat terakhir
          </h2>
        </div>
        {history.length > 0 ? (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => clearHistory()}
            className="h-7 px-2 text-xs text-muted-foreground"
          >
            <Trash2 data-icon="inline-start" className="size-3.5" />
            Hapus riwayat
          </Button>
        ) : null}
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
            const tone = TONES[info.tone];
            return (
              <li key={`${entry.url}-${entry.config}-${entry.at}`}>
                <button
                  type="button"
                  onClick={() => onPick(entry)}
                  className="flex w-full items-center gap-3 py-2 text-left transition-colors hover:bg-muted/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
                  title={entry.url}
                >
                  <span
                    className={cn(
                      "shrink-0 rounded-sm border px-1.5 py-0.5 text-xs font-medium",
                      tone.text,
                      tone.surface,
                      tone.border,
                    )}
                  >
                    {info.text}
                  </span>
                  <span className="min-w-0 flex-1 truncate font-mono text-xs">
                    {entry.url}
                  </span>
                  <span className="shrink-0 font-mono text-xs text-muted-foreground">
                    {entry.config} · {entry.score}
                  </span>
                </button>
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
