<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig">
      <template #id="scope: any">
        <span class="pl-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #userId="scope: any">
        <span class="pl-user tabular-nums">
          {{ scope.row.userId ? $t("pages.trade.common.userWithId", { id: scope.row.userId }) : "—" }}
        </span>
      </template>

      <template #delta="scope: any">
        <span
          class="pl-delta tabular-nums"
          :class="Number(scope.row.delta ?? 0) >= 0 ? 'is-plus' : 'is-minus'"
        >
          {{ Number(scope.row.delta ?? 0) >= 0 ? "+" : "" }}{{ Number(scope.row.delta ?? 0).toLocaleString() }}
        </span>
      </template>

      <template #balanceAfter="scope: any">
        <span class="pl-balance tabular-nums">
          {{ Number(scope.row.balanceAfter ?? 0).toLocaleString() }}
        </span>
      </template>

      <template #refOrderId="scope: any">
        <button
          v-if="Number(scope.row.refOrderId) > 0"
          type="button"
          class="pl-link tabular-nums"
          @click="router.push('/trade/fulfillment/orders')"
        >
          <span>#{{ scope.row.refOrderId }}</span>
          <Icon icon="lucide:arrow-up-right" width="12" height="12" class="pl-link__icon" />
        </button>
        <span v-else class="pl-muted">—</span>
      </template>
    </ProPage>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { useRouter } from "vue-router";
import { Icon } from "@iconify/vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";

import { fetchListPointsLedgers } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const router = useRouter();
const pageRef = ref();

const pointsTypeLabelMap = computed<Record<string, string>>(() => ({
  EARN: $t("pages.mall.points.typeLabel.earn"),
  POINTS_TYPE_EARN: $t("pages.mall.points.typeLabel.earn"),
  POINTS_TYPE_CHECK_IN: $t("pages.mall.points.typeLabel.checkIn"),
  DEDUCT: $t("pages.mall.points.typeLabel.deduct"),
  POINTS_TYPE_DEDUCT: $t("pages.mall.points.typeLabel.deduct"),
  REDEEM: $t("pages.mall.points.typeLabel.redeem"),
  ADJUST: $t("pages.mall.points.typeLabel.adjust"),
}));
// @ts-ignore - intentional incomplete record mirroring existing convention
const pointsTypeTagTypeMap: Record<
  string,
  "success" | "primary" | "warning" | "danger" | "info"
> = {
  EARN: "success",
  POINTS_TYPE_EARN: "success",
  POINTS_TYPE_CHECK_IN: "primary",
  DEDUCT: "warning",
  POINTS_TYPE_DEDUCT: "warning",
  REDEEM: "warning",
  ADJUST: "info",
};

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.points.userId"),
        field: "userId",
        attrs: { placeholder: $t("pages.trade.common.userIdPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.points.type"),
        field: "type",
        attrs: { placeholder: $t("pages.trade.common.allTypes"), clearable: true },
        options: [
          { label: $t("pages.mall.points.typeLabel.earn"), value: "POINTS_TYPE_EARN" },
          { label: $t("pages.mall.points.typeLabel.checkIn"), value: "POINTS_TYPE_CHECK_IN" },
          { label: $t("pages.mall.points.typeLabel.deduct"), value: "POINTS_TYPE_DEDUCT" },
        ],
      },
      {
        type: "input",
        label: $t("pages.mall.points.refOrderId"),
        field: "refOrderId",
        attrs: { placeholder: $t("pages.trade.pointsLedger.refOrderPlaceholder"), clearable: true },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListPointsLedgers(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async () => {},
    toolbar: [],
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
        prop: "userId",
        label: $t("pages.trade.pointsLedger.colUser"),
        width: 104,
        align: "center",
        slotName: "userId",
      },
      {
        prop: "type",
        label: $t("pages.mall.points.type"),
        width: 96,
        align: "center",
        cellType: "tag",
        tagTypeMap: pointsTypeTagTypeMap,
        labelMap: pointsTypeLabelMap.value,
      },
      {
        prop: "delta",
        label: $t("pages.mall.points.delta"),
        width: 112,
        align: "right",
        slotName: "delta",
      },
      {
        prop: "balanceAfter",
        label: $t("pages.mall.points.balanceAfter"),
        width: 116,
        align: "right",
        slotName: "balanceAfter",
      },
      {
        prop: "reason",
        label: $t("pages.mall.points.reason"),
        minWidth: 160,
        align: "left",
      },
      {
        prop: "refOrderId",
        label: $t("pages.mall.points.refOrderId"),
        width: 110,
        align: "center",
        slotName: "refOrderId",
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.points.createdAt"),
        minWidth: 155,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
    ],
  },
}));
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

.pl-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.pl-user {
  font-size: 13px;
  color: var(--el-text-color-regular);
}

.pl-delta {
  font-size: 13.5px;
  font-weight: 700;

  &.is-plus {
    color: #10b981;
  }

  &.is-minus {
    color: #f43f5e;
  }
}

.pl-balance {
  font-size: 13px;
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.pl-link {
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

.pl-muted {
  color: var(--el-text-color-placeholder);
}
</style>
