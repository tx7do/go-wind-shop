<template>
  <div class="finance-page">
    <!-- 顶部提示与操作栏 -->
    <div class="finance-topbar">
      <div class="mock-banner">
        <Icon icon="lucide:triangle-alert" width="15" height="15" class="mock-banner__icon" />
        <span>{{ $t("pages.mall.financeOverview.disclaimer") }}</span>
      </div>
      <div class="finance-topbar__actions">
        <el-button :loading="isRefreshing" @click="handleRefresh">
          <Icon icon="lucide:refresh-cw" width="14" height="14" class="mr-1.5" />
          {{ $t("common.button.refresh") }}
        </el-button>
        <el-button type="primary" :loading="exporting" @click="handleExportOrders">
          <Icon icon="lucide:download" width="14" height="14" class="mr-1.5" />
          {{ $t("pages.mall.financeOverview.exportOrders") }}
        </el-button>
      </div>
    </div>

    <!-- Row 1: 4 个核心财务 KPI 卡片 -->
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
              <el-skeleton v-if="card.isLoading" :rows="0" animated style="width: 112px" />
              <span v-else class="tabular-nums">{{ card.error ? "—" : card.value }}</span>
            </div>
          </div>
          <div class="kpi-card__icon" :class="`kpi-card__icon--${card.tone}`">
            <Icon :icon="card.icon" width="20" height="20" />
          </div>
        </div>
        <div class="kpi-card__footer">
          <span class="kpi-card__sub">{{ card.subLeft }}</span>
          <span class="kpi-card__badge" :class="`kpi-card__badge--${card.badgeTone}`">
            {{ card.subRight }}
          </span>
        </div>
      </div>
    </div>

    <!-- Row 2: 主图表行（趋势 2fr + 分布 1fr） -->
    <div class="analysis-row analysis-row--primary">
      <el-card shadow="never" class="panel-card">
        <template #header>
          <div class="panel-header">
            <div class="card-title-block">
              <span class="card-title">{{ $t("pages.trade.financeOverview.trendTitle") }}</span>
              <span class="card-desc">
                {{ $t("pages.trade.financeOverview.trendDesc", { txCount: txItems.length, refundCount: refundItems.length }) }}
              </span>
            </div>
            <el-button link type="primary" @click="router.push('/trade/finance/payment-transactions')">
              {{ $t("pages.trade.financeOverview.paymentTransactions") }}
              <Icon icon="lucide:arrow-right" width="14" height="14" class="ml-1" />
            </el-button>
          </div>
        </template>
        <el-skeleton v-if="txQuery.isLoading.value" :rows="7" animated />
        <el-alert
          v-else-if="txQuery.error.value"
          :title="$t('pages.dashboard.loadError')"
          type="error"
          :closable="false"
          show-icon
        />
        <div v-else-if="combinedTrend.length === 0" class="chart-empty">
          {{ $t("pages.dashboard.noData") }}
        </div>
        <div v-else class="chart-box">
          <FinanceTrendChart :data="combinedTrend" :currency-symbol="currencySymbol" />
        </div>
      </el-card>

      <el-card shadow="never" class="panel-card">
        <template #header>
          <div class="panel-header">
            <div class="card-title-block">
              <span class="card-title">
                {{ distributionMode === "method" ? $t("pages.trade.financeOverview.distMethodTitle") : $t("pages.trade.financeOverview.distStatusTitle") }}
              </span>
              <span class="card-desc">
                {{ distributionMode === "method" ? $t("pages.trade.financeOverview.distMethodDesc") : $t("pages.trade.financeOverview.distStatusDesc") }}
              </span>
            </div>
            <div class="mode-switch">
              <button
                type="button"
                class="mode-switch__btn"
                :class="{ 'is-active': distributionMode === 'method' }"
                @click="distributionMode = 'method'"
              >
                {{ $t("pages.trade.financeOverview.byMethod") }}
              </button>
              <button
                type="button"
                class="mode-switch__btn"
                :class="{ 'is-active': distributionMode === 'status' }"
                @click="distributionMode = 'status'"
              >
                {{ $t("pages.trade.financeOverview.byStatus") }}
              </button>
            </div>
          </div>
        </template>
        <el-skeleton v-if="txQuery.isLoading.value" :rows="7" animated />
        <el-alert
          v-else-if="txQuery.error.value"
          :title="$t('pages.dashboard.loadError')"
          type="error"
          :closable="false"
          show-icon
        />
        <div v-else-if="activeSlices.length === 0" class="chart-empty">
          {{ $t("pages.dashboard.noData") }}
        </div>
        <div v-else class="chart-box">
          <FinanceStatusPieChart
            :data="activeSlices"
            :center-label="distributionMode === 'method' ? $t('pages.trade.financeOverview.centerSuccessTotal') : $t('pages.trade.financeOverview.centerTxTotal')"
            :currency-symbol="currencySymbol"
          />
        </div>
      </el-card>
    </div>

    <!-- Row 3: 近期支付流水（2fr） + 财务快捷入口（1fr） -->
    <div class="analysis-row analysis-row--primary">
      <el-card shadow="never" class="panel-card">
        <template #header>
          <div class="panel-header">
            <div class="card-title-block">
              <span class="card-title">{{ $t("pages.trade.financeOverview.recentTxTitle") }}</span>
              <span class="card-desc">{{ $t("pages.trade.financeOverview.recentTxDesc") }}</span>
            </div>
            <el-button link type="primary" @click="router.push('/trade/finance/payment-transactions')">
              {{ $t("pages.trade.financeOverview.viewAll") }}
              <Icon icon="lucide:arrow-right" width="14" height="14" class="ml-1" />
            </el-button>
          </div>
        </template>
        <el-skeleton v-if="txQuery.isLoading.value" :rows="5" animated />
        <div v-else-if="recentTxRows.length === 0" class="chart-empty chart-empty--sm">
          {{ $t("pages.dashboard.noData") }}
        </div>
        <vxe-table
          v-else
          :data="recentTxRows"
          border="inner"
          size="small"
          show-overflow="title"
          :row-config="{ keyField: 'id' }"
          class="finance-vxe-table"
        >
          <vxe-column field="id" :title="$t('pages.trade.financeOverview.colTxId')" width="84" align="center">
            <template #default="{ row }">
              <span class="cell-muted tabular-nums">#{{ row.id }}</span>
            </template>
          </vxe-column>
          <vxe-column field="orderId" :title="$t('pages.trade.financeOverview.colOrder')" width="102" align="center">
            <template #default="{ row }">
              <button
                v-if="row.orderId"
                type="button"
                class="cell-link tabular-nums"
                @click="router.push('/trade/fulfillment/orders')"
              >
                #{{ row.orderId }}
                <Icon icon="lucide:arrow-up-right" width="12" height="12" />
              </button>
              <span v-else class="cell-muted">—</span>
            </template>
          </vxe-column>
          <vxe-column field="paymentMethod" :title="$t('pages.trade.financeOverview.colMethod')" width="104" align="center">
            <template #default="{ row }">
              <el-tag
                size="small"
                effect="plain"
                :type="methodTagType(row.paymentMethod)"
              >
                {{ methodLabel(row.paymentMethod) }}
              </el-tag>
            </template>
          </vxe-column>
          <vxe-column field="amount" :title="$t('pages.trade.financeOverview.colAmount')" min-width="116" align="right">
            <template #default="{ row }">
              <span class="cell-amount tabular-nums">
                {{ formatCurrency(row.amount, row.currency) }}
              </span>
            </template>
          </vxe-column>
          <vxe-column field="status" :title="$t('pages.trade.financeOverview.colStatus')" width="96" align="center">
            <template #default="{ row }">
              <el-tag size="small" effect="plain" :type="statusTagType(row.status)">
                {{ statusLabel(row.status) }}
              </el-tag>
            </template>
          </vxe-column>
          <vxe-column field="createdAt" :title="$t('pages.trade.financeOverview.colTime')" min-width="148">
            <template #default="{ row }">
              <span class="cell-muted tabular-nums">{{ formatTime(row.createdAt) }}</span>
            </template>
          </vxe-column>
        </vxe-table>
      </el-card>

      <el-card shadow="never" class="panel-card">
        <template #header>
          <div class="card-title-block">
            <span class="card-title">{{ $t("pages.trade.financeOverview.shortcutsTitle") }}</span>
            <span class="card-desc">{{ $t("pages.trade.financeOverview.shortcutsDesc") }}</span>
          </div>
        </template>
        <div class="shortcut-list">
          <button
            v-for="item in shortcuts"
            :key="item.path"
            type="button"
            class="shortcut-item"
            @click="router.push(item.path)"
          >
            <div class="shortcut-item__icon" :class="`shortcut-item__icon--${item.tone}`">
              <Icon :icon="item.icon" width="16" height="16" />
            </div>
            <div class="shortcut-item__content">
              <span class="shortcut-item__title">{{ item.title }}</span>
              <span class="shortcut-item__desc">{{ item.desc }}</span>
            </div>
            <div class="shortcut-item__right">
              <span
                v-if="item.badge"
                class="shortcut-item__badge tabular-nums"
                :class="`shortcut-item__badge--${item.badgeTone || item.tone}`"
              >
                {{ item.badge }}
              </span>
              <Icon icon="lucide:chevron-right" width="15" height="15" class="shortcut-item__arrow" />
            </div>
          </button>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import { Icon } from "@iconify/vue";
