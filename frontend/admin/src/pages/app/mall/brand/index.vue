<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <template #name="scope: any">
        <div class="brand-name-cell">
          <div class="brand-thumb">
            <img
              v-if="scope.row.logoUrl"
              :src="scope.row.logoUrl"
              :alt="getTranslationField(scope.row, 'name')"
              class="brand-thumb__img"
              @error="(e: any) => (e.target.style.display = 'none')"
            />
            <Icon v-else icon="lucide:tag" width="14" height="14" class="brand-thumb__icon" />
          </div>
          <span class="brand-name-cell__text">{{ getTranslationField(scope.row, "name") }}</span>
        </div>
      </template>

      <template #slug="scope: any">
        <code v-if="hasSlug(scope.row)" class="brand-slug">{{ getTranslationField(scope.row, "slug") }}</code>
        <span v-else class="brand-muted">{{ $t("pages.mall.common.unset") }}</span>
      </template>

      <template #locales="scope: any">
        <div class="brand-locales">
          <el-tag
            v-for="tr in getLocales(scope.row)"
            :key="tr"
            size="small"
            effect="plain"
            type="info"
          >
            {{ tr }}
          </el-tag>
          <span v-if="getLocales(scope.row).length === 0" class="brand-muted">-</span>
        </div>
      </template>

      <template #sortOrder="scope: any">
        <span class="brand-sort tabular-nums">{{ scope.row.sortOrder ?? 0 }}</span>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <BrandDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { Icon } from "@iconify/vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import BrandDrawer from "./brand-drawer.vue";

import { fetchListBrands, useDeleteBrand } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t, useI18n } from "@/core/i18n";

const { mutateAsync: deleteBrand } = useDeleteBrand();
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

function hasSlug(row: any): boolean {
  return getTranslationField(row, "slug") !== "-";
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
        label: $t("pages.mall.brand.name"),
        field: "name",
        attrs: { placeholder: $t("pages.mall.brand.namePlaceholder"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.mall.brand.slug"),
        field: "slug",
        attrs: { placeholder: $t("pages.mall.brand.slugPlaceholder"), clearable: true },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListBrands(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteBrand({ id: ids as any });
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
        label: $t("pages.mall.brand.name"),
        minWidth: 200,
        fixed: "left",
        align: "left",
        slotName: "name",
      },
      {
        prop: "slug",
        label: $t("pages.mall.brand.slug"),
        minWidth: 140,
        align: "left",
        slotName: "slug",
      },
      {
        prop: "locales",
        label: $t("pages.mall.common.configuredLocales"),
        minWidth: 150,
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
        label: $t("pages.mall.brand.createdAt"),
        minWidth: 165,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 180,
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

.brand-name-cell {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  vertical-align: middle;

  &__text {
    font-weight: 500;
    color: var(--el-text-color-primary);
  }
}

.brand-thumb {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: 28px;
  height: 28px;
  border-radius: 6px;
  overflow: hidden;
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-lighter);

  html.dark & {
    background: var(--dark-bg-input);
    border-color: rgba(255, 255, 255, 0.1);
  }

  &__img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  &__icon {
    color: var(--gowind-primary-text);
  }
}

.brand-slug {
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-light);

  html.dark & {
    background: rgba(255, 255, 255, 0.05);
  }
}

.brand-muted {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.brand-locales {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 6px;
}

.brand-sort {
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
</style>
