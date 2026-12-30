<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @operate="handleOperate"
    >
      <template #name="scope: any">
        <div class="attr-name-cell">
          <span class="attr-icon">
            <Icon icon="lucide:sliders-horizontal" width="13" height="13" />
          </span>
          <span class="attr-name-cell__text">{{ getTranslationField(scope.row, "name") }}</span>
        </div>
      </template>

      <template #locales="scope: any">
        <div class="attr-locales">
          <el-tag
            v-for="tr in getLocales(scope.row)"
            :key="tr"
            size="small"
            effect="plain"
            type="info"
          >
            {{ tr }}
          </el-tag>
          <span v-if="getLocales(scope.row).length === 0" class="attr-muted">-</span>
        </div>
      </template>

      <template #sortOrder="scope: any">
        <span class="attr-sort tabular-nums">{{ scope.row.sortOrder ?? 0 }}</span>
      </template>

      <template #createdAt="scope: any">
        <span v-if="scope.row.createdAt" class="attr-time tabular-nums">
          {{ String(formatDateTime(scope.row.createdAt)).slice(0, 16) }}
        </span>
        <span v-else class="attr-muted">—</span>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <ProductAttributeDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { useRouter } from "vue-router";
import { Icon } from "@iconify/vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import ProductAttributeDrawer from "./product-attribute-drawer.vue";

import { fetchListProductAttributes, useDeleteProductAttribute } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { formatDateTime } from "@/utils/date";
import { $t, useI18n } from "@/core/i18n";

const { mutateAsync: deleteProductAttribute } = useDeleteProductAttribute();
const router = useRouter();
const { locale } = useI18n();

const pageRef = ref();
const drawerRef = ref();

function getTranslationField(row: any, field: string): string {
  const translations = Array.isArray(row?.translations) ? row.translations : [];
  const matched =
    translations.find((t: any) => t?.languageCode === locale.value) || translations[0];
  const val = matched?.[field];
  return typeof val === "string" && val.trim() ? val.trim() : "-";
}

function getLocales(row: any): string[] {
  const translations = Array.isArray(row?.translations) ? row.translations : [];
  return translations
    .map((t: any) => t?.languageCode)
    .filter((c: any): c is string => typeof c === "string" && c.trim().length > 0);
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.productAttribute.name"),
        field: "name",
        attrs: { placeholder: $t("pages.mall.productAttribute.namePlaceholder"), clearable: true },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListProductAttributes(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteProductAttribute({ id: ids as any });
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
        prop: "name",
        label: $t("pages.mall.productAttribute.name"),
        minWidth: 200,
        fixed: "left",
        align: "left",
        slotName: "name",
      },
      {
        prop: "locales",
        label: $t("pages.mall.common.configuredLocales"),
        minWidth: 160,
        align: "left",
        slotName: "locales",
      },
      {
        prop: "sortOrder",
        label: $t("common.table.sortOrder"),
        width: 88,
        align: "center",
        slotName: "sortOrder",
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.productAttribute.createdAt"),
        minWidth: 160,
        align: "center",
        slotName: "createdAt",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 240,
        cellType: "tool",
        buttons: [
          {
            name: "values",
            label: $t("pages.mall.productAttribute.values"),
            icon: "lucide:list",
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
  if (data.name === "values" && data.row?.id) {
    router.push({ path: "/mall/product-attribute-values", query: { attrId: String(data.row.id) } });
  }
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

.attr-name-cell {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  vertical-align: middle;

  &__text {
    font-weight: 500;
    color: var(--el-text-color-primary);
  }
}

.attr-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 6px;
  color: var(--gowind-primary-text);
  background: rgba(59, 130, 246, 0.12);
}

.attr-locales {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 6px;
}

.attr-sort {
  display: inline-block;
  min-width: 26px;
  padding: 1px 6px;
  border-radius: 4px;
  font-size: 12px;
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-lighter);

  html.dark & {
    background: rgba(255, 255, 255, 0.04);
  }
}

.attr-time {
  font-size: 12.5px;
  color: var(--el-text-color-regular);
}

.attr-muted {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}
</style>
