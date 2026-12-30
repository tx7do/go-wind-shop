<template>
  <div class="workspace-page">
    <!-- 欢迎横幅 + 实时待办计数条 -->
    <div class="welcome-card">
      <div class="welcome-left">
        <div
          class="welcome-avatar"
          :style="avatarFallbackStyle"
        >
          <img
            v-if="userStore.userInfo?.avatar"
            :src="userStore.userInfo.avatar"
            alt="avatar"
            class="welcome-avatar__img"
          />
          <span v-else>{{ avatarChar }}</span>
        </div>
        <div class="welcome-text">
          <div class="welcome-greeting-row">
            <span class="welcome-greeting">{{ greetingText }}</span>
            <span class="welcome-role-badge">GoWind Shop</span>
          </div>
          <div class="welcome-date">{{ todayText }}</div>
        </div>
      </div>

      <div class="welcome-metrics">
        <button
          v-for="stat in headerStats"
          :key="stat.key"
          type="button"
          class="welcome-stat"
          @click="router.push(stat.path)"
        >
          <span class="welcome-stat__value tabular-nums" :class="`welcome-stat__value--${stat.tone}`">
            {{ stat.value }}
          </span>
          <span class="welcome-stat__label">{{ stat.label }}</span>
        </button>
      </div>
    </div>

    <!-- 快捷入口（电商高频操作 4×2 矩阵） -->
    <el-card shadow="never" class="section-card">
      <template #header>
        <div class="pane-header">
          <div class="card-title-block">
            <span class="card-title">{{ $t("pages.dashboard.workspace.quickAccess.title") }}</span>
            <span class="card-desc">{{ $t("pages.dashboard.workspace.quickAccess.subtitle") }}</span>
          </div>
        </div>
      </template>
      <div class="quick-grid">
        <button
          v-for="link in QUICK_LINKS"
          :key="link.path"
          type="button"
          class="quick-card"
          @click="router.push(link.path)"
        >
          <span class="quick-card__icon" :class="`quick-card__icon--${link.tone}`">
            <Icon :icon="link.icon" width="18" height="18" />
          </span>
          <div class="quick-card__body">
            <span class="quick-card__label">{{ link.label }}</span>
            <span class="quick-card__desc">{{ link.desc }}</span>
          </div>
          <Icon icon="lucide:chevron-right" width="15" height="15" class="quick-card__arrow" />
        </button>
      </div>
    </el-card>

    <!-- 底部等高双栏：我的站内信 + 我的活跃会话 -->
    <div class="bottom-grid">
      <!-- 我的站内信 -->
      <el-card shadow="never" class="section-card pane-card">
        <template #header>
          <div class="pane-header">
            <div class="pane-title-row">
              <span class="card-title">{{ $t("pages.dashboard.workspace.myMessages.title") }}</span>
              <span v-if="unreadCount > 0" class="unread-pill tabular-nums">
                {{ $t("pages.dashboard.workspace.myMessages.unreadBadge", { count: unreadCount }) }}
              </span>
            </div>
            <el-button link type="primary" @click="router.push('/internal-message/inbox')">
              {{ $t("pages.dashboard.workspace.myMessages.viewAll") }}
              <Icon icon="lucide:arrow-right" width="14" height="14" class="ml-1" />
            </el-button>
          </div>
        </template>
        <div v-if="inboxRecentQuery.isLoading.value" class="pane-loading">
          <el-skeleton :rows="5" animated />
        </div>
        <el-empty
          v-else-if="inboxRecentQuery.isError.value"
          :description="inboxRecentQuery.error.value?.message"
        />
        <el-empty
          v-else-if="inboxItems.length === 0"
          :description="$t('pages.dashboard.workspace.myMessages.empty')"
        />
        <template v-else>
          <div class="pane-list">
            <button
              v-for="item in inboxItems"
              :key="item.id"
              type="button"
              class="list-row list-row--clickable"
              @click="router.push('/internal-message/inbox')"
            >
              <span
                class="msg-icon"
                :class="`msg-icon--${resolveMessageTone(item.title)}`"
              >
                <Icon :icon="resolveMessageIcon(item.title)" width="14" height="14" />
              </span>
              <span
                class="list-row__title"
                :class="{ 'list-row__title--unread': item.status === 'RECEIVED' }"
              >
                {{ item.title || "-" }}
              </span>
              <span v-if="item.status === 'RECEIVED'" class="unread-dot" />
              <span class="list-row__time tabular-nums">
                {{ formatDateTime(item.createdAt ?? "") }}
              </span>
            </button>
          </div>
          <div class="pane-pagination">
            <el-pagination
              v-model:current-page="inboxPage"
              size="small"
              background
              layout="total, prev, pager, next"
              :total="inboxTotal"
              :page-size="PANE_PAGE_SIZE"
              :pager-count="5"
            />
          </div>
        </template>
      </el-card>

      <!-- 我的活跃会话 -->
      <el-card shadow="never" class="section-card pane-card">
        <template #header>
          <div class="pane-header">
            <div class="pane-title-row">
              <span class="card-title">{{ $t("pages.dashboard.workspace.mySessions.title") }}</span>
              <span class="session-count-pill tabular-nums">{{ sessionTotal }}</span>
            </div>
            <el-button link type="primary" @click="router.push('/system/online-sessions')">
              {{ $t("pages.dashboard.workspace.mySessions.manage") }}
              <Icon icon="lucide:arrow-right" width="14" height="14" class="ml-1" />
            </el-button>
          </div>
        </template>
        <div v-if="sessionsQuery.isLoading.value" class="pane-loading">
          <el-skeleton :rows="5" animated />
        </div>
        <el-empty
          v-else-if="sessionsQuery.isError.value"
          :description="sessionsQuery.error.value?.message"
        />
        <el-empty
          v-else-if="allSessions.length === 0"
          :description="$t('pages.dashboard.workspace.mySessions.empty')"
        />
        <template v-else>
          <div class="pane-list">
            <div v-for="item in sessionItems" :key="item.jti" class="list-row">
              <div class="session-left">
                <el-tag
                  size="small"
                  effect="plain"
                  :type="item.clientType === 'app' ? 'warning' : 'primary'"
                >
                  {{
                    item.clientType === "app"
                      ? $t("pages.online_session.clientApp")
                      : $t("pages.online_session.clientAdmin")
                  }}
                </el-tag>
                <el-tag v-if="item.current" size="small" effect="plain" type="success">
                  {{ $t("pages.online_session.currentSession") }}
                </el-tag>
                <span class="session-ip tabular-nums">
                  {{ item.ipAddress || $t("pages.dashboard.workspace.mySessions.localNetwork") }}
                </span>
              </div>
              <span class="list-row__time tabular-nums">
                {{ formatDateTime(item.loginAt ?? "") }}
              </span>
            </div>
          </div>
          <div class="pane-pagination">
            <el-pagination
              v-model:current-page="sessionPage"
              size="small"
              background
              layout="total, prev, pager, next"
              :total="sessionTotal"
              :page-size="PANE_PAGE_SIZE"
              :pager-count="5"
            />
          </div>
        </template>
      </el-card>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { Icon } from "@iconify/vue";
