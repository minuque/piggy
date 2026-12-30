import type { UsageService } from "../domains/usage/index.js"
import type { HttpDeps, HttpRouteTable } from "./router.js"

export type UsageRequestDeps = HttpDeps & {
  usage: UsageService
}

export const usageRoutes = {
  "GET /api/v1/platform/usage": async ({ url, deps }) => {
    await deps.usage.ensurePricingLoaded()
    return deps.usage.query({
      range: url.searchParams.get("range") ?? undefined,
      project: url.searchParams.get("project") ?? undefined,
      provider: url.searchParams.get("provider") ?? undefined,
      costMode: url.searchParams.get("costMode") ?? undefined,
    })
  },

  "GET /api/v1/platform/usage/quotas": async ({ url, deps }) => {
    const raw = url.searchParams.get("refresh")
    const refresh = raw === "1" || raw === "true"
    const provider = url.searchParams.get("provider")?.trim() || undefined
    return deps.usage.getQuotas({ refresh, provider })
  },

  "GET /api/v1/platform/usage/settings": async ({ deps }) => deps.usage.getSettings(),

  "PATCH /api/v1/platform/usage/settings": async (ctx) =>
    ctx.deps.usage.patchSettings(await ctx.json()),
} satisfies HttpRouteTable<UsageRequestDeps>
