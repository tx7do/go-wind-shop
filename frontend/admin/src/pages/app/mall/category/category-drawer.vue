<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH } }"
    :close-guard="guard.allowClose"
  >
    <div class="cat-drawer-body">
      <!-- 基本信息分区卡片 -->
      <section class="drawer-section">
        <div class="drawer-section__header">
          <h4 class="drawer-section__title">{{ $t("common.section.basic") }}</h4>
        </div>

        <ElForm
          ref="formRef"
          :model="formData"
          :rules="formRules"
          label-position="top"
          class="drawer-form"
        >
          <div class="form-row-2">
            <ElFormItem :label="$t('pages.mall.category.parent')" prop="parentId">
              <ElTreeSelect
                v-model="formData.parentId"
                :data="parentTreeData"
                :props="{ label: 'label', children: 'children' }"
                :placeholder="$t('pages.mall.category.parentPlaceholder')"
                clearable
                check-strictly
                :render-after-expand="false"
                style="width: 100%"
              />
            </ElFormItem>

            <ElFormItem :label="$t('common.table.sortOrder')" prop="sortOrder">
              <ElInputNumber
                v-model="formData.sortOrder"
                :min="1"
                :max="9999"
                :placeholder="$t('pages.mall.category.sortOrderPlaceholder')"
                style="width: 100%"
              />
            </ElFormItem>
          </div>

          <ElFormItem :label="$t('pages.mall.category.imageUrl')" prop="imageUrl">
            <div class="image-field">
              <div class="image-preview">
                <img
                  v-if="formData.imageUrl && !imgBroken"
                  :src="formData.imageUrl"
                  alt="preview"
                  class="image-preview__img"
                  @error="imgBroken = true"
                />
                <Icon
                  v-else
                  :icon="imgBroken ? 'lucide:image-off' : 'lucide:image'"
                  width="20"
                  height="20"
                  class="image-preview__icon"
                />
              </div>
              <ElInput
                v-model="formData.imageUrl"
                :placeholder="$t('pages.mall.category.imageUrlPlaceholder')"
                clearable
                @input="imgBroken = false"
              />
            </div>
          </ElFormItem>
        </ElForm>
      </section>

      <!-- 多语言翻译分区卡片 -->
      <section class="drawer-section">
        <div class="drawer-section__header">
          <h4 class="drawer-section__title">{{ $t("pages.mall.common.multilingual") }}</h4>
        </div>

        <TranslationTabs
          v-if="visible && formData.translations"
          v-model="formData.translations"
          :fields="translationFields"
          title=""
        />
      </section>
    </div>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="guard.requestClose(handleClose)">
          {{ $t("common.button.cancel") }}
        </ElButton>
        <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ isCreate ? $t("pages.mall.category.button.create") : $t("pages.mall.common.saveChanges") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, watch } from "vue";
import { Icon } from "@iconify/vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";

import {
  useCreateCategory,
  useUpdateCategory,
  fetchGetCategory,
  fetchListCategories,
} from "@/api/composables";
import { $t, useI18n } from "@/core/i18n";
import { DRAWER_WIDTH } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";
import TranslationTabs from "@/components/Pro/TranslationTabs/index.vue";
import type { TranslationFieldConfig } from "@/components/Pro/TranslationTabs/types";
import { PaginationQuery } from "@/core/transport/rest";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createCategory } = useCreateCategory();
const { mutateAsync: updateCategory } = useUpdateCategory();
const { locale } = useI18n();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<number>();
const formRef = ref<FormInstance>();
const imgBroken = ref(false);

const parentTreeData = ref<any[]>([]);

const formData = reactive<{
  sortOrder: number;
  parentId: any;
  imageUrl: string;
  translations: any[];
}>({
  sortOrder: 1,
  parentId: undefined,
  imageUrl: "",
  translations: [],
});

const formRules = computed<FormRules>(() => ({
  sortOrder: [
    { required: true, message: $t("pages.mall.common.sortOrderRequired"), trigger: "change" },
  ],
}));

const translationFields = computed<TranslationFieldConfig[]>(() => [
  { prop: "name", label: $t("pages.mall.category.name"), type: "input" },
  { prop: "slug", label: $t("pages.mall.category.slug"), type: "input" },
  { prop: "description", label: $t("pages.mall.category.description"), type: "textarea" },
  { prop: "fullPath", label: $t("pages.mall.category.fullPath"), type: "input" },
]);

const title = computed(() =>
  isCreate.value ? $t("pages.mall.category.button.create") : $t("pages.mall.category.button.update")
);

