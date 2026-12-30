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

        <ElFormItem :label="$t('pages.mall.userCoupon.userId')" prop="userId">
          <ElInputNumber
            v-model="formData.userId"
            :min="1"
            :step="1"
            :precision="0"
            :placeholder="$t('pages.trade.common.userIdPlaceholder')"
            style="width: 100%"
          />
        </ElFormItem>

        <ElFormItem :label="$t('pages.mall.userCoupon.couponTemplateId')" prop="couponTemplateId">
          <ElInputNumber
            v-model="formData.couponTemplateId"
            :min="1"
            :step="1"
            :precision="0"
            :placeholder="$t('pages.trade.userCoupon.templateFullPlaceholder')"
            style="width: 100%"
          />
        </ElFormItem>

        <ElFormItem :label="$t('pages.mall.userCoupon.status')" prop="status" class="!mb-0">
          <div class="segment-control">
            <button
              type="button"
              class="segment-control__btn"
              :class="{ 'is-active is-primary': formData.status === 'UNUSED' }"
              @click="formData.status = 'UNUSED'"
            >
              {{ $t("pages.mall.userCoupon.statusLabel.UNUSED") }}
            </button>
            <button
              type="button"
              class="segment-control__btn"
              :class="{ 'is-active is-success': formData.status === 'USED' }"
              @click="formData.status = 'USED'"
            >
              {{ $t("pages.mall.userCoupon.statusLabel.USED") }}
            </button>
            <button
              type="button"
              class="segment-control__btn"
              :class="{ 'is-active is-info': formData.status === 'EXPIRED' }"
              @click="formData.status = 'EXPIRED'"
            >
              {{ $t("pages.mall.userCoupon.statusLabel.EXPIRED") }}
            </button>
          </div>
          <div class="form-tip">{{ $t("pages.mall.userCoupon.statusTip") }}</div>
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

import { useCreateUserCoupon } from "@/api/composables";
import { $t } from "@/core/i18n";
import { DRAWER_WIDTH } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createUserCoupon } = useCreateUserCoupon();

const visible = ref(false);
const submitLoading = ref(false);
const formRef = ref<FormInstance>();

const formData = reactive<{
  userId: number | undefined;
  couponTemplateId: number | undefined;
  status: string;
}>({
  userId: undefined,
  couponTemplateId: undefined,
  status: "UNUSED",
});

const formRules: FormRules = {
  userId: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
  couponTemplateId: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
};

const title = computed(() => $t("pages.mall.userCoupon.button.create"));

const guard = useDrawerCloseGuard(() => ({ ...formData }));

function open() {
  visible.value = true;
  resetForm();
  guard.syncBaseline();
}

function handleClose() {
  visible.value = false;
  resetForm();
}

function resetForm() {
  formData.userId = undefined;
  formData.couponTemplateId = undefined;
  formData.status = "UNUSED";
  formRef.value?.clearValidate();
}

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    await createUserCoupon({ ...formData });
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
  padding-right: 4px;
}

.form-tip {
  margin-top: 8px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}

.segment-control {
  width: 100%;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 6px;
  padding: 4px;
  border-radius: 8px;
  background: rgba(148, 163, 184, 0.06);
  border: 1px solid var(--el-border-color-lighter);

  &__btn {
    border: 1px solid transparent;
    background: transparent;
    border-radius: 6px;
    padding: 7px 8px;
    font-size: 12.5px;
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