import { useQuery } from "@tanstack/vue-query";

import { $t } from "@/core/i18n";
import {
  fetchListPaymentTransactions,
  fetchListPaymentRefunds,
  serverExportFile,
} from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";

import FinanceTrendChart, { type FinanceTrendPoint } from "./finance-trend.vue";
import FinanceStatusPieChart, { type FinanceSlice } from "./finance-status-pie.vue";

const router = useRouter();
const distributionMode = ref<"method" | "status">("method");
const exporting = ref(false);

// ============================================================
// 数据拉取（pageSize=100 近期样本，非全量）
// ============================================================
const txQuery = useQuery({
  queryKey: ["finance_txSample"],
  queryFn: () =>
    fetchListPaymentTransactions(
      new PaginationQuery({
        paging: { page: 1, pageSize: 100 },
        orderBy: ["-created_at"],
      })
    ),
});
const refundQuery = useQuery({
  queryKey: ["finance_refundSample"],
  queryFn: () =>
    fetchListPaymentRefunds(
      new PaginationQuery({
        paging: { page: 1, pageSize: 100 },
        orderBy: ["-created_at"],
      })
    ),
});

const isRefreshing = computed(
  () => txQuery.isFetching.value || refundQuery.isFetching.value
);

async function handleRefresh() {
  await Promise.all([txQuery.refetch(), refundQuery.refetch()]);
}

