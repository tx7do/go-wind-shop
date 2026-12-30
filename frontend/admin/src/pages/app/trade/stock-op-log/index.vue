<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <div class="sol-alert">
      <Icon icon="lucide:info" width="15" height="15" class="sol-alert__icon" />
      <span>{{ $t("pages.mall.stockOpLog.alert") }}</span>
    </div>

    <ProPage ref="pageRef" :config="pageConfig">
      <template #id="scope: any">
        <span class="sol-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #skuId="scope: any">
        <code v-if="scope.row.skuId" class="sol-sku tabular-nums">#{{ scope.row.skuId }}</code>
        <span v-else class="sol-muted">—</span>
      </template>

      <template #productId="scope: any">
        <button
          v-if="Number(scope.row.productId) > 0"
          type="button"
          class="sol-link tabular-nums"
          @click="router.push(`/mall/products/${scope.row.productId}/edit?step=1`)"
        >
          <span>#{{ scope.row.productId }}</span>
          <Icon icon="lucide:arrow-up-right" width="12" height="12" class="sol-link__icon" />
        </button>
        <span v-else class="sol-muted">—</span>
      </template>

      <template #delta="scope: any">
        <span
          class="sol-delta tabular-nums"
          :class="Number(scope.row.delta ?? 0) >= 0 ? 'is-plus' : 'is-minus'"
        >
          {{ Number(scope.row.delta ?? 0) >= 0 ? "+" : "" }}{{ scope.row.delta ?? 0 }}
        </span>
      </template>

      <template #change="scope: any">
        <span class="sol-change tabular-nums">
          <span class="sol-change__before">{{ scope.row.stockBefore ?? 0 }}</span>
          <span class="sol-change__arrow">→</span>
          <span class="sol-change__after">{{ scope.row.stockAfter ?? 0 }}</span>
        </span>
      </template>

      <template #refId="scope: any">
        <button
          v-if="Number(scope.row.refId) > 0"
          type="button"
          class="sol-link tabular-nums"
          @click="router.push('/trade/fulfillment/orders')"
        >
          <span>#{{ scope.row.refId }}</span>
          <Icon icon="lucide:arrow-up-right" width="12" height="12" class="sol-link__icon" />
        </button>
        <span v-else class="sol-muted">—</span>
      </template>

      <template #createdBy="scope: any">
        <span v-if="Number(scope.row.createdBy) > 0" class="sol-user tabular-nums">
          {{ $t("pages.trade.common.userWithId", { id: scope.row.createdBy }) }}
        </span>
        <span v-else class="sol-muted">{{ $t("pages.trade.common.system") }}</span>
      </template>

      <template #remark="scope: any">
        <span v-if="scope.row.remark && scope.row.remark !== '-'" class="sol-remark">
          {{ scope.row.remark }}
        </span>
        <span v-else class="sol-muted">—</span>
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

import { fetchListStockOpLogs } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const router = useRouter();
const pageRef = ref();

const reasonLabelMap = computed<Record<string, string>>(() => ({
  ORDER_DEDUCT: $t("pages.mall.stockOpLog.reasonLabel.ORDER_DEDUCT"),
  CANCEL_RESTORE: $t("pages.mall.stockOpLog.reasonLabel.CANCEL_RESTORE"),
  REFUND_RESTORE: $t("pages.mall.stockOpLog.reasonLabel.REFUND_RESTORE"),
  MANUAL_ADJUST: $t("pages.mall.stockOpLog.reasonLabel.MANUAL_ADJUST"),
}));

