<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <div class="ls-alert">
      <Icon icon="lucide:triangle-alert" width="15" height="15" class="ls-alert__icon" />
      <span>{{ $t("pages.mall.lowStock.alert") }}</span>
    </div>

    <ProPage ref="pageRef" :config="pageConfig" @operate="handleOperate">
      <template #skuCode="scope: any">
        <code class="ls-code">{{ scope.row.skuCode || "—" }}</code>
      </template>

      <template #productId="scope: any">
        <button
          v-if="scope.row.productId"
          type="button"
          class="ls-product-link"
          @click="router.push(`/mall/products/${scope.row.productId}/edit?step=1`)"
        >
          <span>
            {{ productNameMap.get(Number(scope.row.productId)) || $t("pages.trade.common.productWithId", { id: scope.row.productId }) }}
          </span>
          <Icon icon="lucide:arrow-up-right" width="12" height="12" class="ls-product-link__icon" />
        </button>
        <span v-else class="ls-muted">—</span>
      </template>

      <template #stockQty="scope: any">
        <el-tag
          size="small"
          effect="plain"
          :type="Number(scope.row.stockQty ?? 0) <= 0 ? 'danger' : 'warning'"
          class="tabular-nums"
        >
          {{ Number(scope.row.stockQty ?? 0) <= 0 ? $t("pages.trade.lowStock.outOfStock") : $t("pages.trade.lowStock.lowLevel", { qty: scope.row.stockQty }) }}
        </el-tag>
      </template>
    </ProPage>

    <StockAdjustDrawer ref="stockAdjustRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, onMounted } from "vue";
import { useRouter } from "vue-router";
import { Icon } from "@iconify/vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import StockAdjustDrawer from "@/pages/app/mall/sku/stock-adjust-drawer.vue";

import { fetchListSkus, fetchListProducts } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t, useI18n } from "@/core/i18n";

const router = useRouter();
const { locale } = useI18n();

const pageRef = ref();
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

onMounted(() => {
  loadProducts();
});

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input-number",
        label: $t("pages.mall.lowStock.threshold"),
        field: "stockQty__lte",
        initialValue: 10,
        attrs: { min: 0 },
      },
      {
        type: "select",
        label: $t("pages.mall.sku.productId"),
        field: "productId",
        attrs: { placeholder: $t("pages.trade.common.allProducts"), clearable: true, filterable: true },
        options: productOptions.value,
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      if (
        queryParams.stockQty__lte === undefined ||
        queryParams.stockQty__lte === null ||
        queryParams.stockQty__lte === ""
      ) {
        queryParams.stockQty__lte = 10;
      }
      const result = await fetchListSkus(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    toolbar: [],
    defaultToolbar: ["refresh", "exports", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "skuCode",
        label: $t("pages.mall.sku.skuCode"),
        minWidth: 160,
        align: "left",
        slotName: "skuCode",
      },
      {
        prop: "productId",
        label: $t("pages.mall.sku.productId"),
        minWidth: 200,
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
        prop: "createdAt",
        label: $t("pages.mall.sku.createdAt"),
        minWidth: 155,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 110,
        cellType: "tool",
        buttons: [
          {
            name: "restock",
            label: $t("pages.trade.lowStock.restock"),
            icon: "lucide:package-plus",
            attrs: { type: "primary" },
          },
        ],
      },
    ],
  },
}));

function handleOperate(data: { name: string; row: any }) {
  if (data.name === "restock") {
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

.ls-alert {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 14px;
  padding: 9px 14px;
  border-radius: 8px;
  font-size: 12.5px;
  line-height: 1.4;
  color: #b45309;
  background-color: rgba(245, 158, 11, 0.1);
  border: 1px solid rgba(245, 158, 11, 0.25);

  html.dark & {
    color: #fbbf24;
    background-color: rgba(245, 158, 11, 0.08);
    border-color: rgba(245, 158, 11, 0.22);
  }

  &__icon {
    flex-shrink: 0;
  }
}

.ls-code {
  display: inline-block;
  padding: 2px 7px;
  border-radius: 5px;
  font-size: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--el-text-color-regular);
  background: rgba(148, 163, 184, 0.12);
}

.ls-product-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: none;
  background: transparent;
  padding: 0;
  cursor: pointer;
  font-size: 13px;
  font-weight: 500;
  color: var(--gowind-primary-text);

  &:hover {
    text-decoration: underline;
  }

  &__icon {
    opacity: 0.7;
  }
}

.ls-muted {
  color: var(--el-text-color-placeholder);
}
</style>
