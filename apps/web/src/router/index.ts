import { createRouter, createWebHistory } from "vue-router"

const WorkbenchShell = () => import("@/shell/WorkbenchShell.vue")
const RuntimeSetupView = () => import("@features/onboarding/components/RuntimeSetupView.vue")
const FocusedRoute = { render: () => null }
const devRoutes = import.meta.env.DEV
  ? [{ path: "/design/:page(.*)*", component: () => import("@features/design-lab/index.vue") }]
  : []
const router = createRouter({
  history: createWebHistory("/"),
  routes: [
    ...devRoutes,
    {
      name: "setup",
      path: "/setup",
      component: RuntimeSetupView,
    },
    {
      path: "/",
      component: WorkbenchShell,
      children: [
        {
          path: "",
          component: FocusedRoute,
        },
        {
          name: "session",
          path: "/sessions/:sessionId",
          component: FocusedRoute,
        },
        {
          name: "error",
          path: "/error",
          component: FocusedRoute,
        },
      ],
    },
  ],
})

export default router
