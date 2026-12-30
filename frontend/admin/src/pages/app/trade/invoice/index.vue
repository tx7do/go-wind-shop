<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <template #id="scope: any">
        <span class="inv-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #orderId="scope: any">
        <button
          v-if="scope.row.orderId"
          type="button"
          class="inv-link tabular-nums"
          @click="router.push('/trade/fulfillment/orders')"
        >
          <span>#{{ scope.row.orderId }}</span>
          <Icon icon="lucide:arrow-up-right" width="12" height="12" class="inv-link__icon" />
        </button>
        <span v-else class="inv-muted">-</span>
      </template>

      <template #invoiceNumber="scope: any">
        <div v-if="scope.row.invoiceNumber" class="inv-num">
          <code class="inv-num__code">{{ scope.row.invoiceNumber }}</code>
          <button
            type="button"
            class="inv-num__copy"
            :title="$t('pages.trade.invoice.copyTitle')"
            @click="copyText(scope.row.invoiceNumber)"
          >
            <Icon icon="lucide:copy" width="12" height="12" />
          </button>
        </div>
        <span v-else class="inv-muted">—</span>
      </template>

      <template #invoiceType="scope: any">
        <span v-if="hasInvoiceType(scope.row.invoiceType)" class="inv-type">
          {{ invoiceTypeLabelMap[scope.row.invoiceType] ?? scope.row.invoiceType }}
        </span>
        <span v-else class="inv-muted">—</span>
      </template>

      <template #amount="scope: any">
        <span class="inv-amount tabular-nums">
          {{ formatCurrency(scope.row.amount, scope.row.currency) }}
        </span>
      </template>
    </ProPage>

    <InvoiceDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { useRouter } from "vue-router";
import { Icon } from "@iconify/vue";
import { Plus } from "@element-plus/icons-vue";
import { ElMessage } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import InvoiceDrawer from "./invoice-drawer.vue";

import { fetchListInvoices, useDeleteInvoice } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const { mutateAsync: deleteInvoice } = useDeleteInvoice();
const router = useRouter();

const pageRef = ref();
const drawerRef = ref();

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

function hasInvoiceType(t?: string): boolean {
  return !!t && t !== "INVOICE_TYPE_UNSPECIFIED" && t !== "—";
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("pages.trade.invoice.copySuccess"));
  } catch {
    ElMessage.warning($t("pages.trade.common.copyFailed"));
  }
}

const invoiceTypeLabelMap = computed<Record<string, string>>(() => ({
  INVOICE_TYPE_UNSPECIFIED: $t("pages.mall.invoice.typeLabel.INVOICE_TYPE_UNSPECIFIED"),
  VAT_GENERAL: $t("pages.mall.invoice.typeLabel.VAT_GENERAL"),
  VAT_SPECIAL: $t("pages.mall.invoice.typeLabel.VAT_SPECIAL"),
  ELECTRONIC: $t("pages.mall.invoice.typeLabel.ELECTRONIC"),
}));

const invoiceStatusLabelMap = computed<Record<string, string>>(() => ({
  STATUS_UNSPECIFIED: $t("pages.mall.invoice.statusLabel.STATUS_UNSPECIFIED"),
  PENDING: $t("pages.mall.invoice.statusLabel.PENDING"),
  ISSUED: $t("pages.mall.invoice.statusLabel.ISSUED"),
  CANCELLED: $t("pages.mall.invoice.statusLabel.CANCELLED"),
}));

// @ts-ignore - intentional incomplete record mirroring existing convention
const invoiceStatusTagTypeMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  PENDING: "warning",
  ISSUED: "success",
  CANCELLED: "info",
};

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.invoice.invoiceNumber"),
        field: "invoiceNumber",
        attrs: { placeholder: $t("pages.trade.invoice.searchNumberPlaceholder"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.mall.invoice.orderId"),
        field: "orderId",
        attrs: { placeholder: $t("pages.trade.invoice.searchOrderPlaceholder"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.mall.invoice.buyerName"),
        field: "buyerName",
        attrs: { placeholder: $t("pages.trade.invoice.searchBuyerPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.invoice.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: invoiceStatusLabelMap.value.PENDING, value: "PENDING" },
          { label: invoiceStatusLabelMap.value.ISSUED, value: "ISSUED" },
          { label: invoiceStatusLabelMap.value.CANCELLED, value: "CANCELLED" },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListInvoices(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteInvoice({ id: ids as any });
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
        prop: "orderId",
        label: $t("pages.mall.invoice.orderId"),
        width: 96,
        align: "center",
        slotName: "orderId",
      },
      {
        prop: "invoiceNumber",
        label: $t("pages.mall.invoice.invoiceNumber"),
        minWidth: 185,
        align: "left",
        slotName: "invoiceNumber",
      },
      {
        prop: "invoiceType",
        label: $t("pages.mall.invoice.invoiceType"),
        minWidth: 120,
        align: "center",
        slotName: "invoiceType",
      },
      {
        prop: "status",
        label: $t("pages.mall.invoice.status"),
        width: 96,
        align: "center",
        cellType: "tag",
        tagTypeMap: invoiceStatusTagTypeMap,
        labelMap: invoiceStatusLabelMap.value,
      },
      {
        prop: "buyerName",
        label: $t("pages.mall.invoice.buyerName"),
        minWidth: 130,
        align: "left",
      },
      {
        prop: "amount",
        label: $t("pages.trade.invoice.colAmount"),
        minWidth: 125,
        align: "right",
        slotName: "amount",
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.invoice.createdAt"),
        minWidth: 155,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 170,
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

.inv-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.inv-link {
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

.inv-num {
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

.inv-type {
  font-size: 12.5px;
  color: var(--el-text-color-regular);
}

.inv-amount {
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.inv-muted {
  color: var(--el-text-color-placeholder);
}
</style>