import { $t, i18n } from "@/core/i18n";
import { useAppUserStore } from "@/stores";
import { useListMyOnlineSessions } from "@/api/composables/online-session";
import { useListUserInbox } from "@/api/composables/internal-message";
import { fetchOrderStatusCounts, fetchRefundStatusCounts } from "@/api/composables/analytics";
import { PaginationQuery } from "@/core/transport/rest";
import { formatDateTime } from "@/utils/date";
import {
  getTelegramAvatarBackground,
  getUserAvatarInitial,
  TELEGRAM_AVATAR_TEXT_SHADOW,
} from "@/utils";

const QUICK_LINKS = computed(() => [
  {
    path: "/mall/products",
    label: $t("pages.dashboard.workspace.quickAccess.links.products.label"),
    desc: $t("pages.dashboard.workspace.quickAccess.links.products.desc"),
    icon: "lucide:package",
    tone: "blue",
  },
  {
    path: "/trade/fulfillment/orders",
    label: $t("pages.dashboard.workspace.quickAccess.links.orders.label"),
    desc: $t("pages.dashboard.workspace.quickAccess.links.orders.desc"),
    icon: "lucide:shopping-bag",
    tone: "emerald",
  },
  {
    path: "/trade/fulfillment/refunds",
    label: $t("pages.dashboard.workspace.quickAccess.links.refunds.label"),
    desc: $t("pages.dashboard.workspace.quickAccess.links.refunds.desc"),
    icon: "lucide:rotate-ccw",
    tone: "amber",
  },
  {
    path: "/trade/finance/finance-overview",
    label: $t("pages.dashboard.workspace.quickAccess.links.financeOverview.label"),
    desc: $t("pages.dashboard.workspace.quickAccess.links.financeOverview.desc"),
    icon: "lucide:wallet",
    tone: "violet",
  },
  {
    path: "/trade/marketing/promotions",
    label: $t("pages.dashboard.workspace.quickAccess.links.promotions.label"),
    desc: $t("pages.dashboard.workspace.quickAccess.links.promotions.desc"),
    icon: "lucide:sparkles",
    tone: "pink",
  },
  {
    path: "/mall/comments",
    label: $t("pages.dashboard.workspace.quickAccess.links.comments.label"),
    desc: $t("pages.dashboard.workspace.quickAccess.links.comments.desc"),
    icon: "lucide:message-square-text",
    tone: "cyan",
  },
  {
    path: "/opm/users",
    label: $t("pages.dashboard.workspace.quickAccess.links.users.label"),
    desc: $t("pages.dashboard.workspace.quickAccess.links.users.desc"),
    icon: "lucide:users",
    tone: "blue",
  },
  {
    path: "/analytics",
    label: $t("pages.dashboard.workspace.quickAccess.links.analytics.label"),
    desc: $t("pages.dashboard.workspace.quickAccess.links.analytics.desc"),
    icon: "lucide:bar-chart-3",
    tone: "emerald",
  },
]);

