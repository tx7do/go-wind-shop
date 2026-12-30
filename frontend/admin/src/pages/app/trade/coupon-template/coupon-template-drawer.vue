<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: '540px' } }"
    :close-guard="guard.allowClose"
  >
    <ElForm
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <div class="space-y-4">
        <!-- 优惠规则 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.trade.couponTemplate.ruleSection") }}
          </div>

          <ElFormItem :label="$t('pages.mall.couponTemplate.discountType')" prop="discountType">
            <div class="segment-control">
              <button
                type="button"
                class="segment-control__btn"
                :class="{ 'is-active is-primary': formData.discountType === 'FIXED_AMOUNT' }"
                @click="formData.discountType = 'FIXED_AMOUNT'"
              >
                {{ $t("pages.trade.couponTemplate.fixedAmount") }}
              </button>
              <button
                type="button"
                class="segment-control__btn"
                :class="{ 'is-active is-warning': formData.discountType === 'PERCENTAGE' }"
                @click="formData.discountType = 'PERCENTAGE'"
              >
                {{ $t("pages.trade.couponTemplate.percentage") }}
              </button>
            </div>
          </ElFormItem>

          <div class="grid grid-cols-2 gap-3">
            <ElFormItem
              v-if="formData.discountType === 'FIXED_AMOUNT'"
              :label="$t('pages.trade.couponTemplate.discountValueYuan')"
              prop="discountValue"
            >
              <ElInputNumber
                v-model="discountValueYuan"
                :min="0"
                :precision="2"
                :step="1"
                style="width: 100%"
              />
            </ElFormItem>

            <ElFormItem
              v-if="formData.discountType === 'PERCENTAGE'"
              :label="$t('pages.trade.couponTemplate.discountPercentage')"
              prop="discountPercentage"
            >
              <ElInputNumber
                v-model="formData.discountPercentage"
                :min="0"
                :max="100"
                :step="1"
                :precision="0"
                style="width: 100%"
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.mall.couponTemplate.currency')" prop="currency">
              <ElSelect
                v-model="formData.currency"
                filterable
                :placeholder="$t('common.placeholder.select')"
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
          </div>

          <ElFormItem :label="$t('pages.mall.couponTemplate.status')" prop="status" class="!mb-0">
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

        <!-- 核销限制与有效期 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.trade.couponTemplate.limitSection") }}
          </div>

          <div class="grid grid-cols-2 gap-3">
            <ElFormItem :label="$t('pages.mall.couponTemplate.maxRedemptions')" prop="maxRedemptions">
              <ElInputNumber
                v-model="formData.maxRedemptions"
                :min="0"
                :step="1"
                :precision="0"
                style="width: 100%"
              />
            </ElFormItem>

            <ElFormItem
              :label="$t('pages.mall.couponTemplate.maxRedemptionsPerUser')"
              prop="maxRedemptionsPerUser"
            >
              <ElInputNumber
                v-model="formData.maxRedemptionsPerUser"
                :min="0"
                :step="1"
                :precision="0"
                style="width: 100%"
              />
            </ElFormItem>
          </div>

          <ElFormItem :label="$t('pages.trade.couponTemplate.validity')" prop="validRange">
            <ElDatePicker
              v-model="validRange"
              type="datetimerange"
              placement="bottom-end"
              format="YYYY-MM-DD HH:mm"
              value-format="YYYY-MM-DDTHH:mm:ss[Z]"
              :shortcuts="ACTIVITY_DATE_RANGE_SHORTCUTS"
              :start-placeholder="$t('pages.trade.common.startTime')"
              :end-placeholder="$t('pages.trade.common.endTime')"
              style="width: 100%"
            />
          </ElFormItem>

          <div class="flex items-center justify-between gap-4 border-t border-slate-200 pt-3 dark:border-[#243247]">
            <div>
              <div class="text-sm font-medium text-slate-700 dark:text-slate-200">
                {{ $t("pages.mall.couponTemplate.claimable") }}
              </div>
              <div class="mt-0.5 text-xs text-slate-400">
                {{ $t("pages.trade.couponTemplate.claimableTip") }}
              </div>
            </div>
            <ElSwitch v-model="formData.claimable" />
          </div>
        </div>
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
  useCreateCouponTemplate,
  useUpdateCouponTemplate,
  fetchGetCouponTemplate,
} from "@/api/composables";
import { $t } from "@/core/i18n";
import { CURRENCY_OPTIONS, ACTIVITY_DATE_RANGE_SHORTCUTS } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createCouponTemplate } = useCreateCouponTemplate();
const { mutateAsync: updateCouponTemplate } = useUpdateCouponTemplate();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<number>();
const formRef = ref<FormInstance>();

