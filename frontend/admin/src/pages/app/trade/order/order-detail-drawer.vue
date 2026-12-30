<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: '760px' } }"
  >
    <div class="space-y-4">
      <!-- 卡片 1：订单概览与金额汇总 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 flex items-center justify-between border-b border-slate-200 pb-2 dark:border-[#243247]"
        >
          <div class="flex items-center gap-2">
            <span class="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400">
              {{ $t("pages.trade.order.overviewTitle") }}
            </span>
            <span class="font-mono text-xs text-slate-400 tabular-nums">#{{ data?.id ?? "-" }}</span>
          </div>
          <ElTag
            v-if="data?.status"
            size="small"
            effect="plain"
            :type="statusTagType(data.status)"
          >
            {{ orderStatusLabelMap[data.status] ?? data.status }}
          </ElTag>
        </div>

        <div class="summary-grid mb-3">
          <div class="summary-stat">
            <span class="summary-stat__label">{{ $t("pages.trade.order.paidAmount") }}</span>
            <span class="summary-stat__val summary-stat__val--primary tabular-nums">
              {{ formatCurrency(data?.totalAmount, data?.currency) }}
            </span>
          </div>
          <div class="summary-stat">
            <span class="summary-stat__label">{{ $t("pages.trade.order.originalAmount") }}</span>
            <span class="summary-stat__val tabular-nums">
              {{ formatCurrency(data?.originalAmount, data?.currency) }}
            </span>
          </div>
          <div class="summary-stat">
            <span class="summary-stat__label">{{ $t("pages.trade.order.discountAmount") }}</span>
            <span
              class="summary-stat__val tabular-nums"
              :class="{ 'summary-stat__val--discount': Number(data?.discountAmount ?? 0) > 0 }"
            >
              {{
                Number(data?.discountAmount ?? 0) > 0
                  ? `-${formatCurrency(data?.discountAmount, data?.currency)}`
                  : "—"
              }}
            </span>
          </div>
        </div>

        <div class="meta-grid">
          <div class="meta-item">
            <span class="meta-item__label">{{ $t("pages.trade.common.buyer") }}</span>
            <span class="meta-item__val tabular-nums">
              {{ data?.userId ? $t("pages.trade.common.userWithId", { id: data.userId }) : "—" }}
            </span>
          </div>
          <div class="meta-item">
            <span class="meta-item__label">{{ $t("pages.trade.order.currency") }}</span>
            <span class="meta-item__val">{{ data?.currency || "CNY" }}</span>
          </div>
          <div class="meta-item">
            <span class="meta-item__label">{{ $t("pages.trade.order.createdAt") }}</span>
            <span class="meta-item__val tabular-nums">
              {{ data?.createdAt ? String(formatDateTime(data.createdAt)).slice(0, 16) : "—" }}
            </span>
          </div>
          <div class="meta-item">
            <span class="meta-item__label">{{ $t("pages.trade.order.updatedAt") }}</span>
            <span class="meta-item__val tabular-nums">
              {{ data?.updatedAt ? String(formatDateTime(data.updatedAt)).slice(0, 16) : "—" }}
            </span>
          </div>
        </div>
      </div>

      <!-- 卡片 2：收货信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
        >
          {{ $t("pages.trade.order.shippingInfo") }}
        </div>

        <div class="meta-grid meta-grid--shipping">
          <div class="meta-item">
            <span class="meta-item__label">{{ $t("pages.trade.order.recipientName") }}</span>
            <span class="meta-item__val">{{ data?.recipientName || "—" }}</span>
          </div>
          <div class="meta-item">
            <span class="meta-item__label">{{ $t("pages.trade.order.recipientPhone") }}</span>
            <span class="meta-item__val tabular-nums">{{ data?.recipientPhone || "—" }}</span>
          </div>
          <div class="meta-item meta-item--full">
            <span class="meta-item__label">{{ $t("pages.trade.order.shippingAddress") }}</span>
            <span class="meta-item__val">{{ data?.shippingAddress || "—" }}</span>
          </div>
        </div>
      </div>

      <!-- 卡片 3：订单项明细（vxe-table，无横向滚动条） -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 flex items-center justify-between border-b border-slate-200 pb-2 dark:border-[#243247]"
        >
          <span class="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400">
            {{ $t("pages.mall.order.orderItemsTitle") }}
          </span>
          <span class="text-xs text-slate-400 tabular-nums">{{ $t("pages.trade.order.itemCount", { count: orderItems.length }) }}</span>
        </div>

        <vxe-table
          :data="orderItems"
          border
          stripe
          size="small"
          :row-config="{ isHover: true, keyField: 'id' }"
        >
          <vxe-column field="id" :title="$t('pages.trade.order.colItemId')" width="84" align="center">
            <template #default="{ row }">
              <span class="text-xs text-slate-400 tabular-nums">#{{ row.id }}</span>
            </template>
          </vxe-column>
          <vxe-column field="skuId" title="SKU ID" width="88" align="center">
            <template #default="{ row }">
              <code class="sku-chip tabular-nums">{{ row.skuId }}</code>
            </template>
          </vxe-column>
          <vxe-column
            field="skuSnapshot"
            :title="$t('pages.trade.order.colSkuSnapshot')"
            min-width="200"
            show-overflow="title"
          >
            <template #default="{ row }">
              <span class="text-xs">{{ formatSnapshot(row.skuSnapshot) }}</span>
            </template>
          </vxe-column>
          <vxe-column field="quantity" :title="$t('pages.trade.order.colQty')" width="68" align="center">
            <template #default="{ row }">
              <span class="tabular-nums">× {{ row.quantity }}</span>
            </template>
          </vxe-column>
          <vxe-column field="unitPrice" :title="$t('pages.trade.order.colUnitPrice')" width="104" align="right">
            <template #default="{ row }">
              <span class="tabular-nums">{{ formatCurrency(row.unitPrice, data?.currency) }}</span>
            </template>
          </vxe-column>
          <vxe-column field="subtotal" :title="$t('pages.trade.order.colSubtotal')" width="104" align="right">
            <template #default="{ row }">
              <span class="font-semibold tabular-nums">
                {{ formatCurrency(row.subtotal, data?.currency) }}
              </span>
            </template>
          </vxe-column>
        </vxe-table>
      </div>
    </div>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="close">{{ $t("common.button.close") }}</ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElButton, ElTag } from "element-plus";

import ProModal from "@/components/Pro/ProModal/index.vue";
import { formatDateTime } from "@/utils";
import { $t } from "@/core/i18n";
import { fetchGetOrder, fetchListOrderItems } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import type { orderservicev1_Order } from "@/api/generated/admin/service/v1";

const visible = ref(false);
const title = ref("");
const data = ref<orderservicev1_Order>();
const orderItems = ref<any[]>([]);

function formatCurrency(v: any, currency?: string): string {
  if (v === null || v === undefined || v === "") return "—";
  const num = Number(v);
  if (!Number.isFinite(num)) return String(v);
  const symbol = currency === "USD" ? "$" : currency === "EUR" ? "€" : "¥";
  return `${symbol}${(num / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

function formatSnapshot(raw: any): string {
  if (raw === null || raw === undefined || raw === "") return "—";
  try {
    const obj = typeof raw === "string" ? JSON.parse(raw) : raw;
    if (obj && typeof obj === "object") {
      return Object.entries(obj)
        .map(([k, v]) => {
          if ((k === "unit_price" || k === "unitPrice" || k === "subtotal") && Number.isFinite(Number(v))) {
            return `${k}: ¥${(Number(v) / 100).toFixed(2)}`;
          }
          return `${k}: ${v}`;
        })
        .join("；");
    }
    return String(raw);
  } catch {
    return String(raw);
  }
}

const orderStatusLabelMap = computed<Record<string, string>>(() => ({
  STATUS_UNSPECIFIED: $t("pages.mall.order.statusLabel.STATUS_UNSPECIFIED"),
  PENDING_PAYMENT: $t("pages.mall.order.statusLabel.PENDING_PAYMENT"),
  PAID: $t("pages.mall.order.statusLabel.PAID"),
  CANCELLED: $t("pages.mall.order.statusLabel.CANCELLED"),
  FULFILLED: $t("pages.mall.order.statusLabel.FULFILLED"),
  CLOSED: $t("pages.mall.order.statusLabel.CLOSED"),
}));

function statusTagType(status?: string): "success" | "primary" | "warning" | "info" {
  switch (status) {
    case "FULFILLED":
      return "success";
    case "PAID":
      return "primary";
    case "PENDING_PAYMENT":
      return "warning";
    default:
      return "info";
  }
}

async function open(id: number | string) {
  title.value = $t("pages.mall.order.detailTitle");
  visible.value = true;
  data.value = await fetchGetOrder({ id: String(id) });
  try {
    const result = await fetchListOrderItems(
      new PaginationQuery({
        paging: { page: 1, pageSize: 100 },
        formValues: { orderId: String(id) },
      })
    );
    orderItems.value = result.items || [];
  } catch {
    orderItems.value = [];
  }
}

function close() {
  visible.value = false;
  data.value = undefined;
  orderItems.value = [];
}

defineExpose({
  open,
});
</script>

<style lang="scss" scoped>
.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.summary-stat {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 12px;
  border-radius: 8px;
  background: var(--el-fill-color-blank);
  border: 1px solid var(--el-border-color-lighter);

  html.dark & {
    background: var(--dark-bg-drawer-input);
    border-color: #243247;
  }

  &__label {
    font-size: 11.5px;
    color: var(--el-text-color-secondary);
  }

  &__val {
    font-size: 17px;
    font-weight: 700;
    color: var(--el-text-color-primary);

    &--primary {
      color: var(--gowind-primary-text);
    }

    &--discount {
      color: #4ade80;
    }
  }
}

.meta-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 16px;

  &--shipping {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

.meta-item {
  display: flex;
  flex-direction: column;
  gap: 2px;

  &--full {
    grid-column: 1 / -1;
  }

  &__label {
    font-size: 11.5px;
    color: var(--el-text-color-secondary);
  }

  &__val {
    font-size: 13px;
    color: var(--el-text-color-primary);
  }
}

.sku-chip {
  padding: 1px 6px;
  border-radius: 4px;
  font-size: 11.5px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-light);

  html.dark & {
    background: var(--dark-bg-drawer-input);
  }
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
}
</style>
