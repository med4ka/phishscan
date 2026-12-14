import type {
  AblationReport,
  ConfigDetail,
  ConfigSummary,
  DatasetMeta,
  ErrorRow,
  EvalReport,
  RunSummary,
  ScanResponse,
  SearchReport,
  TuneResponse,
} from "./types"

// ApiError is a failed API call with an HTTP status (0 when unreachable).
export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.name = "ApiError"
    this.status = status
  }
}

// request calls one API path with a 10 second timeout and unwraps server errors.
async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, {
      ...init,
      headers: { "Content-Type": "application/json", ...init?.headers },
      signal: AbortSignal.timeout(10_000),
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === "TimeoutError") {
      throw new ApiError(0, "Server API tidak menjawab dalam 10 detik.")
    }
    throw new ApiError(0, "Server API tidak terjangkau, jalankan scripts/dev.ps1.")
  }

  const body = await response.json().catch(() => null)
  if (!response.ok) {
    const message =
      body && typeof body === "object" && "error" in body
        ? String((body as { error: unknown }).error)
        : `Permintaan gagal (HTTP ${response.status}).`
    throw new ApiError(response.status, message)
  }
  return body as T
}

// api is the typed client for every dashboard endpoint.
export const api = {
  scan: (url: string, config: string) =>
    request<ScanResponse>("/api/scan", {
      method: "POST",
      body: JSON.stringify({ url, config }),
    }),
  configs: () => request<ConfigSummary[]>("/api/configs"),
  config: (name: string) =>
    request<ConfigDetail>(`/api/configs/${encodeURIComponent(name)}`),
  evalRuns: () => request<RunSummary[]>("/api/eval/runs"),
  evalRun: (name: string) =>
    request<EvalReport>(`/api/eval/runs/${encodeURIComponent(name)}`),
  evalErrors: (name: string) =>
    request<ErrorRow[]>(`/api/eval/runs/${encodeURIComponent(name)}/errors`),
  evalSearch: (name: string) =>
    request<SearchReport>(`/api/eval/search/${encodeURIComponent(name)}`),
  evalAblation: (name: string) =>
    request<AblationReport>(`/api/eval/ablation/${encodeURIComponent(name)}`),
  datasetMeta: () => request<DatasetMeta>("/api/dataset/meta"),
  tune: (config: string) =>
    request<TuneResponse>("/api/eval/tune", {
      method: "POST",
      body: JSON.stringify({ config }),
    }),
}
