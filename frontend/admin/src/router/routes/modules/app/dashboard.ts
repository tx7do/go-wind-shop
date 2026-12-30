import type { RouteRecordRaw } from "vue-router";
import { Layout } from "@/layouts";

const routes: RouteRecordRaw[] = [
  {
    name: "Dashboard",
    path: "/dashboard",
    component: Layout,
    meta: {
      icon: "lucide:layout-dashboard",
      order: 1,
      title: "routes.dashboard.title",
      authority: ["sys:platform_admin", "sys:tenant_manager"],
    },

    children: [
      {
        name: "Analytics",
        path: "/analytics",
        component: () => import("@/pages/app/dashboard/analytics/index.vue"),
        meta: {
          order: 1,
          affixTab: true,
          icon: "lucide:bar-chart-3",
          title: "routes.dashboard.analytics",
          authority: ["sys:platform_admin", "sys:tenant_manager"],
        },
      },
      {
        name: "Workspace",
        path: "/workspace",
        component: () => import("@/pages/app/dashboard/workspace/index.vue"),
        meta: {
          order: 2,
          icon: "lucide:layout-grid",
          title: "routes.dashboard.workspace",
          authority: ["sys:platform_admin", "sys:tenant_manager"],
        },
      },
    ],
  },
];

export default routes;