const router = useRouter();
const userStore = useAppUserStore();

const greetingKey = computed(() => {
  const hour = new Date().getHours();
  if (hour < 6) return "night";
  if (hour < 12) return "morning";
  if (hour < 18) return "afternoon";
  return "evening";
});

const displayName = computed(
  () => userStore.userInfo?.realname || userStore.userInfo?.nickname || userStore.userInfo?.username || ""
);

const avatarChar = computed(() =>
  getUserAvatarInitial(
    userStore.userInfo as { nickname?: string; realname?: string; username?: string } | null
  )
);

const avatarFallbackStyle = computed(() => ({
  background: getTelegramAvatarBackground(
    userStore.userInfo?.id,
    userStore.userInfo?.username || userStore.userInfo?.realname
  ),
  textShadow: TELEGRAM_AVATAR_TEXT_SHADOW,
}));

const greetingText = computed(() => {
  const base = `pages.dashboard.workspace.greeting.${greetingKey.value}`;
  return displayName.value ? $t(`${base}With`, { name: displayName.value }) : $t(base);
});

const locale = computed(() => {
  const l = i18n.global.locale as unknown as { value?: string };
  return l?.value || "zh-CN";
});

const todayText = computed(() => {
  const date = new Intl.DateTimeFormat(locale.value, {
    year: "numeric",
    month: "long",
    day: "numeric",
    weekday: "long",
  }).format(new Date());
  return $t("pages.dashboard.workspace.today", { date });
});

