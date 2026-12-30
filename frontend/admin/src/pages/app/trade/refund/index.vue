<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @operate="handleOperate">
      <template #id="scope: any">
        <span class="refund-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #transactionId="scope: any">
        <button
          v-if="scope.row.transactionId"
          type="button"
          class="refund-link tabular-nums"
          @click="router.push('/trade/finance/payment-transactions')"
        >
          <span>#{{ scope.row.transactionId }}</span>
          <Icon icon="lucide:arrow-up-right" width="12" height="12" class="refund-link__icon" />
        </button>
        <span v-else class="refund-muted">-</span>
      </template>

      <template #amount="scope: any">
        <span class="refund-amount tabular-nums">
          {{ formatCurrency(scope.row.amount, scope.row.currency) }}
        </span>
      </template>

      <template #businessRefId="scope: any">
        <div v-if="scope.row.businessRefId" class="refund-ref">
          <code class="refund-ref__code">{{ scope.row.businessRefId }}</code>
          <button
            type="button"
            class="refund-ref__copy"
            :title="$t('pages.trade.refund.copyRefTitle')"
            @click="copyText(scope.row.businessRefId)"
          >
            <Icon icon="lucide:copy" width="12" height="12" />
          </button>
        </div>
        <span v-else class="refund-muted">—</span>
      </template>
    </ProPage>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { Icon } from "@iconify/vue";
import { ElMessage, ElMessageBox } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";

import { fetchListPaymentRefunds, useUpdatePaymentRefund } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const { mutateAsync: updateRefund } = useUpdatePaymentRefund();
const router = useRouter();
const pageRef = ref();

function formatCurrency(amount: any, currency?: string): string {
  if (amount === null || amount === undefined || amount === "") return "—";
  const num = Number(amount);
  if (!Number.isFinite(num)) return String(amount);
  const symbol = currency === "USD" ? "$" : currency === "EUR" ? "€" : "¥";
  return `${symbol}${(num / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("pages.trade.refund.copyRefSuccess"));
  } catch {
    ElMessage.warning($t("pages.trade.common.copyFailed"));
  }
}

const refundStatusTagTypeMap: Record<
  string,
  "success" | "primary" | "warning" | "danger" | "info"
> = {
  SUCCEEDED: "success",
  PENDING: "warning",
  FAILED: "danger",
  STATUS_UNSPECIFIED: "info",
};

const refundStatusLabelMap = computed<Record<string, string>>(() => ({
  SUCCEEDED: $t("pages.mall.refund.statusLabel.SUCCEEDED"),
  PENDING: $t("pages.mall.refund.statusLabel.PENDING"),
  FAILED: $t("pages.mall.refund.statusLabel.FAILED"),
  STATUS_UNSPECIFIED: $t("pages.mall.refund.statusLabel.STATUS_UNSPECIFIED"),
}));

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.refund.transactionId"),
        field: "transactionId",
        attrs: { placeholder: $t("pages.trade.refund.txIdPlaceholder"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.mall.refund.businessRefId"),
        field: "businessRefId",
        attrs: { placeholder: $t("pages.trade.refund.refIdPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.refund.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: refundStatusLabelMap.value.PENDING, value: "PENDING" },
          { label: refundStatusLabelMap.value.SUCCEEDED, value: "SUCCEEDED" },
          { label: refundStatusLabelMap.value.FAILED, value: "FAILED" },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListPaymentRefunds(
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
        label: $t("pages.mall.refund.id"),
        width: 96,
        align: "center",
        slotName: "id",
      },
      {
        prop: "transactionId",
        label: $t("pages.mall.refund.transactionId"),
        width: 120,
        align: "center",
        slotName: "transactionId",
      },
      {
        prop: "amount",
        label: $t("pages.mall.refund.amount"),
        minWidth: 130,
        align: "right",
        slotName: "amount",
      },
      {
        prop: "status",
        label: $t("pages.mall.refund.status"),
        width: 108,
        align: "center",
        cellType: "tag",
        tagTypeMap: refundStatusTagTypeMap,
        labelMap: refundStatusLabelMap.value,
      },
      {
        prop: "businessRefId",
        label: $t("pages.mall.refund.businessRefId"),
        minWidth: 210,
        slotName: "businessRefId",
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.refund.createdAt"),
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
          {
            name: "approve",
            label: $t("pages.trade.refund.approve"),
            icon: "lucide:check-circle-2",
            attrs: { type: "success" },
            visible: (row: any) => row.status === "PENDING",
          },
          {
            name: "reject",
            label: $t("pages.trade.refund.reject"),
            icon: "lucide:x-circle",
            attrs: { type: "danger" },
            visible: (row: any) => row.status === "PENDING",
          },
        ],
      },
    ],
  },
}));

async function handleOperate(data: { name: string; row: any }) {
  const { name, row } = data;
  if (!row || row.status !== "PENDING") return;

  const target = name === "approve" ? "SUCCEEDED" : name === "reject" ? "FAILED" : null;
  if (!target) return;

  const amountText = formatCurrency(row.amount, row.currency);
  const confirmMsg =
    target === "SUCCEEDED"
      ? $t("pages.trade.refund.approveConfirm", { id: row.id, amount: amountText })
      : $t("pages.trade.refund.rejectConfirm", { id: row.id, amount: amountText });

  try {
    await ElMessageBox.confirm(confirmMsg, $t("common.notification.confirmTitle"), {
      type: target === "SUCCEEDED" ? "success" : "warning",
      confirmButtonText:
        target === "SUCCEEDED"
          ? $t("pages.trade.refund.confirmApprove")
          : $t("pages.trade.refund.confirmReject"),
      cancelButtonText: $t("common.button.cancel"),
    });
  } catch {
    return;
  }

  try {
    await updateRefund({
      id: row.id,
      values: { status: target },
    });
    ElMessage.success(
      target === "SUCCEEDED"
        ? $t("pages.trade.refund.approveSuccess")
        : $t("pages.trade.refund.rejectSuccess")
    );
    pageRef.value?.refresh();
  } catch {
    ElMessage.error($t("common.notification.updateFailed"));
  }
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

.refund-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.refund-link {
  display: inline-flex;
  align-items: center;
  gap: 3px;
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

  &__icon {
    opacity: 0.7;
  }
}

.refund-amount {
  font-size: 13px;
  font-weight: 600;
  color: #fbbf24;
}

.refund-ref {
  display: inline-flex;
  align-items: center;
  gap: 6px;

  &__code {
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

  &__copy {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 3px;
    border: none;
    border-radius: 4px;
    background: transparent;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    transition: all 0.15s ease;

    &:hover {
      color: var(--gowind-primary-text);
      background: rgba(59, 130, 246, 0.1);
    }
  }
}

.refund-muted {
  color: var(--el-text-color-placeholder);
}
</style>
