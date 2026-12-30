<template>
  <div class="translation-tabs" :class="{ 'translation-tabs--bare': title === '' }">
    <ElDivider v-if="title !== ''" content-position="left">
      {{ title || $t("common.section.translations") }}
    </ElDivider>
    <ElTabs v-model="activeName" class="translation-tabs__tabs">
      <ElTabPane
        v-for="(lang, index) in languages"
        :key="lang.languageCode"
        :label="lang.nativeName || lang.languageName || lang.languageCode"
        :name="String(index)"
      >
        <ElForm label-position="top" class="translation-form">
          <ElFormItem v-for="field in fields" :key="field.prop" :label="field.label">
            <ElInput
              v-if="field.type === 'input'"
              v-model="getOrCreateEntry(lang.languageCode!)![field.prop]"
              :placeholder="$t('common.placeholder.inputField', { label: field.label })"
              clearable
            />
            <ElInput
              v-else-if="field.type === 'textarea'"
              v-model="getOrCreateEntry(lang.languageCode!)![field.prop]"
              type="textarea"
              :rows="3"
              :placeholder="$t('common.placeholder.inputField', { label: field.label })"
            />
            <Editor
              v-else-if="field.type === 'richtext'"
              v-model="getOrCreateEntry(lang.languageCode!)![field.prop]"
              :editor-type="EditorType.RICH_TEXT"
              :height="field.editorHeight ?? 240"
              :placeholder="$t('common.placeholder.inputField', { label: field.label })"
            />
            <ElInputNumber
              v-else-if="field.type === 'input-number'"
              v-model="getOrCreateEntry(lang.languageCode!)![field.prop]"
              style="width: 100%"
            />
          </ElFormItem>
        </ElForm>
      </ElTabPane>
    </ElTabs>
  </div>
</template>

<script lang="ts" setup>
import { ref, unref, watchEffect } from "vue";
import { Editor, EditorType } from "@/components/Editor";
import { fetchListLanguages } from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t, i18n } from "@/core/i18n";
import type { TranslationFieldConfig } from "./types";

defineOptions({ name: "TranslationTabs" });

const props = defineProps<{
  modelValue: any[];
  fields: TranslationFieldConfig[];
  /** 分区标题；空串隐藏 divider（宿主已有"基本信息"头时不重复），缺省"多语言翻译" */
  title?: string;
}>();

const emit = defineEmits<{
  (e: "update:modelValue", v: any[]): void;
}>();

const languages = ref<any[]>([]);
const activeName = ref("0");

// 加载启用的语言列表
async function loadLanguages() {
  try {
    const resp = await fetchListLanguages(
      new PaginationQuery({ paging: { page: 1, pageSize: 999 } })
    );
    languages.value = (resp.items || [])
      .filter((l) => l.isEnabled === true)
      .sort((a, b) => {
        const current = unref(i18n.global.locale);
        if (a.languageCode === current) return -1;
        if (b.languageCode === current) return 1;
        return 0;
      });
    if (languages.value.length > 0) {
      activeName.value = "0";
    }
  } catch (e) {
    languages.value = [];
  }
}

loadLanguages();

// 根据 languageCode 查找或创建对应的翻译条目（确保 v-model 绑定生效）
function getOrCreateEntry(languageCode: string): Record<string, any> | undefined {
  if (!props.modelValue) {
    emit("update:modelValue", []);
    return undefined;
  }
  let entry = props.modelValue.find((t: any) => t && t.languageCode === languageCode);
  if (!entry) {
    entry = { languageCode };
    const next = [...props.modelValue, entry];
    emit("update:modelValue", next);
  }
  return entry as Record<string, any>;
}

// 当语言列表变化时，确保每个语言都有对应的翻译条目
watchEffect(() => {
  if (!languages.value.length || !props.modelValue) return;
  let changed = false;
  const next = [...props.modelValue];
  for (const lang of languages.value) {
    const code = lang.languageCode;
    if (!code) continue;
    const exists = next.find((t: any) => t && t.languageCode === code);
    if (!exists) {
      next.push({ languageCode: code });
      changed = true;
    }
  }
  if (changed) {
    emit("update:modelValue", next);
  }
});
</script>

<style lang="scss" scoped>
.translation-tabs {
  margin-top: 12px;

  &--bare {
    margin-top: 0;
  }

  :deep(.el-tabs__header) {
    margin-bottom: 14px;
  }

  :deep(.el-tabs__nav-wrap::after) {
    height: 1px;
    background-color: var(--el-border-color-lighter);
  }

  html.dark & :deep(.el-tabs__nav-wrap::after) {
    background-color: rgba(255, 255, 255, 0.08);
  }

  :deep(.el-tabs__item) {
    font-size: 12.5px;
    font-weight: 500;
    padding: 0 10px;
    height: 34px;
    line-height: 34px;
  }

  :deep(.el-tabs__nav-prev),
  :deep(.el-tabs__nav-next) {
    line-height: 34px;
  }
}

.translation-form {
  padding: 0;

  :deep(.el-form-item) {
    margin-bottom: 14px;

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
}
</style>
