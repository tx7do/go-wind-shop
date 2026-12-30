<script setup lang="ts">
definePageMeta({
  layout: 'account',
  middleware: 'auth',
})
import { computed, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { XIcon } from '@/plugins/xicon';
import {
  useListUserInbox,
  useMarkNotificationAsRead,
  useDeleteNotificationFromInbox,
  invalidateUserInbox,
} from '@/api/composables';
import { useAccessStore } from '@/stores/modules/core/access.state';

const { t } = useI18n();

useHead({ title: t('messages.title') });

const accessStore = useAccessStore();
const isLogin = computed(() => {
  const token = accessStore.accessToken;
  return !!token?.value && !accessStore.loginExpired;
});

type MessageStatus = 'SENT' | 'RECEIVED' | 'READ' | 'REVOKED' | 'DELETED';
type MessageEntity = {
  id?: number | string;
  messageId?: number | string;
  title?: string;
  content?: string;
  status?: MessageStatus;
  receivedAt?: string;
  readAt?: string;
  createdAt?: string;
};

const inboxQuery = useListUserInbox(
  computed(() => ({
    page: 1,
    pageSize: 100,
    noPaging: false,
    sorting: [{ field: 'id', direction: 'DESC' }],
  })),
  { enabled: isLogin },
);
const messages = computed<MessageEntity[]>(() => {
  const items = (inboxQuery.data?.value as any)?.items ?? [];
  return (items as MessageEntity[]) ?? [];
});
const loading = computed(() => inboxQuery.isPending.value);
const loadError = computed(() => inboxQuery.isError.value);

function isUnread(m: MessageEntity): boolean {
  return m.status === 'SENT' || m.status === 'RECEIVED';
}

const unreadMessages = computed(() => messages.value.filter(isUnread));
const unreadCount = computed(() => unreadMessages.value.length);
const readCount = computed(() => messages.value.length - unreadCount.value);

const filterTab = ref<'all' | 'unread' | 'read'>('all');
const PAGE_STEP = 10;
const visibleCount = ref(PAGE_STEP);

const filteredMessages = computed(() => {
  if (filterTab.value === 'unread') return unreadMessages.value;
  if (filterTab.value === 'read') return messages.value.filter((m) => !isUnread(m));
  return messages.value;
});

const displayedMessages = computed(() =>
  filteredMessages.value.slice(0, visibleCount.value),
);
const remainingCount = computed(() =>
  Math.max(0, filteredMessages.value.length - visibleCount.value),
);

watch(filterTab, () => {
  visibleCount.value = PAGE_STEP;
});

function messageVisual(title?: string): { icon: string; cls: string } {
  const s = title || '';
  if (/发货|物流/.test(s)) return { icon: 'lucide:truck', cls: 'bg-blue-500/12 text-blue-500 dark:text-blue-400' };
  if (/退款/.test(s)) return { icon: 'lucide:rotate-ccw', cls: 'bg-amber-500/12 text-amber-600 dark:text-amber-400' };
  if (/取消/.test(s)) return { icon: 'lucide:x-circle', cls: 'bg-rose-500/12 text-rose-500 dark:text-rose-400' };
  if (/支付|成功/.test(s)) return { icon: 'lucide:check-circle-2', cls: 'bg-emerald-500/12 text-emerald-600 dark:text-emerald-400' };
  if (/满减|活动|优惠|券|秒杀|拼团/.test(s)) return { icon: 'lucide:badge-percent', cls: 'bg-violet-500/12 text-violet-600 dark:text-violet-400' };
  return { icon: 'lucide:bell', cls: 'bg-secondary text-muted-foreground' };
}

function formatTime(ts?: string): string {
  if (!ts) return '—';
  return String(ts).replace('T', ' ').slice(0, 16);
}

const expandedId = ref<number | string | null>(null);
function toggleDetail(m: MessageEntity) {
  const id = m.id;
  if (!id) return;
  expandedId.value = expandedId.value === id ? null : id;
  if (expandedId.value === id && isUnread(m)) {
    markReadMutation.mutate([Number(id)]);
  }
}

const markReadMutation = useMarkNotificationAsRead({
  onSuccess: () => {
    toast.success(t('messages.result.markedRead'));
    invalidateUserInbox();
  },
  onError: (err: any) => toast.error(err?.message || t('messages.errors.markReadFailed')),
});

const deleteMutation = useDeleteNotificationFromInbox({
  onSuccess: () => {
    toast.success(t('messages.result.deleted'));
    invalidateUserInbox();
  },
  onError: (err: any) => toast.error(err?.message || t('messages.errors.deleteFailed')),
});

function handleMarkRead(m: MessageEntity) {
  if (!m.id || !isUnread(m)) return;
  markReadMutation.mutate([Number(m.id)]);
}

function handleMarkAllRead() {
  const ids = unreadMessages.value.map((m) => Number(m.id)).filter((n) => Number.isFinite(n) && n > 0);
  if (ids.length === 0) return;
  markReadMutation.mutate(ids);
}

function handleDelete(m: MessageEntity) {
  if (!m.id) return;
  if (!window.confirm(t('messages.confirm.delete'))) return;
  deleteMutation.mutate([Number(m.id)]);
}

const anyPending = computed(
  () => markReadMutation.isPending.value || deleteMutation.isPending.value,
);
</script>

<template>
  <LayoutPageHero
    :title="t('messages.title')"
    :description="t('messages.subtitle')"
    icon="lucide:bell"
    size="sm"
  >
    <UiStatusBadge
      v-if="unreadCount > 0"
      tone="primary"
      dot
      :label="t('messages.unread', { count: unreadCount })"
    />
  </LayoutPageHero>

  <LayoutSectionContainer>
    <UiAuthGate v-if="!isLogin" />

    <UiListSkeleton v-else-if="loading" :rows="5" :header="false" />

    <UiAppEmpty v-else-if="loadError" variant="error">
      <template #action>
        <UiButton variant="outline" size="sm" @click="inboxQuery.refetch()">
          {{ t('ui.button.retry') }}
        </UiButton>
      </template>
    </UiAppEmpty>

    <template v-else>
      <!-- 工具栏：筛选 + 一键全部已读 -->
      <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-2">
          <button
            type="button"
            class="rounded-full border px-3 py-1 text-xs transition-colors"
            :class="filterTab === 'all'
              ? 'border-primary bg-primary-soft font-medium text-primary-soft-foreground'
              : 'border-border bg-card text-muted-foreground hover:text-foreground'"
            @click="filterTab = 'all'"
          >
            {{ t('messages.filterAll') }} <span class="ml-0.5 tabular-nums opacity-80">({{ messages.length }})</span>
          </button>
          <button
            type="button"
            class="rounded-full border px-3 py-1 text-xs transition-colors"
            :class="filterTab === 'unread'
              ? 'border-primary bg-primary-soft font-medium text-primary-soft-foreground'
              : 'border-border bg-card text-muted-foreground hover:text-foreground'"
            @click="filterTab = 'unread'"
          >
            {{ t('messages.filterUnread') }} <span class="ml-0.5 tabular-nums opacity-80">({{ unreadCount }})</span>
          </button>
          <button
            type="button"
            class="rounded-full border px-3 py-1 text-xs transition-colors"
            :class="filterTab === 'read'
              ? 'border-primary bg-primary-soft font-medium text-primary-soft-foreground'
              : 'border-border bg-card text-muted-foreground hover:text-foreground'"
            @click="filterTab = 'read'"
          >
            {{ t('messages.filterRead') }} <span class="ml-0.5 tabular-nums opacity-80">({{ readCount }})</span>
          </button>
        </div>

        <UiButton
          v-if="unreadCount > 0"
          variant="outline"
          size="sm"
          :disabled="anyPending"
          @click="handleMarkAllRead"
        >
          <XIcon icon="lucide:check-check" :size="14" />
          {{ t('messages.markAllRead') }}
        </UiButton>
      </div>

      <UiAppEmpty
        v-if="filteredMessages.length === 0"
        variant="noData"
        :description="filterTab === 'unread' ? t('messages.emptyUnread') : t('messages.empty')"
      />

      <div v-else class="overflow-hidden rounded-xl border border-border bg-card shadow-card">
        <ul class="divide-y divide-border">
          <li
            v-for="msg in displayedMessages"
            :key="msg.id"
            class="group transition-colors hover:bg-secondary/40"
            :class="isUnread(msg) ? '' : 'opacity-75'"
          >
            <div class="flex items-start gap-3 px-4 py-3.5">
              <!-- 语义图标 + 未读角点 -->
              <div class="relative mt-0.5 shrink-0">
                <span
                  :class="['flex size-9 items-center justify-center rounded-full', messageVisual(msg.title).cls]"
                >
                  <XIcon :icon="messageVisual(msg.title).icon" :size="16" />
                </span>
                <span
                  v-if="isUnread(msg)"
                  class="absolute -right-0.5 -top-0.5 h-2.5 w-2.5 rounded-full border-2 border-card bg-primary"
                  :aria-label="t('messages.unreadAria')"
                />
              </div>

              <!-- 正文 -->
              <div class="min-w-0 flex-1">
                <button
                  type="button"
                  class="block w-full text-left"
                  @click="toggleDetail(msg)"
                >
                  <div class="flex items-center justify-between gap-3">
                    <span
                      class="min-w-0 truncate text-sm text-foreground"
                      :class="isUnread(msg) ? 'font-semibold' : 'font-medium'"
                    >
                      {{ msg.title || '—' }}
                    </span>
                    <span class="shrink-0 text-[11px] tabular-nums text-muted-foreground">
                      {{ formatTime(msg.receivedAt || msg.createdAt) }}
                    </span>
                  </div>
                  <p class="mt-0.5 line-clamp-1 text-xs text-muted-foreground">
                    {{ msg.content || '—' }}
                  </p>
                </button>

                <div
                  v-if="expandedId === msg.id && msg.content"
                  class="mt-2.5 rounded-lg bg-secondary/50 px-3 py-2 text-xs leading-relaxed text-foreground"
                >
                  {{ msg.content }}
                </div>
              </div>

              <!-- 紧凑行内操作 -->
              <div class="flex shrink-0 items-center gap-1 self-center">
                <button
                  v-if="isUnread(msg)"
                  type="button"
                  :disabled="anyPending"
                  class="rounded-md px-2 py-1 text-xs text-primary transition-colors hover:bg-primary-soft"
                  @click="handleMarkRead(msg)"
                >
                  {{ t('messages.markReadShort') }}
                </button>
                <button
                  type="button"
                  :disabled="anyPending"
                  class="rounded-md px-2 py-1 text-xs text-muted-foreground transition-colors hover:bg-destructive-soft hover:text-destructive"
                  @click="handleDelete(msg)"
                >
                  {{ t('messages.delete') }}
                </button>
              </div>
            </div>
          </li>
        </ul>
      </div>

      <!-- 分批加载更多 -->
      <div
        v-if="filteredMessages.length > PAGE_STEP"
        class="mt-4 flex items-center justify-center gap-3"
      >
        <UiButton
          v-if="remainingCount > 0"
          variant="outline"
          size="sm"
          @click="visibleCount += PAGE_STEP"
        >
          {{ t('messages.loadMore', { count: remainingCount }) }}
        </UiButton>
        <UiButton
          v-else
          variant="ghost"
          size="sm"
          @click="visibleCount = PAGE_STEP"
        >
          {{ t('messages.collapse') }}
        </UiButton>
      </div>
    </template>
  </LayoutSectionContainer>
</template>
