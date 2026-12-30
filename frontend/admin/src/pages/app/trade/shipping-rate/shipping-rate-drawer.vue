<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH } }"
    :close-guard="guard.allowClose"
  >
    <ElForm
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
        >
          {{ $t("common.section.basic") }}
        </div>

        <ElFormItem :label="$t('pages.mall.shippingRate.region')" prop="region">
          <ElInput
            v-model="formData.region"
            :placeholder="$t('pages.trade.shippingRate.regionPlaceholder')"
            clearable
          />
        </ElFormItem>

        <div class="grid grid-cols-2 gap-3">
          <ElFormItem :label="$t('pages.trade.shippingRate.baseFeeYuan')" prop="baseFee">
            <ElInputNumber
              v-model="baseFeeYuan"
              :min="0"
              :precision="2"
              :step="1"
              style="width: 100%"
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.trade.shippingRate.perUnitFeeYuan')" prop="perUnitFee">
            <ElInputNumber
              v-model="perUnitFeeYuan"
              :min="0"
              :precision="2"
              :step="0.5"
              style="width: 100%"
            />
          </ElFormItem>
        </div>

        <ElFormItem :label="$t('pages.mall.shippingRate.currency')" prop="currency">
          <ElSelect
            v-model="formData.currency"
            filterable
            allow-create
            default-first-option
            :placeholder="$t('pages.trade.common.currencyPlaceholder')"
            style="width: 100%"
          >
            <ElOption
              v-for="item in CURRENCY_OPTIONS"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </ElSelect>
        </ElFormItem>

        <ElFormItem :label="$t('pages.mall.shippingRate.status')" prop="status" class="!mb-0">
          <div class="segment-control">
            <button
              type="button"
              class="segment-control__btn"
              :class="{ 'is-active is-success': formData.status === 'ACTIVE' }"
              @click="formData.status = 'ACTIVE'"
            >
              {{ $t("pages.trade.common.active") }}
            </button>
            <button
              type="button"
              class="segment-control__btn"
              :class="{ 'is-active is-info': formData.status === 'INACTIVE' }"
              @click="formData.status = 'INACTIVE'"
            >
              {{ $t("pages.trade.common.inactive") }}
            </button>
          </div>
        </ElFormItem>
      </div>
    </ElForm>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="guard.requestClose(handleClose)">
          {{ $t("common.button.cancel") }}
        </ElButton>
        <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ $t("common.button.confirm") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, watch } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";

import {
  useCreateShippingRate,
  useUpdateShippingRate,
  fetchGetShippingRate,
} from "@/api/composables";
import { $t } from "@/core/i18n";
import { DRAWER_WIDTH, CURRENCY_OPTIONS } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createShippingRate } = useCreateShippingRate();
const { mutateAsync: updateShippingRate } = useUpdateShippingRate();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<number>();
const formRef = ref<FormInstance>();

const formData = reactive<{
  region: string;
  baseFee: number; // 分
  perUnitFee: number; // 分
  status: string;
  currency: string;
}>({
  region: "",
  baseFee: 0,
  perUnitFee: 0,
  status: "ACTIVE",
  currency: "CNY",
});

const baseFeeYuan = computed({
  get: () => Number(((formData.baseFee ?? 0) / 100).toFixed(2)),
  set: (v?: number) => {
    formData.baseFee = v ? Math.round(v * 100) : 0;
  },
});

const perUnitFeeYuan = computed({
  get: () => Number(((formData.perUnitFee ?? 0) / 100).toFixed(2)),
  set: (v?: number) => {
    formData.perUnitFee = v ? Math.round(v * 100) : 0;
  },
});

const formRules: FormRules = {
  region: [{ required: true, message: $t("common.validate.required"), trigger: "blur" }],
  status: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
  currency: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
};

const title = computed(() =>
  isCreate.value
    ? $t("pages.mall.shippingRate.button.create")
    : $t("pages.mall.shippingRate.button.update")
);

const guard = useDrawerCloseGuard(() => ({ ...formData }));

function open(row?: any) {
  visible.value = true;

  if (row) {
    isCreate.value = false;
    currentId.value = row.id;
    fetchGetShippingRate({ id: row.id })
      .then((resp: any) => {
        formData.region = resp.region ?? "";
        formData.baseFee = Number(resp.baseFee ?? 0);
        formData.perUnitFee = Number(resp.perUnitFee ?? 0);
        formData.status = resp.status ?? "ACTIVE";
        formData.currency = resp.currency ?? "CNY";
        guard.syncBaseline();
      })
      .catch(() => {
        ElMessage.error($t("common.message.error"));
      });
  } else {
    isCreate.value = true;
    currentId.value = undefined;
    resetForm();
  }

  guard.syncBaseline();
}

function handleClose() {
  visible.value = false;
  resetForm();
}

function resetForm() {
  formData.region = "";
  formData.baseFee = 0;
  formData.perUnitFee = 0;
  formData.status = "ACTIVE";
  formData.currency = "CNY";
  formRef.value?.clearValidate();
}

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    const values = { ...formData };

    if (isCreate.value) {
      await createShippingRate(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateShippingRate({ id: currentId.value!, values });
      ElMessage.success($t("common.notification.updateSuccess"));
    }

    emit("success");
    handleClose();
  } catch (error) {
    if (error !== false) {
      ElMessage.error(
        isCreate.value
          ? $t("common.notification.createFailed")
          : $t("common.notification.updateFailed")
      );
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
  padding-right: 4px;
}

.segment-control {
  width: 100%;
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 6px;
  padding: 4px;
  border-radius: 8px;
  background: rgba(148, 163, 184, 0.06);
  border: 1px solid var(--el-border-color-lighter);

  &__btn {
    border: 1px solid transparent;
    background: transparent;
    border-radius: 6px;
    padding: 7px 10px;
    font-size: 13px;
    font-weight: 500;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    transition: all 0.15s ease;

    &.is-active.is-success {
      background: rgba(16, 185, 129, 0.16);
      border-color: rgba(16, 185, 129, 0.35);
      color: #059669;
      font-weight: 600;

      html.dark & {
        color: #34d399;
      }
    }

    &.is-active.is-info {
      background: rgba(148, 163, 184, 0.16);
      border-color: rgba(148, 163, 184, 0.35);
      color: var(--el-text-color-primary);
      font-weight: 600;
    }
  }
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
