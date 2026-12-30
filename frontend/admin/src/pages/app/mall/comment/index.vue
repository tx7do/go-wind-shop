<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @edit="handleEdit"
      @operate="handleOperate"
    >
      <template #id="scope: any">
        <span class="cmt-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #objectId="scope: any">
        <button
          v-if="scope.row.contentType === 'CONTENT_TYPE_PRODUCT' && scope.row.objectId"
          type="button"
          class="cmt-product-link"
          @click="goProduct(scope.row.objectId)"
        >
          <span>{{ productNameMap.get(Number(scope.row.objectId)) || $t("pages.mall.common.productRef", { id: scope.row.objectId }) }}</span>
          <Icon icon="lucide:arrow-up-right" width="12" height="12" class="cmt-product-link__icon" />
        </button>
        <span v-else class="cmt-muted">#{{ scope.row.objectId ?? "-" }}</span>
      </template>

      <template #content="scope: any">
        <span class="cmt-content" :title="scope.row.content">{{ scope.row.content || "-" }}</span>
      </template>

      <template #createdBy="scope: any">
        <span class="cmt-author tabular-nums">
          {{ scope.row.createdBy ? $t("pages.mall.common.userRef", { id: scope.row.createdBy }) : "-" }}
        </span>
      </template>
    </ProPage>

    <CommentDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, onMounted } from "vue";
import { useRouter } from "vue-router";
import { Icon } from "@iconify/vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import CommentDrawer from "./comment-drawer.vue";

import { fetchListComments, fetchListProducts } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t, useI18n } from "@/core/i18n";

const router = useRouter();
const { locale } = useI18n();

const pageRef = ref();
const drawerRef = ref();

const productOptions = ref<{ label: string; value: number }[]>([]);
const productNameMap = ref<Map<number, string>>(new Map());

function getProductName(prod: any): string {
  const translations = Array.isArray(prod?.translations) ? prod.translations : [];
  const matched =
    translations.find((t: any) => t?.languageCode === locale.value) || translations[0];
  return matched?.name || `#${prod.id}`;
}

async function loadProducts() {
  try {
    const resp = await fetchListProducts(
      new PaginationQuery({ paging: { page: 1, pageSize: 500 } })
    );
    const items = (resp.items || []) as any[];
    const map = new Map<number, string>();
    const opts: { label: string; value: number }[] = [];
    items.forEach((p) => {
      const id = Number(p.id);
      const name = getProductName(p);
      map.set(id, name);
      opts.push({ label: `${name} (#${id})`, value: id });
    });
    productNameMap.value = map;
    productOptions.value = opts;
  } catch {
    productNameMap.value = new Map();
    productOptions.value = [];
  }
}

function goProduct(id: number | string) {
  router.push(`/mall/products/${id}/edit`);
}

onMounted(() => {
  loadProducts();
});

const commentTypeLabelMap = computed<Record<string, string>>(() => ({
  CONTENT_TYPE_PRODUCT: $t("pages.mall.comment.typeLabel.CONTENT_TYPE_PRODUCT"),
  CONTENT_TYPE_SHOP: $t("pages.mall.comment.typeLabel.CONTENT_TYPE_SHOP"),
  CONTENT_TYPE_POST: $t("pages.mall.comment.typeLabel.CONTENT_TYPE_POST"),
}));

// @ts-ignore - intentional incomplete record mirroring existing convention
const commentTypeTagTypeMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  CONTENT_TYPE_PRODUCT: "primary",
  CONTENT_TYPE_SHOP: "warning",
  CONTENT_TYPE_POST: "info",
};

