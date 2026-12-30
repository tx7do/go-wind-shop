<template>
  <div class="analytics-page">
    <!-- Row 1: 4 个核心经营 KPI 卡片 -->
    <div class="kpi-grid">
      <div
        v-for="card in metricCards"
        :key="card.key"
        class="kpi-card"
        :class="`kpi-card--${card.tone}`"
      >
        <div class="kpi-card__top">
          <div class="kpi-card__meta">
            <span class="kpi-card__title">{{ card.title }}</span>
            <div class="kpi-card__value">
              <el-skeleton v-if="card.isLoading" :rows="0" animated style="width: 96px" />
              <span v-else class="tabular-nums">{{ card.error ? "—" : card.value }}</span>
            </div>
          </div>
          <div class="kpi-card__icon" :class="`kpi-card__icon--${card.tone}`">
            <Icon :icon="card.icon" width="20" height="20" />
          </div>
        </div>
        <div class="kpi-card__footer">
          <span class="kpi-card__sub">{{ card.subLeft }}</span>
          <span class="kpi-card__badge" :class="`kpi-card__badge--${card.badgeTone || card.tone}`">
            {{ card.subRight }}
          </span>
        </div>
      </div>
    </div>

    <!-- Row 2: 主分析行（成交与订单趋势 + 订单状态分布） -->
    <div class="analysis-row analysis-row--primary">
      <el-card shadow="never" class="panel-card">
        <template #header>
          <div class="panel-header">
            <div class="card-title-block">
              <span class="card-title">订单与成交额趋势</span>
              <span class="card-desc">按日聚合近期订单金额与下单笔数（样本 {{ sampleOrders.length }} 笔）</span>
            </div>
            <el-button link type="primary" @click="router.push('/trade/finance/finance-overview')">
              财务总览
              <Icon icon="lucide:arrow-right" width="14" height="14" class="ml-1" />
            </el-button>
          </div>
        </template>
        <el-skeleton v-if="recentOrdersQuery.isLoading.value" :rows="7" animated />
        <el-alert
          v-else-if="recentOrdersQuery.error.value"
          :title="$t('pages.dashboard.loadError')"
          type="error"
          :closable="false"
          show-icon
        />
        <div v-else-if="orderTrendData.length === 0" class="chart-empty">
          {{ $t("pages.dashboard.noData") }}
        </div>
        <div v-else class="chart-box chart-box--trend">
          <AnalyticsOrderTrendChart :data="orderTrendData" />
        </div>
      </el-card>

      <el-card shadow="never" class="panel-card">
        <template #header>
          <div class="card-title-block">
            <span class="card-title">{{ $t("pages.dashboard.chartOrderStatusTitle") }}</span>
            <span class="card-desc">各履约状态订单占比</span>
          </div>
        </template>
        <el-skeleton v-if="orderStatusQuery.isLoading.value" :rows="7" animated />
        <el-alert
          v-else-if="orderStatusQuery.error.value"
          :title="$t('pages.dashboard.loadError')"
          type="error"
          :closable="false"
          show-icon
        />
        <div v-else-if="orderStatusSlices.length === 0" class="chart-empty">
          {{ $t("pages.dashboard.noData") }}
        </div>
        <div v-else class="chart-box chart-box--donut">
          <AnalyticsOrderStatusChart :data="orderStatusSlices" center-label="全部订单" />
        </div>
      </el-card>
    </div>

    <!-- Row 3: 支付渠道 & 退款状态（等宽双栏） -->
    <div class="analysis-row analysis-row--equal">
      <el-card shadow="never" class="panel-card">
        <template #header>
          <div class="panel-header">
            <div class="card-title-block">
              <span class="card-title">{{ $t("pages.dashboard.chartPaymentMethodTitle") }}</span>
              <span class="card-desc">各支付渠道交易流水分布</span>
            </div>
            <el-button link type="primary" @click="router.push('/trade/finance/payment-transactions')">
              支付流水
              <Icon icon="lucide:arrow-right" width="14" height="14" class="ml-1" />
            </el-button>
          </div>
        </template>
        <el-skeleton v-if="paymentMethodQuery.isLoading.value" :rows="6" animated />
        <el-alert
          v-else-if="paymentMethodQuery.error.value"
          :title="$t('pages.dashboard.loadError')"
          type="error"
          :closable="false"
          show-icon
        />
        <div v-else-if="paymentMethodSlices.length === 0" class="chart-empty">
          {{ $t("pages.dashboard.noData") }}
        </div>
        <div v-else class="chart-box chart-box--channel">
          <AnalyticsPaymentMethodChart :data="paymentMethodSlices" center-label="支付笔数" />
        </div>
      </el-card>

      <el-card shadow="never" class="panel-card">
        <template #header>
          <div class="panel-header">
            <div class="card-title-block">
              <span class="card-title">{{ $t("pages.dashboard.chartRefundStatusTitle") }}</span>
              <span class="card-desc">退款申请当前处理进度</span>
            </div>
            <el-button link type="primary" @click="router.push('/trade/fulfillment/refunds')">
              退款管理
              <Icon icon="lucide:arrow-right" width="14" height="14" class="ml-1" />
            </el-button>
          </div>
        </template>
        <el-skeleton v-if="refundStatusQuery.isLoading.value" :rows="6" animated />
        <el-alert
          v-else-if="refundStatusQuery.error.value"
          :title="$t('pages.dashboard.loadError')"
          type="error"
          :closable="false"
          show-icon
        />
        <div v-else-if="refundStatusSlices.length === 0" class="chart-empty">
          {{ $t("pages.dashboard.noData") }}
        </div>
        <div v-else class="chart-box chart-box--channel">
          <AnalyticsOrderStatusChart :data="refundStatusSlices" center-label="退款单" />
        </div>
      </el-card>
    </div>

    <!-- Row 4: 最近订单 + 经营待办快照 -->
    <div class="analysis-row analysis-row--primary">
      <el-card shadow="never" class="panel-card">
        <template #header>
          <div class="panel-header">
            <div class="card-title-block">
              <span class="card-title">{{ $t("pages.dashboard.recentOrdersTitle") }}</span>
              <span class="card-desc">最新 10 笔订单明细</span>
            </div>
            <el-button link type="primary" @click="router.push('/trade/fulfillment/orders')">
              全部订单
              <Icon icon="lucide:arrow-right" width="14" height="14" class="ml-1" />
            </el-button>
          </div>
        </template>
        <el-skeleton v-if="recentOrdersQuery.isLoading.value" :rows="6" animated />
        <el-alert
          v-else-if="recentOrdersQuery.error.value"
          :title="$t('pages.dashboard.loadError')"
          type="error"
          :closable="false"
          show-icon
        />
        <vxe-table
          v-else
          :data="recentOrders"
          size="small"
          border
          :row-config="{ isHover: true, keyField: 'id' }"
          :empty-text="$t('pages.dashboard.noData')"
        >
          <vxe-column field="id" :title="$t('pages.mall.order.id')" width="96">
            <template #default="{ row }">
              <span class="order-id tabular-nums">#{{ row.id }}</span>
            </template>
          </vxe-column>
          <vxe-column :title="$t('pages.mall.order.status')" width="112" align="center">
            <template #default="{ row }">
              <el-tag
                v-if="row.status && orderStatusLabelMap[row.status]"
                size="small"
                effect="plain"
                round
                :type="orderStatusTagTypeMap[row.status] ?? 'info'"
              >
                {{ orderStatusLabelMap[row.status] }}
              </el-tag>
              <span v-else>-</span>
            </template>
          </vxe-column>
          <vxe-column
            field="totalAmount"
            :title="$t('pages.mall.order.totalAmount')"
            min-width="120"
            align="right"
          >
            <template #default="{ row }">
              <span class="amount-cell tabular-nums">
                {{ formatCurrency(row.totalAmount, row.currency) }}
              </span>
            </template>
          </vxe-column>
          <vxe-column :title="$t('pages.mall.order.createdAt')" min-width="140">
            <template #default="{ row }">
              <span class="time-cell tabular-nums">
                {{ String(formatDateTime(row.createdAt ?? "")).slice(0, 16) }}
              </span>
            </template>
          </vxe-column>
          <vxe-column title="操作" width="76" align="center">
            <template #default>
              <el-button link type="primary" size="small" @click="router.push('/trade/fulfillment/orders')">
                查看
              </el-button>
            </template>
          </vxe-column>
        </vxe-table>
      </el-card>

      <el-card shadow="never" class="panel-card">
        <template #header>
          <div class="card-title-block">
            <span class="card-title">经营待办快照</span>
            <span class="card-desc">快速定位待处理订单、退款与目录管理</span>
          </div>
        </template>
        <div class="todo-list">
          <button
            v-for="item in quickSnapshotItems"
            :key="item.label"
            type="button"
            class="todo-item"
            @click="router.push(item.path)"
          >
            <div class="todo-item__left">
              <span class="todo-item__icon" :class="`todo-item__icon--${item.tone}`">
                <Icon :icon="item.icon" width="16" height="16" />
              </span>
              <div class="todo-item__text">
                <div class="todo-item__label">{{ item.label }}</div>
                <div class="todo-item__desc">{{ item.desc }}</div>
              </div>
            </div>
            <div class="todo-item__right">
              <span class="todo-item__count tabular-nums" :class="`todo-item__count--${item.tone}`">
                {{ item.value }}
              </span>
              <Icon icon="lucide:chevron-right" width="15" height="15" class="todo-item__arrow" />
            </div>
          </button>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed } from "vue";
