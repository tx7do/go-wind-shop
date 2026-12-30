<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <template #id="scope: any">
        <span class="sr-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #region="scope: any">
        <span class="sr-region">
          <Icon icon="lucide:map-pin" width="13" height="13" class="sr-region__icon" />
          <span>{{ scope.row.region || "—" }}</span>
        </span>
      </template>

      <template #baseFee="scope: any">
        <span class="sr-fee tabular-nums">
          {{ formatMoney(scope.row.baseFee, scope.row.currency) }}
        </span>
      </template>

      <template #perUnitFee="scope: any">
        <span class="sr-unit-fee tabular-nums">
          {{ $t("pages.trade.shippingRate.perUnitValue", { amount: formatMoney(scope.row.perUnitFee, scope.row.currency) }) }}
        </span>
      </template>

      <template #currency="scope: any">
        <span v-if="scope.row.currency" class="sr-currency">{{ scope.row.currency }}</span>
        <span v-else class="sr-muted">—</span>
      </template>
    </ProPage>

    <ShippingRateDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { Icon } from "@iconify/vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import ShippingRateDrawer from "./shipping-rate-drawer.vue";

import { fetchListShippingRates, useDeleteShippingRate } from "@/api/composables";
import { CURRENCY_OPTIONS } from "@/constants";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const { mutateAsync: deleteShippingRate } = useDeleteShippingRate();

const pageRef = ref();
const drawerRef = ref();

function formatMoney(fen: any, currency?: string): string {
  const num = Number(fen ?? 0);
  if (!Number.isFinite(num)) return "—";
  const matched = CURRENCY_OPTIONS.find((c) => c.value === currency);
  const symbol = matched?.symbol || "¥";
  return `${symbol}${(num / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

// @ts-ignore - intentional incomplete record mirroring existing convention
const shippingRateStatusLabelMap = computed<Record<string, string>>(() => ({
  STATUS_UNSPECIFIED: $t("pages.mall.shippingRate.statusLabel.STATUS_UNSPECIFIED"),
  ACTIVE: $t("pages.mall.shippingRate.statusLabel.ACTIVE"),
  INACTIVE: $t("pages.mall.shippingRate.statusLabel.INACTIVE"),
}));
// @ts-ignore - intentional incomplete record mirroring existing convention
const shippingRateStatusTagTypeMap: Record<
  string,
  "success" | "primary" | "warning" | "danger" | "info"
> = {
  ACTIVE: "success",
  INACTIVE: "info",
};

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.shippingRate.region"),
        field: "region",
        attrs: { placeholder: $t("pages.trade.shippingRate.searchRegionPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.shippingRate.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: shippingRateStatusLabelMap.value.ACTIVE, value: "ACTIVE" },
          { label: shippingRateStatusLabelMap.value.INACTIVE, value: "INACTIVE" },
        ],
      },
      {
        type: "select",
        label: $t("pages.mall.shippingRate.currency"),
        field: "currency",
        attrs: { placeholder: $t("pages.trade.common.allCurrencies"), clearable: true, filterable: true },
        options: CURRENCY_OPTIONS.map((c) => ({ label: c.label, value: c.value })),
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListShippingRates(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteShippingRate({ id: ids as any });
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
        prop: "id",
        label: "ID",
        width: 80,
        align: "center",
        slotName: "id",
      },
      {
        prop: "region",
        label: $t("pages.mall.shippingRate.region"),
        minWidth: 150,
        align: "left",
        slotName: "region",
      },
      {
        prop: "baseFee",
        label: $t("pages.trade.shippingRate.baseFee"),
        width: 120,
        align: "right",
        slotName: "baseFee",
      },
      {
        prop: "perUnitFee",
        label: $t("pages.trade.shippingRate.perUnitFee"),
        width: 132,
        align: "right",
        slotName: "perUnitFee",
      },
      {
        prop: "currency",
        label: $t("pages.mall.shippingRate.currency"),
        width: 96,
        align: "center",
        slotName: "currency",
      },
      {
        prop: "status",
        label: $t("pages.mall.shippingRate.status"),
        width: 96,
        align: "center",
        cellType: "tag",
        tagTypeMap: shippingRateStatusTagTypeMap,
        labelMap: shippingRateStatusLabelMap.value,
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.shippingRate.createdAt"),
        minWidth: 152,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 145,
        cellType: "tool",
        buttons: [
          { name: "edit", label: $t("common.button.edit"), icon: "lucide:pen-line" },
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

.sr-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.sr-region {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-weight: 500;
  color: var(--el-text-color-primary);

  &__icon {
    color: var(--gowind-primary-text);
    opacity: 0.78;
    flex-shrink: 0;
  }
}

.sr-fee {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.sr-unit-fee {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.sr-currency {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 5px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--el-text-color-regular);
  background: rgba(148, 163, 184, 0.12);
  border: 1px solid rgba(148, 163, 184, 0.18);
}

.sr-muted {
  color: var(--el-text-color-placeholder);
}
</style>
