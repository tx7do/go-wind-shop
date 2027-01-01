/**
 * 支持的语言类型
 * 与应用使用的语言值保持一致
 */
export type SupportedLanguagesType =
  | "zh-CN"
  | "zh-TW"
  | "en-US"
  | "ja-JP"
  | "ko-KR"
  | "es-ES"
  | "fr-FR"
  | "ar-SA"
  | "de-DE"
  | "pt-BR"
  | "ru-RU"
  | "vi-VN"
  | "th-TH"
  | "id-ID";

/**
 * 页面切换动画
 */
export type PageTransitionType = "fade" | "fade-down" | "fade-slide" | "fade-up";
