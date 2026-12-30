<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <template #id="scope: any">
        <span class="mt-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #name="scope: any">
        <span class="mt-name">
          <span class="mt-crown" :class="`mt-crown--lv${Math.min(5, Math.max(1, Number(scope.row.level ?? 1)))}`">
            <Icon icon="lucide:crown" width="13" height="13" />
          </span>
          <span>{{ scope.row.name || "—" }}</span>
        </span>
      </template>

      <template #level="scope: any">
        <span class="mt-level tabular-nums">Lv.{{ scope.row.level ?? 1 }}</span>
      </template>

      <template #minSpend="scope: any">
        <span class="mt-spend tabular-nums">
          ¥{{ (Number(scope.row.minSpend ?? 0) / 100).toLocaleString(undefined, { maximumFractionDigits: 0 }) }}
        </span>
      </template>

      <template #pointsMultiplier="scope: any">
        <span
          class="mt-multiplier tabular-nums"
          :class="{ 'is-boosted': Number(scope.row.pointsMultiplier ?? 1) > 1 }"
        >
          {{ scope.row.pointsMultiplier ?? 1 }}x
        </span>
      </template>
    </ProPage>

    <MTDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { Icon } from "@iconify/vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import MTDrawer from "./member-tier-drawer.vue";
import { fetchListMemberTiers, useDeleteMemberTier } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const { mutateAsync: deleteTier } = useDeleteMemberTier();
const pageRef = ref();
const drawerRef = ref();

const statusLabelMap = computed<Record<string, string>>(() => ({
  ACTIVE: $t("pages.trade.common.active"),
  INACTIVE: $t("pages.trade.common.inactive"),
}));

// @ts-ignore - intentional incomplete record mirroring existing convention
const statusTagTypeMap: Record<string, "success" | "info"> = {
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
        label: $t("pages.mall.memberTier.name"),
        field: "name",
        attrs: { placeholder: $t("pages.trade.memberTier.searchNamePlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.memberTier.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: $t("pages.trade.common.active"), value: "ACTIVE" },
          { label: $t("pages.trade.common.inactive"), value: "INACTIVE" },
        ],
      },
    ],
  },
  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListMemberTiers(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteTier({ id: ids as any });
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
        width: 84,
        align: "center",
        slotName: "id",
      },
      {
        prop: "name",
        label: $t("pages.mall.memberTier.name"),
        minWidth: 160,
        align: "left",
        slotName: "name",
      },
      {
        prop: "level",
        label: $t("pages.mall.memberTier.level"),
        width: 100,
        align: "center",
        slotName: "level",
      },
      {
        prop: "minSpend",
        label: $t("pages.mall.memberTier.minSpend"),
        width: 150,
        align: "right",
        slotName: "minSpend",
      },
      {
        prop: "pointsMultiplier",
        label: $t("pages.mall.memberTier.pointsMultiplier"),
        width: 120,
        align: "center",
        slotName: "pointsMultiplier",
      },
      {
        prop: "status",
        label: $t("pages.mall.memberTier.status"),
        width: 100,
        align: "center",
        cellType: "tag",
        tagTypeMap: statusTagTypeMap,
        labelMap: statusLabelMap.value,
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 150,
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

.mt-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.mt-name {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.mt-crown {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;

  &--lv1 {
    background: rgba(148, 163, 184, 0.14);
    color: #94a3b8;
  }
  &--lv2 {
    background: rgba(180, 83, 9, 0.16);
    color: #d97706;
  }
  &--lv3 {
    background: rgba(148, 163, 184, 0.22);
    color: #cbd5e1;
  }
  &--lv4 {
    background: rgba(245, 158, 11, 0.18);
    color: #fbbf24;
  }
  &--lv5 {
    background: rgba(139, 92, 246, 0.18);
    color: #a78bfa;
  }
}

.mt-level {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 5px;
  font-size: 12px;
  font-weight: 600;
  color: var(--el-text-color-regular);
  background: rgba(148, 163, 184, 0.12);
}

.mt-spend {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.mt-multiplier {
  display: inline-block;
  padding: 2px 9px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  color: var(--el-text-color-secondary);
  background: rgba(148, 163, 184, 0.12);

  &.is-boosted {
    color: #10b981;
    background: rgba(16, 185, 129, 0.14);
  }
}
</style>
