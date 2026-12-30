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

          <ElFormItem :label="$t('pages.mall.seckill.name')" prop="name">
            <ElInput
              v-model="formData.name"
              :placeholder="$t('pages.trade.seckill.namePlaceholder')"
              clearable
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.mall.seckill.status')" prop="status" class="!mb-0">
            <div class="segment-control">
              <button
                type="button"
                class="segment-control__btn"
                :class="{ 'is-active is-success': formData.status === 'ACTIVE' }"
                @click="formData.status = 'ACTIVE'"
              >
                {{ $t("pages.mall.seckill.statusLabel.active") }}
              </button>
              <button
                type="button"
                class="segment-control__btn"
                :class="{ 'is-active is-info': formData.status === 'INACTIVE' }"
                @click="formData.status = 'INACTIVE'"
              >
                {{ $t("pages.mall.seckill.statusLabel.inactive") }}
              </button>
            </div>
          </ElFormItem>
        </div>

        <!-- 价格、库存与时间 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.trade.seckill.ruleSection") }}
          </div>

          <div class="grid grid-cols-2 gap-3">
            <ElFormItem :label="$t('pages.mall.seckill.skuId')" prop="skuId">
              <ElInputNumber
                v-model="formData.skuId"
                :min="1"
                :step="1"
                :step-strictly="true"
                :precision="0"
                style="width: 100%"
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.trade.seckill.priceYuan')" prop="seckillPriceYuan">
              <ElInputNumber
                v-model="formData.seckillPriceYuan"
                :min="0.01"
                :precision="2"
                :step="1"
                style="width: 100%"
              />
            </ElFormItem>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <ElFormItem :label="$t('pages.mall.seckill.totalStock')" prop="totalStock">
              <ElInputNumber
                v-model="formData.totalStock"
                :min="1"
                :step="1"
                :step-strictly="true"
                :precision="0"
                style="width: 100%"
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.mall.seckill.perUserLimit')" prop="perUserLimit">
              <ElInputNumber
                v-model="formData.perUserLimit"
                :min="1"
                :step="1"
                :step-strictly="true"
                :precision="0"
                style="width: 100%"
              />
            </ElFormItem>
          </div>

          <ElFormItem :label="$t('pages.mall.seckill.validRange')" prop="validRange" class="!mb-0">
            <ElDatePicker
              v-model="formData.validRange"
              type="datetimerange"
              placement="bottom-end"
              value-format="YYYY-MM-DDTHH:mm:ss[Z]"
              format="YYYY-MM-DD HH:mm"
              :shortcuts="ACTIVITY_DATE_RANGE_SHORTCUTS"
              :start-placeholder="$t('pages.trade.common.startTime')"
              :end-placeholder="$t('pages.trade.common.endTime')"
              style="width: 100%"
            />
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

import {
  useCreateSeckillActivity,
  useUpdateSeckillActivity,
} from "@/api/composables";
import { $t } from "@/core/i18n";
import { ACTIVITY_DATE_RANGE_SHORTCUTS } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createSeckill } = useCreateSeckillActivity();
const { mutateAsync: updateSeckill } = useUpdateSeckillActivity();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<number>();
const formRef = ref<FormInstance>();

const formData = reactive<{
  name: string;
  skuId: number;
  seckillPriceYuan: number;
  totalStock: number;
  perUserLimit: number;
  validRange: [string, string] | null;
  status: string;
}>({
  name: "",
  skuId: 1,
  seckillPriceYuan: 1,
  totalStock: 100,
  perUserLimit: 1,
  validRange: null,
  status: "ACTIVE",
});

const formRules: FormRules = {
  name: [{ required: true, message: $t("common.validate.required"), trigger: "blur" }],
  skuId: [{ required: true, message: $t("common.validate.required"), trigger: "blur" }],
  status: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
};

const title = computed(() =>
  isCreate.value ? $t("pages.mall.seckill.button.create") : $t("pages.mall.seckill.button.update")
);

const guard = useDrawerCloseGuard(() => ({ ...formData }));

function resetForm() {
  formData.name = "";
  formData.skuId = 1;
  formData.seckillPriceYuan = 1;
  formData.totalStock = 100;
  formData.perUserLimit = 1;
  formData.validRange = null;
  formData.status = "ACTIVE";
  formRef.value?.clearValidate();
}

function open(row?: any) {
  visible.value = true;

  if (row) {
    isCreate.value = false;
    currentId.value = row.id;
    formData.name = row.name ?? "";
    formData.skuId = Number(row.skuId ?? 1);
    formData.seckillPriceYuan = (Number(row.seckillPrice ?? 0)) / 100;
    formData.totalStock = Number(row.totalStock ?? 100);
    formData.perUserLimit = Number(row.perUserLimit ?? 1);
    formData.validRange =
      row.validFrom && row.validUntil ? [row.validFrom, row.validUntil] : null;
    formData.status = row.status ?? "ACTIVE";
    guard.syncBaseline();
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

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    const values: Record<string, any> = {
      name: formData.name,
      skuId: formData.skuId,
      seckillPrice: Math.round(formData.seckillPriceYuan * 100),
      totalStock: formData.totalStock,
      perUserLimit: formData.perUserLimit,
      status: formData.status,
    };
    if (formData.validRange && formData.validRange.length === 2) {
      values.validFrom = formData.validRange[0];
      values.validUntil = formData.validRange[1];
    }

    if (isCreate.value) {
      await createSeckill(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateSeckill({ id: currentId.value!, values });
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
