import type { Label } from "./types"

// KEY is the localStorage key for the local scan history.
const KEY = "phishscan.history.v1"

// HistoryEntry is one scan kept in this browser only.
export interface HistoryEntry {
  url: string
  config: string
  label: Label
  score: number
  at: number
}

// EMPTY is the stable snapshot used during server rendering.
const EMPTY: HistoryEntry[] = []

// snapshot caches the parsed list so useSyncExternalStore sees a stable value.
let snapshot: HistoryEntry[] | null = null

const listeners = new Set<() => void>()

// loadHistory reads the saved scans, returning [] when storage is unavailable.
export function loadHistory(): HistoryEntry[] {
  try {
    const raw = window.localStorage.getItem(KEY)
    if (!raw) return []
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed.filter(isEntry).slice(0, 10)
  } catch {
    return []
  }
}

// saveHistory keeps at most ten entries, newest first, ignoring storage errors.
export function saveHistory(entries: HistoryEntry[]): void {
  try {
    window.localStorage.setItem(KEY, JSON.stringify(entries.slice(0, 10)))
  } catch {
    // Storage can be blocked or full; the dashboard still works without history.
  }
}

// getHistorySnapshot returns the current list, reading storage once.
export function getHistorySnapshot(): HistoryEntry[] {
  if (snapshot === null) snapshot = loadHistory()
  return snapshot
}

// getHistoryServerSnapshot returns the empty list while rendering on the server.
export function getHistoryServerSnapshot(): HistoryEntry[] {
  return EMPTY
}

// subscribeHistory notifies subscribers when local history changes.
export function subscribeHistory(listener: () => void): () => void {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

// addHistory prepends one scan, dedupes by URL and config, and caps the list.
export function addHistory(entry: HistoryEntry): HistoryEntry[] {
  const kept = [
    entry,
    ...getHistorySnapshot().filter(
      (item) => !(item.url === entry.url && item.config === entry.config),
    ),
  ].slice(0, 10)
  saveHistory(kept)
  snapshot = kept
  for (const listener of listeners) listener()
  return kept
}

// clearHistory empties the saved list and notifies subscribers.
export function clearHistory(): void {
  saveHistory([])
  snapshot = []
  for (const listener of listeners) listener()
}

// isEntry guards against malformed JSON in localStorage.
function isEntry(value: unknown): value is HistoryEntry {
  if (!value || typeof value !== "object") return false
  const entry = value as Record<string, unknown>
  return (
    typeof entry.url === "string" &&
    typeof entry.config === "string" &&
    typeof entry.score === "number" &&
    typeof entry.at === "number" &&
    (entry.label === "safe" ||
      entry.label === "suspicious" ||
      entry.label === "phishing")
  )
}
