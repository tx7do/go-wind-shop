<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH } }"
    :close-guard="guard.allowClose"
  >
    <div
      class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div
        class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
      >
        {{ $t("common.section.basic") }}
      </div>

      <ElForm
        ref="formRef"
        :model="formData"
        :rules="formRules"
        label-position="top"
        class="drawer-form"
      >
        <ElFormItem :label="$t('pages.mall.shipment.create.orderId')" prop="orderId">
          <ElSelect
            v-model="formData.orderId"
            :placeholder="$t('pages.trade.shipment.orderPlaceholder')"
            clearable
            filterable
            style="width: 100%"
          >
            <ElOption
              v-for="item in orderOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </ElSelect>
        </ElFormItem>

        <ElFormItem :label="$t('pages.mall.shipment.create.carrier')" prop="carrier">
          <ElInput
            v-model="formData.carrier"
            :placeholder="$t('pages.trade.shipment.carrierPlaceholder')"
            clearable
          />
          <div class="carrier-chips">
            <button
              v-for="c in commonCarriers"
              :key="c"
              type="button"
              class="carrier-chip"
              :class="{ 'is-active': formData.carrier === c }"
              @click="formData.carrier = c"
            >
              {{ c }}
            </button>
          </div>
        </ElFormItem>

        <ElFormItem :label="$t('pages.mall.shipment.create.trackingNumber')" prop="trackingNumber">
          <ElInput
            v-model="formData.trackingNumber"
            :placeholder="$t('pages.trade.shipment.trackingPlaceholder')"
            clearable
          />
        </ElFormItem>
      </ElForm>
    </div>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="guard.requestClose(handleClose)">
          {{ $t("common.button.cancel") }}
        </ElButton>
        <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ $t("pages.trade.shipment.createButton") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, watch } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";

import { useCreateShipment, fetchListOrders } from "@/api/composables";
import { $t } from "@/core/i18n";
import { DRAWER_WIDTH } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";
import { PaginationQuery } from "@/core/transport/rest";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createShipment } = useCreateShipment();

const visible = ref(false);
const submitLoading = ref(false);
const formRef = ref<FormInstance>();

const commonCarriers = computed(() => [
  $t("pages.trade.shipment.carriers.sf"),
  $t("pages.trade.shipment.carriers.jd"),
  $t("pages.trade.shipment.carriers.yto"),
  $t("pages.trade.shipment.carriers.zto"),
  $t("pages.trade.shipment.carriers.dhl"),
  $t("pages.trade.shipment.carriers.fedex"),
]);

const formData = reactive<{ orderId: number | undefined; carrier: string; trackingNumber: string }>({
  orderId: undefined,
  carrier: "",
  trackingNumber: "",
});

const formRules = computed<FormRules>(() => ({
  orderId: [{ required: true, message: $t("pages.trade.shipment.orderRequired"), trigger: "change" }],
  carrier: [{ required: true, message: $t("pages.trade.shipment.carrierRequired"), trigger: "blur" }],
  trackingNumber: [{ required: true, message: $t("pages.trade.shipment.trackingRequired"), trigger: "blur" }],
}));

const orderOptions = ref<{ value: number; label: string }[]>([]);

const title = computed(() => $t("pages.mall.shipment.create.title"));

async function loadOptions() {
  try {
    const resp = await fetchListOrders(
      new PaginationQuery({
        paging: { page: 1, pageSize: 200 },
        formValues: { status: "PAID" },
      })
    );
    orderOptions.value = ((resp.items || []) as any[]).map((o) => ({
      value: o.id,
      label: `#${o.id} · ¥${(Number(o.totalAmount ?? 0) / 100).toFixed(2)}`,
    }));
  } catch {
    orderOptions.value = [];
  }
}

const guard = useDrawerCloseGuard(() => ({ ...formData }));

function open() {
  visible.value = true;
  resetForm();
  loadOptions();
  guard.syncBaseline();
}

function handleClose() {
  visible.value = false;
  resetForm();
}

function resetForm() {
  formData.orderId = undefined;
  formData.carrier = "";
  formData.trackingNumber = "";
  formRef.value?.clearValidate();
}

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    await createShipment({
      data: {
        orderId: formData.orderId,
        carrier: formData.carrier,
        trackingNumber: formData.trackingNumber,
      },
    });
    ElMessage.success($t("common.notification.createSuccess"));

    emit("success");
    handleClose();
  } catch (error) {
    if (error !== false) {
      ElMessage.error($t("common.notification.createFailed"));
    }
  } finally {
    submitLoading.value = false;
  }
}

watch(visible, (val) => {
  if (!val) resetForm();
});

defineExpose({
  open,
});
</script>

<style lang="scss" scoped>
.drawer-form {
  :deep(.el-form-item:last-child) {
    margin-bottom: 0;
  }

  :deep(.el-form-item__label) {
    font-size: 12.5px;
    font-weight: 500;
    color: var(--el-text-color-regular);
    padding-bottom: 6px;
  }
}

.carrier-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}

.carrier-chip {
  padding: 2px 9px;
  border-radius: 999px;
  border: 1px solid var(--el-border-color-lighter);
  background: transparent;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  transition: all 0.15s ease;

  html.dark & {
    border-color: #243247;
  }

  &:hover {
    color: var(--el-text-color-primary);
    border-color: var(--el-color-primary-light-5);
  }

  &.is-active {
    color: var(--gowind-primary-text);
    background: rgba(59, 130, 246, 0.14);
    border-color: rgba(59, 130, 246, 0.35);
  }
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