function flattenCategories(items: any[]): any[] {
  const out: any[] = [];
  const walk = (list: any[]) => {
    list.forEach((it) => {
      out.push(it);
      if (Array.isArray(it?.children) && it.children.length > 0) {
        walk(it.children);
      }
    });
  };
  walk(items);
  return out;
}

// 构建父级类目树，并排除当前编辑节点及其后代（防止成环）
async function loadParentTree(excludeId?: number) {
  try {
    const resp = await fetchListCategories(
      new PaginationQuery({ paging: { page: 1, pageSize: 999 } })
    );
    const items = flattenCategories(resp.items || []);
    const excluded = new Set<number>();
    if (excludeId !== undefined) {
      excluded.add(excludeId);
      let added = true;
      while (added) {
        added = false;
        items.forEach((it) => {
          if (it.parentId && excluded.has(it.parentId) && !excluded.has(it.id)) {
            excluded.add(it.id);
            added = true;
          }
        });
      }
    }

    const map = new Map<number, any>();
    const roots: any[] = [];
    items.forEach((it: any) => {
      if (excluded.has(it.id)) return;
      map.set(it.id, {
        value: it.id,
        label: getTranslationField(it, "name") || `#${it.id}`,
        children: [],
      });
    });
    items.forEach((it: any) => {
      if (excluded.has(it.id)) return;
      const node = map.get(it.id);
      const pid = it.parentId;
      if (pid && map.has(pid)) {
        map.get(pid).children.push(node);
      } else if (node) {
        roots.push(node);
      }
    });
    parentTreeData.value = roots;
  } catch {
    parentTreeData.value = [];
  }
}

function getTranslationField(row: any, field: string): string {
  const translations = Array.isArray(row?.translations) ? row.translations : [];
  const matched =
    translations.find((t: any) => t?.languageCode === locale.value) || translations[0];
  return matched?.[field] ?? "";
}

const guard = useDrawerCloseGuard(() => ({ ...formData }));

function open(row?: any, defaultParentId?: number) {
  visible.value = true;
  imgBroken.value = false;

  if (row) {
    isCreate.value = false;
    currentId.value = row.id;
    loadParentTree(row.id);
    fetchGetCategory({ id: row.id })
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
    if (defaultParentId !== undefined) {
      formData.parentId = defaultParentId;
    }
    loadParentTree();
  }

  guard.syncBaseline();
}

function handleClose() {
  visible.value = false;
  resetForm();
}

function resetForm() {
  formData.sortOrder = 1;
  formData.parentId = undefined;
  formData.imageUrl = "";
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
      await createCategory(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateCategory({ id: currentId.value!, values });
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
.cat-drawer-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.drawer-section {
  padding: 16px;
  border-radius: 8px;
  border: 1px solid #e2e8f0;
  background: rgba(248, 250, 252, 0.7);

  html.dark & {
    background: rgba(15, 23, 42, 0.55);
    border-color: #243247;
  }

  &__header {
    padding-bottom: 8px;
    margin-bottom: 12px;
    border-bottom: 1px solid #e2e8f0;

    html.dark & {
      border-bottom-color: #243247;
    }
  }

  &__title {
    margin: 0;
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.05em;
    color: #64748b;

    html.dark & {
      color: #94a3b8;
    }
  }
}

.drawer-form {
  :deep(.el-form-item) {
    margin-bottom: 16px;

    &:last-child {
      margin-bottom: 0;
    }
  }

  :deep(.el-form-item__label) {
    font-size: 12.5px;
    font-weight: 500;
    color: var(--el-text-color-regular);
    padding-bottom: 6px;
  }

  :deep(.el-input-number.is-controls-right .el-input__wrapper) {
    padding-left: 12px;
    padding-right: 40px;
  }

  :deep(.el-input-number.is-controls-right .el-input__inner) {
    text-align: left;
  }

  html.dark & :deep(.el-input-number__increase),
  html.dark & :deep(.el-input-number__decrease) {
    background: transparent;
    border-color: rgba(255, 255, 255, 0.08);
    color: var(--el-text-color-secondary);

    &:hover {
      color: var(--gowind-primary-text);
    }
  }
}

.form-row-2 {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;

  @media (max-width: 560px) {
    grid-template-columns: 1fr;
  }
}

.image-field {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
}

.image-preview {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: 44px;
  height: 44px;
  border-radius: 8px;
  overflow: hidden;
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-lighter);

  html.dark & {
    background: var(--dark-bg-input);
    border-color: rgba(255, 255, 255, 0.12);
  }

  &__img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  &__icon {
    color: var(--el-text-color-placeholder);
  }
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
