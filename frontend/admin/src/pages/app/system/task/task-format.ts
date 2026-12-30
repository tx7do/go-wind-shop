/**
 * 任务管理页面 JSON 语法高亮与 Cron 表达式轻解析工具
 * 样式与零 XSS 声明式分词与 React JsonHighlight 及 policy_evaluation_log 保持一致
 */

import { $t } from "@/core/i18n";

export type JsonTokenType = "key" | "string" | "number" | "boolean" | "null" | "punct" | "plain";

export interface JsonToken {
  type: JsonTokenType;
  text: string;
}

export const JSON_TOKEN_CLASS: Record<JsonTokenType, string> = {
  key: "text-sky-600 dark:text-sky-400",
  string: "text-emerald-600 dark:text-emerald-400",
  number: "text-amber-600 dark:text-amber-300",
  boolean: "font-semibold text-purple-600 dark:text-purple-400",
  null: "text-slate-400 italic",
  punct: "text-slate-400 dark:text-slate-500",
  plain: "text-slate-700 dark:text-slate-200",
};

/** 零 XSS 声明式 JSON 分词器 */
export function tokenizeJson(text: string): JsonToken[] {
  const regex =
    /("(?:\\.|[^"])*")(\s*:)?|\b(true|false)\b|\b(null)\b|(-?\b\d+(?:\.\d+)?(?:[eE][+-]?\d+)?\b)|([{}\[\],:])/g;
  const tokens: JsonToken[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = regex.exec(text)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({ type: "plain", text: text.slice(lastIndex, match.index) });
    }
    if (match[1] !== undefined) {
      if (match[2] !== undefined) {
        tokens.push({ type: "key", text: match[1] });
        tokens.push({ type: "punct", text: match[2] });
      } else {
        tokens.push({ type: "string", text: match[1] });
      }
    } else if (match[3] !== undefined) {
      tokens.push({ type: "boolean", text: match[3] });
    } else if (match[4] !== undefined) {
      tokens.push({ type: "null", text: match[4] });
    } else if (match[5] !== undefined) {
      tokens.push({ type: "number", text: match[5] });
    } else if (match[6] !== undefined) {
      tokens.push({ type: "punct", text: match[6] });
    }
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < text.length) {
    tokens.push({ type: "plain", text: text.slice(lastIndex) });
  }
  return tokens;
}

/** 安全格式化 JSON 字符串；非合法 JSON 返回原文 */
export function formatMaybeJson(raw?: string | null): string {
  if (!raw) return "";
  const trimmed = raw.trim();
  if (!trimmed) return "";
  try {
    return JSON.stringify(JSON.parse(trimmed), null, 2);
  } catch {
    // 非 JSON 文本原样展示
    return raw;
  }
}

const WEEKDAY_KEYS: Record<string, string> = {
  "0": "pages.task.cron.weekdays.0",
  "1": "pages.task.cron.weekdays.1",
  "2": "pages.task.cron.weekdays.2",
  "3": "pages.task.cron.weekdays.3",
  "4": "pages.task.cron.weekdays.4",
  "5": "pages.task.cron.weekdays.5",
  "6": "pages.task.cron.weekdays.6",
  "7": "pages.task.cron.weekdays.7",
};

/** 轻量解析常见 5 段式 Cron 表达式为可读说明 */
export function describeCronSpec(spec?: string | null): string | null {
  if (!spec) return null;
  const parts = spec.trim().split(/\s+/);
  if (parts.length !== 5) return null;
  const [min, hour, dom, mon, dow] = parts;

  if (mon !== "*") return null;

  // 每分钟 / 每 N 分钟
  if (hour === "*" && dom === "*" && dow === "*") {
    if (min === "*") return $t("pages.task.cron.everyMinute");
    const stepMin = min.match(/^\*\/(\d+)$/);
    if (stepMin) return $t("pages.task.cron.everyNMinutes", { n: stepMin[1] });
    if (/^\d+$/.test(min)) return $t("pages.task.cron.everyHourAtMin", { min: min.padStart(2, "0") });
    return null;
  }

  // 每 N 小时 / 每天 HH:mm
  if (dom === "*" && dow === "*" && /^\d+$/.test(min)) {
    const stepHour = hour.match(/^\*\/(\d+)$/);
    if (stepHour) {
      return min === "0"
        ? $t("pages.task.cron.everyNHoursOnHour", { n: stepHour[1] })
        : $t("pages.task.cron.everyNHoursAtMin", { n: stepHour[1], min: min.padStart(2, "0") });
    }
    if (/^\d+$/.test(hour)) {
      return $t("pages.task.cron.dailyAt", {
        hour: hour.padStart(2, "0"),
        min: min.padStart(2, "0"),
      });
    }
  }

  // 每周某天 HH:mm
  if (dom === "*" && /^\d+$/.test(min) && /^\d+$/.test(hour) && WEEKDAY_KEYS[dow]) {
    return $t("pages.task.cron.weeklyAt", {
      weekday: $t(WEEKDAY_KEYS[dow]),
      hour: hour.padStart(2, "0"),
      min: min.padStart(2, "0"),
    });
  }

  // 每月某日 HH:mm
  if (dow === "*" && /^\d+$/.test(min) && /^\d+$/.test(hour) && /^\d+$/.test(dom)) {
    return $t("pages.task.cron.monthlyAt", {
      day: dom,
      hour: hour.padStart(2, "0"),
      min: min.padStart(2, "0"),
    });
  }

  return null;
}
