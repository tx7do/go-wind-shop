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

        <ElFormItem :label="$t('pages.mall.taxRate.region')" prop="region">
          <ElInput
            v-model="formData.region"
            :placeholder="$t('pages.trade.taxRate.regionPlaceholder')"
            clearable
          />
        </ElFormItem>

        <ElFormItem :label="$t('pages.trade.taxRate.taxRateInt')" prop="taxRate">
          <!-- 后端 taxRate 为 int32（整数百分比），小数会被 protojson 拒绝（400） -->
          <div class="w-full space-y-2">
            <ElInputNumber
              v-model="formData.taxRate"
              :min="0"
              :max="100"
              :step="1"
              :step-strictly="true"
              :precision="0"
              style="width: 100%"
            />
            <div class="preset-chips">
              <button
                v-for="preset in RATE_PRESETS"
                :key="preset"
                type="button"
                class="preset-chip tabular-nums"
                :class="{ 'is-active': formData.taxRate === preset }"
                @click="formData.taxRate = preset"
              >
                {{ preset }}%
              </button>
            </div>
          </div>
        </ElFormItem>

        <ElFormItem :label="$t('pages.mall.taxRate.currency')" prop="currency">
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

        <ElFormItem :label="$t('pages.mall.taxRate.status')" prop="status" class="!mb-0">
          <div class="status-segment">
            <button
              type="button"
              class="status-segment__btn"
              :class="{ 'is-active is-success': formData.status === 'ACTIVE' }"
              @click="formData.status = 'ACTIVE'"
            >
              {{ $t("pages.trade.common.active") }}
            </button>
            <button
              type="button"
              class="status-segment__btn"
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

import { useCreateTaxRate, useUpdateTaxRate, fetchGetTaxRate } from "@/api/composables";
import { $t } from "@/core/i18n";
import { DRAWER_WIDTH, CURRENCY_OPTIONS } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{
  success: [];
}>();

const RATE_PRESETS = [0, 3, 6, 9, 13, 17];

const { mutateAsync: createTaxRate } = useCreateTaxRate();
const { mutateAsync: updateTaxRate } = useUpdateTaxRate();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<number>();
const formRef = ref<FormInstance>();

const formData = reactive<{
  region: string;
  taxRate: number;
  status: string;
  currency: string;
}>({
  region: "",
  taxRate: 13,
  status: "ACTIVE",
  currency: "CNY",
});

const formRules: FormRules = {
  region: [{ required: true, message: $t("common.validate.required"), trigger: "blur" }],
  status: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
  currency: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
};

const title = computed(() =>
  isCreate.value ? $t("pages.mall.taxRate.button.create") : $t("pages.mall.taxRate.button.update")
);

const guard = useDrawerCloseGuard(() => ({ ...formData }));

function open(row?: any) {
  visible.value = true;

  if (row) {
    isCreate.value = false;
    currentId.value = row.id;
    fetchGetTaxRate({ id: row.id })
      .then((resp: any) => {
        Object.assign(formData, resp);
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
  formData.taxRate = 13;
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
      await createTaxRate(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateTaxRate({ id: currentId.value!, values });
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

.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.preset-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.preset-chip {
  padding: 4px 11px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 500;
  color: var(--el-text-color-regular);
  background: rgba(148, 163, 184, 0.08);
  border: 1px solid rgba(148, 163, 184, 0.2);
  cursor: pointer;
  transition: all 0.15s ease;

  &:hover {
    border-color: rgba(59, 130, 246, 0.45);
    color: var(--el-text-color-primary);
  }

  &.is-active {
    background: rgba(59, 130, 246, 0.16);
    border-color: rgba(59, 130, 246, 0.45);
    color: #3b82f6;
    font-weight: 600;

    html.dark & {
      color: #60a5fa;
    }
  }
}

.status-segment {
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