function resolveMessageTone(title?: string): string {
  const t = title || "";
  if (t.includes("支付成功") || t.includes("退款成功") || t.includes("完成")) return "success";
  if (t.includes("取消") || t.includes("关闭")) return "info";
  if (t.includes("预警") || t.includes("失败") || t.includes("异常")) return "danger";
  if (t.includes("退款") || t.includes("待")) return "warning";
  return "primary";
}

function resolveMessageIcon(title?: string): string {
  const t = title || "";
  if (t.includes("支付")) return "lucide:credit-card";
  if (t.includes("退款")) return "lucide:rotate-ccw";
  if (t.includes("取消") || t.includes("关闭")) return "lucide:ban";
  if (t.includes("发货") || t.includes("物流")) return "lucide:truck";
  return "lucide:bell";
}

const hasUserId = computed(() => !!userStore.userInfo?.id);

const inboxUnreadQuery = useListUserInbox(
  computed(
    () =>
      new PaginationQuery({
        paging: { page: 1, pageSize: 1 },
        formValues: {
          recipient_user_id: String(userStore.userInfo?.id ?? ""),
          status: "RECEIVED",
        },
      })
  ),
  { enabled: hasUserId }
);
const unreadCount = computed(() => Number(inboxUnreadQuery.data.value?.total ?? 0));

const orderStatusQuery = useQuery({
  queryKey: ["workspace_orderStatusCounts"],
  queryFn: () => fetchOrderStatusCounts(),
});
const refundStatusQuery = useQuery({
  queryKey: ["workspace_refundStatusCounts"],
  queryFn: () => fetchRefundStatusCounts(),
});

const pendingFulfillCount = computed(
  () => (orderStatusQuery.data.value ?? []).find((e) => e.key === "PAID")?.count ?? 0
);
const pendingRefundCount = computed(
  () => (refundStatusQuery.data.value ?? []).find((e) => e.key === "PENDING")?.count ?? 0
);

const PANE_PAGE_SIZE = 7;

const inboxPage = ref(1);
const inboxRecentQuery = useListUserInbox(
  computed(
    () =>
      new PaginationQuery({
        paging: { page: inboxPage.value, pageSize: PANE_PAGE_SIZE },
        formValues: { recipient_user_id: String(userStore.userInfo?.id ?? "") },
      })
  ),
  { enabled: hasUserId, placeholderData: keepPreviousData }
);
const inboxItems = computed(() => inboxRecentQuery.data.value?.items ?? []);
const inboxTotal = computed(() => Number(inboxRecentQuery.data.value?.total ?? 0));

const sessionsQuery = useListMyOnlineSessions();
const allSessions = computed(() => sessionsQuery.data.value?.items ?? []);
const sessionTotal = computed(() => allSessions.value.length);
const sessionPage = ref(1);
const sessionItems = computed(() => {
  const start = (sessionPage.value - 1) * PANE_PAGE_SIZE;
  return allSessions.value.slice(start, start + PANE_PAGE_SIZE);
});

const headerStats = computed(() => [
  {
    key: "pending-fulfill",
    label: $t("pages.dashboard.workspace.stats.pendingFulfill"),
    value: pendingFulfillCount.value,
    tone: pendingFulfillCount.value > 0 ? "primary" : "neutral",
    path: "/trade/fulfillment/orders",
  },
  {
    key: "pending-refund",
    label: $t("pages.dashboard.workspace.stats.pendingRefund"),
    value: pendingRefundCount.value,
    tone: pendingRefundCount.value > 0 ? "warning" : "neutral",
    path: "/trade/fulfillment/refunds",
  },
  {
    key: "unread-messages",
    label: $t("pages.dashboard.workspace.stats.unreadMessages"),
    value: unreadCount.value,
    tone: unreadCount.value > 0 ? "danger" : "neutral",
    path: "/internal-message/inbox",
  },
  {
    key: "active-sessions",
    label: $t("pages.dashboard.workspace.stats.activeSessions"),
    value: sessionTotal.value,
    tone: "success",
    path: "/system/online-sessions",
  },
]);

