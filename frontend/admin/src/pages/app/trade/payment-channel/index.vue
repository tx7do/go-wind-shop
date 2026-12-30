<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <template #id="scope: any">
        <span class="pc-id tabular-nums">#{{ scope.row.id }}</span>
      </template>

      <template #name="scope: any">
        <span class="pc-name">{{ scope.row.name || "-" }}</span>
      </template>

      <template #channel="scope: any">
        <span class="pc-channel">
          <Icon :icon="channelIcon(scope.row.channel)" width="14" height="14" :class="`pc-channel__icon--${channelTone(scope.row.channel)}`" />
          <span>{{ channelLabel(scope.row.channel) }}</span>
        </span>
      </template>

      <template #appId="scope: any">
        <code v-if="scope.row.appId" class="pc-appid">{{ scope.row.appId }}</code>
        <span v-else class="pc-muted">—</span>
      </template>

      <template #credentialsConfigured="scope: any">
        <el-tag
          v-if="scope.row.channel === 'PAYMENT_CHANNEL_MOCK'"
          size="small"
          effect="plain"
          type="info"
        >
          {{ $t("pages.trade.paymentChannel.noCredentials") }}
        </el-tag>
        <el-tag
          v-else
          size="small"
          effect="plain"
          :type="scope.row.credentialsConfigured ? 'success' : 'danger'"
        >
          {{
            scope.row.credentialsConfigured
              ? $t("pages.mall.paymentChannel.credentialsConfigured")
              : $t("pages.mall.paymentChannel.credentialsMissing")
          }}
        </el-tag>
      </template>
    </ProPage>

    <PaymentChannelDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { Icon } from "@iconify/vue";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import PaymentChannelDrawer from "./payment-channel-drawer.vue";

import { fetchListPaymentChannelConfigs, useDeletePaymentChannelConfig } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

const { mutateAsync: deleteChannel } = useDeletePaymentChannelConfig();

const pageRef = ref();
const drawerRef = ref();

const CHANNEL_LABEL_KEY: Record<string, string> = {
  PAYMENT_CHANNEL_MOCK: "mock",
  PAYMENT_CHANNEL_WECHAT_NATIVE: "wechatNative",
  PAYMENT_CHANNEL_WECHAT_H5: "wechatH5",
  PAYMENT_CHANNEL_ALIPAY_PAGE: "alipayPage",
};

function channelLabel(ch?: string): string {
  return $t(`pages.mall.paymentChannel.channelType.${CHANNEL_LABEL_KEY[ch ?? ""] ?? "mock"}`);
}

function channelIcon(ch?: string): string {
  if (ch?.includes("WECHAT")) return "lucide:message-circle";
  if (ch?.includes("ALIPAY")) return "lucide:wallet";
  return "lucide:flask-conical";
}

function channelTone(ch?: string): string {
  if (ch?.includes("WECHAT")) return "green";
  if (ch?.includes("ALIPAY")) return "blue";
  return "amber";
}

// @ts-ignore - intentional incomplete record mirroring existing convention
const enabledTagTypeMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  true: "success",
  false: "info",
};
const enabledLabelMap = computed<Record<string, string>>(() => ({
  true: $t("pages.mall.paymentChannel.enabledOn"),
  false: $t("pages.mall.paymentChannel.enabledOff"),
}));
// @ts-ignore - intentional incomplete record mirroring existing convention
const sandboxTagTypeMap: Record<string, "success" | "primary" | "warning" | "danger" | "info"> = {
  true: "warning",
  false: "primary",
};
const sandboxLabelMap = computed<Record<string, string>>(() => ({
  true: $t("pages.mall.paymentChannel.sandboxOn"),
  false: $t("pages.mall.paymentChannel.sandboxOff"),
}));

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.mall.paymentChannel.name"),
        field: "name",
        attrs: { placeholder: $t("pages.trade.paymentChannel.namePlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.mall.paymentChannel.channel"),
        field: "channel",
        attrs: { placeholder: $t("pages.trade.common.allChannels"), clearable: true },
        options: [
          { label: channelLabel("PAYMENT_CHANNEL_MOCK"), value: "PAYMENT_CHANNEL_MOCK" },
          { label: channelLabel("PAYMENT_CHANNEL_WECHAT_NATIVE"), value: "PAYMENT_CHANNEL_WECHAT_NATIVE" },
          { label: channelLabel("PAYMENT_CHANNEL_WECHAT_H5"), value: "PAYMENT_CHANNEL_WECHAT_H5" },
          { label: channelLabel("PAYMENT_CHANNEL_ALIPAY_PAGE"), value: "PAYMENT_CHANNEL_ALIPAY_PAGE" },
        ],
      },
      {
        type: "select",
        label: $t("pages.mall.paymentChannel.enabled"),
        field: "enabled",
        attrs: { placeholder: $t("pages.trade.common.allStatus"), clearable: true },
        options: [
          { label: enabledLabelMap.value.true, value: true },
          { label: enabledLabelMap.value.false, value: false },
        ],
      },
      {
        type: "select",
        label: $t("pages.mall.paymentChannel.sandbox"),
        field: "sandbox",
        attrs: { placeholder: $t("pages.trade.common.allModes"), clearable: true },
        options: [
          { label: sandboxLabelMap.value.true, value: true },
          { label: sandboxLabelMap.value.false, value: false },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListPaymentChannelConfigs(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteChannel({ id: ids as any });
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
        label: $t("pages.mall.paymentChannel.name"),
        minWidth: 160,
        align: "left",
        slotName: "name",
      },
      {
        prop: "channel",
        label: $t("pages.mall.paymentChannel.channel"),
        minWidth: 160,
        align: "left",
        slotName: "channel",
      },
      {
        prop: "appId",
        label: $t("pages.mall.paymentChannel.appId"),
        minWidth: 160,
        align: "left",
        slotName: "appId",
      },
      {
        prop: "sandbox",
        label: $t("pages.mall.paymentChannel.sandbox"),
        width: 96,
        align: "center",
        cellType: "tag",
        tagTypeMap: sandboxTagTypeMap,
        labelMap: sandboxLabelMap.value,
      },
      {
        prop: "enabled",
        label: $t("pages.mall.paymentChannel.enabled"),
        width: 96,
        align: "center",
        cellType: "tag",
        tagTypeMap: enabledTagTypeMap,
        labelMap: enabledLabelMap.value,
      },
      {
        prop: "credentialsConfigured",
        label: $t("pages.mall.paymentChannel.credentials"),
        width: 112,
        align: "center",
        slotName: "credentialsConfigured",
      },
      {
        prop: "updatedAt",
        label: $t("pages.mall.paymentChannel.updatedAt"),
        minWidth: 155,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 170,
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

.pc-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.pc-name {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.pc-channel {
  display: inline-flex;
  align-items: center;
  gap: 6px;

  &__icon--green { color: #10b981; }
  &__icon--blue { color: #3b82f6; }
  &__icon--amber { color: #f59e0b; }
}

.pc-appid {
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-light);

  html.dark & {
    background: rgba(255, 255, 255, 0.06);
  }
}

.pc-muted {
  color: var(--el-text-color-placeholder);
}
</style>
