// Label is the verdict assigned by the engine.

export type Label = "safe" | "suspicious" | "phishing"

// Finding is one heuristic feature result from a scan.
export interface Finding {
  id: string
  name: string
  triggered: boolean
  weight: number
  evidence: string
}

// ScanResult is the engine verdict for one URL.
export interface ScanResult {
  url: string
  score: number
  label: Label
  findings: Finding[]
  config_ver: number
}

// ParsedURL is the normalized URL breakdown returned by the server.
export interface ParsedURL {
  raw: string
  scheme: string
  scheme_added: boolean
  userinfo?: string
  host: string
  host_unicode: string
  port?: string
  is_ip_host: boolean
  registered_domain: string
  tld: string
  subdomains: string[]
  path: string
  query?: string
  has_at: boolean
}

// ConfigRef is the config identity echoed by a scan.
export interface ConfigRef {
  name: string
  version: number
  threshold_suspicious: number
  threshold_phishing: number
}

// ScanResponse is the body of POST /api/scan.
export interface ScanResponse {
  result: ScanResult
  parsed: ParsedURL
  config: ConfigRef
}

// ConfigSummary is one row of GET /api/configs.
export interface ConfigSummary {
  name: string
  version: number
  frozen: boolean
  disabled: string[]
  threshold_suspicious: number
  threshold_phishing: number
  keyword_scope: string
}

// Brand is one impersonation target from a config.
export interface Brand {
  name: string
  category: string
  aliases: string[]
  official_domains: string[]
  strict: boolean
}

// EngineConfig is the full scoring config returned by GET /api/configs/{name}.
export interface EngineConfig {
  name?: string
  version: number
  threshold_suspicious: number
  threshold_phishing: number
  keyword_scope: string
  weights: Record<string, number>
  max_subdomains: number
  max_url_length: number
  max_host_hyphens: number
  phishing_keywords: string[]
  risky_tlds: string[]
  blacklist: string[]
  disabled: string[]
  brands?: Brand[]
}

// ConfigDetail is the body of GET /api/configs/{name}.
export interface ConfigDetail {
  name: string
  frozen: boolean
  config: EngineConfig
}

// Interval is a Wilson score interval.
export interface Interval {
  estimate: number
  low: number
  high: number
}

// Metric is a confusion matrix with derived scores.
export interface Metric {
  tp: number
  fp: number
  tn: number
  fn: number
  accuracy: number
  precision: number
  recall: number
  f1: number
  fpr: number
  ci: {
    precision: Interval
    recall: Interval
    fpr: Interval
  }
}

// Counts is a bare confusion matrix used per slice.
export interface Counts {
  tp: number
  fp: number
  tn: number
  fn: number
}

// FeatureStats is one feature's contribution inside an eval report.
export interface FeatureStats {
  id: string
  phishing: number
  legit: number
  precision: number
  coverage: number
}

// SliceRow is the report row for one dataset source.
export interface SliceRow {
  source: string
  synthetic: boolean
  rows: number
  strict: Counts
  lenient: Counts
}

// RunSummary is one row of GET /api/eval/runs.
export interface RunSummary {
  name: string
  split: string
  config_name: string
  dataset_sha256: string
  unparseable: number
  strict: Metric
  lenient: Metric
  has_search: boolean
  has_ablation: boolean
  by_slice: SliceRow[]
}

// EvalReport is the body of GET /api/eval/runs/{name}.
export interface EvalReport {
  name: string
  split: string
  dataset_sha256: string
  config: EngineConfig
  metrics: { strict: Metric; lenient: Metric }
  by_slice: SliceRow[]
  by_feature: FeatureStats[]
  score_hist: { legit: number[]; phishing: number[] }
  unparseable: number
}

// FoldResult is one cross-validation fold from a weight search.
export interface FoldResult {
  fold: number
  train_rows: number
  val_rows: number
  weights: Record<string, number>
  threshold_suspicious: number
  threshold_phishing: number
  f1: number
  recall: number
  fpr: number
}

// WeightRange is the min/max weight seen across folds.
export interface WeightRange {
  id: string
  min: number
  max: number
}

// SearchReport is the body of GET /api/eval/search/{name}.
export interface SearchReport {
  name: string
  dataset: string
  dataset_sha256: string
  seed: number
  max_fpr: number
  folds: number
  restarts: number
  disabled: string[] | null
  tune_rows: number
  cv: FoldResult[]
  cv_summary: {
    f1_mean: number
    f1_std: number
    fpr_mean: number
    fpr_std: number
    recall_mean: number
    recall_std: number
  }
  weight_range: WeightRange[]
  final: {
    baseline: Omit<Metric, "ci">
    tuned: Omit<Metric, "ci">
    weights: Record<string, number>
    threshold_suspicious: number
    threshold_phishing: number
    feasible: boolean
  }
}

// AblationRow is one "feature disabled" delta row.
export interface AblationRow {
  id: string
  metrics: Omit<Metric, "ci">
  delta_f1: number
  delta_fpr: number
  delta_recall: number
}

// AblationReport is the body of GET /api/eval/ablation/{name}.
export interface AblationReport {
  name: string
  dataset_sha256: string
  config: EngineConfig
  full: Omit<Metric, "ci">
  rows: AblationRow[]
}

// ErrorRow is one tune-split misclassification from GET /api/eval/runs/{name}/errors.
export interface ErrorRow {
  url: string
  label: string
  score: number
  features: string
}

// DatasetMeta is the body of GET /api/dataset/meta.
export interface DatasetMeta {
  seed: number
  args: Record<string, string | number>
  dropped: Record<string, number>
  inputs_sha256: Record<string, string>
  counts: Array<{
    label: string
    split: string
    source: string
    synthetic: boolean
    rows: number
  }>
  path_percent: Array<{
    label: string
    split: string
    rows: number
    with_path: number
    percent: number
  }>
}

// TuneResponse is the body of POST /api/eval/tune.
export interface TuneResponse {
  split: string
  config: ConfigRef
  rows: number
  dataset_rows: number
  elapsed_ms: number
  strict: Metric
  lenient: Metric
  by_feature: Array<{
    id: string
    phishing: number
    legit: number
    precision: number
    coverage: number
  }>
  score_hist: { legit: number[]; phishing: number[] }
}
