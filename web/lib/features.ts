// FEATURE_NAMES maps engine feature IDs to the Indonesian names the engine reports.
export const FEATURE_NAMES: Record<string, string> = {
  F01: "Host berupa IP address",
  F02: "Ada simbol @ di URL",
  F03: "Subdomain berlebihan",
  F04: "Kata pancingan",
  F05: "Typosquatting brand",
  F06: "Brand di domain tidak resmi",
  F07: "TLD berisiko",
  F08: "Tanpa HTTPS",
  F09: "URL panjang atau host banyak tanda hubung",
  F10: "Domain di blacklist",
}

// featureName returns the display name for a feature ID.
export function featureName(id: string): string {
  return FEATURE_NAMES[id] ?? id
}

// FEATURE_ORDER is the canonical order of feature IDs.
export const FEATURE_ORDER = Object.keys(FEATURE_NAMES)
