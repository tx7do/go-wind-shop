<template>
  <el-dropdown trigger="click" @command="handleLanguageChange">
    <SvgIcon icon="language" :class="size" />
    <template #dropdown>
      <el-dropdown-menu>
        <el-dropdown-item
          v-for="item in availableLanguages"
          :key="item.code"
          :disabled="locale === item.code"
          :command="item.code"
        >
          {{ item.name }}
        </el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>
</template>

<script setup lang="ts">
import { preferencesManager } from "@/core/preferences";
import type { SupportedLanguagesType } from "@/core/preferences";
import { loadLocaleMessages } from "@/core/i18n";
import SvgIcon from "@/components/SvgIcon/index.vue";

defineProps({
  size: {
    type: String,
    required: false,
  },
});

const { locale, t } = useI18n();

// 可用语言列表
const availableLanguages: { code: SupportedLanguagesType; name: string; locale: string }[] = [
  { code: "zh-CN", name: "简体中文", locale: "zh-CN" },
  { code: "zh-TW", name: "繁體中文", locale: "zh-TW" },
  { code: "en-US", name: "English", locale: "en-US" },
  { code: "ja-JP", name: "日本語", locale: "ja-JP" },
  { code: "ko-KR", name: "한국어", locale: "ko-KR" },
  { code: "es-ES", name: "Español", locale: "es-ES" },
  { code: "fr-FR", name: "Français", locale: "fr-FR" },
  { code: "ar-SA", name: "العربية", locale: "ar-SA" },
  { code: "de-DE", name: "Deutsch", locale: "de-DE" },
  { code: "pt-BR", name: "Português", locale: "pt-BR" },
  { code: "ru-RU", name: "Русский", locale: "ru-RU" },
  { code: "vi-VN", name: "Tiếng Việt", locale: "vi-VN" },
  { code: "th-TH", name: "ไทย", locale: "th-TH" },
  { code: "id-ID", name: "Bahasa Indonesia", locale: "id-ID" },
];

/**
 * 处理语言切换
 *
 * @param lang  语言（zh-cn、en-US）
 */
async function handleLanguageChange(lang: SupportedLanguagesType) {
  // 更新 i18n
  await loadLocaleMessages(lang);

  // 更新 HTML lang 属性
  document.documentElement.lang = lang;

  // 更新 preferences
  preferencesManager.updatePreferences({
    app: { locale: lang },
  });

  // 同步更新 vue-i18n
  locale.value = lang;

  // 等待下一个 tick 确保 locale 更新完成
  await nextTick();

  // 使用新的 locale 获取翻译文本
  ElMessage.success(t("common.langSelect.message.success"));
}
</script>