watch(sessionTotal, (total) => {
  const maxPage = Math.max(1, Math.ceil(total / PANE_PAGE_SIZE));
  if (sessionPage.value > maxPage) sessionPage.value = maxPage;
});
watch(inboxTotal, (total) => {
  const maxPage = Math.max(1, Math.ceil(total / PANE_PAGE_SIZE));
  if (inboxPage.value > maxPage) inboxPage.value = maxPage;
});
</script>

<style lang="scss" scoped>
.workspace-page {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.tabular-nums {
  font-variant-numeric: tabular-nums;
}

/* ---------- Welcome Banner ---------- */
.welcome-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 20px;
  padding: 20px 24px;
  border-radius: 12px;
  background-color: var(--el-bg-color-overlay);
  border: 1px solid var(--el-border-color-lighter);

  html.dark & {
    background:
      radial-gradient(ellipse 55% 120% at 10% 50%, rgba(59, 130, 246, 0.14) 0%, transparent 65%),
      var(--el-bg-color);
    border-color: rgba(255, 255, 255, 0.08);
  }
}

.welcome-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.welcome-avatar {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 50px;
  height: 50px;
  border-radius: 999px;
  overflow: hidden;
  font-size: 20px;
  font-weight: 700;
  color: #ffffff;
  flex-shrink: 0;
  box-shadow: 0 4px 14px rgba(0, 0, 0, 0.2);

  &__img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}

.welcome-greeting-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.welcome-greeting {
  font-size: 19px;
  font-weight: 700;
  color: var(--el-text-color-primary);
}

.welcome-role-badge {
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 500;
  color: #3b82f6;
  background: rgba(59, 130, 246, 0.12);
  border: 1px solid rgba(59, 130, 246, 0.22);
}

