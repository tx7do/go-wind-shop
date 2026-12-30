<script setup lang="ts">
import { XIcon } from '@/plugins/xicon'
import { usePreferences } from '@/core/preferences/use-preferences'

definePageMeta({
  layout: 'account',
  middleware: 'auth',
})

const { t, locale } = useI18n()
const switchLocalePath = useSwitchLocalePath()

useHead({ title: t('settings.preference.title') })

const { themePreferences: themePref, setTheme: setThemeMode } = usePreferences()

const themeOptions: { key: 'light' | 'dark' | 'auto'; labelKey: string; icon: string; descKey: string }[] = [
  { key: 'light', labelKey: 'settings.preference.theme_light', icon: 'lucide:sun', descKey: 'settings.preference.theme_light_desc' },
  { key: 'dark', labelKey: 'settings.preference.theme_dark', icon: 'lucide:moon', descKey: 'settings.preference.theme_dark_desc' },
  { key: 'auto', labelKey: 'settings.preference.theme_auto', icon: 'lucide:sun-moon', descKey: 'settings.preference.theme_auto_desc' },
]

const languageOptions: { key: 'zh-CN' | 'en-US' | 'ja-JP'; labelKey: string; native: string; tag: string }[] = [
  { key: 'zh-CN', labelKey: 'settings.preference.language_chinese', native: '简体中文', tag: 'ZH' },
  { key: 'en-US', labelKey: 'settings.preference.language_english', native: 'English', tag: 'EN' },
  { key: 'ja-JP', labelKey: 'settings.preference.language_japanese', native: '日本語', tag: 'JA' },
]

const handleLocaleChange = (v: 'zh-CN' | 'en-US' | 'ja-JP') => {
  if (v === locale.value) return
  navigateTo(switchLocalePath(v))
}
</script>

<template>
  <LayoutPageHero
    :title="t('settings.preference.title')"
    :description="t('settings.preference.subtitle')"
    icon="carbon:settings"
    size="sm"
  />

  <LayoutSectionContainer>
    <div class="flex flex-col gap-5">
      <!-- 主题设置 -->
      <section class="rounded-xl border border-border bg-card p-5 shadow-card md:p-6">
        <div class="mb-4">
          <h2 class="text-sm font-semibold text-foreground">{{ t('settings.preference.theme_settings') }}</h2>
          <p class="mt-0.5 text-xs text-muted-foreground">{{ t('settings.preference.theme_desc') }}</p>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <button
            v-for="opt in themeOptions"
            :key="opt.key"
            type="button"
            class="flex items-start gap-3.5 rounded-xl border p-4 text-left transition-colors"
            :class="themePref.mode === opt.key
              ? 'border-primary bg-primary-soft/60'
              : 'border-border bg-secondary/35 hover:border-primary/40 hover:bg-secondary/60'"
            @click="setThemeMode(opt.key)"
          >
            <span
              class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg"
              :class="themePref.mode === opt.key
                ? 'bg-primary text-primary-foreground'
                : 'bg-card text-muted-foreground border border-border'"
            >
              <XIcon :icon="opt.icon" :size="18" />
            </span>
            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-2">
                <span class="text-sm font-semibold text-foreground">{{ t(opt.labelKey as any) }}</span>
                <XIcon
                  v-if="themePref.mode === opt.key"
                  icon="lucide:check"
                  :size="15"
                  class="shrink-0 text-primary"
                />
              </div>
              <p class="mt-0.5 text-xs text-muted-foreground">{{ t(opt.descKey as any) }}</p>
            </div>
          </button>
        </div>
      </section>

      <!-- 语言设置 -->
      <section class="rounded-xl border border-border bg-card p-5 shadow-card md:p-6">
        <div class="mb-4">
          <h2 class="text-sm font-semibold text-foreground">{{ t('settings.preference.language_settings') }}</h2>
          <p class="mt-0.5 text-xs text-muted-foreground">{{ t('settings.preference.language_desc') }}</p>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <button
            v-for="opt in languageOptions"
            :key="opt.key"
            type="button"
            class="flex items-center gap-3.5 rounded-xl border p-4 text-left transition-colors"
            :class="locale === opt.key
              ? 'border-primary bg-primary-soft/60'
              : 'border-border bg-secondary/35 hover:border-primary/40 hover:bg-secondary/60'"
            @click="handleLocaleChange(opt.key)"
          >
            <span
              class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-xs font-bold tracking-wider"
              :class="locale === opt.key
                ? 'bg-primary text-primary-foreground'
                : 'bg-card text-muted-foreground border border-border'"
            >
              {{ opt.tag }}
            </span>
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-semibold text-foreground">{{ opt.native }}</p>
              <p class="mt-0.5 truncate text-xs text-muted-foreground">{{ t(opt.labelKey as any) }}</p>
            </div>
            <XIcon
              v-if="locale === opt.key"
              icon="lucide:check"
              :size="15"
              class="shrink-0 text-primary"
            />
          </button>
        </div>
      </section>
    </div>
  </LayoutSectionContainer>
</template>