// @ts-ignore - intentional incomplete record mirroring existing convention
const reasonTagTypeMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  ORDER_DEDUCT: "info",
  CANCEL_RESTORE: "warning",
  REFUND_RESTORE: "warning",
  MANUAL_ADJUST: "primary",
};

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        field: "skuId",
        label: $t("pages.mall.stockOpLog.skuId"),
        attrs: { placeholder: $t("pages.trade.common.skuIdPlaceholder"), clearable: true },
      },
      {
        type: "select",
        field: "reason",
        label: $t("pages.mall.stockOpLog.reason"),
        attrs: { placeholder: $t("pages.trade.common.allReasons"), clearable: true },
        options: [
          { label: reasonLabelMap.value.ORDER_DEDUCT, value: "ORDER_DEDUCT" },
          { label: reasonLabelMap.value.CANCEL_RESTORE, value: "CANCEL_RESTORE" },
          { label: reasonLabelMap.value.REFUND_RESTORE, value: "REFUND_RESTORE" },
          { label: reasonLabelMap.value.MANUAL_ADJUST, value: "MANUAL_ADJUST" },
        ],
      },
      {
        type: "input",
        field: "refId",
        label: $t("pages.mall.stockOpLog.refId"),
        attrs: { placeholder: $t("pages.trade.stockOpLog.refIdPlaceholder"), clearable: true },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListStockOpLogs(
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
        width: 78,
        align: "center",
        slotName: "id",
      },
      {
        prop: "skuId",
        label: $t("pages.mall.stockOpLog.skuId"),
        width: 100,
        align: "center",
        slotName: "skuId",
      },
      {
        prop: "productId",
        label: $t("pages.mall.stockOpLog.productId"),
        width: 96,
        align: "center",
        slotName: "productId",
      },
      {
        prop: "delta",
        label: $t("pages.mall.stockOpLog.delta"),
        width: 92,
        align: "right",
        slotName: "delta",
      },
      {
        prop: "stockBefore",
        label: $t("pages.trade.stockOpLog.colChange"),
        width: 116,
        align: "center",
        slotName: "change",
      },
      {
        prop: "reason",
        label: $t("pages.mall.stockOpLog.reason"),
        width: 108,
        align: "center",
        cellType: "tag",
        tagTypeMap: reasonTagTypeMap,
        labelMap: reasonLabelMap.value,
      },
      {
        prop: "refId",
        label: $t("pages.mall.stockOpLog.refId"),
        width: 100,
        align: "center",
        slotName: "refId",
      },
      {
        prop: "remark",
        label: $t("pages.mall.stockOpLog.remark"),
        minWidth: 160,
        align: "left",
        slotName: "remark",
      },
      {
        prop: "createdBy",
        label: $t("pages.mall.stockOpLog.createdBy"),
        width: 96,
        align: "center",
        slotName: "createdBy",
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.stockOpLog.createdAt"),
        minWidth: 152,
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

.sol-alert {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 14px;
  padding: 9px 14px;
  border-radius: 8px;
  font-size: 12.5px;
  line-height: 1.4;
  color: #475569;
  background-color: rgba(148, 163, 184, 0.08);
  border: 1px solid rgba(148, 163, 184, 0.22);

  html.dark & {
    color: #94a3b8;
    background-color: rgba(148, 163, 184, 0.06);
    border-color: rgba(148, 163, 184, 0.16);
  }

  &__icon {
    flex-shrink: 0;
    color: #60a5fa;
  }
}

.sol-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.sol-sku {
  display: inline-block;
  padding: 2px 7px;
  border-radius: 5px;
  font-size: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--el-text-color-regular);
  background: rgba(148, 163, 184, 0.12);
}

.sol-delta {
  font-size: 13.5px;
  font-weight: 700;

  &.is-plus {
    color: #10b981;
  }

  &.is-minus {
    color: #f43f5e;
  }
}

.sol-change {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12.5px;

  &__before {
    color: var(--el-text-color-secondary);
  }

  &__arrow {
    color: var(--el-text-color-placeholder);
  }

  &__after {
    font-weight: 600;
    color: var(--el-text-color-primary);
  }
}

.sol-link {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  border: none;
  background: transparent;
  padding: 0;
  cursor: pointer;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--gowind-primary-text);

  &:hover {
    text-decoration: underline;
  }

  &__icon {
    opacity: 0.72;
  }
}

.sol-user,
.sol-remark {
  font-size: 12.5px;
  color: var(--el-text-color-regular);
}

.sol-muted {
  color: var(--el-text-color-placeholder);
}
</style>
