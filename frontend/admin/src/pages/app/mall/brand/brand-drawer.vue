<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH } }"
    :close-guard="guard.allowClose"
  >
    <div class="space-y-4">
      <!-- 卡片 1：基本信息（对齐 org-drawer.vue 基座规范） -->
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
          <ElFormItem :label="$t('pages.mall.brand.logoUrl')" prop="logoUrl">
            <div class="flex w-full items-center gap-3">
              <div
                class="flex h-11 w-11 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-slate-200 bg-slate-100 dark:border-[#243247] dark:bg-[#161f30]"
              >
                <img
                  v-if="formData.logoUrl && !imgBroken"
                  :src="formData.logoUrl"
                  alt="logo"
                  class="h-full w-full object-cover"
                  @error="imgBroken = true"
                />
                <Icon
                  v-else
                  :icon="imgBroken ? 'lucide:image-off' : 'lucide:image'"
                  width="18"
                  height="18"
                  class="text-slate-400"
                />
              </div>
              <ElInput
                v-model="formData.logoUrl"
                :placeholder="$t('pages.mall.brand.logoUrlPlaceholder')"
                clearable
                @input="imgBroken = false"
              />
            </div>
          </ElFormItem>

          <ElFormItem :label="$t('common.table.sortOrder')" prop="sortOrder">
            <ElInputNumber
              v-model="formData.sortOrder"
              :min="1"
              :max="9999"
              style="width: 100%"
            />
          </ElFormItem>
        </ElForm>
      </div>

      <!-- 卡片 2：多语言信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
        >
          {{ $t("pages.mall.common.multilingual") }}
        </div>

        <TranslationTabs
          v-if="visible && formData.translations"
          v-model="formData.translations"
          :fields="translationFields"
          title=""
        />
      </div>
    </div>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="guard.requestClose(handleClose)">
          {{ $t("common.button.cancel") }}
        </ElButton>
        <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ isCreate ? $t("pages.mall.brand.button.create") : $t("pages.mall.common.saveChanges") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, watch } from "vue";
import { Icon } from "@iconify/vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";

import { useCreateBrand, useUpdateBrand, fetchGetBrand } from "@/api/composables";
import { $t } from "@/core/i18n";
import { DRAWER_WIDTH } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";
import TranslationTabs from "@/components/Pro/TranslationTabs/index.vue";
import type { TranslationFieldConfig } from "@/components/Pro/TranslationTabs/types";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createBrand } = useCreateBrand();
const { mutateAsync: updateBrand } = useUpdateBrand();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<number>();
const formRef = ref<FormInstance>();
const imgBroken = ref(false);

const formData = reactive<{ logoUrl: string; sortOrder: number; translations: any[] }>({
  logoUrl: "",
  sortOrder: 1,
  translations: [],
});

const formRules = computed<FormRules>(() => ({
  sortOrder: [
    { required: true, message: $t("pages.mall.common.sortOrderRequired"), trigger: "change" },
  ],
}));

const translationFields = computed<TranslationFieldConfig[]>(() => [
  { prop: "name", label: $t("pages.mall.brand.name"), type: "input" },
  { prop: "slug", label: $t("pages.mall.brand.slug"), type: "input" },
  { prop: "description", label: $t("pages.mall.brand.description"), type: "textarea" },
]);

const title = computed(() =>
  isCreate.value ? $t("pages.mall.brand.button.create") : $t("pages.mall.brand.button.update")
);

const guard = useDrawerCloseGuard(() => ({ ...formData }));

function open(row?: any) {
  visible.value = true;
  imgBroken.value = false;

  if (row) {
    isCreate.value = false;
    currentId.value = row.id;
    fetchGetBrand({ id: row.id })
      .then((resp: any) => {
        Object.assign(formData, resp);
        if (!Array.isArray(formData.translations)) {
          formData.translations = [];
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
  formData.logoUrl = "";
  formData.sortOrder = 1;
  formData.translations = [];
  imgBroken.value = false;
  formRef.value?.clearValidate();
}

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    const values = { ...formData };

    if (isCreate.value) {
      await createBrand(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateBrand({ id: currentId.value!, values });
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

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