.welcome-date {
  margin-top: 4px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.welcome-metrics {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.welcome-stat {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-width: 96px;
  padding: 10px 16px;
  border-radius: 10px;
  border: 1px solid var(--el-border-color-lighter);
  background: var(--el-fill-color-blank);
  cursor: pointer;
  transition: border-color 0.2s ease, background-color 0.2s ease;

  html.dark & {
    background: rgba(255, 255, 255, 0.03);
    border-color: rgba(255, 255, 255, 0.07);
  }

  &:hover {
    border-color: rgba(59, 130, 246, 0.45);
    background: rgba(59, 130, 246, 0.06);
  }

  &__value {
    font-size: 20px;
    font-weight: 700;
    line-height: 1.2;

    &--primary { color: #3b82f6; }
    &--success { color: #10b981; }
    &--warning { color: #f59e0b; }
    &--danger { color: #f43f5e; }
    &--neutral { color: var(--el-text-color-primary); }
  }

  &__label {
    margin-top: 2px;
    font-size: 11px;
    color: var(--el-text-color-secondary);
    white-space: nowrap;
  }
}

/* ---------- Cards ---------- */
.section-card {
  border-radius: 12px;
  border: 1px solid var(--el-border-color-lighter);

  html.dark & {
    background-color: var(--el-bg-color);
    border-color: rgba(255, 255, 255, 0.08);
  }

  :deep(.el-card__header) {
    padding: 14px 20px;
    border-bottom: 1px solid var(--el-border-color-lighter);

    html.dark & {
      border-bottom-color: rgba(255, 255, 255, 0.06);
    }
  }

  :deep(.el-card__body) {
    padding: 16px 20px;
  }
}

.card-title-block {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.card-desc {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.pane-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.pane-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.unread-pill {
  padding: 1px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 500;
  color: #f43f5e;
  background: rgba(244, 63, 94, 0.14);
}

.session-count-pill {
  padding: 1px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 500;
  color: #10b981;
  background: rgba(16, 185, 129, 0.14);
}

/* ---------- Quick Access 4x2 ---------- */
.quick-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;

  @media (max-width: 1200px) {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  @media (max-width: 640px) {
    grid-template-columns: 1fr;
  }
}

.quick-card {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  padding: 14px 16px;
  text-align: left;
  border-radius: 10px;
  background: var(--el-fill-color-blank);
  border: 1px solid var(--el-border-color-lighter);
  cursor: pointer;
  transition: border-color 0.2s ease, background-color 0.2s ease, transform 0.15s ease;

  html.dark & {
    background: rgba(255, 255, 255, 0.025);
    border-color: rgba(255, 255, 255, 0.06);
  }

  &:hover {
    border-color: rgba(59, 130, 246, 0.4);
    background: rgba(59, 130, 246, 0.07);
    transform: translateY(-1px);

    .quick-card__arrow {
      transform: translateX(2px);
      color: var(--gowind-primary-text);
    }
  }

  &__icon {
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: 38px;
    height: 38px;
    border-radius: 10px;

    &--blue { color: #3b82f6; background: rgba(59, 130, 246, 0.12); }
    &--emerald { color: #10b981; background: rgba(16, 185, 129, 0.12); }
    &--amber { color: #f59e0b; background: rgba(245, 158, 11, 0.12); }
    &--violet { color: #8b5cf6; background: rgba(139, 92, 246, 0.12); }
    &--pink { color: #ec4899; background: rgba(236, 72, 153, 0.12); }
    &--cyan { color: #06b6d4; background: rgba(6, 182, 212, 0.12); }
  }

  &__body {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
    flex: 1;
  }

  &__label {
    font-size: 13.5px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  &__desc {
    font-size: 11.5px;
    color: var(--el-text-color-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  &__arrow {
    flex-shrink: 0;
    color: var(--el-text-color-placeholder);
    transition: transform 0.2s ease, color 0.2s ease;
  }
}

/* ---------- Bottom Dual Panes ---------- */
.bottom-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;

  @media (max-width: 960px) {
    grid-template-columns: 1fr;
  }
}

.pane-card {
  display: flex;
  flex-direction: column;
  min-height: 390px;

  :deep(.el-card__body) {
    display: flex;
    flex-direction: column;
    flex: 1;
  }
}

.pane-list {
  display: flex;
  flex-direction: column;
  min-height: 294px;
}

.list-row {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  height: 42px;
  padding: 0 8px;
  box-sizing: border-box;
  border: none;
  background: transparent;
  text-align: left;
  border-bottom: 1px solid var(--el-border-color-extra-light);

  html.dark & {
    border-bottom-color: rgba(255, 255, 255, 0.05);
  }

  &:last-child {
    border-bottom: none;
  }

  &--clickable {
    cursor: pointer;
    border-radius: 6px;
    transition: background-color 0.15s ease;

    &:hover {
      background: var(--el-fill-color-light);

      html.dark & {
        background: rgba(255, 255, 255, 0.04);
      }
    }
  }

  &__title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 13px;
    color: var(--el-text-color-regular);

    &--unread {
      font-weight: 600;
      color: var(--el-text-color-primary);
    }
  }

  &__time {
    flex-shrink: 0;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}

.msg-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: 26px;
  height: 26px;
  border-radius: 7px;

  &--primary { color: #3b82f6; background: rgba(59, 130, 246, 0.12); }
  &--success { color: #10b981; background: rgba(16, 185, 129, 0.12); }
  &--warning { color: #f59e0b; background: rgba(245, 158, 11, 0.12); }
  &--danger { color: #f43f5e; background: rgba(244, 63, 94, 0.12); }
  &--info { color: #94a3b8; background: rgba(148, 163, 184, 0.14); }
}

.unread-dot {
  width: 6px;
  height: 6px;
  border-radius: 999px;
  background: #f43f5e;
  flex-shrink: 0;
}

.session-left {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 0;
}

.session-ip {
  font-size: 13px;
  color: var(--el-text-color-regular);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pane-pagination {
  display: flex;
  justify-content: center;
  margin-top: auto;
  padding-top: 12px;

  :deep(.el-pagination) {
    flex-wrap: wrap;
    justify-content: center;
    row-gap: 4px;
  }
}
</style>
