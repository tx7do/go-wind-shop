<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <template #id="scope: any">
        <span class="tr-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #region="scope: any">
        <span class="tr-region">
          <Icon icon="lucide:map-pin" width="13" height="13" class="tr-region__icon" />
          <span>{{ scope.row.region || "—" }}</span>
        </span>
      </template>

      <template #taxRate="scope: any">
        <span class="tr-rate tabular-nums">
          {{ scope.row.taxRate !== null && scope.row.taxRate !== undefined ? `${scope.row.taxRate}%` : "—" }}
        </span>
      </template>

      <template #currency="scope: any">
        <span v-if="scope.row.currency" class="tr-currency">{{ scope.row.currency }}</span>
        <span v-else class="tr-muted">—</span>
      </template>
    </ProPage>

    <TaxRateDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { Icon } from "@iconify/vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import TaxRateDrawer from "./tax-rate-drawer.vue";

import { fetchListTaxRates, useDeleteTaxRate } from "@/api/composables";
import { CURRENCY_OPTIONS } from "@/constants";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const { mutateAsync: deleteTaxRate } = useDeleteTaxRate();

const pageRef = ref();
const drawerRef = ref();

// @ts-ignore - intentional incomplete record mirroring existing convention
const taxRateStatusLabelMap = computed<Record<string, string>>(() => ({
  STATUS_UNSPECIFIED: $t("pages.mall.taxRate.statusLabel.STATUS_UNSPECIFIED"),
  ACTIVE: $t("pages.mall.taxRate.statusLabel.ACTIVE"),
  INACTIVE: $t("pages.mall.taxRate.statusLabel.INACTIVE"),
}));
// @ts-ignore - intentional incomplete record mirroring existing convention
const taxRateStatusTagTypeMap: Record<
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
        label: $t("pages.mall.taxRate.region"),
        field: "region",
        attrs: { placeholder: $t("pages.trade.taxRate.searchRegionPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.taxRate.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: taxRateStatusLabelMap.value.ACTIVE, value: "ACTIVE" },
          { label: taxRateStatusLabelMap.value.INACTIVE, value: "INACTIVE" },
        ],
      },
      {
        type: "select",
        label: $t("pages.mall.taxRate.currency"),
        field: "currency",
        attrs: { placeholder: $t("pages.trade.common.allCurrencies"), clearable: true, filterable: true },
        options: CURRENCY_OPTIONS.map((c) => ({ label: c.label, value: c.value })),
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListTaxRates(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteTaxRate({ id: ids as any });
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: $t("common.button.add"),
        icon: "lucide:plus",
        attrs: { type: "primary", plain: false },
      },
    ],
    defaultToolbar: ["refresh", "exports", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "id",
        label: "ID",
        width: 84,
        align: "center",
        slotName: "id",
      },
      {
        prop: "region",
        label: $t("pages.mall.taxRate.region"),
        minWidth: 160,
        align: "left",
        slotName: "region",
      },
      {
        prop: "taxRate",
        label: $t("pages.trade.taxRate.colTaxRate"),
        width: 110,
        align: "right",
        slotName: "taxRate",
      },
      {
        prop: "currency",
        label: $t("pages.mall.taxRate.currency"),
        width: 100,
        align: "center",
        slotName: "currency",
      },
      {
        prop: "status",
        label: $t("pages.mall.taxRate.status"),
        width: 100,
        align: "center",
        cellType: "tag",
        tagTypeMap: taxRateStatusTagTypeMap,
        labelMap: taxRateStatusLabelMap.value,
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.taxRate.createdAt"),
        minWidth: 155,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 150,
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

.tr-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.tr-region {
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

.tr-rate {
  font-size: 13.5px;
  font-weight: 700;
  color: var(--el-text-color-primary);
}

.tr-currency {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 5px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--el-text-color-regular);
  background: rgba(148, 163, 184, 0.12);
  border: 1px solid rgba(148, 163, 184, 0.18);
}

.tr-muted {
  color: var(--el-text-color-placeholder);
}
</style>