const formData = reactive<{
  discountType: string;
  discountValue: number; // 分
  discountPercentage: number;
  maxRedemptions: number;
  maxRedemptionsPerUser: number;
  status: string;
  currency: string;
  claimable: boolean;
}>({
  discountType: "FIXED_AMOUNT",
  discountValue: 0,
  discountPercentage: 0,
  maxRedemptions: 0,
  maxRedemptionsPerUser: 0,
  status: "ACTIVE",
  currency: "CNY",
  claimable: false,
});

const validRange = ref<[string, string] | null>(null);

const discountValueYuan = computed({
  get: () => Number(((formData.discountValue ?? 0) / 100).toFixed(2)),
  set: (v?: number) => {
    formData.discountValue = v ? Math.round(v * 100) : 0;
  },
});

const formRules: FormRules = {
  discountType: [{ required: true, message: $t("common.validation.required"), trigger: "change" }],
  status: [{ required: true, message: $t("common.validation.required"), trigger: "change" }],
  currency: [{ required: true, message: $t("common.validation.required"), trigger: "change" }],
};

const title = computed(() =>
  isCreate.value
    ? $t("pages.mall.couponTemplate.button.create")
    : $t("pages.mall.couponTemplate.button.update")
);

const guard = useDrawerCloseGuard(() => ({ ...formData, validRange: validRange.value }));

function open(row?: any) {
  visible.value = true;

  if (row) {
    isCreate.value = false;
    currentId.value = row.id;
    fetchGetCouponTemplate({ id: row.id })
      .then((resp: any) => {
        formData.discountType = resp.discountType ?? "FIXED_AMOUNT";
        formData.discountValue = Number(resp.discountValue ?? 0);
        formData.discountPercentage = Number(resp.discountPercentage ?? 0);
        formData.maxRedemptions = Number(resp.maxRedemptions ?? 0);
        formData.maxRedemptionsPerUser = Number(resp.maxRedemptionsPerUser ?? 0);
        formData.status = resp.status ?? "ACTIVE";
        formData.currency = resp.currency ?? "CNY";
        formData.claimable = Boolean(resp.claimable);
        validRange.value =
          resp.validFrom && resp.validUntil ? [resp.validFrom, resp.validUntil] : null;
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
  formData.discountType = "FIXED_AMOUNT";
  formData.discountValue = 0;
  formData.discountPercentage = 0;
  formData.maxRedemptions = 0;
  formData.maxRedemptionsPerUser = 0;
  formData.status = "ACTIVE";
  formData.currency = "CNY";
  formData.claimable = false;
  validRange.value = null;
  formRef.value?.clearValidate();
}

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    const values: Record<string, any> = { ...formData };
    if (validRange.value && validRange.value.length === 2) {
      values.validFrom = validRange.value[0];
      values.validUntil = validRange.value[1];
    }

    if (isCreate.value) {
      await createCouponTemplate(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateCouponTemplate({ id: currentId.value!, values });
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

    &.is-active.is-primary {
      background: rgba(59, 130, 246, 0.16);
      border-color: rgba(59, 130, 246, 0.35);
      color: #3b82f6;
      font-weight: 600;

      html.dark & {
        color: #60a5fa;
      }
    }

    &.is-active.is-success {
      background: rgba(16, 185, 129, 0.16);
      border-color: rgba(16, 185, 129, 0.35);
      color: #059669;
      font-weight: 600;

      html.dark & {
        color: #34d399;
      }
    }

    &.is-active.is-warning {
      background: rgba(245, 158, 11, 0.16);
      border-color: rgba(245, 158, 11, 0.35);
      color: #d97706;
      font-weight: 600;

      html.dark & {
        color: #fbbf24;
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
