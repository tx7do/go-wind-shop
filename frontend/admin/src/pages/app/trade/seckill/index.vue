<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <template #id="scope: any">
        <span class="sk-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #name="scope: any">
        <span class="sk-name">{{ scope.row.name || "—" }}</span>
      </template>

      <template #skuId="scope: any">
        <code v-if="scope.row.skuId" class="sk-sku tabular-nums">#{{ scope.row.skuId }}</code>
        <span v-else class="sk-muted">—</span>
      </template>

      <template #seckillPrice="scope: any">
        <span class="sk-price tabular-nums">
          ¥{{ ((Number(scope.row.seckillPrice ?? 0)) / 100).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }) }}
        </span>
      </template>

      <template #progress="scope: any">
        <div class="sk-progress">
          <div class="sk-progress__top tabular-nums">
            <span>{{ scope.row.soldCount ?? 0 }} / {{ scope.row.totalStock ?? 0 }}</span>
            <span
              class="sk-progress__pct"
              :class="{ 'is-soldout': calcPct(scope.row) >= 100 }"
            >
              {{ calcPct(scope.row) >= 100 ? $t("pages.trade.seckill.soldOut") : `${calcPct(scope.row)}%` }}
            </span>
          </div>
          <div class="sk-progress__track">
            <div
              class="sk-progress__bar"
              :class="{ 'is-soldout': calcPct(scope.row) >= 100 }"
              :style="{ width: `${Math.min(100, calcPct(scope.row))}%` }"
            />
          </div>
        </div>
      </template>

      <template #perUserLimit="scope: any">
        <span class="sk-limit tabular-nums">{{ $t("pages.trade.seckill.limitPerUser", { count: scope.row.perUserLimit ?? 1 }) }}</span>
      </template>

      <template #validity="scope: any">
        <div v-if="scope.row.validFrom || scope.row.validUntil" class="sk-validity tabular-nums">
          <span>{{ formatDate(scope.row.validFrom) }}</span>
          <span class="sk-validity__sep">→</span>
          <span>{{ formatDate(scope.row.validUntil) }}</span>
        </div>
        <span v-else class="sk-muted">—</span>
      </template>
    </ProPage>

    <SeckillDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import SeckillDrawer from "./seckill-drawer.vue";

import { fetchListSeckillActivities, useDeleteSeckillActivity } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const { mutateAsync: deleteSeckill } = useDeleteSeckillActivity();

const pageRef = ref();
const drawerRef = ref();

function formatDate(ts?: string): string {
  if (!ts) return $t("pages.trade.common.unlimited");
  return String(ts).replace("T", " ").slice(0, 16);
}

function calcPct(row: any): number {
  const sold = Number(row.soldCount ?? 0);
  const total = Number(row.totalStock ?? 0);
  if (total <= 0) return 0;
  return Math.round((sold / total) * 100);
}

const seckillStatusLabelMap = computed<Record<string, string>>(() => ({
  ACTIVE: $t("pages.mall.seckill.statusLabel.active"),
  INACTIVE: $t("pages.mall.seckill.statusLabel.inactive"),
}));
// @ts-ignore - intentional incomplete record mirroring existing convention
const seckillStatusTagTypeMap: Record<
  string,
  "success" | "primary" | "warning" | "danger" | "info"
> = {
  ACTIVE: "success",
  INACTIVE: "info",
};

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.seckill.name"),
        field: "name",
        attrs: { placeholder: $t("pages.trade.common.activityNamePlaceholder"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.mall.seckill.skuId"),
        field: "skuId",
        attrs: { placeholder: $t("pages.trade.common.skuIdPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.seckill.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: seckillStatusLabelMap.value.ACTIVE, value: "ACTIVE" },
          { label: seckillStatusLabelMap.value.INACTIVE, value: "INACTIVE" },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListSeckillActivities(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteSeckill({ id: ids as any });
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: $t("common.button.add"),
        attrs: { type: "primary", plain: false, icon: Plus },
      } as ToolsButton,
    ],
    defaultToolbar: ["refresh", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "id",
        label: "ID",
        width: 78,
        align: "center",
        slotName: "id",
      },
      {
        prop: "name",
        label: $t("pages.mall.seckill.name"),
        minWidth: 180,
        align: "left",
        slotName: "name",
      },
      {
        prop: "skuId",
        label: $t("pages.mall.seckill.skuId"),
        width: 96,
        align: "center",
        slotName: "skuId",
      },
      {
        prop: "seckillPrice",
        label: $t("pages.mall.seckill.seckillPrice"),
        width: 112,
        align: "right",
        slotName: "seckillPrice",
      },
      {
        prop: "soldCount",
        label: $t("pages.mall.seckill.soldProgress"),
        width: 150,
        align: "left",
        slotName: "progress",
      },
      {
        prop: "perUserLimit",
        label: $t("pages.mall.seckill.perUserLimit"),
        width: 96,
        align: "center",
        slotName: "perUserLimit",
      },
      {
        prop: "validity",
        label: $t("pages.trade.seckill.colValidity"),
        minWidth: 250,
        align: "left",
        slotName: "validity",
      },
      {
        prop: "status",
        label: $t("pages.mall.seckill.status"),
        width: 90,
        align: "center",
        cellType: "tag",
        tagTypeMap: seckillStatusTagTypeMap,
        labelMap: seckillStatusLabelMap.value,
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

.sk-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.sk-name {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.sk-sku {
  display: inline-block;
  padding: 2px 7px;
  border-radius: 5px;
  font-size: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--el-text-color-regular);
  background: rgba(148, 163, 184, 0.12);
}

.sk-price {
  font-size: 13.5px;
  font-weight: 700;
  color: #f59e0b;
}

.sk-progress {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 2px 0;

  &__top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 12px;
    color: var(--el-text-color-regular);
  }

  &__pct {
    font-weight: 600;
    color: #3b82f6;

    &.is-soldout {
      color: #f43f5e;
    }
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
    background: linear-gradient(90deg, #3b82f6, #60a5fa);
    transition: width 0.2s ease;

    &.is-soldout {
      background: #f43f5e;
    }
  }
}

.sk-limit {
  display: inline-block;
  padding: 2px 7px;
  border-radius: 5px;
  font-size: 11.5px;
  color: var(--el-text-color-secondary);
  background: rgba(148, 163, 184, 0.1);
}

.sk-validity {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);

  &__sep {
    opacity: 0.55;
  }
}

.sk-muted {
  color: var(--el-text-color-placeholder);
}
</style>