const commentStatusLabelMap = computed<Record<string, string>>(() => ({
  STATUS_PENDING: $t("pages.mall.comment.statusLabel.STATUS_PENDING"),
  STATUS_APPROVED: $t("pages.mall.comment.statusLabel.STATUS_APPROVED"),
  STATUS_REJECTED: $t("pages.mall.comment.statusLabel.STATUS_REJECTED"),
  STATUS_SPAM: $t("pages.mall.comment.statusLabel.STATUS_SPAM"),
}));
// @ts-ignore - intentional incomplete record mirroring existing convention
const commentStatusTagTypeMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  STATUS_PENDING: "warning",
  STATUS_APPROVED: "success",
  STATUS_REJECTED: "danger",
  STATUS_SPAM: "info",
};

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "select",
        label: $t("pages.mall.comment.status"),
        field: "status",
        attrs: { placeholder: $t("pages.mall.common.allStatus"), clearable: true },
        options: [
          { label: commentStatusLabelMap.value.STATUS_PENDING, value: "STATUS_PENDING" },
          { label: commentStatusLabelMap.value.STATUS_APPROVED, value: "STATUS_APPROVED" },
          { label: commentStatusLabelMap.value.STATUS_REJECTED, value: "STATUS_REJECTED" },
          { label: commentStatusLabelMap.value.STATUS_SPAM, value: "STATUS_SPAM" },
        ],
      },
      {
        type: "select",
        label: $t("pages.mall.comment.contentType"),
        field: "contentType",
        attrs: { placeholder: $t("pages.mall.comment.allTypes"), clearable: true },
        options: [
          { label: commentTypeLabelMap.value.CONTENT_TYPE_PRODUCT, value: "CONTENT_TYPE_PRODUCT" },
          { label: commentTypeLabelMap.value.CONTENT_TYPE_SHOP, value: "CONTENT_TYPE_SHOP" },
          { label: commentTypeLabelMap.value.CONTENT_TYPE_POST, value: "CONTENT_TYPE_POST" },
        ],
      },
      {
        type: "select",
        label: $t("pages.mall.comment.relatedProduct"),
        field: "objectId",
        attrs: { placeholder: $t("pages.mall.common.allProducts"), clearable: true, filterable: true },
        options: productOptions.value,
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListComments(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    toolbar: [],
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
        prop: "contentType",
        label: $t("pages.mall.comment.contentType"),
        width: 108,
        align: "center",
        cellType: "tag",
        tagTypeMap: commentTypeTagTypeMap,
        labelMap: commentTypeLabelMap.value,
      },
      {
        prop: "objectId",
        label: $t("pages.mall.comment.relatedObject"),
        minWidth: 180,
        align: "left",
        slotName: "objectId",
      },
      {
        prop: "content",
        label: $t("pages.mall.comment.content"),
        minWidth: 260,
        align: "left",
        slotName: "content",
      },
      {
        prop: "status",
        label: $t("pages.mall.comment.status"),
        width: 100,
        align: "center",
        cellType: "tag",
        tagTypeMap: commentStatusTagTypeMap,
        labelMap: commentStatusLabelMap.value,
      },
      {
        prop: "createdBy",
        label: $t("pages.mall.comment.author"),
        width: 100,
        align: "center",
        slotName: "createdBy",
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.comment.createdAt"),
        minWidth: 150,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 100,
        cellType: "tool",
        buttons: [
          { name: "review", label: $t("pages.mall.comment.review"), icon: "lucide:shield-check" },
        ],
      },
    ],
  },
}));

function handleEdit(row: any) {
  drawerRef.value?.open(row);
}

function handleOperate(data: { name: string; row: any }) {
  if (data.name === "review" && data.row) {
    drawerRef.value?.open(data.row);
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

.cmt-id {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.cmt-product-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 0;
  border: none;
  background: transparent;
  cursor: pointer;
  color: var(--gowind-primary-text);
  font-size: 13px;
  text-align: left;

  &:hover {
    text-decoration: underline;
  }

  &__icon {
    opacity: 0.7;
    flex-shrink: 0;
  }
}

.cmt-content {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--el-text-color-primary);
}

.cmt-author {
  font-size: 12px;
  color: var(--el-text-color-regular);
}

.cmt-muted {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}
</style>
