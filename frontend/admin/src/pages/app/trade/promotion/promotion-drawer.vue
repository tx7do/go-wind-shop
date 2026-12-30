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
        <!-- 基本信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("common.section.basic") }}
          </div>

          <ElFormItem :label="$t('pages.mall.promotion.name')" prop="name">
            <ElInput
              v-model="formData.name"
              :placeholder="$t('pages.trade.promotion.namePlaceholder')"
              clearable
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.mall.promotion.promoType')" prop="promoType">
            <div class="segment-control">
              <button
                type="button"
                class="segment-control__btn"
                :class="{ 'is-active is-warning': formData.promoType === 'SPECIAL_PRICE' }"
                @click="formData.promoType = 'SPECIAL_PRICE'"
              >
                {{ $t("pages.mall.promotion.promoTypeLabel.SPECIAL_PRICE") }}
              </button>
              <button
                type="button"
                class="segment-control__btn"
                :class="{ 'is-active is-success': formData.promoType === 'FULL_REDUCTION' }"
                @click="formData.promoType = 'FULL_REDUCTION'"
              >
                {{ $t("pages.mall.promotion.promoTypeLabel.FULL_REDUCTION") }}
              </button>
            </div>
          </ElFormItem>

          <ElFormItem :label="$t('pages.mall.promotion.status')" prop="status" class="!mb-0">
            <div class="segment-control">
              <button
                type="button"
                class="segment-control__btn"
                :class="{ 'is-active is-success': formData.status === 'ACTIVE' }"
                @click="formData.status = 'ACTIVE'"
              >
                {{ $t("pages.mall.promotion.statusLabel.ACTIVE") }}
              </button>
              <button
                type="button"
                class="segment-control__btn"
                :class="{ 'is-active is-info': formData.status === 'INACTIVE' }"
                @click="formData.status = 'INACTIVE'"
              >
                {{ $t("pages.mall.promotion.statusLabel.INACTIVE") }}
              </button>
            </div>
          </ElFormItem>
        </div>

        <!-- 优惠规则与有效期 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.trade.promotion.ruleAndValidity") }}
          </div>

          <template v-if="formData.promoType === 'SPECIAL_PRICE'">
            <ElFormItem :label="$t('pages.mall.promotion.productId')" prop="productId">
              <ElInputNumber
                v-model="formData.productId"
                :min="1"
                :controls="false"
                :placeholder="$t('pages.trade.promotion.productIdPlaceholder')"
                class="!w-full"
              />
              <div class="form-tip">{{ $t("pages.mall.promotion.productIdTip") }}</div>
            </ElFormItem>

            <ElFormItem :label="$t('pages.mall.promotion.specialPrice')" prop="specialPrice">
              <ElInputNumber
                v-model="specialPriceYuan"
                :min="0.01"
                :precision="2"
                :step="1"
                class="!w-full"
              />
              <div class="form-tip">{{ $t("pages.mall.promotion.amountUnitTip") }}</div>
            </ElFormItem>
          </template>

          <div v-if="formData.promoType === 'FULL_REDUCTION'" class="grid grid-cols-2 gap-3">
            <ElFormItem :label="$t('pages.mall.promotion.thresholdAmount')" prop="thresholdAmount">
              <ElInputNumber
                v-model="thresholdYuan"
                :min="0.01"
                :precision="2"
                :step="1"
                class="!w-full"
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.mall.promotion.reductionAmount')" prop="reductionAmount">
              <ElInputNumber
                v-model="reductionYuan"
                :min="0.01"
                :precision="2"
                :step="1"
                class="!w-full"
              />
            </ElFormItem>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <ElFormItem :label="$t('pages.mall.promotion.currency')" prop="currency">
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

            <ElFormItem :label="$t('pages.mall.promotion.priority')" prop="priority">
              <ElInputNumber
                v-model="formData.priority"
                :min="0"
                :max="9999"
                class="!w-full"
              />
            </ElFormItem>
          </div>

          <ElFormItem :label="$t('pages.mall.promotion.validity')" prop="validRange" class="!mb-0">
            <ElDatePicker
              v-model="validRange"
              type="datetimerange"
              placement="bottom-end"
              value-format="x"
              format="YYYY-MM-DD HH:mm"
              :shortcuts="ACTIVITY_DATE_RANGE_SHORTCUTS"
              :start-placeholder="$t('pages.mall.promotion.validFrom')"
              :end-placeholder="$t('pages.mall.promotion.validUntil')"
              class="!w-full"
            />
            <div class="form-tip">{{ $t("pages.mall.promotion.priorityTip") }}</div>
          </ElFormItem>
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

