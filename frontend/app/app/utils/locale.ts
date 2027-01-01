import type { SupportedLanguagesType } from '@/core/preferences/types';

export interface LocaleMeta {
  code: SupportedLanguagesType;
  name: string;
  tag: string;
  dir: 'ltr' | 'rtl';
}

export const SUPPORTED_LOCALES: LocaleMeta[] = [
  { code: 'zh-CN', name: '简体中文', tag: 'ZH', dir: 'ltr' },
  { code: 'zh-TW', name: '繁體中文', tag: 'TW', dir: 'ltr' },
  { code: 'en-US', name: 'English', tag: 'EN', dir: 'ltr' },
  { code: 'ja-JP', name: '日本語', tag: 'JA', dir: 'ltr' },
  { code: 'ko-KR', name: '한국어', tag: 'KO', dir: 'ltr' },
  { code: 'es-ES', name: 'Español', tag: 'ES', dir: 'ltr' },
  { code: 'fr-FR', name: 'Français', tag: 'FR', dir: 'ltr' },
  { code: 'ar-SA', name: 'العربية', tag: 'AR', dir: 'rtl' },
  { code: 'de-DE', name: 'Deutsch', tag: 'DE', dir: 'ltr' },
  { code: 'pt-BR', name: 'Português', tag: 'PT', dir: 'ltr' },
  { code: 'ru-RU', name: 'Русский', tag: 'RU', dir: 'ltr' },
  { code: 'vi-VN', name: 'Tiếng Việt', tag: 'VI', dir: 'ltr' },
  { code: 'th-TH', name: 'ไทย', tag: 'TH', dir: 'ltr' },
  { code: 'id-ID', name: 'Bahasa Indonesia', tag: 'ID', dir: 'ltr' },
];

const SHORT_LOCALE_MAP: Record<string, SupportedLanguagesType> = {
  zh: 'zh-CN',
  en: 'en-US',
  ja: 'ja-JP',
  ko: 'ko-KR',
  es: 'es-ES',
  fr: 'fr-FR',
  ar: 'ar-SA',
  de: 'de-DE',
  pt: 'pt-BR',
  ru: 'ru-RU',
  vi: 'vi-VN',
  th: 'th-TH',
  id: 'id-ID',
};

export function normalizeLocale(code: string): SupportedLanguagesType {
  if (code?.includes('-')) return code as SupportedLanguagesType;
  return SHORT_LOCALE_MAP[code] || 'zh-CN';
}

export function getLocaleDirection(locale: string): 'ltr' | 'rtl' {
  const normalized = (locale || '').toLowerCase();
  return normalized === 'ar-sa' || normalized.startsWith('ar') ? 'rtl' : 'ltr';
}

export function isRtlLocale(locale: string): boolean {
  return getLocaleDirection(locale) === 'rtl';
}

/**
 * 直接从 Nuxt i18n 运行时获取当前 locale（实时值）
 * 适用于 API composables、service 层等非 setup 上下文
 */
export function getCurrentLocale(): SupportedLanguagesType {
  if (import.meta.server) return 'zh-CN';
  try {
    const nuxtApp = useNuxtApp();
    const locale = (nuxtApp.$i18n as any)?.locale?.value as string;
    if (!locale) return 'zh-CN';
    return normalizeLocale(locale);
  } catch {
    return 'zh-CN';
  }
}
