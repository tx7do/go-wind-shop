/**
 * 分类图标兜底映射：优先按分类名称做语义匹配，未命中时按 id 取模兜底。
 * QuickNav、侧栏分类菜单与分类索引页共用，保证同一分类在各处图标一致。
 */
export const CATEGORY_ICON_SET = [
  'lucide:shopping-bag',
  'lucide:package',
  'lucide:layout-grid',
  'lucide:headphones',
  'lucide:laptop',
  'lucide:camera',
  'lucide:gift',
  'lucide:sparkles',
] as const

const KEYWORD_ICON_RULES: Array<[RegExp, string]> = [
  [/智能家居|家居|灯|照明|smart\s*home|home/i, 'lucide:home'],
  [/配件|充电|线材|支架|扩展|accessor|cable|charger/i, 'lucide:plug'],
  [/手机|phone|mobile/i, 'lucide:smartphone'],
  [/穿戴|手表|手环|眼镜|wearable|watch|band/i, 'lucide:watch'],
  [/耳机|音箱|音频|headphone|audio|speaker/i, 'lucide:headphones'],
  [/电脑|笔记本|平板|laptop|computer|tablet/i, 'lucide:laptop'],
  [/相机|摄像|影音|camera|video/i, 'lucide:camera'],
]

export function categoryIconFor(id?: number | string, name?: string): string {
  if (name) {
    for (const [pattern, icon] of KEYWORD_ICON_RULES) {
      if (pattern.test(name)) return icon
    }
  }
  const n = Number(id ?? 0) || 0
  return CATEGORY_ICON_SET[Math.abs(n) % CATEGORY_ICON_SET.length]!
}
