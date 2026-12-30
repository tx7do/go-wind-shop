import dayjs from "dayjs";
import { i18n } from "@/core/i18n";

export interface DateRangeShortcut {
  readonly text: string;
  value: () => [Date, Date];
}

/**
 * 营销/活动类日期时间范围快捷选项（面向今日及未来）
 */
export const ACTIVITY_DATE_RANGE_SHORTCUTS: DateRangeShortcut[] = [
  {
    get text() {
      return i18n.global.t("common.dateRange.today");
    },
    value: () => [dayjs().startOf("day").toDate(), dayjs().endOf("day").toDate()],
  },
  {
    get text() {
      return i18n.global.t("common.dateRange.tomorrow");
    },
    value: () => [
      dayjs().add(1, "day").startOf("day").toDate(),
      dayjs().add(1, "day").endOf("day").toDate(),
    ],
  },
  {
    get text() {
      return i18n.global.t("common.dateRange.next3Days");
    },
    value: () => [dayjs().startOf("day").toDate(), dayjs().add(2, "day").endOf("day").toDate()],
  },
  {
    get text() {
      return i18n.global.t("common.dateRange.next7Days");
    },
    value: () => [dayjs().startOf("day").toDate(), dayjs().add(6, "day").endOf("day").toDate()],
  },
  {
    get text() {
      return i18n.global.t("common.dateRange.next30Days");
    },
    value: () => [dayjs().startOf("day").toDate(), dayjs().add(29, "day").endOf("day").toDate()],
  },
  {
    get text() {
      return i18n.global.t("common.dateRange.thisMonth");
    },
    value: () => [dayjs().startOf("month").toDate(), dayjs().endOf("month").toDate()],
  },
];

/**
 * 日志/统计查询类日期时间范围快捷选项（面向今日及历史）
 */
export const PAST_DATE_RANGE_SHORTCUTS: DateRangeShortcut[] = [
  {
    get text() {
      return i18n.global.t("common.dateRange.today");
    },
    value: () => [dayjs().startOf("day").toDate(), dayjs().endOf("day").toDate()],
  },
  {
    get text() {
      return i18n.global.t("common.dateRange.yesterday");
    },
    value: () => [
      dayjs().subtract(1, "day").startOf("day").toDate(),
      dayjs().subtract(1, "day").endOf("day").toDate(),
    ],
  },
  {
    get text() {
      return i18n.global.t("common.dateRange.thisWeek");
    },
    value: () => [dayjs().startOf("week").toDate(), dayjs().endOf("week").toDate()],
  },
  {
    get text() {
      return i18n.global.t("common.dateRange.lastWeek");
    },
    value: () => [
      dayjs().subtract(1, "week").startOf("week").toDate(),
      dayjs().subtract(1, "week").endOf("week").toDate(),
    ],
  },
  {
    get text() {
      return i18n.global.t("common.dateRange.thisMonth");
    },
    value: () => [dayjs().startOf("month").toDate(), dayjs().endOf("month").toDate()],
  },
  {
    get text() {
      return i18n.global.t("common.dateRange.lastMonth");
    },
    value: () => [
      dayjs().subtract(1, "month").startOf("month").toDate(),
      dayjs().subtract(1, "month").endOf("month").toDate(),
    ],
  },
];