const txItems = computed<any[]>(() => (txQuery.data.value?.items ?? []) as any[]);
const refundItems = computed<any[]>(() => (refundQuery.data.value?.items ?? []) as any[]);

// ============================================================
// 币种与金额格式化（数据库金额单位为 分，展示统一 ÷ 100 转为 元）
// ============================================================
function getSymbol(currency?: string): string {
  if (currency === "USD") return "$";
  if (currency === "EUR") return "€";
  return "¥";
}

function formatCurrency(fen: number | string | null | undefined, currency?: string): string {
  if (fen === null || fen === undefined || fen === "") return "—";
  const num = Number(fen);
  if (!Number.isFinite(num)) return "—";
  const sym = getSymbol(currency);
  return `${sym}${(num / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

function formatTime(ts?: string): string {
  if (!ts) return "—";
  return String(ts).replace("T", " ").slice(0, 16);
}

function dominantCurrencyByAmount(arr: any[]): string {
  const sums = new Map<string, number>();
  for (const it of arr) {
    if (it.status !== "SUCCEEDED") continue;
    const c = it.currency;
    if (typeof c !== "string" || !c) continue;
    sums.set(c, (sums.get(c) ?? 0) + Number(it.amount ?? 0));
  }
  let dom = "";
  let domSum = -1;
  for (const [c, s] of sums) {
    if (s > domSum) {
      dom = c;
      domSum = s;
    }
  }
  return dom;
}

const txDominantCurrency = computed(() => dominantCurrencyByAmount(txItems.value));
const refundDominantCurrency = computed(() => dominantCurrencyByAmount(refundItems.value));
const activeCurrency = computed(() => txDominantCurrency.value || refundDominantCurrency.value || "CNY");
const currencySymbol = computed(() => getSymbol(activeCurrency.value));
const isSameCurrency = computed(
  () =>
    txDominantCurrency.value === "" ||
    refundDominantCurrency.value === "" ||
    txDominantCurrency.value === refundDominantCurrency.value
);

// ============================================================
// 核心统计（单位：分）
// ============================================================
const succeededTxItems = computed(() =>
  txItems.value.filter(
    (it) => it.status === "SUCCEEDED" && (!txDominantCurrency.value || it.currency === txDominantCurrency.value)
  )
);
const succeededRefundItems = computed(() =>
  refundItems.value.filter(
    (it) => it.status === "SUCCEEDED" && (!refundDominantCurrency.value || it.currency === refundDominantCurrency.value)
  )
);
const pendingRefundItems = computed(() =>
  refundItems.value.filter((it) => it.status === "PENDING")
);

const txVolumeFen = computed(() =>
  succeededTxItems.value.reduce((sum, it) => sum + Number(it.amount ?? 0), 0)
);
const refundVolumeFen = computed(() =>
  succeededRefundItems.value.reduce((sum, it) => sum + Number(it.amount ?? 0), 0)
);
const pendingRefundFen = computed(() =>
  pendingRefundItems.value.reduce((sum, it) => sum + Number(it.amount ?? 0), 0)
);
const avgTxFen = computed(() =>
  succeededTxItems.value.length > 0
    ? txVolumeFen.value / succeededTxItems.value.length
    : 0
);
const netRevenueFen = computed(() =>
  isSameCurrency.value ? txVolumeFen.value - refundVolumeFen.value : null
);
const refundRatePct = computed(() => {
  if (!isSameCurrency.value || txVolumeFen.value <= 0) return null;
  return (refundVolumeFen.value / txVolumeFen.value) * 100;
});
const netRetentionPct = computed(() => {
  if (refundRatePct.value === null) return null;
  return Math.max(0, 100 - refundRatePct.value);
});

// ============================================================
// 4 KPI 卡片
// ============================================================
const metricCards = computed(() => {
  const pendingCount = pendingRefundItems.value.length;
  return [
    {
      key: "txVolume",
      title: $t("pages.mall.financeOverview.metricCardTransactionVolumeTitle"),
      icon: "lucide:badge-japanese-yen",
      tone: "primary",
      value: formatCurrency(txVolumeFen.value, activeCurrency.value),
      subLeft: $t("pages.trade.financeOverview.metricSuccessTxCount", { count: succeededTxItems.value.length }),
      subRight: $t("pages.trade.financeOverview.metricAvgAmount", { amount: formatCurrency(avgTxFen.value, activeCurrency.value) }),
      badgeTone: "primary",
      isLoading: txQuery.isLoading.value,
      error: txQuery.error.value,
    },
    {
      key: "refundVolume",
      title: $t("pages.mall.financeOverview.metricCardRefundVolumeTitle"),
      icon: "lucide:rotate-ccw",
      tone: "warning",
      value: formatCurrency(refundVolumeFen.value, refundDominantCurrency.value || activeCurrency.value),
      subLeft: $t("pages.trade.financeOverview.metricSuccessRefundCount", { count: succeededRefundItems.value.length }),
      subRight:
        refundRatePct.value !== null
          ? $t("pages.trade.financeOverview.metricRefundRate", { rate: refundRatePct.value.toFixed(1) })
          : $t("pages.trade.financeOverview.crossCurrency"),
      badgeTone: refundRatePct.value !== null && refundRatePct.value >= 20 ? "danger" : "warning",
      isLoading: refundQuery.isLoading.value,
      error: refundQuery.error.value,
    },
    {
      key: "netRevenue",
      title: $t("pages.mall.financeOverview.metricCardNetRevenueTitle"),
      icon: "lucide:wallet",
      tone: "success",
      value:
        netRevenueFen.value !== null
          ? formatCurrency(netRevenueFen.value, activeCurrency.value)
          : "N/A",
      subLeft: $t("pages.trade.financeOverview.metricNetFormula"),
      subRight:
        netRetentionPct.value !== null
          ? $t("pages.trade.financeOverview.metricNetRetention", { rate: netRetentionPct.value.toFixed(1) })
          : $t("pages.trade.financeOverview.crossCurrency"),
      badgeTone: "success",
      isLoading: txQuery.isLoading.value || refundQuery.isLoading.value,
      error: txQuery.error.value || refundQuery.error.value,
    },
    {
      key: "pendingRefund",
      title: $t("pages.trade.financeOverview.metricPendingRefundTitle"),
      icon: "lucide:clock",
      tone: pendingCount > 0 ? "danger" : "info",
      value: formatCurrency(pendingRefundFen.value, activeCurrency.value),
      subLeft: $t("pages.trade.financeOverview.metricPendingRefundCount", { count: pendingCount }),
      subRight: pendingCount > 0 ? $t("pages.trade.financeOverview.needAction") : $t("pages.trade.financeOverview.cleared"),
      badgeTone: pendingCount > 0 ? "danger" : "success",
      isLoading: refundQuery.isLoading.value,
      error: refundQuery.error.value,
    },
  ];
});

// ============================================================
// 双序列趋势（交易额 + 退款额，单位：元）
// ============================================================
const combinedTrend = computed<FinanceTrendPoint[]>(() => {
  const txByDate = new Map<string, number>();
  for (const it of succeededTxItems.value) {
    const day = typeof it.createdAt === "string" ? it.createdAt.slice(0, 10) : "";
    if (!day) continue;
    txByDate.set(day, (txByDate.get(day) ?? 0) + Number(it.amount ?? 0) / 100);
  }
  const refundByDate = new Map<string, number>();
  for (const it of succeededRefundItems.value) {
    const day = typeof it.createdAt === "string" ? it.createdAt.slice(0, 10) : "";
    if (!day) continue;
    refundByDate.set(day, (refundByDate.get(day) ?? 0) + Number(it.amount ?? 0) / 100);
  }
  const allDates = Array.from(new Set([...txByDate.keys(), ...refundByDate.keys()])).sort();
  return allDates.map((date) => ({
    date,
    txAmount: txByDate.get(date) ?? 0,
    refundAmount: refundByDate.get(date) ?? 0,
  }));
});

// ============================================================
// 支付方式 / 支付状态 标签与分布（单位：元）
// ============================================================
const txStatusLabelMap = computed<Record<string, string>>(() => ({
  STATUS_UNSPECIFIED: $t("pages.mall.paymentTransaction.statusLabel.STATUS_UNSPECIFIED"),
  PENDING: $t("pages.mall.paymentTransaction.statusLabel.PENDING"),
  SUCCEEDED: $t("pages.mall.paymentTransaction.statusLabel.SUCCEEDED"),
  FAILED: $t("pages.mall.paymentTransaction.statusLabel.FAILED"),
  REFUNDED: $t("pages.mall.paymentTransaction.statusLabel.REFUNDED"),
}));

const txMethodLabelMap = computed<Record<string, string>>(() => ({
  ALIPAY: $t("pages.mall.paymentTransaction.methodLabel.ALIPAY"),
  WECHAT: $t("pages.mall.paymentTransaction.methodLabel.WECHAT"),
  BALANCE: $t("pages.mall.paymentTransaction.methodLabel.BALANCE"),
  CARD: $t("pages.mall.paymentTransaction.methodLabel.CARD"),
  MOCK: $t("pages.mall.paymentTransaction.methodLabel.MOCK"),
}));

const METHOD_COLOR_MAP: Record<string, string> = {
  ALIPAY: "#1677ff",
  WECHAT: "#10b981",
  BALANCE: "#f59e0b",
  CARD: "#8b5cf6",
  MOCK: "#64748b",
};

function statusLabel(st?: string): string {
  return (st && txStatusLabelMap.value[st]) || st || "—";
}
function statusTagType(st?: string): "success" | "warning" | "danger" | "info" {
  if (st === "SUCCEEDED") return "success";
  if (st === "PENDING") return "warning";
  if (st === "FAILED") return "danger";
  return "info";
}
function methodLabel(m?: string): string {
  return (m && txMethodLabelMap.value[m]) || m || "—";
}
function methodTagType(m?: string): "primary" | "success" | "warning" | "info" {
  if (m === "ALIPAY") return "primary";
  if (m === "WECHAT") return "success";
  if (m === "BALANCE") return "warning";
  return "info";
}

const methodSlices = computed<FinanceSlice[]>(() => {
  const byMethod = new Map<string, number>();
  for (const it of succeededTxItems.value) {
    const m = typeof it.paymentMethod === "string" && it.paymentMethod ? it.paymentMethod : "MOCK";
    byMethod.set(m, (byMethod.get(m) ?? 0) + Number(it.amount ?? 0) / 100);
  }
  return Array.from(byMethod.entries()).map(([key, value]) => ({
    name: methodLabel(key),
    value,
    color: METHOD_COLOR_MAP[key] || "#94a3b8",
  }));
});

const statusSlices = computed<FinanceSlice[]>(() => {
  const byStatus = new Map<string, number>();
  for (const it of txItems.value) {
    const st = typeof it.status === "string" ? it.status : "";
    if (!st || st === "REFUNDED") continue;
    byStatus.set(st, (byStatus.get(st) ?? 0) + Number(it.amount ?? 0) / 100);
  }
  return Array.from(byStatus.entries()).map(([key, value]) => ({
    name: statusLabel(key),
    value,
    semantic: statusTagType(key),
  }));
});

const activeSlices = computed(() =>
  distributionMode.value === "method" ? methodSlices.value : statusSlices.value
);

const recentTxRows = computed(() =>
  txItems.value.slice(0, 8).map((row) => ({ ...row }))
);

const shortcuts = computed(() => [
  {
    title: $t("pages.trade.financeOverview.shortcutRefundTitle"),
    desc: $t("pages.trade.financeOverview.shortcutRefundDesc"),
    icon: "lucide:rotate-ccw",
    tone: pendingRefundItems.value.length > 0 ? "danger" : "warning",
    badge: pendingRefundItems.value.length > 0 ? $t("pages.trade.financeOverview.shortcutRefundBadge", { count: pendingRefundItems.value.length }) : "",
    badgeTone: "danger",
    path: "/trade/fulfillment/refunds",
  },
  {
    title: $t("pages.trade.financeOverview.shortcutTxTitle"),
    desc: $t("pages.trade.financeOverview.shortcutTxDesc"),
    icon: "lucide:receipt-text",
    tone: "primary",
    badge: txItems.value.length > 0 ? $t("pages.trade.financeOverview.shortcutTxBadge", { count: txItems.value.length }) : "",
    badgeTone: "info",
    path: "/trade/finance/payment-transactions",
  },
  {
    title: $t("pages.trade.financeOverview.shortcutChannelTitle"),
    desc: $t("pages.trade.financeOverview.shortcutChannelDesc"),
    icon: "lucide:credit-card",
    tone: "success",
    badge: "",
    path: "/trade/finance/payment-channels",
  },
  {
    title: $t("pages.trade.financeOverview.shortcutInvoiceTitle"),
    desc: $t("pages.trade.financeOverview.shortcutInvoiceDesc"),
    icon: "lucide:file-text",
    tone: "info",
    badge: "",
    path: "/trade/fulfillment/invoices",
  },
  {
    title: $t("pages.trade.financeOverview.shortcutTaxTitle"),
    desc: $t("pages.trade.financeOverview.shortcutTaxDesc"),
    icon: "lucide:percent",
    tone: "info",
    badge: "",
    path: "/trade/finance/tax-rates",
  },
]);

// ============================================================
// 服务端 XLSX 导出
// ============================================================
async function handleExportOrders() {
  exporting.value = true;
  try {
    await serverExportFile("admin/v1/orders:export", new PaginationQuery({}));
    ElMessage.success($t("common.notification.operationSuccess"));
  } catch {
    ElMessage.error($t("common.notification.operationFailed"));
  } finally {
    exporting.value = false;
  }
}
</script>

<style lang="scss" scoped>
.finance-page {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.tabular-nums {
  font-variant-numeric: tabular-nums;
}

/* ---------- Top Bar ---------- */
.finance-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;

  &__actions {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-shrink: 0;
  }
}

.mock-banner {
  flex: 1 1 380px;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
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
  background-color: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  transition: border-color 0.2s ease, transform 0.2s ease;

  &:hover {
    border-color: var(--el-border-color);
    transform: translateY(-1px);
  }

  &__top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }

  &__meta {
    min-width: 0;
    flex: 1;
  }

  &__title {
    display: block;
    font-size: 13px;
    font-weight: 500;
    color: var(--el-text-color-secondary);
    margin-bottom: 8px;
  }

  &__value {
    font-size: 26px;
    font-weight: 700;
    line-height: 1.15;
    letter-spacing: -0.4px;
    color: var(--el-text-color-primary);
  }

  &__icon {
    width: 40px;
    height: 40px;
    border-radius: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;

    &--primary {
      background: rgba(59, 130, 246, 0.12);
      color: #3b82f6;
    }
    &--success {
      background: rgba(16, 185, 129, 0.12);
      color: #10b981;
    }
    &--warning {
      background: rgba(245, 158, 11, 0.12);
      color: #f59e0b;
    }
    &--danger {
      background: rgba(244, 63, 94, 0.12);
      color: #f43f5e;
    }
    &--info {
      background: rgba(148, 163, 184, 0.14);
      color: #94a3b8;
    }
  }

  &__footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding-top: 10px;
    border-top: 1px solid var(--el-border-color-lighter);
  }

  &__sub {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  &__badge {
    font-size: 11px;
    font-weight: 600;
    padding: 2px 8px;
    border-radius: 999px;
    white-space: nowrap;
    flex-shrink: 0;

    &--primary {
      background: rgba(59, 130, 246, 0.12);
      color: #60a5fa;
    }
    &--success {
      background: rgba(16, 185, 129, 0.12);
      color: #34d399;
    }
    &--warning {
      background: rgba(245, 158, 11, 0.14);
      color: #fbbf24;
    }
    &--danger {
      background: rgba(244, 63, 94, 0.14);
      color: #fb7185;
    }
    &--info {
      background: rgba(148, 163, 184, 0.14);
      color: var(--el-text-color-secondary);
    }
  }
}

/* ---------- Panels ---------- */
.analysis-row {
  display: grid;
  gap: 16px;

  &--primary {
    grid-template-columns: minmax(0, 2fr) minmax(300px, 1fr);

    @media (max-width: 1100px) {
      grid-template-columns: 1fr;
    }
  }
}

.panel-card {
  border-radius: 12px;
  border: 1px solid var(--el-border-color-lighter);
  background-color: var(--el-bg-color);

  :deep(.el-card__header) {
    padding: 14px 18px;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  :deep(.el-card__body) {
    padding: 16px 18px;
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
  min-width: 0;
}

.card-title {
  font-size: 14.5px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.card-desc {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.mode-switch {
  display: inline-flex;
  padding: 2px;
  border-radius: 7px;
  background: rgba(148, 163, 184, 0.08);
  border: 1px solid var(--el-border-color-lighter);
  flex-shrink: 0;

  &__btn {
    border: none;
    background: transparent;
    padding: 3px 10px;
    border-radius: 5px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    transition: all 0.15s ease;

    &.is-active {
      background: rgba(59, 130, 246, 0.16);
      color: #3b82f6;
      font-weight: 600;

      html.dark & {
        color: #60a5fa;
      }
    }
  }
}

.chart-box {
  height: 300px;
  width: 100%;
}

.chart-empty {
  height: 300px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  color: var(--el-text-color-secondary);

  &--sm {
    height: 180px;
  }
}

/* ---------- Table Cells ---------- */
.cell-muted {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.cell-amount {
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.cell-link {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  border: none;
  background: transparent;
  padding: 0;
  cursor: pointer;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--gowind-primary-text);

  &:hover {
    text-decoration: underline;
  }
}

/* ---------- Shortcuts ---------- */
.shortcut-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.shortcut-item {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 11px 12px;
  border-radius: 10px;
  border: 1px solid var(--el-border-color-lighter);
  background: transparent;
  cursor: pointer;
  text-align: left;
  transition: all 0.15s ease;

  &:hover {
    border-color: var(--el-border-color);
    background: rgba(148, 163, 184, 0.06);
  }

  &__icon {
    width: 34px;
    height: 34px;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;

    &--primary {
      background: rgba(59, 130, 246, 0.12);
      color: #3b82f6;
    }
    &--success {
      background: rgba(16, 185, 129, 0.12);
      color: #10b981;
    }
    &--warning {
      background: rgba(245, 158, 11, 0.12);
      color: #f59e0b;
    }
    &--danger {
      background: rgba(244, 63, 94, 0.12);
      color: #f43f5e;
    }
    &--info {
      background: rgba(148, 163, 184, 0.12);
      color: #94a3b8;
    }
  }

  &__content {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  &__title {
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  &__desc {
    font-size: 11.5px;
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

  &__badge {
    font-size: 11px;
    font-weight: 600;
    padding: 2px 7px;
    border-radius: 999px;

    &--danger {
      background: rgba(244, 63, 94, 0.14);
      color: #fb7185;
    }
    &--info {
      background: rgba(148, 163, 184, 0.14);
      color: var(--el-text-color-secondary);
    }
  }

  &__arrow {
    color: var(--el-text-color-placeholder);
  }
}
</style>
