<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <template #id="scope: any">
        <span class="pm-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #name="scope: any">
        <span class="pm-name">{{ scope.row.name || "—" }}</span>
      </template>

      <template #scope="scope: any">
        <el-tag
          v-if="!Number(scope.row.productId)"
          size="small"
          effect="plain"
          type="info"
        >
          {{ $t("pages.mall.promotion.storeWide") }}
        </el-tag>
        <span v-else class="pm-product tabular-nums">
          {{ $t("pages.trade.common.productWithId", { id: scope.row.productId }) }}
        </span>
      </template>

      <template #rule="scope: any">
        <div v-if="scope.row.promoType === 'FULL_REDUCTION'" class="pm-rule tabular-nums">
          <span>{{ $t("pages.trade.promotion.fullLabel", { amount: formatYuan(scope.row.thresholdAmount) }) }}</span>
          <span class="pm-rule__discount">{{ $t("pages.trade.promotion.reduceLabel", { amount: formatYuan(scope.row.reductionAmount) }) }}</span>
        </div>
        <div v-else-if="scope.row.promoType === 'SPECIAL_PRICE'" class="pm-rule tabular-nums">
          <span class="pm-rule__special">{{ $t("pages.trade.promotion.specialPriceLabel", { amount: formatYuan(scope.row.specialPrice) }) }}</span>
        </div>
        <span v-else class="pm-muted">—</span>
      </template>

      <template #validity="scope: any">
        <div v-if="scope.row.validFrom || scope.row.validUntil" class="pm-validity tabular-nums">
          <span>{{ formatDate(scope.row.validFrom) }}</span>
          <span class="pm-validity__sep">→</span>
          <span>{{ formatDate(scope.row.validUntil) }}</span>
        </div>
        <span v-else class="pm-muted">{{ $t("pages.trade.common.longTerm") }}</span>
      </template>

      <template #priority="scope: any">
        <span class="pm-priority tabular-nums">{{ scope.row.priority ?? 0 }}</span>
      </template>
    </ProPage>

    <PromotionDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import PromotionDrawer from "./promotion-drawer.vue";

import { fetchListPromotions, useDeletePromotion } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const pageRef = ref();
const drawerRef = ref();

const { mutateAsync: deletePromotion } = useDeletePromotion();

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

const promoTypeTagMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  SPECIAL_PRICE: "warning",
  FULL_REDUCTION: "success",
};

const promoTypeLabelMap = computed<Record<string, string>>(() => ({
  SPECIAL_PRICE: $t("pages.mall.promotion.promoTypeLabel.SPECIAL_PRICE"),
  FULL_REDUCTION: $t("pages.mall.promotion.promoTypeLabel.FULL_REDUCTION"),
}));

const statusTagMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  ACTIVE: "success",
  INACTIVE: "info",
};

const statusLabelMap = computed<Record<string, string>>(() => ({
  ACTIVE: $t("pages.mall.promotion.statusLabel.ACTIVE"),
  INACTIVE: $t("pages.mall.promotion.statusLabel.INACTIVE"),
}));

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.promotion.name"),
        field: "name",
        attrs: { placeholder: $t("pages.trade.common.activityNamePlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.promotion.promoType"),
        field: "promoType",
        attrs: { placeholder: $t("pages.trade.common.allTypes"), clearable: true },
        options: [
          { label: promoTypeLabelMap.value.SPECIAL_PRICE, value: "SPECIAL_PRICE" },
          { label: promoTypeLabelMap.value.FULL_REDUCTION, value: "FULL_REDUCTION" },
        ],
      },
      {
        type: "select",
        label: $t("pages.mall.promotion.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: statusLabelMap.value.ACTIVE, value: "ACTIVE" },
          { label: statusLabelMap.value.INACTIVE, value: "INACTIVE" },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListPromotions(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deletePromotion({ id: ids as any });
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
        prop: "name",
        label: $t("pages.mall.promotion.name"),
        minWidth: 180,
        align: "left",
        slotName: "name",
      },
      {
        prop: "promoType",
        label: $t("pages.mall.promotion.promoType"),
        width: 96,
        align: "center",
        cellType: "tag",
        tagTypeMap: promoTypeTagMap,
        labelMap: promoTypeLabelMap.value,
      },
      {
        prop: "productId",
        label: $t("pages.mall.promotion.productId"),
        width: 112,
        align: "center",
        slotName: "scope",
      },
      {
        prop: "rule",
        label: $t("pages.trade.promotion.colRule"),
        minWidth: 180,
        align: "left",
        slotName: "rule",
      },
      {
        prop: "priority",
        label: $t("pages.mall.promotion.priority"),
        width: 80,
        align: "center",
        slotName: "priority",
      },
      {
        prop: "validity",
        label: $t("pages.trade.promotion.colValidity"),
        minWidth: 255,
        align: "left",
        slotName: "validity",
      },
      {
        prop: "status",
        label: $t("pages.mall.promotion.status"),
        width: 96,
        align: "center",
        cellType: "tag",
        tagTypeMap: statusTagMap,
        labelMap: statusLabelMap.value,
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

.pm-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.pm-name {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.pm-product {
  font-size: 12.5px;
  color: var(--el-text-color-regular);
}

.pm-rule {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--el-text-color-regular);

  &__discount {
    font-weight: 600;
    color: #10b981;
  }

  &__special {
    font-weight: 600;
    color: #f59e0b;
  }
}

.pm-validity {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);

  &__sep {
    opacity: 0.55;
  }
}

.pm-priority {
  display: inline-block;
  min-width: 24px;
  padding: 1px 7px;
  border-radius: 5px;
  font-size: 12px;
  font-weight: 600;
  color: var(--el-text-color-regular);
  background: rgba(148, 163, 184, 0.12);
}

.pm-muted {
  color: var(--el-text-color-placeholder);
}
</style>
