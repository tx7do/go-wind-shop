<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @operate="handleOperate">
      <template #id="scope: any">
        <button
          type="button"
          class="order-id-link tabular-nums"
          @click="drawerRef?.open(scope.row.id)"
        >
          #{{ scope.row.id }}
        </button>
      </template>

      <template #userId="scope: any">
        <span class="order-user tabular-nums">
          {{ scope.row.userId ? $t("pages.trade.common.userWithId", { id: scope.row.userId }) : "-" }}
        </span>
      </template>

      <template #totalAmount="scope: any">
        <span class="order-amount order-amount--primary tabular-nums">
          {{ formatCurrency(scope.row.totalAmount, scope.row.currency) }}
        </span>
      </template>

      <template #originalAmount="scope: any">
        <span class="order-amount order-amount--muted tabular-nums">
          {{ formatCurrency(scope.row.originalAmount, scope.row.currency) }}
        </span>
      </template>

      <template #discountAmount="scope: any">
        <span
          v-if="Number(scope.row.discountAmount ?? 0) > 0"
          class="order-amount order-amount--discount tabular-nums"
        >
          -{{ formatCurrency(scope.row.discountAmount, scope.row.currency) }}
        </span>
        <span v-else class="order-muted">—</span>
      </template>
    </ProPage>

    <!-- 订单详情抽屉（只读） -->
    <OrderDetailDrawer ref="drawerRef" @close="handleRefresh" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import OrderDetailDrawer from "./order-detail-drawer.vue";

import { fetchListOrders, useUpdateOrder } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const { mutateAsync: updateOrder } = useUpdateOrder();

const pageRef = ref();
const drawerRef = ref();

function formatCurrency(amount: any, currency?: string): string {
  if (amount === null || amount === undefined || amount === "") return "-";
  const num = Number(amount);
  if (!Number.isFinite(num)) return String(amount);
  const symbol = currency === "USD" ? "$" : currency === "EUR" ? "€" : "¥";
  return `${symbol}${(num / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

const orderStatusTagTypeMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  PENDING_PAYMENT: "warning",
  PAID: "primary",
  CANCELLED: "info",
  FULFILLED: "success",
  CLOSED: "info",
  STATUS_UNSPECIFIED: "info",
};

const orderStatusLabelMap = computed<Record<string, string>>(() => ({
  STATUS_UNSPECIFIED: $t("pages.mall.order.statusLabel.STATUS_UNSPECIFIED"),
  PENDING_PAYMENT: $t("pages.mall.order.statusLabel.PENDING_PAYMENT"),
  PAID: $t("pages.mall.order.statusLabel.PAID"),
  CANCELLED: $t("pages.mall.order.statusLabel.CANCELLED"),
  FULFILLED: $t("pages.mall.order.statusLabel.FULFILLED"),
  CLOSED: $t("pages.mall.order.statusLabel.CLOSED"),
}));

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.order.id"),
        field: "id",
        attrs: { placeholder: $t("pages.trade.order.idPlaceholder"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.mall.order.userId"),
        field: "userId",
        attrs: { placeholder: $t("pages.trade.order.userIdPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.order.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: orderStatusLabelMap.value.PENDING_PAYMENT, value: "PENDING_PAYMENT" },
          { label: orderStatusLabelMap.value.PAID, value: "PAID" },
          { label: orderStatusLabelMap.value.FULFILLED, value: "FULFILLED" },
          { label: orderStatusLabelMap.value.CANCELLED, value: "CANCELLED" },
          { label: orderStatusLabelMap.value.CLOSED, value: "CLOSED" },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListOrders(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    toolbar: [],
    toolbarRight: [],
    defaultToolbar: ["refresh", "exports", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "id",
        label: $t("pages.mall.order.id"),
        width: 100,
        fixed: "left",
        align: "left",
        slotName: "id",
      },
      {
        prop: "userId",
        label: $t("pages.trade.common.buyer"),
        width: 110,
        align: "center",
        slotName: "userId",
      },
      {
        prop: "totalAmount",
        label: $t("pages.mall.order.totalAmount"),
        minWidth: 130,
        align: "right",
        slotName: "totalAmount",
      },
      {
        prop: "originalAmount",
        label: $t("pages.mall.order.originalAmount"),
        minWidth: 120,
        align: "right",
        slotName: "originalAmount",
      },
      {
        prop: "discountAmount",
        label: $t("pages.mall.order.discountAmount"),
        minWidth: 110,
        align: "right",
        slotName: "discountAmount",
      },
      {
        prop: "status",
        label: $t("pages.mall.order.status"),
        width: 110,
        align: "center",
        cellType: "tag",
        tagTypeMap: orderStatusTagTypeMap,
        labelMap: orderStatusLabelMap.value,
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.order.createdAt"),
        minWidth: 155,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 190,
        cellType: "tool",
        buttons: [
          { name: "detail", label: $t("common.button.detail"), icon: "lucide:eye" },
          {
            name: "close",
            label: $t("pages.mall.order.close"),
            icon: "lucide:octagon-x",
            attrs: { type: "danger" },
            visible: (row: any) => row.status === "PAID" || row.status === "FULFILLED",
          },
          {
            name: "cancel",
            label: $t("pages.mall.order.cancel"),
            icon: "lucide:ban",
            attrs: { type: "warning" },
            visible: (row: any) => row.status === "PENDING_PAYMENT",
          },
        ],
      },
    ],
  },
}));

async function handleOperate(data: { name: string; row: any }) {
  const { name, row } = data;

  if (name === "detail") {
    drawerRef.value?.open(row.id);
    return;
  }

  if (name === "close") {
    try {
      await ElMessageBox.confirm($t("pages.mall.order.close"), $t("common.notification.confirmTitle"), {
        type: "warning",
      });
    } catch {
      return;
    }

    try {
      await updateOrder({
        id: row.id,
        values: { status: "CLOSED" },
        expectedStatus: [row.status],
      });
      ElMessage.success($t("common.notification.updateSuccess"));
      pageRef.value?.refresh();
    } catch {
      ElMessage.error($t("common.notification.updateFailed"));
    }
  }

  if (name === "cancel") {
    try {
      await ElMessageBox.confirm($t("pages.mall.order.cancelConfirm"), $t("common.notification.confirmTitle"), {
        type: "warning",
      });
    } catch {
      return;
    }

    try {
      await updateOrder({
        id: row.id,
        values: { status: "CANCELLED" },
        expectedStatus: [row.status],
      });
      ElMessage.success($t("common.notification.updateSuccess"));
      pageRef.value?.refresh();
    } catch {
      ElMessage.error($t("common.notification.updateFailed"));
    }
  }
}

function handleRefresh() {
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

.order-id-link {
  padding: 0;
  border: none;
  background: transparent;
  cursor: pointer;
  font-size: 13px;
  font-weight: 600;
  color: var(--gowind-primary-text);

  &:hover {
    text-decoration: underline;
  }
}

.order-user {
  font-size: 12.5px;
  color: var(--el-text-color-regular);
}

.order-amount {
  font-size: 13px;

  &--primary {
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  &--muted {
    color: var(--el-text-color-secondary);
  }

  &--discount {
    font-weight: 500;
    color: #4ade80;
  }
}

.order-muted {
  color: var(--el-text-color-placeholder);
}
</style>
