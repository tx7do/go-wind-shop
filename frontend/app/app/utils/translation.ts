import { getCurrentLocale } from '@/utils/locale';

function normalizeLocale(code?: string): string {
  return (code || '').trim().toLowerCase().replace(/_/g, '-');
}

function isNonEmptyString(val: unknown): val is string {
  return typeof val === 'string' && val.trim().length > 0;
}

/**
 * 多语言实体翻译取值（与 go-wind-cms fallback 语义对齐）：
 * 1. 精确匹配当前 locale
 * 2. 前缀匹配（如 en ↔ en-US、zh ↔ zh-CN）
 * 3. 回退到第一条译文
 *
 * 传入 preferredField（如 'name' / 'description'）时，
 * 若匹配到的记录该字段为空，会自动回退到首个该字段非空的已有译文。
 */
export function pickTranslation<T extends { languageCode?: string }>(
  translations: T[] | undefined | null,
  locale: string = getCurrentLocale(),
  preferredField?: keyof T,
): T | undefined {
  if (!translations || translations.length === 0) return undefined;

  const target = normalizeLocale(locale);
  const targetBase = target.split('-')[0] || '';

  const hasContent = (item: T | undefined) => {
    if (!item) return false;
    if (!preferredField) return true;
    return isNonEmptyString(item[preferredField]);
  };

  if (target) {
    // 1. 精确匹配
    const exact = translations.find((tr) => normalizeLocale(tr.languageCode) === target);
    if (hasContent(exact)) return exact;

    // 2. 前缀匹配（en <-> en-US）
    if (targetBase) {
      const prefix = translations.find((tr) => {
        const code = normalizeLocale(tr.languageCode);
        return code === targetBase || code.startsWith(`${targetBase}-`);
      });
      if (hasContent(prefix)) return prefix;
    }
  }

  // 3. 回退到第一条有效译文
  if (preferredField) {
    const nonEmpty = translations.find((tr) => hasContent(tr));
    if (nonEmpty) return nonEmpty;
  }

  return translations[0];
}

/** 名称取当前语言译文，缺失或为空时自动回退到任意已有非空译文，最后才用占位符。 */
export function translationName(
  translations: Array<{ name?: string; languageCode?: string }> | undefined | null,
  fallback = '—',
  locale: string = getCurrentLocale(),
): string {
  const picked = pickTranslation(translations, locale, 'name');
  return isNonEmptyString(picked?.name) ? picked.name.trim() : fallback;
}
