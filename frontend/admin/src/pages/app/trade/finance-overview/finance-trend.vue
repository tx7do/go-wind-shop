<template>
  <EchartsUI ref="chartRef" height="100%" />
</template>

<script lang="ts" setup>
import type { EChartsOption } from "echarts";

import { EchartsUI, EchartsUIType, useEcharts } from "@/plugins/echarts";
import { usePreferences } from "@/core/preferences";
import { $t } from "@/core/i18n";

import { computed, ref, watch } from "vue";

export interface FinanceTrendPoint {
  date: string;
  txAmount: number;
  refundAmount: number;
}

const props = defineProps<{
  data: FinanceTrendPoint[];
  currencySymbol?: string;
}>();

const chartRef = ref<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);
const { isDark } = usePreferences();

const symbol = computed(() => props.currencySymbol || "¥");
const TEXT_PRIMARY = computed(() => (isDark.value ? "#f1f5f9" : "#1f2937"));
const TEXT_SECONDARY = computed(() => (isDark.value ? "#94a3b8" : "#6b7280"));
const TOOLTIP_BG = computed(() =>
  isDark.value ? "rgba(22,31,48,0.96)" : "rgba(255,255,255,0.96)"
);
const TOOLTIP_BORDER = computed(() => (isDark.value ? "#273549" : "#e5eaf2"));
const AXIS_LINE = computed(() => (isDark.value ? "#334155" : "#dcdfe6"));
const SPLIT_LINE = computed(() =>
  isDark.value ? "rgba(255,255,255,0.06)" : "rgba(0,0,0,0.06)"
);

const TX_COLOR = "#3b82f6";
const REFUND_COLOR = "#f59e0b";

function formatMoney(val: number): string {
  return `${symbol.value}${Number(val ?? 0).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

const chartOptions = computed<EChartsOption>(() => {
  const dates = props.data.map((p) => p.date.slice(5)); // MM-DD
  const txValues = props.data.map((p) => Number(p.txAmount.toFixed(2)));
  const refundValues = props.data.map((p) => Number(p.refundAmount.toFixed(2)));

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: {
        type: "shadow",
        shadowStyle: {
          color: isDark.value ? "rgba(148,163,184,0.08)" : "rgba(15,23,42,0.04)",
        },
      },
      backgroundColor: TOOLTIP_BG.value,
      borderColor: TOOLTIP_BORDER.value,
      borderWidth: 1,
      borderRadius: 8,
      padding: [10, 14],
      textStyle: { color: TEXT_PRIMARY.value, fontSize: 12 },
      formatter: (params: any) => {
        const list = Array.isArray(params) ? params : [params];
        const idx = list[0]?.dataIndex ?? 0;
        const fullDate = props.data[idx]?.date ?? list[0]?.axisValue ?? "";
        const rows = list
          .map(
            (item: any) =>
              `<div style="display:flex;align-items:center;justify-content:space-between;gap:16px;margin-top:4px;">` +
              `<span style="display:inline-flex;align-items:center;gap:6px;">` +
              `<span style="width:8px;height:8px;border-radius:50%;background:${item.color};display:inline-block;"></span>` +
              `${item.seriesName}</span>` +
              `<strong style="font-variant-numeric:tabular-nums;">${formatMoney(Number(item.value ?? 0))}</strong>` +
              `</div>`
          )
          .join("");
        return `<div style="font-weight:600;margin-bottom:4px;">${fullDate}</div>${rows}`;
      },
    },
    legend: {
      top: 0,
      right: 8,
      icon: "roundRect",
      itemWidth: 10,
      itemHeight: 10,
      itemGap: 16,
      textStyle: { color: TEXT_SECONDARY.value, fontSize: 12 },
    },
    grid: { left: 12, right: 16, top: 36, bottom: 12, outerBoundsMode: "same", outerBoundsContain: "axisLabel" },
    xAxis: {
      type: "category",
      data: dates,
      axisLine: { lineStyle: { color: AXIS_LINE.value } },
      axisLabel: { color: TEXT_SECONDARY.value, fontSize: 11 },
      axisTick: { show: false },
    },
    yAxis: {
      type: "value",
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: {
        color: TEXT_SECONDARY.value,
        fontSize: 11,
        formatter: (val: number) => `${symbol.value}${val.toLocaleString()}`,
      },
      splitLine: { lineStyle: { color: SPLIT_LINE.value, type: "dashed" } },
    },
    series: [
      {
        name: $t("pages.trade.financeOverview.seriesSuccessTx"),
        type: "line",
        data: txValues,
        smooth: true,
        symbol: "circle",
        symbolSize: 6,
        lineStyle: { color: TX_COLOR, width: 2.5 },
        itemStyle: { color: TX_COLOR },
        areaStyle: {
          color: {
            type: "linear",
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: "rgba(59,130,246,0.22)" },
              { offset: 1, color: "rgba(59,130,246,0.01)" },
            ],
          },
        },
      },
      {
        name: $t("pages.trade.financeOverview.seriesRefund"),
        type: "bar",
        barMaxWidth: 18,
        data: refundValues,
        itemStyle: {
          color: REFUND_COLOR,
          borderRadius: [4, 4, 0, 0],
        },
      },
    ],
  };
});

watch(
  () => chartOptions.value,
  (options) => {
    renderEcharts(options);
  },
  { immediate: true, deep: true }
);
</script>
