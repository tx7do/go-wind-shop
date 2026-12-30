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

        <ElFormItem :label="$t('pages.mall.memberTier.name')" prop="name">
          <ElInput
            v-model="formData.name"
            :placeholder="$t('pages.trade.memberTier.namePlaceholder')"
            clearable
          />
        </ElFormItem>

        <div class="grid grid-cols-2 gap-3">
          <ElFormItem :label="$t('pages.mall.memberTier.level')" prop="level">
            <ElInputNumber
              v-model="formData.level"
              :min="1"
              :step="1"
              :step-strictly="true"
              :precision="0"
              style="width: 100%"
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.mall.memberTier.pointsMultiplier')" prop="pointsMultiplier">
            <ElInputNumber
              v-model="formData.pointsMultiplier"
              :min="1"
              :step="1"
              :step-strictly="true"
              :precision="0"
              style="width: 100%"
            />
          </ElFormItem>
        </div>

        <ElFormItem :label="$t('pages.trade.memberTier.minSpendYuan')" prop="minSpendYuan">
          <ElInputNumber
            v-model="formData.minSpendYuan"
            :min="0"
            :precision="0"
            :step="100"
            style="width: 100%"
          />
        </ElFormItem>

        <ElFormItem :label="$t('pages.mall.memberTier.status')" prop="status" class="!mb-0">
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
import { useCreateMemberTier, useUpdateMemberTier } from "@/api/composables";
import { $t } from "@/core/i18n";
import { DRAWER_WIDTH } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{ success: [] }>();
const { mutateAsync: createTier } = useCreateMemberTier();
const { mutateAsync: updateTier } = useUpdateMemberTier();
const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<number>();
const formRef = ref<FormInstance>();

const formData = reactive({
  name: "",
  level: 1,
  minSpendYuan: 0,
  pointsMultiplier: 1,
  status: "ACTIVE",
});

const formRules: FormRules = {
  name: [{ required: true, message: $t("common.validate.required"), trigger: "blur" }],
  level: [{ required: true, message: $t("common.validate.required"), trigger: "blur" }],
};

const title = computed(() =>
  isCreate.value
    ? $t("pages.mall.memberTier.button.create")
    : $t("pages.mall.memberTier.button.update")
);

const guard = useDrawerCloseGuard(() => ({ ...formData }));

function resetForm() {
  formData.name = "";
  formData.level = 1;
  formData.minSpendYuan = 0;
  formData.pointsMultiplier = 1;
  formData.status = "ACTIVE";
  formRef.value?.clearValidate();
}

function open(row?: any) {
  visible.value = true;
  if (row) {
    isCreate.value = false;
    currentId.value = row.id;
    formData.name = row.name ?? "";
    formData.level = Number(row.level ?? 1);
    formData.minSpendYuan = Number(row.minSpend ?? 0) / 100;
    formData.pointsMultiplier = Number(row.pointsMultiplier ?? 1);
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
    const values = {
      name: formData.name,
      level: formData.level,
      minSpend: Math.round(formData.minSpendYuan * 100),
      pointsMultiplier: formData.pointsMultiplier,
      status: formData.status,
    };
    if (isCreate.value) {
      await createTier(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateTier({ id: currentId.value!, values });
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

defineExpose({ open });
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