import { useRouter } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { Icon } from "@iconify/vue";
import { $t } from "@/core/i18n";
import { formatDateTime } from "@/utils/date";
import { PaginationQuery } from "@/core/transport/rest";
import { fetchListPaymentRefunds } from "@/api/composables/payment-refund";

import AnalyticsOrderTrendChart, { type OrderTrendPoint } from "./analytics-order-trend.vue";
import AnalyticsOrderStatusChart from "./analytics-order-status.vue";
import AnalyticsPaymentMethodChart from "./analytics-payment-method.vue";

import {
  fetchCatalogTotals,
  fetchOrderStatusCounts,
  fetchPaymentMethodCounts,
  fetchOrderTotal,
  fetchPaymentTransactionTotal,
  fetchRefundTotal,
  fetchRefundStatusCounts,
  fetchRecentOrders,
  type DistributionEntry,
} from "@/api/composables/analytics";

const router = useRouter();

function formatCurrency(amount: number | string | null | undefined, currency?: string): string {
  if (amount === null || amount === undefined || amount === "") return "-";
  const num = Number(amount);
  if (!Number.isFinite(num)) return String(amount);
  const symbol = currency === "USD" ? "$" : currency === "EUR" ? "€" : "¥";
  return `${symbol}${(num / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

const orderStatusLabelMap: Record<string, string> = {
  STATUS_UNSPECIFIED: $t("pages.mall.order.statusLabel.STATUS_UNSPECIFIED"),
  PENDING_PAYMENT: $t("pages.mall.order.statusLabel.PENDING_PAYMENT"),
  PAID: $t("pages.mall.order.statusLabel.PAID"),
  CANCELLED: $t("pages.mall.order.statusLabel.CANCELLED"),
  FULFILLED: $t("pages.mall.order.statusLabel.FULFILLED"),
  CLOSED: $t("pages.mall.order.statusLabel.CLOSED"),
};

const orderStatusTagTypeMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  PENDING_PAYMENT: "warning",
  PAID: "primary",
  CANCELLED: "info",
  FULFILLED: "success",
  CLOSED: "info",
  STATUS_UNSPECIFIED: "info",
};

const refundStatusLabelMap: Record<string, string> = {
  PENDING: $t("pages.mall.refund.statusLabel.PENDING"),
  SUCCEEDED: $t("pages.mall.refund.statusLabel.SUCCEEDED"),
  FAILED: $t("pages.mall.refund.statusLabel.FAILED"),
};

const refundStatusTagTypeMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  PENDING: "warning",
  SUCCEEDED: "success",
  FAILED: "danger",
};

const paymentMethodLabelMap: Record<string, string> = {
  ALIPAY: $t("pages.mall.paymentTransaction.methodLabel.ALIPAY"),
  WECHAT: $t("pages.mall.paymentTransaction.methodLabel.WECHAT"),
};

const paymentMethodColorMap: Record<string, string> = {
  ALIPAY: "#1677ff",
  WECHAT: "#10b981",
};

// ============================================================
// Queries
// ============================================================
const ordersTotalQuery = useQuery({
  queryKey: ["analytics_orderTotal"],
  queryFn: () => fetchOrderTotal(),
});
const paymentsTotalQuery = useQuery({
  queryKey: ["analytics_paymentTxTotal"],
  queryFn: () => fetchPaymentTransactionTotal(),
});
const refundsTotalQuery = useQuery({
  queryKey: ["analytics_refundTotal"],
  queryFn: () => fetchRefundTotal(),
});
const refundsListQuery = useQuery({
  queryKey: ["analytics_refundsSample"],
  queryFn: () =>
    fetchListPaymentRefunds(
      new PaginationQuery({ paging: { page: 1, pageSize: 100 } })
    ),
});
const catalogTotalsQuery = useQuery({
  queryKey: ["analytics_catalogTotals"],
  queryFn: () => fetchCatalogTotals(),
});
const orderStatusQuery = useQuery({
  queryKey: ["analytics_orderStatusCounts"],
  queryFn: () => fetchOrderStatusCounts(),
});
const paymentMethodQuery = useQuery({
  queryKey: ["analytics_paymentMethodCounts"],
  queryFn: () => fetchPaymentMethodCounts(),
});
const refundStatusQuery = useQuery({
  queryKey: ["analytics_refundStatusCounts"],
  queryFn: () => fetchRefundStatusCounts(),
});
const recentOrdersQuery = useQuery({
  queryKey: ["analytics_recentOrders_100"],
  queryFn: () => fetchRecentOrders(100),
});

// ============================================================
// Derived Metrics
// ============================================================
const sampleOrders = computed(() => (recentOrdersQuery.data.value?.items ?? []) as any[]);
const recentOrders = computed(() => sampleOrders.value.slice(0, 10));

const validOrders = computed(() =>
  sampleOrders.value.filter((o) => o.status === "PAID" || o.status === "FULFILLED")
);

const gmvFen = computed(() =>
  validOrders.value.reduce((sum, o) => sum + Number(o.totalAmount ?? 0), 0)
);

const avgOrderValueFen = computed(() =>
  validOrders.value.length > 0 ? Math.round(gmvFen.value / validOrders.value.length) : 0
);

const succeededRefundFen = computed(() => {
  const items = (refundsListQuery.data.value?.items ?? []) as any[];
  return items
    .filter((r) => r.status === "SUCCEEDED")
    .reduce((sum, r) => sum + Number(r.amount ?? 0), 0);
});

const orderStatusCount = (status: string) =>
  (orderStatusQuery.data.value ?? []).find((e) => e.key === status)?.count ?? 0;

const refundStatusCount = (status: string) =>
  (refundStatusQuery.data.value ?? []).find((e) => e.key === status)?.count ?? 0;

const orderTrendData = computed<OrderTrendPoint[]>(() => {
  const map = new Map<string, { amountFen: number; count: number }>();
  for (const o of sampleOrders.value) {
    const raw = typeof o.createdAt === "string" ? o.createdAt.slice(0, 10) : "";
    if (!raw) continue;
    const prev = map.get(raw) ?? { amountFen: 0, count: 0 };
    prev.amountFen += Number(o.totalAmount ?? 0);
    prev.count += 1;
    map.set(raw, prev);
  }
  return Array.from(map.entries())
    .sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0))
    .map(([date, val]) => ({
      date,
      amountYuan: val.amountFen / 100,
      count: val.count,
    }));
});

const orderStatusSlices = computed(() => {
  const raw = orderStatusQuery.data.value ?? [];
  return raw
    .filter((e: DistributionEntry) => orderStatusLabelMap[e.key] !== undefined && e.count > 0)
    .map((e: DistributionEntry) => ({
      name: orderStatusLabelMap[e.key] ?? e.key,
      value: e.count,
      semantic: orderStatusTagTypeMap[e.key] ?? "info",
    }));
});

const refundStatusSlices = computed(() => {
  const raw = refundStatusQuery.data.value ?? [];
  return raw
    .filter((e: DistributionEntry) => refundStatusLabelMap[e.key] !== undefined && e.count > 0)
    .map((e: DistributionEntry) => ({
      name: refundStatusLabelMap[e.key] ?? e.key,
      value: e.count,
      semantic: refundStatusTagTypeMap[e.key] ?? "info",
    }));
});

const paymentMethodSlices = computed(() => {
  const raw = paymentMethodQuery.data.value ?? [];
  return raw
    .filter((e: DistributionEntry) => paymentMethodLabelMap[e.key] !== undefined && e.count > 0)
    .map((e: DistributionEntry) => ({
      name: paymentMethodLabelMap[e.key] ?? e.key,
      value: e.count,
      color: paymentMethodColorMap[e.key] ?? "#3b82f6",
    }));
});

// ============================================================
// KPI Cards (4 Executive Metrics)
// ============================================================
const metricCards = computed(() => {
  const ordersValue = ordersTotalQuery.data.value ?? 0;
  const refundsValue = refundsTotalQuery.data.value ?? 0;
  const pendingRefunds = refundStatusCount("PENDING");
  const pendingPay = orderStatusCount("PENDING_PAYMENT");
  const toFulfill = orderStatusCount("PAID");
  const fulfilled = orderStatusCount("FULFILLED");
  const catalog = catalogTotalsQuery.data.value;

  return [
    {
      key: "gmv",
      title: "有效成交额 (GMV)",
      icon: "lucide:badge-japanese-yen",
      tone: "primary",
      value: formatCurrency(gmvFen.value, "CNY"),
      subLeft: `有效订单 ${validOrders.value.length} 笔`,
      subRight: `客单价 ${formatCurrency(avgOrderValueFen.value, "CNY")}`,
      badgeTone: "primary",
      isLoading: recentOrdersQuery.isLoading.value,
      error: recentOrdersQuery.error.value,
    },
    {
      key: "orders",
      title: $t("pages.dashboard.metricCardOrdersTitle"),
      icon: "lucide:shopping-bag",
      tone: "success",
      value: ordersValue.toLocaleString(),
      subLeft: `已发货 ${fulfilled} · 待发货 ${toFulfill}`,
      subRight: pendingPay > 0 ? `待支付 ${pendingPay}` : "无待支付",
      badgeTone: pendingPay > 0 ? "warning" : "success",
      isLoading: ordersTotalQuery.isLoading.value,
      error: ordersTotalQuery.error.value,
    },
    {
      key: "refunds",
      title: "退款总额",
      icon: "lucide:rotate-ccw",
      tone: "warning",
      value: formatCurrency(succeededRefundFen.value, "CNY"),
      subLeft: `退款记录共 ${refundsValue} 笔`,
      subRight: pendingRefunds > 0 ? `待处理 ${pendingRefunds}` : "已全部处理",
      badgeTone: pendingRefunds > 0 ? "danger" : "success",
      isLoading: refundsListQuery.isLoading.value || refundsTotalQuery.isLoading.value,
      error: refundsListQuery.error.value || refundsTotalQuery.error.value,
    },
    {
      key: "catalog",
      title: "在售商品",
      icon: "lucide:package",
      tone: "info",
      value: (catalog?.products ?? 0).toLocaleString(),
      subLeft: `品牌 ${catalog?.brands ?? 0} · 分类 ${catalog?.categories ?? 0}`,
      subRight: `流水 ${paymentsTotalQuery.data.value ?? 0} 笔`,
      badgeTone: "info",
      isLoading: catalogTotalsQuery.isLoading.value,
      error: catalogTotalsQuery.error.value,
    },
  ];
});

const quickSnapshotItems = computed(() => [
  {
    label: "待发货订单",
    desc: "已支付等待安排发货",
    value: orderStatusCount("PAID"),
    icon: "lucide:truck",
    tone: "primary",
    path: "/trade/fulfillment/orders",
  },
  {
    label: "待支付订单",
    desc: "尚未完成付款的订单",
    value: orderStatusCount("PENDING_PAYMENT"),
    icon: "lucide:clock",
    tone: "warning",
    path: "/trade/fulfillment/orders",
  },
  {
    label: "待处理退款",
    desc: "需运营审核或打款的退款",
    value: refundStatusCount("PENDING"),
    icon: "lucide:alert-circle",
    tone: "danger",
    path: "/trade/fulfillment/refunds",
  },
  {
    label: "已发货订单",
    desc: "已完成履约的订单",
    value: orderStatusCount("FULFILLED"),
    icon: "lucide:check-circle-2",
    tone: "success",
    path: "/trade/fulfillment/shipment",
  },
  {
    label: "支付流水核对",
    desc: "查看渠道交易明细与状态",
    value: paymentsTotalQuery.data.value ?? 0,
    icon: "lucide:credit-card",
    tone: "info",
    path: "/trade/finance/payment-transactions",
  },
  {
    label: "商品目录管理",
    desc: `共 ${catalogTotalsQuery.data.value?.brands ?? 0} 个品牌 / ${catalogTotalsQuery.data.value?.categories ?? 0} 个分类`,
    value: catalogTotalsQuery.data.value?.products ?? 0,
    icon: "lucide:layers",
    tone: "info",
    path: "/mall/products",
  },
]);
</script>

<style lang="scss" scoped>
.analytics-page {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.tabular-nums {
  font-variant-numeric: tabular-nums;
}

/* ---------- KPI Row ---------- */
.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;

  @media (max-width: 1200px) {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  @media (max-width: 640px) {
    grid-template-columns: 1fr;
  }
}

.kpi-card {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 14px;
  padding: 18px 20px;
  background-color: var(--el-bg-color-overlay);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  transition: border-color 0.2s ease, transform 0.2s ease, box-shadow 0.2s ease;

  &:hover {
    border-color: var(--el-color-primary-light-5);
    box-shadow: 0 6px 18px rgba(15, 23, 42, 0.06);
  }

  html.dark & {
    background-color: var(--el-bg-color);
    border-color: rgba(255, 255, 255, 0.08);

    &:hover {
      border-color: rgba(59, 130, 246, 0.4);
      box-shadow: 0 8px 24px rgba(0, 0, 0, 0.32);
    }
  }

  &__top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }

  &__meta {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 0;
  }

  &__title {
    font-size: 13px;
    font-weight: 500;
    color: var(--el-text-color-secondary);
  }

  &__value {
    font-size: 26px;
    font-weight: 700;
    line-height: 1.15;
    letter-spacing: -0.02em;
    color: var(--el-text-color-primary);
  }

  &__icon {
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: 40px;
    height: 40px;
    border-radius: 10px;

    &--primary {
      color: #3b82f6;
      background-color: rgba(59, 130, 246, 0.12);
    }

    &--success {
      color: #10b981;
      background-color: rgba(16, 185, 129, 0.12);
    }

    &--warning {
      color: #f59e0b;
      background-color: rgba(245, 158, 11, 0.12);
    }

    &--info {
      color: #8b5cf6;
      background-color: rgba(139, 92, 246, 0.12);
    }
  }

  &__footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding-top: 12px;
    border-top: 1px solid var(--el-border-color-lighter);
    font-size: 12px;

    html.dark & {
      border-top-color: rgba(255, 255, 255, 0.06);
    }
  }

  &__sub {
    color: var(--el-text-color-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  &__badge {
    flex-shrink: 0;
    padding: 2px 8px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 500;

    &--primary {
      color: #3b82f6;
      background-color: rgba(59, 130, 246, 0.12);
    }

    &--success {
      color: #10b981;
      background-color: rgba(16, 185, 129, 0.12);
    }

    &--warning {
      color: #f59e0b;
      background-color: rgba(245, 158, 11, 0.12);
    }

    &--danger {
      color: #f43f5e;
      background-color: rgba(244, 63, 94, 0.12);
    }

    &--info {
      color: var(--el-text-color-regular);
      background-color: rgba(148, 163, 184, 0.14);
    }
  }
}

/* ---------- Analysis Grid Rows ---------- */
.analysis-row {
  display: grid;
  gap: 16px;

  &--primary {
    grid-template-columns: minmax(0, 1.85fr) minmax(300px, 1fr);

    @media (max-width: 1120px) {
      grid-template-columns: 1fr;
    }
  }

  &--equal {
    grid-template-columns: repeat(2, minmax(0, 1fr));

    @media (max-width: 960px) {
      grid-template-columns: 1fr;
    }
  }
}

.panel-card {
  border-radius: 12px;
  border: 1px solid var(--el-border-color-lighter);
  min-width: 0;

  html.dark & {
    background-color: var(--el-bg-color);
    border-color: rgba(255, 255, 255, 0.08);
  }

  :deep(.el-card__header) {
    padding: 16px 20px;
    border-bottom: 1px solid var(--el-border-color-lighter);

    html.dark & {
      border-bottom-color: rgba(255, 255, 255, 0.06);
    }
  }

  :deep(.el-card__body) {
    padding: 16px 20px;
  }
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.card-title-block {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.card-desc {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.chart-box {
  width: 100%;

  &--trend,
  &--donut {
    height: 300px;
  }

  &--channel {
    height: 260px;
  }
}

.chart-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 260px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

/* ---------- Recent Orders Table ---------- */
.order-id {
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.amount-cell {
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.time-cell {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

/* ---------- Quick Snapshot / Todo List ---------- */
.todo-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.todo-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  padding: 11px 14px;
  text-align: left;
  background-color: var(--el-fill-color-blank);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  cursor: pointer;
  transition: border-color 0.2s ease, background-color 0.2s ease, transform 0.15s ease;

  html.dark & {
    background-color: rgba(255, 255, 255, 0.025);
    border-color: rgba(255, 255, 255, 0.06);
  }

  &:hover {
    border-color: var(--el-color-primary-light-5);
    background-color: var(--el-color-primary-light-9);

    html.dark & {
      border-color: rgba(59, 130, 246, 0.35);
      background-color: rgba(59, 130, 246, 0.08);
    }

    .todo-item__arrow {
      transform: translateX(2px);
      color: var(--gowind-primary-text);
    }
  }

  &__left {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }

  &__icon {
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: 34px;
    height: 34px;
    border-radius: 8px;

    &--primary {
      color: #3b82f6;
      background-color: rgba(59, 130, 246, 0.12);
    }

    &--success {
      color: #10b981;
      background-color: rgba(16, 185, 129, 0.12);
    }

    &--warning {
      color: #f59e0b;
      background-color: rgba(245, 158, 11, 0.12);
    }

    &--danger {
      color: #f43f5e;
      background-color: rgba(244, 63, 94, 0.12);
    }

    &--info {
      color: #8b5cf6;
      background-color: rgba(139, 92, 246, 0.12);
    }
  }

  &__text {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }

  &__label {
    font-size: 13px;
    font-weight: 500;
    color: var(--el-text-color-primary);
  }

  &__desc {
    font-size: 11px;
    color: var(--el-text-color-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  &__right {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-shrink: 0;
  }

  &__count {
    font-size: 16px;
    font-weight: 700;

    &--primary {
      color: #3b82f6;
    }

    &--success {
      color: #10b981;
    }

    &--warning {
      color: #f59e0b;
    }

    &--danger {
      color: #f43f5e;
    }

    &--info {
      color: var(--el-text-color-primary);
    }
  }

  &__arrow {
    color: var(--el-text-color-placeholder);
    transition: transform 0.2s ease, color 0.2s ease;
  }
}
</style>