import { useCreatePromotion, useUpdatePromotion, fetchGetPromotion } from "@/api/composables";
import { $t } from "@/core/i18n";
import { CURRENCY_OPTIONS, ACTIVITY_DATE_RANGE_SHORTCUTS } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createPromotion } = useCreatePromotion();
const { mutateAsync: updatePromotion } = useUpdatePromotion();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<number>();
const formRef = ref<FormInstance>();

const formData = reactive<{
  name: string;
  promoType: string;
  productId: number | undefined;
  specialPrice: number;
  thresholdAmount: number;
  reductionAmount: number;
  priority: number;
  currency: string;
  status: string;
}>({
  name: "",
  promoType: "SPECIAL_PRICE",
  productId: undefined,
  specialPrice: 0,
  thresholdAmount: 0,
  reductionAmount: 0,
  priority: 0,
  currency: "CNY",
  status: "ACTIVE",
});

const validRange = ref<[number, number] | null>(null);

const specialPriceYuan = computed({
  get: () => (formData.specialPrice ? formData.specialPrice / 100 : undefined),
  set: (v?: number) => {
    formData.specialPrice = v ? Math.round(v * 100) : 0;
  },
});
const thresholdYuan = computed({
  get: () => (formData.thresholdAmount ? formData.thresholdAmount / 100 : undefined),
  set: (v?: number) => {
    formData.thresholdAmount = v ? Math.round(v * 100) : 0;
  },
});
const reductionYuan = computed({
  get: () => (formData.reductionAmount ? formData.reductionAmount / 100 : undefined),
  set: (v?: number) => {
    formData.reductionAmount = v ? Math.round(v * 100) : 0;
  },
});

const formRules: FormRules = {
  name: [{ required: true, message: $t("common.validate.required"), trigger: "blur" }],
  promoType: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
  currency: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
  status: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
};

const title = computed(() =>
  isCreate.value
    ? $t("pages.mall.promotion.button.create")
    : $t("pages.mall.promotion.button.update")
);

const guard = useDrawerCloseGuard(() => ({ ...formData, validRange: validRange.value }));

function open(row?: any) {
  visible.value = true;

  if (row) {
    isCreate.value = false;
    currentId.value = row.id;
    fetchGetPromotion({ id: row.id })
      .then((resp: any) => {
        formData.name = resp.name ?? "";
        formData.promoType = resp.promoType ?? "SPECIAL_PRICE";
        formData.productId = Number(resp.productId) > 0 ? Number(resp.productId) : undefined;
        formData.specialPrice = Number(resp.specialPrice ?? 0);
        formData.thresholdAmount = Number(resp.thresholdAmount ?? 0);
        formData.reductionAmount = Number(resp.reductionAmount ?? 0);
        formData.priority = resp.priority ?? 0;
        formData.currency = resp.currency ?? "CNY";
        formData.status = resp.status ?? "ACTIVE";
        if (resp.validFrom && resp.validUntil) {
          validRange.value = [
            new Date(resp.validFrom).getTime(),
            new Date(resp.validUntil).getTime(),
          ];
        } else {
          validRange.value = null;
        }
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
  formData.name = "";
  formData.promoType = "SPECIAL_PRICE";
  formData.productId = undefined;
  formData.specialPrice = 0;
  formData.thresholdAmount = 0;
  formData.reductionAmount = 0;
  formData.priority = 0;
  formData.currency = "CNY";
  formData.status = "ACTIVE";
  validRange.value = null;
  formRef.value?.clearValidate();
}

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    const values: Record<string, any> = {
      name: formData.name,
      promoType: formData.promoType,
      priority: formData.priority,
      currency: formData.currency,
      status: formData.status,
    };
    if (formData.promoType === "SPECIAL_PRICE") {
      values.productId = formData.productId;
      values.specialPrice = formData.specialPrice;
    }
    if (formData.promoType === "FULL_REDUCTION") {
      values.thresholdAmount = formData.thresholdAmount;
      values.reductionAmount = formData.reductionAmount;
      values.productId = 0;
    }
    if (validRange.value) {
      values.validFrom = new Date(validRange.value[0]).toISOString();
      values.validUntil = new Date(validRange.value[1]).toISOString();
    }

    if (isCreate.value) {
      await createPromotion(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updatePromotion({ id: currentId.value!, values });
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

.form-tip {
  width: 100%;
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--el-text-color-secondary);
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
