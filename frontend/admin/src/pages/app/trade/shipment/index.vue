<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @operate="handleOperate"
    >
      <template #id="scope: any">
        <span class="ship-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #orderId="scope: any">
        <button
          v-if="scope.row.orderId"
          type="button"
          class="ship-order-link tabular-nums"
          @click="router.push('/trade/fulfillment/orders')"
        >
          <span>#{{ scope.row.orderId }}</span>
          <Icon icon="lucide:arrow-up-right" width="12" height="12" class="ship-order-link__icon" />
        </button>
        <span v-else class="ship-muted">-</span>
      </template>

      <template #trackingNumber="scope: any">
        <div v-if="scope.row.trackingNumber" class="ship-tracking">
          <code class="ship-tracking__code">{{ scope.row.trackingNumber }}</code>
          <button
            type="button"
            class="ship-tracking__copy"
            :title="$t('pages.trade.shipment.copyTrackingTitle')"
            @click="copyTracking(scope.row.trackingNumber)"
          >
            <Icon icon="lucide:copy" width="12" height="12" />
          </button>
        </div>
        <span v-else class="ship-muted">-</span>
      </template>
    </ProPage>

    <!-- 创建物流单抽屉 -->
    <ShipmentDrawer ref="drawerRef" @success="handleRefresh" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { Icon } from "@iconify/vue";
import { Plus } from "@element-plus/icons-vue";
import { ElMessage, ElMessageBox } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import ShipmentDrawer from "./shipment-drawer.vue";

import { fetchListShipments, useUpdateShipment } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const { mutateAsync: updateShipment } = useUpdateShipment();
const router = useRouter();

const pageRef = ref();
const drawerRef = ref();

const shipmentStatusTagTypeMap: Record<
  string,
  "success" | "primary" | "warning" | "danger" | "info"
> = {
  PENDING: "warning",
  SHIPPED: "primary",
  DELIVERED: "success",
  STATUS_UNSPECIFIED: "info",
};

const shipmentStatusLabelMap = computed<Record<string, string>>(() => ({
  STATUS_UNSPECIFIED: $t("pages.mall.shipment.statusLabel.STATUS_UNSPECIFIED"),
  PENDING: $t("pages.mall.shipment.statusLabel.PENDING"),
  SHIPPED: $t("pages.mall.shipment.statusLabel.SHIPPED"),
  DELIVERED: $t("pages.mall.shipment.statusLabel.DELIVERED"),
}));

async function copyTracking(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("pages.trade.shipment.copyTrackingSuccess"));
  } catch {
    ElMessage.warning($t("pages.trade.common.copyFailed"));
  }
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.shipment.orderId"),
        field: "orderId",
        attrs: { placeholder: $t("pages.trade.shipment.searchOrderPlaceholder"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.mall.shipment.carrier"),
        field: "carrier",
        attrs: { placeholder: $t("pages.trade.shipment.searchCarrierPlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.shipment.status"),
        field: "status",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: shipmentStatusLabelMap.value.PENDING, value: "PENDING" },
          { label: shipmentStatusLabelMap.value.SHIPPED, value: "SHIPPED" },
          { label: shipmentStatusLabelMap.value.DELIVERED, value: "DELIVERED" },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListShipments(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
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
        label: $t("pages.mall.shipment.id"),
        width: 96,
        align: "center",
        slotName: "id",
      },
      {
        prop: "orderId",
        label: $t("pages.mall.shipment.orderId"),
        width: 110,
        align: "center",
        slotName: "orderId",
      },
      {
        prop: "carrier",
        label: $t("pages.mall.shipment.carrier"),
        minWidth: 130,
      },
      {
        prop: "trackingNumber",
        label: $t("pages.mall.shipment.trackingNumber"),
        minWidth: 200,
        slotName: "trackingNumber",
      },
      {
        prop: "status",
        label: $t("pages.mall.shipment.status"),
        width: 108,
        align: "center",
        cellType: "tag",
        tagTypeMap: shipmentStatusTagTypeMap,
        labelMap: shipmentStatusLabelMap.value,
      },
      {
        prop: "createdAt",
        label: $t("pages.mall.shipment.createdAt"),
        minWidth: 155,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 140,
        cellType: "tool",
        buttons: [
          {
            name: "fulfill",
            label: $t("pages.mall.shipment.fulfill"),
            icon: "lucide:truck",
            attrs: { type: "warning" },
            visible: (row: any) => row.status === "PENDING",
          },
          {
            name: "deliver",
            label: $t("pages.mall.shipment.deliver"),
            icon: "lucide:package-check",
            attrs: { type: "success" },
            visible: (row: any) => row.status === "SHIPPED",
          },
        ],
      },
    ],
  },
}));

async function handleOperate(data: { name: string; row: any }) {
  const { name, row } = data;

  const transitionMap: Record<
    string,
    { target: "SHIPPED" | "DELIVERED"; expected: ("PENDING" | "SHIPPED")[]; confirmKey: string }
  > = {
    fulfill: { target: "SHIPPED", expected: ["PENDING"], confirmKey: "pages.mall.shipment.confirm.fulfill" },
    deliver: { target: "DELIVERED", expected: ["SHIPPED"], confirmKey: "pages.mall.shipment.confirm.deliver" },
  };

  const action = transitionMap[name];
  if (!action) return;

  try {
    await ElMessageBox.confirm($t(action.confirmKey), $t("common.notification.confirmTitle"), {
      type: "warning",
    });
  } catch {
    return;
  }

  try {
    await updateShipment({
      id: row.id,
      values: { status: action.target },
      expectedStatus: action.expected,
    });
    ElMessage.success($t("common.notification.updateSuccess"));
    pageRef.value?.refresh();
  } catch {
    ElMessage.error($t("common.notification.updateFailed"));
  }
}

function handleAdd() {
  drawerRef.value?.open();
}

function handleRefresh() {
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

.ship-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.ship-order-link {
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
    opacity: 0.7;
  }
}

.ship-tracking {
  display: inline-flex;
  align-items: center;
  gap: 6px;

  &__code {
    padding: 2px 6px;
    border-radius: 4px;
    font-size: 12px;
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    color: var(--el-text-color-primary);
    background: var(--el-fill-color-light);

    html.dark & {
      background: rgba(255, 255, 255, 0.06);
    }
  }

  &__copy {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 3px;
    border: none;
    border-radius: 4px;
    background: transparent;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    transition: all 0.15s ease;

    &:hover {
      color: var(--gowind-primary-text);
      background: rgba(59, 130, 246, 0.1);
    }
  }
}

.ship-muted {
  color: var(--el-text-color-placeholder);
}
</style>
