<template>
  <EchartsUI ref="chartRef" height="100%" />
</template>

<script lang="ts" setup>
import type { EChartsOption } from "echarts";

import { EchartsUI, EchartsUIType, useEcharts } from "@/plugins/echarts";
import { usePreferences } from "@/core/preferences";
import { $t } from "@/core/i18n";

import { computed, ref, watch } from "vue";

export interface FinanceSlice {
  name: string;
  value: number; // in yuan
  color?: string;
  semantic?: "success" | "primary" | "warning" | "danger" | "info";
}

const props = defineProps<{
  data: FinanceSlice[];
  centerLabel?: string;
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

const FALLBACK_COLORS: Record<NonNullable<FinanceSlice["semantic"]>, string> = {
  primary: "#3b82f6",
  success: "#10b981",
  warning: "#f59e0b",
  danger: "#f43f5e",
  info: "#94a3b8",
};

function resolveColor(slice: FinanceSlice): string {
  if (slice.color) return slice.color;
  const sem = slice.semantic || "info";
  const resolved = getComputedStyle(document.documentElement)
    .getPropertyValue(`--el-color-${sem}`)
    .trim();
  return resolved || FALLBACK_COLORS[sem] || "#94a3b8";
}

function formatCompactMoney(val: number): string {
  return `${symbol.value}${val.toLocaleString(undefined, {
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  })}`;
}

function formatFullMoney(val: number): string {
  return `${symbol.value}${val.toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

const chartOptions = computed<EChartsOption>(() => {
  const total = props.data.reduce((sum, s) => sum + s.value, 0);
  const seriesData = props.data.map((slice) => ({
    name: slice.name,
    value: Number(slice.value.toFixed(2)),
    itemStyle: { color: resolveColor(slice) },
  }));

  return {
    tooltip: {
      trigger: "item",
      backgroundColor: TOOLTIP_BG.value,
      borderColor: TOOLTIP_BORDER.value,
      borderWidth: 1,
      borderRadius: 8,
      padding: [10, 14],
      textStyle: { color: TEXT_PRIMARY.value, fontSize: 12 },
      formatter: (p: any) =>
        `<div style="font-weight:600;margin-bottom:4px;">${p.name}</div>` +
        `<div style="font-variant-numeric:tabular-nums;"><strong>${formatFullMoney(Number(p.value ?? 0))}</strong> (${p.percent}%)</div>`,
    },
    title: {
      text: formatCompactMoney(total),
      subtext: props.centerLabel || $t("pages.trade.financeOverview.centerDefault"),
      left: "center",
      top: "30%",
      itemGap: 4,
      textStyle: {
        fontSize: 20,
        fontWeight: 700,
        color: TEXT_PRIMARY.value,
      },
      subtextStyle: {
        fontSize: 11,
        color: TEXT_SECONDARY.value,
      },
    },
    legend: {
      type: "plain",
      bottom: 0,
      left: "center",
      icon: "circle",
      itemWidth: 8,
      itemHeight: 8,
      itemGap: 10,
      textStyle: { color: TEXT_SECONDARY.value, fontSize: 11 },
      formatter: (name: string) => {
        const hit = props.data.find((s) => s.name === name);
        if (!hit) return name;
        const pct = total > 0 ? Math.round((hit.value / total) * 100) : 0;
        return `${name} ${formatCompactMoney(hit.value)} (${pct}%)`;
      },
    },
    series: [
      {
        type: "pie",
        center: ["50%", "38%"],
        radius: ["48%", "69%"],
        avoidLabelOverlap: true,
        padAngle: 2,
        itemStyle: { borderRadius: 4, borderWidth: 0 },
        label: { show: false },
        labelLine: { show: false },
        emphasis: { scaleSize: 4, label: { show: false } },
        data: seriesData,
        animationType: "scale",
        animationEasing: "cubicOut",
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
