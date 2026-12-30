<template>
  <EchartsUI ref="chartRef" height="100%" />
</template>

<script lang="ts" setup>
import type { EChartsOption } from "echarts";

import { EchartsUI, EchartsUIType, useEcharts } from "@/plugins/echarts";
import { usePreferences } from "@/core/preferences";

import { computed, ref, watch } from "vue";
import { $t } from "@/core/i18n";

interface MethodSlice {
  name: string;
  value: number;
  color: string;
}

const props = defineProps<{
  data: MethodSlice[];
  centerLabel?: string;
}>();

const chartRef = ref<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);
const { isDark } = usePreferences();

const SLICE_PALETTE = ["#3b82f6", "#10b981", "#f59e0b", "#8b5cf6", "#ef4444", "#06b6d4"];
const TEXT_PRIMARY = computed(() => (isDark.value ? "#f1f5f9" : "#1f2937"));
const TEXT_SECONDARY = computed(() => (isDark.value ? "#94a3b8" : "#6b7280"));
const TOOLTIP_BG = computed(() =>
  isDark.value ? "rgba(22,31,48,0.96)" : "rgba(255,255,255,0.96)"
);
const TOOLTIP_BORDER = computed(() => (isDark.value ? "#273549" : "#e5eaf2"));

const chartOptions = computed<EChartsOption>(() => {
  const total = props.data.reduce((sum, s) => sum + s.value, 0);
  const seriesData = props.data.map((slice, index) => ({
    name: slice.name,
    value: slice.value,
    itemStyle: { color: slice.color || SLICE_PALETTE[index % SLICE_PALETTE.length] },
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
      formatter: "{b}<br/><strong>{c}</strong> ({d}%)",
    },
    title: {
      text: String(total),
      subtext: props.centerLabel || $t("pages.dashboard.analyticsPage.paymentCountLabel"),
      left: "center",
      top: "33%",
      itemGap: 4,
      textStyle: {
        fontSize: 24,
        fontWeight: 700,
        color: TEXT_PRIMARY.value,
      },
      subtextStyle: {
        fontSize: 11,
        color: TEXT_SECONDARY.value,
      },
    },
    legend: {
      type: "scroll",
      bottom: 0,
      left: "center",
      icon: "circle",
      itemWidth: 8,
      itemHeight: 8,
      itemGap: 14,
      textStyle: { color: TEXT_SECONDARY.value, fontSize: 11 },
      formatter: (name: string) => {
        const hit = props.data.find((s) => s.name === name);
        if (!hit) return name;
        const pct = total > 0 ? Math.round((hit.value / total) * 100) : 0;
        return `${name} ${hit.value} (${pct}%)`;
      },
    },
    series: [
      {
        type: "pie",
        center: ["50%", "40%"],
        radius: ["50%", "72%"],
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
