<template>
  <EchartsUI ref="chartRef" height="100%" />
</template>

<script lang="ts" setup>
import type { EChartsOption } from "echarts";
import { EchartsUI, EchartsUIType, useEcharts } from "@/plugins/echarts";
import { usePreferences } from "@/core/preferences";
import { computed, ref, watch } from "vue";
import { $t } from "@/core/i18n";

export interface OrderTrendPoint {
  date: string;
  amountYuan: number;
  count: number;
}

const props = defineProps<{
  data: OrderTrendPoint[];
}>();

const chartRef = ref<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);
const { isDark } = usePreferences();

const TEXT_PRIMARY = computed(() => (isDark.value ? "#f1f5f9" : "#1f2937"));
const TEXT_SECONDARY = computed(() => (isDark.value ? "#94a3b8" : "#6b7280"));
const TOOLTIP_BG = computed(() =>
  isDark.value ? "rgba(22,31,48,0.96)" : "rgba(255,255,255,0.96)"
);
const TOOLTIP_BORDER = computed(() => (isDark.value ? "#273549" : "#e5eaf2"));
const SPLIT_LINE = computed(() =>
  isDark.value ? "rgba(148,163,184,0.1)" : "rgba(15,23,42,0.06)"
);

const chartOptions = computed<EChartsOption>(() => {
  const dates = props.data.map((d) => d.date.slice(5)); // MM-DD
  const amounts = props.data.map((d) => Number(d.amountYuan.toFixed(2)));
  const counts = props.data.map((d) => d.count);
  const maxCount = counts.reduce((m, c) => (c > m ? c : m), 1);

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "cross", lineStyle: { color: "rgba(59,130,246,0.35)" } },
      backgroundColor: TOOLTIP_BG.value,
      borderColor: TOOLTIP_BORDER.value,
      borderWidth: 1,
      borderRadius: 8,
      padding: [10, 14],
      textStyle: { color: TEXT_PRIMARY.value, fontSize: 12 },
      formatter: (params: any) => {
        if (!Array.isArray(params) || params.length === 0) return "";
        const idx = params[0].dataIndex;
        const fullDate = props.data[idx]?.date ?? params[0].axisValue;
        const lines = [`<div style="font-weight:600;margin-bottom:6px">${fullDate}</div>`];
        for (const p of params) {
          const valStr =
            p.seriesIndex === 0
              ? `¥${Number(p.value ?? 0).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
              : $t("pages.dashboard.analyticsPage.ordersCount", { count: p.value ?? 0 });
          lines.push(
            `<div style="display:flex;align-items:center;justify-content:space-between;gap:16px;margin-top:3px">` +
              `<span>${p.marker}${p.seriesName}</span>` +
              `<span style="font-weight:600;font-variant-numeric:tabular-nums">${valStr}</span>` +
              `</div>`
          );
        }
        return lines.join("");
      },
    },
    legend: {
      top: 0,
      right: 4,
      icon: "roundRect",
      itemWidth: 10,
      itemHeight: 10,
      itemGap: 16,
      textStyle: { color: TEXT_SECONDARY.value, fontSize: 12 },
    },
    grid: { left: 10, right: 10, top: 38, bottom: 8, outerBoundsMode: "same", outerBoundsContain: "axisLabel" },
    xAxis: {
      type: "category",
      data: dates,
      axisLine: { lineStyle: { color: SPLIT_LINE.value } },
      axisTick: { show: false },
      axisLabel: { color: TEXT_SECONDARY.value, fontSize: 11, margin: 10 },
    },
    yAxis: [
      {
        type: "value",
        name: $t("pages.dashboard.analyticsPage.amountAxisLabel"),
        nameTextStyle: { color: TEXT_SECONDARY.value, fontSize: 11, padding: [0, 0, 0, 10] },
        axisLabel: {
          color: TEXT_SECONDARY.value,
          fontSize: 11,
          formatter: (val: number) => (val >= 1000 ? `¥${(val / 1000).toFixed(val % 1000 === 0 ? 0 : 1)}k` : `¥${val}`),
        },
        splitLine: { lineStyle: { color: SPLIT_LINE.value, type: "dashed" } },
      },
      {
        type: "value",
        minInterval: 1,
        max: Math.max(3, Math.ceil(maxCount * 1.8)),
        axisLabel: {
          color: TEXT_SECONDARY.value,
          fontSize: 11,
          formatter: (val: number) => $t("pages.dashboard.analyticsPage.ordersCount", { count: val }),
        },
        splitLine: { show: false },
      },
    ],
    series: [
      {
        name: $t("pages.dashboard.analyticsPage.seriesOrderAmount"),
        type: "line",
        yAxisIndex: 0,
        smooth: true,
        symbol: "circle",
        symbolSize: 6,
        lineStyle: { color: "#3b82f6", width: 2.5 },
        itemStyle: { color: "#3b82f6" },
        areaStyle: {
          color: {
            type: "linear",
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: isDark.value ? "rgba(59,130,246,0.28)" : "rgba(59,130,246,0.18)" },
              { offset: 1, color: "rgba(59,130,246,0.01)" },
            ],
          },
        },
        data: amounts,
      },
      {
        name: $t("pages.dashboard.analyticsPage.seriesOrderCount"),
        type: "bar",
        yAxisIndex: 1,
        barMaxWidth: 20,
        itemStyle: {
          color: isDark.value ? "rgba(16,185,129,0.55)" : "rgba(16,185,129,0.65)",
          borderRadius: [4, 4, 0, 0],
        },
        data: counts,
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
