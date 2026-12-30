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
        <div class="prod-name-cell">
          <div class="prod-thumb">
            <img
              v-if="scope.row.imageUrl"
              :src="scope.row.imageUrl"
              :alt="getTranslationField(scope.row, 'name')"
              class="prod-thumb__img"
              @error="(e: any) => (e.target.style.display = 'none')"
            />
            <Icon v-else icon="lucide:package" width="14" height="14" class="prod-thumb__icon" />
          </div>
          <span class="prod-name-cell__text">{{ getTranslationField(scope.row, "name") }}</span>
        </div>
      </template>

      <template #slug="scope: any">
        <code v-if="hasSlug(scope.row)" class="prod-slug">{{ getTranslationField(scope.row, "slug") }}</code>
        <span v-else class="prod-muted">{{ $t("pages.mall.common.unset") }}</span>
      </template>

      <template #locales="scope: any">
        <div class="prod-locales">
          <el-tag
            v-for="tr in getLocales(scope.row)"
            :key="tr"
            size="small"
            effect="plain"
            type="info"
          >
            {{ tr }}
          </el-tag>
          <span v-if="getLocales(scope.row).length === 0" class="prod-muted">-</span>
        </div>
      </template>

      <template #status="scope: any">
        <ElTag size="small" :type="statusTagType(scope.row.status)" effect="plain">
          {{ statusLabel(scope.row.status) }}
        </ElTag>
      </template>
    </ProPage>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, onActivated } from "vue";
import { useRouter } from "vue-router";
import { Icon } from "@iconify/vue";
import { ElTag } from "element-plus";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";

import { fetchListProducts, useDeleteProduct } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t, useI18n } from "@/core/i18n";

const { mutateAsync: deleteProduct } = useDeleteProduct();
const { locale } = useI18n();
const router = useRouter();

onActivated(() => {
  pageRef.value?.refresh();
});

const pageRef = ref();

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

function statusLabel(status: any): string {
  switch (status) {
    case "PRODUCT_STATUS_ACTIVE":
      return $t("common.status.active");
    case "PRODUCT_STATUS_INACTIVE":
      return $t("common.status.inactive");
    case "PRODUCT_STATUS_DRAFT":
      return $t("common.status.draft");
    default:
      return $t("common.text.unknown");
  }
}

function statusTagType(status: any): "success" | "info" | "warning" {
  switch (status) {
    case "PRODUCT_STATUS_ACTIVE":
      return "success";
    case "PRODUCT_STATUS_INACTIVE":
      return "info";
    case "PRODUCT_STATUS_DRAFT":
      return "warning";
    default:
      return "info";
  }
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.product.name"),
        field: "name",
        attrs: { placeholder: $t("pages.mall.product.namePlaceholder"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.mall.product.slug"),
        field: "slug",
        attrs: { placeholder: $t("pages.mall.product.slugSearchPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.product.status"),
        field: "status",
        attrs: { placeholder: $t("pages.mall.common.allStatus"), clearable: true },
        options: [
          { label: $t("common.status.active"), value: "PRODUCT_STATUS_ACTIVE" },
          { label: $t("common.status.draft"), value: "PRODUCT_STATUS_DRAFT" },
          { label: $t("common.status.inactive"), value: "PRODUCT_STATUS_INACTIVE" },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListProducts(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteProduct({ id: ids as any });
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
        label: $t("pages.mall.product.name"),
        minWidth: 260,
        fixed: "left",
        align: "left",
        slotName: "name",
      },
      {
        prop: "slug",
        label: $t("pages.mall.product.slug"),
        minWidth: 130,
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
        prop: "status",
        label: $t("pages.mall.product.status"),
        width: 100,
        align: "center",
        slotName: "status",
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.product.createdAt"),
        minWidth: 160,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 240,
        cellType: "tool",
        buttons: [
          { name: "edit", label: $t("common.button.edit"), icon: "lucide:pen-line" },
          {
            name: "sales",
            label: $t("pages.mall.product.salesEntry"),
            icon: "lucide:layers",
          },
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
  router.push("/mall/products/create");
}

function handleEdit(row: any) {
  router.push(`/mall/products/${row.id}/edit`);
}

function handleOperate(data: { name: string; row: any }) {
  if (data.name === "sales") {
    router.push(`/mall/products/${data.row.id}/edit?step=1`);
  }
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;
}

.prod-name-cell {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  vertical-align: middle;

  &__text {
    font-weight: 500;
    color: var(--el-text-color-primary);
  }
}

.prod-thumb {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: 32px;
  height: 32px;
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

.prod-slug {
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

.prod-muted {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.prod-locales {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 6px;
}
</style>
