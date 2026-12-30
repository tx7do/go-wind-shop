<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig">
      <template #id="scope: any">
        <span class="pt-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #orderId="scope: any">
        <button
          v-if="scope.row.orderId"
          type="button"
          class="pt-link tabular-nums"
          @click="router.push('/trade/fulfillment/orders')"
        >
          <span>#{{ scope.row.orderId }}</span>
          <Icon icon="lucide:arrow-up-right" width="12" height="12" class="pt-link__icon" />
        </button>
        <span v-else class="pt-muted">—</span>
      </template>

      <template #userId="scope: any">
        <span class="pt-user tabular-nums">
          {{ scope.row.userId ? $t("pages.trade.common.userWithId", { id: scope.row.userId }) : "—" }}
        </span>
      </template>

      <template #amount="scope: any">
        <span class="pt-amount tabular-nums">
          {{ formatCurrency(scope.row.amount, scope.row.currency) }}
        </span>
      </template>
    </ProPage>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { Icon } from "@iconify/vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";

import { fetchListPaymentTransactions } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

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

const paymentStatusTagTypeMap: Record<
  string,
  "success" | "primary" | "warning" | "danger" | "info"
> = {
  SUCCEEDED: "success",
  PENDING: "warning",
  FAILED: "danger",
  REFUNDED: "info",
  STATUS_UNSPECIFIED: "info",
};

const paymentStatusLabelMap = computed<Record<string, string>>(() => ({
  SUCCEEDED: $t("pages.mall.paymentTransaction.statusLabel.SUCCEEDED"),
  PENDING: $t("pages.mall.paymentTransaction.statusLabel.PENDING"),
  FAILED: $t("pages.mall.paymentTransaction.statusLabel.FAILED"),
  REFUNDED: $t("pages.mall.paymentTransaction.statusLabel.REFUNDED"),
  STATUS_UNSPECIFIED: $t("pages.mall.paymentTransaction.statusLabel.STATUS_UNSPECIFIED"),
}));

const paymentMethodLabelMap = computed<Record<string, string>>(() => ({
  ALIPAY: $t("pages.mall.paymentTransaction.methodLabel.ALIPAY"),
  WECHAT: $t("pages.mall.paymentTransaction.methodLabel.WECHAT"),
  BALANCE: $t("pages.mall.paymentTransaction.methodLabel.BALANCE"),
  CARD: $t("pages.mall.paymentTransaction.methodLabel.CARD"),
  MOCK: $t("pages.mall.paymentTransaction.methodLabel.MOCK"),
}));

const businessTypeLabelMap = computed<Record<string, string>>(() => ({
  BUSINESS_TYPE_CONSUME: $t("pages.mall.paymentTransaction.businessTypeLabel.BUSINESS_TYPE_CONSUME"),
  BUSINESS_TYPE_REFUND: $t("pages.mall.paymentTransaction.businessTypeLabel.BUSINESS_TYPE_REFUND"),
  BUSINESS_TYPE_RECHARGE: $t("pages.mall.paymentTransaction.businessTypeLabel.BUSINESS_TYPE_RECHARGE"),
}));

// @ts-ignore - intentional incomplete record mirroring existing convention
const paymentMethodTagTypeMap: Record<
  string,
  "success" | "primary" | "warning" | "danger" | "info"
> = {
  ALIPAY: "primary",
  WECHAT: "success",
  BALANCE: "warning",
  CARD: "info",
  MOCK: "info",
};

// @ts-ignore - intentional incomplete record mirroring existing convention
const businessTypeTagTypeMap: Record<
  string,
  "success" | "primary" | "warning" | "danger" | "info"
> = {
  BUSINESS_TYPE_CONSUME: "primary",
  BUSINESS_TYPE_REFUND: "warning",
  BUSINESS_TYPE_RECHARGE: "success",
};

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.paymentTransaction.orderId"),
        field: "orderId",
        attrs: { placeholder: $t("pages.trade.paymentTransaction.orderPlaceholder"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.mall.paymentTransaction.userId"),
        field: "userId",
        attrs: { placeholder: $t("pages.trade.paymentTransaction.userPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.paymentTransaction.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: paymentStatusLabelMap.value.SUCCEEDED, value: "SUCCEEDED" },
          { label: paymentStatusLabelMap.value.PENDING, value: "PENDING" },
          { label: paymentStatusLabelMap.value.FAILED, value: "FAILED" },
          { label: paymentStatusLabelMap.value.REFUNDED, value: "REFUNDED" },
        ],
      },
      {
        type: "select",
        label: $t("pages.mall.paymentTransaction.paymentMethod"),
        field: "paymentMethod",
        attrs: { placeholder: $t("pages.trade.common.allMethods"), clearable: true },
        options: [
          { label: paymentMethodLabelMap.value.ALIPAY, value: "ALIPAY" },
          { label: paymentMethodLabelMap.value.WECHAT, value: "WECHAT" },
          { label: paymentMethodLabelMap.value.BALANCE, value: "BALANCE" },
          { label: paymentMethodLabelMap.value.CARD, value: "CARD" },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListPaymentTransactions(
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
        label: $t("pages.mall.paymentTransaction.id"),
        width: 96,
        align: "center",
        slotName: "id",
      },
      {
        prop: "orderId",
        label: $t("pages.mall.paymentTransaction.orderId"),
        width: 108,
        align: "center",
        slotName: "orderId",
      },
      {
        prop: "userId",
        label: $t("pages.trade.common.buyer"),
        width: 108,
        align: "center",
        slotName: "userId",
      },
      {
        prop: "amount",
        label: $t("pages.mall.paymentTransaction.amount"),
        minWidth: 130,
        align: "right",
        slotName: "amount",
      },
      {
        prop: "status",
        label: $t("pages.mall.paymentTransaction.status"),
        width: 104,
        align: "center",
        cellType: "tag",
        tagTypeMap: paymentStatusTagTypeMap,
        labelMap: paymentStatusLabelMap.value,
      },
      {
        prop: "paymentMethod",
        label: $t("pages.mall.paymentTransaction.paymentMethod"),
        width: 112,
        align: "center",
        cellType: "tag",
        tagTypeMap: paymentMethodTagTypeMap,
        labelMap: paymentMethodLabelMap.value,
      },
      {
        prop: "businessType",
        label: $t("pages.mall.paymentTransaction.businessType"),
        width: 108,
        align: "center",
        cellType: "tag",
        tagTypeMap: businessTypeTagTypeMap,
        labelMap: businessTypeLabelMap.value,
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.paymentTransaction.createdAt"),
        minWidth: 155,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
    ],
  },
}));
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

.pt-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.pt-link {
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

.pt-user {
  font-size: 12.5px;
  color: var(--el-text-color-regular);
}

.pt-amount {
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.pt-muted {
  color: var(--el-text-color-placeholder);
}
</style>
