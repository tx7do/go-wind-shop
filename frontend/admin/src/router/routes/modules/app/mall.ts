import type { RouteRecordRaw } from "vue-router";
import { Layout } from "@/layouts";

const mall: RouteRecordRaw[] = [
  {
    path: "/mall",
    name: "MallManagement",
    component: Layout,
    redirect: "/mall/products",
    meta: {
      order: 2,
      icon: "lucide:shopping-bag",
      title: "routes.mall.moduleName",
      keepAlive: true,
      authority: ["sys:platform_admin"],
    },
    children: [
      {
        path: "products",
        name: "MallProductManagement",
        meta: {
          order: 1,
          icon: "lucide:package",
          title: "routes.mall.product",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/mall/product/index.vue"),
      },
      {
        path: "products/create",
        name: "MallProductCreate",
        meta: {
          hideInMenu: true,
          title: "routes.mall.productCreate",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/mall/product/edit.vue"),
      },
      {
        path: "products/:id/edit",
        name: "MallProductEdit",
        meta: {
          hideInMenu: true,
          title: "routes.mall.productEdit",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/mall/product/edit.vue"),
      },
      {
        path: "categories",
        name: "MallCategoryManagement",
        meta: {
          order: 2,
          icon: "lucide:folder-tree",
          title: "routes.mall.category",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/mall/category/index.vue"),
      },
      {
        path: "brands",
        name: "MallBrandManagement",
        meta: {
          order: 3,
          icon: "lucide:award",
          title: "routes.mall.brand",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/mall/brand/index.vue"),
      },
      {
        path: "skus",
        name: "MallSkuManagement",
        meta: {
          order: 4,
          icon: "lucide:barcode",
          title: "routes.mall.sku",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/mall/sku/index.vue"),
      },
      {
        path: "product-attributes",
        name: "MallProductAttributeManagement",
        meta: {
          order: 5,
          icon: "lucide:sliders-horizontal",
          title: "routes.mall.productAttribute",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/mall/product-attribute/index.vue"),
      },
      {
        path: "product-attribute-values",
        name: "MallProductAttributeValueManagement",
        meta: {
          hideInMenu: true,
          title: "routes.mall.productAttributeValue",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/mall/product-attribute-value/index.vue"),
      },
      {
        path: "comments",
        name: "MallCommentManagement",
        meta: {
          order: 6,
          icon: "lucide:message-square-text",
          title: "routes.mall.comment",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/mall/comment/index.vue"),
      },
    ],
  },
];

export default mall;
