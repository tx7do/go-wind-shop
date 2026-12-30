<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <div class="sa-alert">
      <Icon icon="lucide:triangle-alert" width="15" height="15" class="sa-alert__icon" />
      <span>{{ $t("pages.mall.stockAlert.alert") }}</span>
    </div>

    <ProPage ref="pageRef" :config="pageConfig" @edit="handleEdit">
      <template #id="scope: any">
        <span class="sa-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #skuId="scope: any">
        <code v-if="scope.row.skuId" class="sa-sku tabular-nums">#{{ scope.row.skuId }}</code>
        <span v-else class="sa-muted">—</span>
      </template>

      <template #stockQtyAtTrigger="scope: any">
        <span
          class="sa-qty tabular-nums"
          :class="Number(scope.row.stockQtyAtTrigger ?? 0) <= 0 ? 'is-danger' : 'is-warning'"
        >
          {{ scope.row.stockQtyAtTrigger ?? 0 }}
        </span>
      </template>

      <template #threshold="scope: any">
        <span class="sa-threshold tabular-nums">≤ {{ scope.row.threshold ?? 0 }}</span>
      </template>

      <template #action="scope: any">
        <el-button
          link
          :type="scope.row.status === 'RESOLVED' ? 'info' : 'primary'"
          size="small"
          @click="handleEdit(scope.row)"
        >
          <Icon
            :icon="scope.row.status === 'RESOLVED' ? 'lucide:eye' : 'lucide:check-circle-2'"
            width="14"
            height="14"
            class="mr-1"
          />
          {{ scope.row.status === "RESOLVED" ? $t("pages.trade.stockAlert.actionDetail") : $t("pages.trade.stockAlert.actionHandle") }}
        </el-button>
      </template>
    </ProPage>

    <StockAlertDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { Icon } from "@iconify/vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import StockAlertDrawer from "./stock-alert-drawer.vue";

import { fetchListStockAlerts } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const pageRef = ref();
const drawerRef = ref();

const statusLabelMap = computed<Record<string, string>>(() => ({
  OPEN: $t("pages.mall.stockAlert.statusLabel.OPEN"),
  RESOLVED: $t("pages.mall.stockAlert.statusLabel.RESOLVED"),
}));

// @ts-ignore - intentional incomplete record mirroring existing convention
const statusTagTypeMap: Record<string, "success" | "warning" | "info"> = {
  OPEN: "warning",
  RESOLVED: "success",
};

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.stockAlert.skuId"),
        field: "skuId",
        attrs: { placeholder: $t("pages.trade.common.skuIdPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.stockAlert.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: statusLabelMap.value.OPEN, value: "OPEN" },
          { label: statusLabelMap.value.RESOLVED, value: "RESOLVED" },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListStockAlerts(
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
        prop: "id",
        label: "ID",
        width: 80,
        align: "center",
        slotName: "id",
      },
      {
        prop: "skuId",
        label: $t("pages.mall.stockAlert.skuId"),
        width: 112,
        align: "center",
        slotName: "skuId",
      },
      {
        prop: "stockQtyAtTrigger",
        label: $t("pages.mall.stockAlert.stockQtyAtTrigger"),
        width: 120,
        align: "right",
        slotName: "stockQtyAtTrigger",
      },
      {
        prop: "threshold",
        label: $t("pages.mall.stockAlert.threshold"),
        width: 100,
        align: "right",
        slotName: "threshold",
      },
      {
        prop: "status",
        label: $t("pages.mall.stockAlert.status"),
        width: 100,
        align: "center",
        cellType: "tag",
        tagTypeMap: statusTagTypeMap,
        labelMap: statusLabelMap.value,
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.stockAlert.createdAt"),
        minWidth: 155,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 100,
        align: "center",
        slotName: "action",
      },
    ],
  },
}));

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

.sa-alert {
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

.sa-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.sa-sku {
  display: inline-block;
  padding: 2px 7px;
  border-radius: 5px;
  font-size: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--el-text-color-regular);
  background: rgba(148, 163, 184, 0.12);
}

.sa-qty {
  font-size: 13.5px;
  font-weight: 700;

  &.is-danger {
    color: #f43f5e;
  }

  &.is-warning {
    color: #f59e0b;
  }
}

.sa-threshold {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.sa-muted {
  color: var(--el-text-color-placeholder);
}
</style>
