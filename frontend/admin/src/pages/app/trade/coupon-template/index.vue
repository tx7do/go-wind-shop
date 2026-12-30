<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <template #id="scope: any">
        <span class="ct-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #benefit="scope: any">
        <span
          v-if="scope.row.discountType === 'FIXED_AMOUNT'"
          class="ct-benefit ct-benefit--amount tabular-nums"
        >
          {{ $t("pages.trade.couponTemplate.instantOff", { amount: formatYuan(scope.row.discountValue) }) }}
        </span>
        <span
          v-else-if="scope.row.discountType === 'PERCENTAGE'"
          class="ct-benefit ct-benefit--pct tabular-nums"
        >
          {{ $t("pages.trade.couponTemplate.percentOff", { pct: scope.row.discountPercentage ?? 0 }) }}
        </span>
        <span v-else class="ct-muted">—</span>
      </template>

      <template #redemption="scope: any">
        <div class="ct-progress">
          <div class="ct-progress__top tabular-nums">
            <span>{{ scope.row.redeemedCount ?? 0 }} / {{ scope.row.maxRedemptions || "∞" }}</span>
            <span class="ct-progress__sub">
              {{ $t("pages.trade.couponTemplate.perUserLimit", { count: scope.row.maxRedemptionsPerUser || "∞" }) }}
            </span>
          </div>
          <div v-if="Number(scope.row.maxRedemptions) > 0" class="ct-progress__track">
            <div
              class="ct-progress__bar"
              :style="{ width: `${Math.min(100, calcPct(scope.row))}%` }"
            />
          </div>
        </div>
      </template>

      <template #validity="scope: any">
        <div v-if="scope.row.validFrom || scope.row.validUntil" class="ct-validity tabular-nums">
          <span>{{ formatDate(scope.row.validFrom) }}</span>
          <span class="ct-validity__sep">→</span>
          <span>{{ formatDate(scope.row.validUntil) }}</span>
        </div>
        <span v-else class="ct-muted">{{ $t("pages.trade.common.longTerm") }}</span>
      </template>

      <template #status="scope: any">
        <el-tag size="small" effect="plain" :type="statusTagType(scope.row.status)">
          {{ statusLabel(scope.row.status) }}
        </el-tag>
      </template>
    </ProPage>

    <CouponTemplateDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import CouponTemplateDrawer from "./coupon-template-drawer.vue";

import { fetchListCouponTemplates, useDeleteCouponTemplate } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const { mutateAsync: deleteCouponTemplate } = useDeleteCouponTemplate();

const pageRef = ref();
const drawerRef = ref();

