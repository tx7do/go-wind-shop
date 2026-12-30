<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @operate="handleOperate"
    >
      <template #skuCode="scope: any">
        <code class="sku-code">{{ scope.row.skuCode || "-" }}</code>
      </template>

      <template #id="scope: any">
        <span class="sku-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #productId="scope: any">
        <button
          v-if="scope.row.productId"
          type="button"
          class="sku-product-link"
          @click="goProductSales(scope.row.productId)"
        >
          <span class="sku-product-link__name">
            {{ productNameMap.get(Number(scope.row.productId)) || $t("pages.mall.common.productRef", { id: scope.row.productId }) }}
          </span>
          <Icon icon="lucide:arrow-up-right" width="12" height="12" class="sku-product-link__icon" />
        </button>
        <span v-else class="sku-muted">-</span>
      </template>

      <template #stockQty="scope: any">
        <el-tag
          size="small"
          effect="plain"
          :type="stockTagType(Number(scope.row.stockQty ?? 0))"
          class="tabular-nums"
        >
          {{ stockBadgeText(Number(scope.row.stockQty ?? 0)) }}
        </el-tag>
      </template>
    </ProPage>

    <StockAdjustDrawer ref="stockAdjustRef" @success="handleSuccess" />

    <!-- 新增/编辑抽屉 -->
    <SkuDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, onMounted } from "vue";
import { useRouter } from "vue-router";
import { Icon } from "@iconify/vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import SkuDrawer from "./sku-drawer.vue";
import StockAdjustDrawer from "./stock-adjust-drawer.vue";

import { fetchListSkus, fetchListProducts, useDeleteSku } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t, useI18n } from "@/core/i18n";

const { mutateAsync: deleteSku } = useDeleteSku();
const { locale } = useI18n();
const router = useRouter();

const pageRef = ref();
const drawerRef = ref();
const stockAdjustRef = ref();

const productOptions = ref<{ label: string; value: number }[]>([]);
const productNameMap = ref<Map<number, string>>(new Map());

function getProductName(prod: any): string {
  const translations = Array.isArray(prod?.translations) ? prod.translations : [];
  const matched =
    translations.find((t: any) => t?.languageCode === locale.value) || translations[0];
  return matched?.name || `#${prod.id}`;
}

async function loadProducts() {
  try {
    const resp = await fetchListProducts(
      new PaginationQuery({ paging: { page: 1, pageSize: 500 } })
    );
    const items = (resp.items || []) as any[];
    const map = new Map<number, string>();
    const opts: { label: string; value: number }[] = [];
    items.forEach((p) => {
      const id = Number(p.id);
      const name = getProductName(p);
      map.set(id, name);
      opts.push({ label: `${name} (#${id})`, value: id });
    });
    productNameMap.value = map;
    productOptions.value = opts;
  } catch {
    productNameMap.value = new Map();
    productOptions.value = [];
  }
}

function stockTagType(qty: number): "danger" | "warning" | "success" {
  if (qty <= 0) return "danger";
  if (qty <= 10) return "warning";
  return "success";
}

function stockBadgeText(qty: number): string {
  if (qty <= 0) return $t("pages.mall.sku.outOfStock");
  if (qty <= 10) return $t("pages.mall.sku.lowStockBadge", { qty });
  return String(qty);
}

function goProductSales(productId: number | string) {
  router.push(`/mall/products/${productId}/edit?step=1`);
}

onMounted(() => {
  loadProducts();
});

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.sku.skuCode"),
        field: "skuCode",
        attrs: { placeholder: $t("pages.mall.sku.skuCodePlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.sku.productId"),
        field: "productId",
        attrs: { placeholder: $t("pages.mall.common.allProducts"), clearable: true, filterable: true },
        options: productOptions.value,
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListSkus(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteSku({ id: ids as any });
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: $t("common.button.add"),
        attrs: { type: "primary", plain: false, icon: Plus },
      } as ToolsButton,
    ],
    defaultToolbar: ["refresh", "exports", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "skuCode",
        label: $t("pages.mall.sku.skuCode"),
        minWidth: 165,
        fixed: "left",
        align: "left",
        slotName: "skuCode",
      },
      {
        prop: "productId",
        label: $t("pages.mall.sku.productId"),
        minWidth: 220,
        align: "left",
        slotName: "productId",
      },
      {
        prop: "stockQty",
        label: $t("pages.mall.sku.stockQty"),
        width: 120,
        align: "center",
        slotName: "stockQty",
      },
      {
        prop: "id",
        label: "ID",
        width: 88,
        align: "center",
        slotName: "id",
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.sku.createdAt"),
        minWidth: 160,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 230,
        cellType: "tool",
        buttons: [
          { name: "edit", label: $t("common.button.edit"), icon: "lucide:pen-line" },
          { name: "adjust", label: $t("pages.mall.stockAdjust.button"), icon: "lucide:package-plus" },
          {
            name: "delete",
            label: $t("common.button.delete"),
            icon: "lucide:trash-2",
            attrs: { type: "danger" },
          },
        ],
      },
    ],
  },
}));

function handleAdd() {
  drawerRef.value?.open();
}

function handleEdit(row: any) {
  drawerRef.value?.open(row);
}

function handleOperate(data: { name: string; row: any }) {
  if (data.name === "adjust") {
    stockAdjustRef.value?.open(data.row);
  }
}

function handleSuccess() {
  pageRef.value?.refresh();
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;
}

.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.sku-code {
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--el-text-color-primary);
  background: var(--el-fill-color-light);

  html.dark & {
    background: rgba(255, 255, 255, 0.06);
  }
}

.sku-id {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.sku-product-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 0;
  border: none;
  background: transparent;
  cursor: pointer;
  color: var(--gowind-primary-text);
  font-size: 13px;
  text-align: left;

  &:hover {
    text-decoration: underline;
  }

  &__icon {
    opacity: 0.7;
    flex-shrink: 0;
  }
}

.sku-muted {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}
</style>
