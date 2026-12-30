<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @operate="handleOperate"
      @toolbar="handleToolbar"
    >
      <template #name="scope: any">
        <div class="cat-name-cell">
          <div class="cat-thumb">
            <img
              v-if="scope.row.imageUrl"
              :src="scope.row.imageUrl"
              :alt="getTranslationField(scope.row, 'name')"
              class="cat-thumb__img"
              @error="(e: any) => (e.target.style.display = 'none')"
            />
            <Icon v-else icon="lucide:folder-tree" width="14" height="14" class="cat-thumb__icon" />
          </div>
          <span class="cat-name-cell__text">{{ getTranslationField(scope.row, "name") }}</span>
          <span
            v-if="Array.isArray(scope.row.children) && scope.row.children.length > 0"
            class="cat-child-badge tabular-nums"
          >
            {{ $t("pages.mall.category.subItemsCount", { count: scope.row.children.length }) }}
          </span>
        </div>
      </template>

      <template #slug="scope: any">
        <code v-if="hasSlug(scope.row)" class="cat-slug">{{ getTranslationField(scope.row, "slug") }}</code>
        <span v-else class="cat-muted">{{ $t("pages.mall.common.unset") }}</span>
      </template>

      <template #locales="scope: any">
        <div class="cat-locales">
          <el-tag
            v-for="tr in getLocales(scope.row)"
            :key="tr"
            size="small"
            effect="plain"
            type="info"
          >
            {{ tr }}
          </el-tag>
          <span v-if="getLocales(scope.row).length === 0" class="cat-muted">-</span>
        </div>
      </template>

      <template #sortOrder="scope: any">
        <span class="cat-sort tabular-nums">{{ scope.row.sortOrder ?? 0 }}</span>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <CategoryDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { Icon } from "@iconify/vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import CategoryDrawer from "./category-drawer.vue";

import { fetchListCategories, useDeleteCategory } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t, useI18n } from "@/core/i18n";

const { mutateAsync: deleteCategory } = useDeleteCategory();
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
  const val = getTranslationField(row, "slug");
  return val !== "-";
}

function getLocales(row: any): string[] {
  const translations = Array.isArray(row?.translations) ? row.translations : [];
  return translations
    .map((t: any) => t?.languageCode)
    .filter((c: any): c is string => typeof c === "string" && c.trim().length > 0);
}

// 后端返回扁平列表或带 children 的树；统一确保顶级与子级正确挂载并按 sortOrder 排序。
function ensureTree(items: any[]): any[] {
  const alreadyNested = items.some((it) => Array.isArray(it?.children) && it.children.length > 0);
  if (alreadyNested) {
    return items;
  }
  const map = new Map<any, any>();
  const roots: any[] = [];
  items.forEach((it) => map.set(it.id, { ...it, children: [] }));
  items.forEach((it) => {
    const node = map.get(it.id);
    if (it.parentId && map.has(it.parentId)) {
      map.get(it.parentId).children.push(node);
    } else {
      roots.push(node);
    }
  });
  const sortFn = (a: any, b: any) => Number(a.sortOrder ?? 0) - Number(b.sortOrder ?? 0);
  const sortRecursive = (list: any[]) => {
    list.sort(sortFn);
    list.forEach((n) => {
      if (Array.isArray(n.children) && n.children.length > 0) {
        sortRecursive(n.children);
      }
    });
  };
  sortRecursive(roots);
  return roots;
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.category.name"),
        field: "name",
        attrs: { placeholder: $t("pages.mall.category.namePlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.category.level"),
        field: "level",
        attrs: { placeholder: $t("pages.mall.category.levelAll"), clearable: true },
        options: [
          { label: $t("pages.mall.category.levelRoot"), value: "root" },
          { label: $t("pages.mall.category.levelChild"), value: "child" },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, level, name, ...rest } = query;
      const formValues: Record<string, any> = { ...rest };
      if (name) formValues.name = name;
      const result = await fetchListCategories(
        new PaginationQuery({
          paging: { page: 1, pageSize: 200 },
          formValues,
        })
      );
      const rawItems: any[] = result.items || [];
      let items = ensureTree(rawItems);
      if (level === "root") {
        items = items.map((it) => ({ ...it, children: [] }));
      } else if (level === "child") {
        const flatChildren: any[] = [];
        const collect = (list: any[]) => {
          list.forEach((n) => {
            if (n.parentId) flatChildren.push({ ...n, children: [] });
            if (Array.isArray(n.children) && n.children.length > 0) collect(n.children);
          });
        };
        collect(items);
        items = flatChildren;
      }
      return { items, total: Number(result.total ?? rawItems.length) };
    },
    deleteAction: async (ids: string) => {
      await deleteCategory({ id: ids as any });
    },
    toolbar: [
      {
        name: "expandAll",
        label: $t("pages.mall.category.expandAll"),
        icon: "lucide:chevrons-down",
      },
      {
        name: "collapseAll",
        label: $t("pages.mall.category.collapseAll"),
        icon: "lucide:chevrons-up",
      },
    ],
    toolbarRight: [
      {
        name: "add",
        label: $t("common.button.add"),
        attrs: { type: "primary", plain: false, icon: Plus },
      } as ToolsButton,
    ],
    defaultToolbar: ["refresh", "exports", "filter"],
    tableAttrs: {
      border: true,
      stripe: false,
      rowConfig: { keyField: "id" },
      treeConfig: {
        childrenField: "children",
        expandAll: true,
        indent: 22,
        showLine: true,
      },
    },
    columns: [
      {
        prop: "name",
        label: $t("pages.mall.category.name"),
        minWidth: 260,
        fixed: "left",
        align: "left",
        treeNode: true,
        slotName: "name",
      },
      {
        prop: "slug",
        label: $t("pages.mall.category.slug"),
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
        label: $t("pages.mall.category.createdAt"),
        minWidth: 165,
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
          { name: "addChild", label: $t("pages.mall.category.addChild"), icon: "lucide:plus" },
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

function getVxeTable() {
  return pageRef.value?.tableRef?.tableRef;
}

function handleToolbar(name: string) {
  const vxe = getVxeTable();
  if (name === "expandAll") {
    vxe?.setAllTreeExpand?.(true);
  } else if (name === "collapseAll") {
    vxe?.clearTreeExpand?.();
  }
}

function handleOperate(data: { name: string; row?: any }) {
  if (data.name === "addChild" && data.row) {
    drawerRef.value?.open(undefined, data.row.id);
  } else if (data.name === "expandAll") {
    handleToolbar("expandAll");
  } else if (data.name === "collapseAll") {
    handleToolbar("collapseAll");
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

.cat-name-cell {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  vertical-align: middle;

  &__text {
    font-weight: 500;
    color: var(--el-text-color-primary);
  }
}

.cat-thumb {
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
    background: rgba(255, 255, 255, 0.04);
    border-color: rgba(255, 255, 255, 0.08);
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

.cat-child-badge {
  padding: 1px 7px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 500;
  color: var(--gowind-primary-text);
  background: rgba(59, 130, 246, 0.12);
}

.cat-slug {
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

.cat-muted {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.cat-locales {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 6px;
}

.cat-sort {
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