function formatYuan(fen: any): string {
  const num = Number(fen ?? 0);
  if (!Number.isFinite(num)) return "¥0.00";
  return `¥${(num / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

function formatDate(ts?: string): string {
  if (!ts) return $t("pages.trade.common.unlimited");
  return String(ts).replace("T", " ").slice(0, 16);
}

function calcPct(row: any): number {
  const used = Number(row.redeemedCount ?? 0);
  const max = Number(row.maxRedemptions ?? 0);
  if (max <= 0) return 0;
  return Math.round((used / max) * 100);
}

function statusTagType(st?: string): "success" | "info" | "danger" | "warning" {
  if (st === "ACTIVE") return "success";
  if (st === "INACTIVE") return "info";
  if (st === "EXPIRED") return "danger";
  return "info";
}

function statusLabel(st?: string): string {
  if (st === "ACTIVE") return $t("pages.mall.couponTemplate.statusLabel.ACTIVE");
  if (st === "INACTIVE") return $t("pages.mall.couponTemplate.statusLabel.INACTIVE");
  if (st === "EXPIRED") return $t("pages.trade.couponTemplate.expired");
  if (st === "STATUS_UNSPECIFIED" || !st) return $t("pages.mall.couponTemplate.statusLabel.STATUS_UNSPECIFIED");
  return st;
}

const couponTypeLabelMap = computed<Record<string, string>>(() => ({
  DISCOUNT_TYPE_UNSPECIFIED: $t("pages.mall.couponTemplate.typeLabel.DISCOUNT_TYPE_UNSPECIFIED"),
  FIXED_AMOUNT: $t("pages.mall.couponTemplate.typeLabel.FIXED_AMOUNT"),
  PERCENTAGE: $t("pages.mall.couponTemplate.typeLabel.PERCENTAGE"),
}));
// @ts-ignore - intentional incomplete record mirroring existing convention
const couponTypeTagTypeMap: Record<
  string,
  "success" | "primary" | "warning" | "danger" | "info"
> = {
  FIXED_AMOUNT: "primary",
  PERCENTAGE: "warning",
};
const claimableLabelMap = computed<Record<string, string>>(() => ({
  true: $t("pages.mall.couponTemplate.claimableLabel.true"),
  false: $t("pages.mall.couponTemplate.claimableLabel.false"),
}));
// @ts-ignore - intentional incomplete record mirroring existing convention
const claimableTagTypeMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  true: "success",
  false: "info",
};

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "select",
        label: $t("pages.mall.couponTemplate.discountType"),
        field: "discountType",
        attrs: { placeholder: $t("pages.trade.common.allTypes"), clearable: true },
        options: [
          { label: couponTypeLabelMap.value.FIXED_AMOUNT, value: "FIXED_AMOUNT" },
          { label: couponTypeLabelMap.value.PERCENTAGE, value: "PERCENTAGE" },
        ],
      },
      {
        type: "select",
        label: $t("pages.mall.couponTemplate.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: $t("pages.mall.couponTemplate.statusLabel.ACTIVE"), value: "ACTIVE" },
          { label: $t("pages.mall.couponTemplate.statusLabel.INACTIVE"), value: "INACTIVE" },
        ],
      },
      {
        type: "select",
        label: $t("pages.mall.couponTemplate.claimable"),
        field: "claimable",
        attrs: { placeholder: $t("common.text.all"), clearable: true },
        options: [
          { label: claimableLabelMap.value.true, value: true },
          { label: claimableLabelMap.value.false, value: false },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListCouponTemplates(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteCouponTemplate({ id: ids as any });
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
        prop: "discountType",
        label: $t("pages.mall.couponTemplate.discountType"),
        width: 108,
        align: "center",
        cellType: "tag",
        tagTypeMap: couponTypeTagTypeMap,
        labelMap: couponTypeLabelMap.value,
      },
      {
        prop: "discountValue",
        label: $t("pages.trade.couponTemplate.colBenefit"),
        minWidth: 132,
        align: "left",
        slotName: "benefit",
      },
      {
        prop: "redeemedCount",
        label: $t("pages.trade.couponTemplate.colRedemption"),
        minWidth: 168,
        align: "left",
        slotName: "redemption",
      },
      {
        prop: "validity",
        label: $t("pages.trade.couponTemplate.validity"),
        minWidth: 255,
        align: "left",
        slotName: "validity",
      },
      {
        prop: "status",
        label: $t("pages.mall.couponTemplate.status"),
        width: 92,
        align: "center",
        slotName: "status",
      },
      {
        prop: "claimable",
        label: $t("pages.mall.couponTemplate.claimable"),
        width: 96,
        align: "center",
        cellType: "tag",
        tagTypeMap: claimableTagTypeMap,
        labelMap: claimableLabelMap.value,
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 145,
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

.ct-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.ct-benefit {
  font-size: 13.5px;
  font-weight: 700;

  &--amount {
    color: var(--gowind-primary-text);
  }

  &--pct {
    color: #f59e0b;
  }
}

.ct-progress {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 2px 0;

  &__top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    font-size: 12px;
    color: var(--el-text-color-regular);
  }

  &__sub {
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }

  &__track {
    height: 5px;
    width: 100%;
    border-radius: 999px;
    background: rgba(148, 163, 184, 0.18);
    overflow: hidden;
  }

  &__bar {
    height: 100%;
    border-radius: 999px;
    background: linear-gradient(90deg, #10b981, #34d399);
    transition: width 0.2s ease;
  }
}

.ct-validity {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);

  &__sep {
    opacity: 0.55;
  }
}

.ct-muted {
  color: var(--el-text-color-placeholder);
}
</style>
