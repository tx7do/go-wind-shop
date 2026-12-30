import dayjs from "dayjs";

export interface DateRangeShortcut {
  text: string;
  value: () => [Date, Date];
}

/**
 * 营销/活动类日期时间范围快捷选项（面向今日及未来）
 */
export const ACTIVITY_DATE_RANGE_SHORTCUTS: DateRangeShortcut[] = [
  {
    text: "今天",
    value: () => [dayjs().startOf("day").toDate(), dayjs().endOf("day").toDate()],
  },
  {
    text: "明天",
    value: () => [
      dayjs().add(1, "day").startOf("day").toDate(),
      dayjs().add(1, "day").endOf("day").toDate(),
    ],
  },
  {
    text: "未来 3 天",
    value: () => [dayjs().startOf("day").toDate(), dayjs().add(2, "day").endOf("day").toDate()],
  },
  {
    text: "未来 7 天",
    value: () => [dayjs().startOf("day").toDate(), dayjs().add(6, "day").endOf("day").toDate()],
  },
  {
    text: "未来 30 天",
    value: () => [dayjs().startOf("day").toDate(), dayjs().add(29, "day").endOf("day").toDate()],
  },
  {
    text: "本月",
    value: () => [dayjs().startOf("month").toDate(), dayjs().endOf("month").toDate()],
  },
];

/**
 * 日志/统计查询类日期时间范围快捷选项（面向今日及历史）
 */
export const PAST_DATE_RANGE_SHORTCUTS: DateRangeShortcut[] = [
  {
    text: "今天",
    value: () => [dayjs().startOf("day").toDate(), dayjs().endOf("day").toDate()],
  },
  {
    text: "昨天",
    value: () => [
      dayjs().subtract(1, "day").startOf("day").toDate(),
      dayjs().subtract(1, "day").endOf("day").toDate(),
    ],
  },
  {
    text: "本周",
    value: () => [dayjs().startOf("week").toDate(), dayjs().endOf("week").toDate()],
  },
  {
    text: "上周",
    value: () => [
      dayjs().subtract(1, "week").startOf("week").toDate(),
      dayjs().subtract(1, "week").endOf("week").toDate(),
    ],
  },
  {
    text: "本月",
    value: () => [dayjs().startOf("month").toDate(), dayjs().endOf("month").toDate()],
  },
  {
    text: "上月",
    value: () => [
      dayjs().subtract(1, "month").startOf("month").toDate(),
      dayjs().subtract(1, "month").endOf("month").toDate(),
    ],
  },
];
