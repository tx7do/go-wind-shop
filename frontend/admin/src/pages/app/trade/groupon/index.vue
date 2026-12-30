<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit" @operate="handleOperate">
      <template #id="scope: any">
        <span class="gp-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #name="scope: any">
        <span class="gp-name">{{ scope.row.name || "—" }}</span>
      </template>

      <template #skuId="scope: any">
        <code v-if="scope.row.skuId" class="gp-sku tabular-nums">#{{ scope.row.skuId }}</code>
        <span v-else class="gp-muted">—</span>
      </template>

      <template #groupPrice="scope: any">
        <span class="gp-price tabular-nums">
          ¥{{ ((Number(scope.row.groupPrice ?? 0)) / 100).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }) }}
        </span>
      </template>

      <template #groupSize="scope: any">
        <span class="gp-pill gp-pill--primary tabular-nums">{{ $t("pages.trade.groupon.groupSizeUnit", { count: scope.row.groupSize ?? 2 }) }}</span>
      </template>

      <template #groupValidHours="scope: any">
        <span class="gp-pill tabular-nums">{{ $t("pages.trade.groupon.hoursUnit", { count: scope.row.groupValidHours ?? 24 }) }}</span>
      </template>
    </ProPage>

    <GrouponDrawer ref="drawerRef" @success="handleSuccess" />
    <GrouponGroupsDrawer ref="groupsDrawerRef" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import GrouponDrawer from "./groupon-drawer.vue";
import GrouponGroupsDrawer from "./groupon-groups-drawer.vue";

import { fetchListGrouponActivities, useDeleteGrouponActivity } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const { mutateAsync: deleteGroupon } = useDeleteGrouponActivity();

const pageRef = ref();
const drawerRef = ref();
const groupsDrawerRef = ref();

const grouponStatusLabelMap = computed<Record<string, string>>(() => ({
  ACTIVE: $t("pages.mall.groupon.statusLabel.active"),
  INACTIVE: $t("pages.mall.groupon.statusLabel.inactive"),
}));
// @ts-ignore - intentional incomplete record mirroring existing convention
const grouponStatusTagTypeMap: Record<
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
        label: $t("pages.mall.groupon.name"),
        field: "name",
        attrs: { placeholder: $t("pages.trade.common.activityNamePlaceholder"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.mall.groupon.skuId"),
        field: "skuId",
        attrs: { placeholder: $t("pages.trade.common.skuIdPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.groupon.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: grouponStatusLabelMap.value.ACTIVE, value: "ACTIVE" },
          { label: grouponStatusLabelMap.value.INACTIVE, value: "INACTIVE" },
        ],
      },
    ],
  },
  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListGrouponActivities(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteGroupon({ id: ids as any });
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
        width: 80,
        align: "center",
        slotName: "id",
      },
      {
        prop: "name",
        label: $t("pages.mall.groupon.name"),
        minWidth: 180,
        align: "left",
        slotName: "name",
      },
      {
        prop: "skuId",
        label: $t("pages.mall.groupon.skuId"),
        width: 100,
        align: "center",
        slotName: "skuId",
      },
      {
        prop: "groupPrice",
        label: $t("pages.mall.groupon.groupPrice"),
        width: 120,
        align: "right",
        slotName: "groupPrice",
      },
      {
        prop: "groupSize",
        label: $t("pages.mall.groupon.groupSize"),
        width: 100,
        align: "center",
        slotName: "groupSize",
      },
      {
        prop: "groupValidHours",
        label: $t("pages.trade.groupon.colValidHours"),
        width: 108,
        align: "center",
        slotName: "groupValidHours",
      },
      {
        prop: "status",
        label: $t("pages.mall.groupon.status"),
        width: 92,
        align: "center",
        cellType: "tag",
        tagTypeMap: grouponStatusTagTypeMap,
        labelMap: grouponStatusLabelMap.value,
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 225,
        cellType: "tool",
        buttons: [
          {
            name: "groups",
            label: $t("pages.mall.groupon.groups"),
            icon: "lucide:users",
          },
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

function handleOperate(data: { name: string; row: any }) {
  if (data.name === "groups") {
    handleGroups(data.row);
  }
}

function handleGroups(row: any) {
  groupsDrawerRef.value?.open(row);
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

.gp-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.gp-name {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.gp-sku {
  display: inline-block;
  padding: 2px 7px;
  border-radius: 5px;
  font-size: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--el-text-color-regular);
  background: rgba(148, 163, 184, 0.12);
}

.gp-price {
  font-size: 13.5px;
  font-weight: 700;
  color: var(--gowind-primary-text);
}

.gp-pill {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 5px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  background: rgba(148, 163, 184, 0.12);

  &--primary {
    color: #3b82f6;
    background: rgba(59, 130, 246, 0.12);
    font-weight: 600;

    html.dark & {
      color: #60a5fa;
    }
  }
}

.gp-muted {
  color: var(--el-text-color-placeholder);
}
</style>
