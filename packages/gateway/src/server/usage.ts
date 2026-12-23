import type { UsageService } from "../domains/usage/index.js"
import type { HttpDeps, HttpRouteTable } from "./router.js"

export type UsageRequestDeps = HttpDeps & {
  usage: UsageService
}

export const usageRoutes = {
  "GET /api/v1/platform/usage": async ({ url, deps }) =>
    deps.usage.query({
      range: url.searchParams.get("range") ?? undefined,
      project: url.searchParams.get("project") ?? undefined,
      provider: url.searchParams.get("provider") ?? undefined,
      costMode: url.searchParams.get("costMode") ?? undefined,
    }),
} satisfies HttpRouteTable<UsageRequestDeps>
