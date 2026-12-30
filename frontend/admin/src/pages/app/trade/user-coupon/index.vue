<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd">
      <template #id="scope: any">
        <span class="uc-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #userId="scope: any">
        <span class="uc-user tabular-nums">
          {{ scope.row.userId ? $t("pages.trade.common.userWithId", { id: scope.row.userId }) : "—" }}
        </span>
      </template>

      <template #couponTemplateId="scope: any">
        <button
          v-if="scope.row.couponTemplateId"
          type="button"
          class="uc-link tabular-nums"
          @click="router.push('/trade/marketing/coupon-templates')"
        >
          <span>{{ $t("pages.trade.common.templateWithId", { id: scope.row.couponTemplateId }) }}</span>
          <Icon icon="lucide:arrow-up-right" width="12" height="12" class="uc-link__icon" />
        </button>
        <span v-else class="uc-muted">—</span>
      </template>
    </ProPage>

    <UserCouponDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { useRouter } from "vue-router";
import { Icon } from "@iconify/vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import UserCouponDrawer from "./user-coupon-drawer.vue";

import { fetchListUserCoupons, useDeleteUserCoupon } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const router = useRouter();
const { mutateAsync: deleteUserCoupon } = useDeleteUserCoupon();

const pageRef = ref();
const drawerRef = ref();

const userCouponStatusLabelMap = computed<Record<string, string>>(() => ({
  STATUS_UNSPECIFIED: $t("pages.mall.userCoupon.statusLabel.STATUS_UNSPECIFIED"),
  UNUSED: $t("pages.mall.userCoupon.statusLabel.UNUSED"),
  USED: $t("pages.mall.userCoupon.statusLabel.USED"),
  EXPIRED: $t("pages.mall.userCoupon.statusLabel.EXPIRED"),
}));
// @ts-ignore - intentional incomplete record mirroring existing convention
const userCouponStatusTagTypeMap: Record<
  string,
  "success" | "primary" | "warning" | "danger" | "info"
> = {
  UNUSED: "primary",
  USED: "success",
  EXPIRED: "info",
};

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.userCoupon.userId"),
        field: "userId",
        attrs: { placeholder: $t("pages.trade.common.userIdPlaceholder"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.mall.userCoupon.couponTemplateId"),
        field: "couponTemplateId",
        attrs: { placeholder: $t("pages.trade.userCoupon.templatePlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.userCoupon.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: userCouponStatusLabelMap.value.UNUSED, value: "UNUSED" },
          { label: userCouponStatusLabelMap.value.USED, value: "USED" },
          { label: userCouponStatusLabelMap.value.EXPIRED, value: "EXPIRED" },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListUserCoupons(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteUserCoupon({ id: ids as any });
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
        width: 84,
        align: "center",
        slotName: "id",
      },
      {
        prop: "userId",
        label: $t("pages.mall.userCoupon.userId"),
        minWidth: 120,
        align: "center",
        slotName: "userId",
      },
      {
        prop: "couponTemplateId",
        label: $t("pages.trade.userCoupon.colTemplate"),
        minWidth: 132,
        align: "center",
        slotName: "couponTemplateId",
      },
      {
        prop: "status",
        label: $t("pages.mall.userCoupon.status"),
        width: 110,
        align: "center",
        cellType: "tag",
        tagTypeMap: userCouponStatusTagTypeMap,
        labelMap: userCouponStatusLabelMap.value,
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.userCoupon.createdAt"),
        minWidth: 155,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 110,
        cellType: "tool",
        buttons: [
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

.uc-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.uc-user {
  font-size: 13px;
  color: var(--el-text-color-regular);
}

.uc-link {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 0;
  border: none;
  background: transparent;
  cursor: pointer;
  font-size: 13px;
  font-weight: 600;
  color: var(--gowind-primary-text);

  &:hover {
    text-decoration: underline;
  }

  &__icon {
    opacity: 0.72;
  }
}

.uc-muted {
  color: var(--el-text-color-placeholder);
}
</style>
