import { apiRequest } from "@/shared/lib/api-client"
import type { OverviewData } from "./types"

export async function fetchOverview(signal?: AbortSignal): Promise<OverviewData> {
  return apiRequest<OverviewData>("/api/v1/overview", { signal })
}
