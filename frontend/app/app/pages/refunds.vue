<script setup lang="ts">
definePageMeta({
  layout: 'account',
  middleware: 'auth',
})
import { computed, ref } from 'vue';
import { XIcon } from '@/plugins/xicon';
import { useListPaymentRefunds } from '@/api/composables';
import { useAccessStore } from '@/stores/modules/core/access.state';
import { useUserStore } from '@/stores/modules/core/user.state';

const { t } = useI18n();

useHead({ title: t('refunds.title') });

const accessStore = useAccessStore();
const userStore = useUserStore();

const isLogin = computed(() => {
  const token = accessStore.accessToken;
  return !!token?.value && !accessStore.loginExpired;
});
// 退款单没有 userId 字段，但携带 OperatorID mixin 的 created_by（创建者ID）。
// 买家发起的退款 created_by 即其本人，故按 createdBy 过滤等价于“我的退款”。
const currentUserId = computed(() => userStore.user?.id ?? 0);

type RefundStatus = 'PENDING' | 'SUCCEEDED' | 'FAILED' | 'STATUS_UNSPECIFIED';
type FilterKey = 'all' | 'PENDING' | 'SUCCEEDED' | 'FAILED';
type RefundEntity = {
  id?: number | string;
  transactionId?: number | string;
  amount?: number | string;
  currency?: string;
  status?: RefundStatus;
  reason?: string;
  createdAt?: string;
};

const PAGE_SIZE = 10;
const page = ref(1);
const activeFilter = ref<FilterKey>('all');

const refundsQuery = useListPaymentRefunds(
  computed(() => ({
    page: page.value,
    pageSize: PAGE_SIZE,
    noPaging: false,
    sorting: [{ field: 'id', direction: 'DESC' }],
    query: JSON.stringify({ createdBy: currentUserId.value }),
  })),
  { enabled: computed(() => isLogin.value && currentUserId.value > 0) },
);
const refunds = computed<RefundEntity[]>(() => {
  const items = (refundsQuery.data?.value as any)?.items ?? [];
  return (items as RefundEntity[]) ?? [];
});
const filteredRefunds = computed(() => {
  if (activeFilter.value === 'all') return refunds.value;
  return refunds.value.filter((r) => r.status === activeFilter.value);
});
const refundsLoading = computed(() => refundsQuery.isPending.value);
const refundsError = computed(() => refundsQuery.isError.value);

const totalCount = computed(() => Number((refundsQuery.data?.value as any)?.total ?? refunds.value.length));
const totalPages = computed(() => Math.max(1, Math.ceil(totalCount.value / PAGE_SIZE)));

function goToPage(p: number) {
  const clamped = Math.min(Math.max(1, p), totalPages.value);
  if (clamped !== page.value) {
    page.value = clamped;
  }
}

const STATUS_LABEL_KEY: Record<RefundStatus, string> = {
  PENDING: 'refunds.status.pending',
  SUCCEEDED: 'refunds.status.succeeded',
  FAILED: 'refunds.status.failed',
  STATUS_UNSPECIFIED: 'refunds.status.status_unspecified',
};
type BadgeTone = 'neutral' | 'primary' | 'success' | 'warning' | 'danger';
const STATUS_TONE: Record<RefundStatus, BadgeTone> = {
  PENDING: 'warning',
  SUCCEEDED: 'success',
  FAILED: 'danger',
  STATUS_UNSPECIFIED: 'neutral',
};

function statusLabel(s: RefundStatus | undefined): string {
  return t(STATUS_LABEL_KEY[s ?? 'STATUS_UNSPECIFIED']);
}
function statusTone(s: RefundStatus | undefined): BadgeTone {
  return STATUS_TONE[s ?? 'STATUS_UNSPECIFIED'];
}

function statusVisual(s: RefundStatus | undefined): { icon: string; cls: string } {
  if (s === 'SUCCEEDED') return { icon: 'lucide:check-circle-2', cls: 'bg-emerald-500/12 text-emerald-600 dark:text-emerald-400' };
  if (s === 'PENDING') return { icon: 'lucide:clock', cls: 'bg-amber-500/12 text-amber-600 dark:text-amber-400' };
  if (s === 'FAILED') return { icon: 'lucide:x-circle', cls: 'bg-rose-500/12 text-rose-500 dark:text-rose-400' };
  return { icon: 'lucide:rotate-ccw', cls: 'bg-secondary text-muted-foreground' };
}

const FILTER_TABS = computed<Array<{ key: FilterKey; label: string }>>(() => [
  { key: 'all', label: t('refunds.filterAll') },
  { key: 'PENDING', label: t('refunds.status.pending') },
  { key: 'SUCCEEDED', label: t('refunds.status.succeeded') },
  { key: 'FAILED', label: t('refunds.status.failed') },
]);

function formatCreatedAt(ts: string | undefined): string {
  if (!ts) return '—';
  return String(ts).replace('T', ' ').slice(0, 16);
}

function toFen(v: number | string | undefined): number {
  const fen = Number(v ?? 0);
  return Number.isFinite(fen) ? fen : 0;
}
</script>

<template>
  <LayoutPageHero
    :title="t('refunds.title')"
    :description="t('refunds.subtitle')"
    icon="lucide:rotate-ccw"
    size="sm"
  />

  <LayoutSectionContainer>
    <UiAuthGate v-if="!isLogin" />

    <UiListSkeleton v-else-if="refundsLoading" :rows="5" variant="row" />

    <!-- 错误态：网络/服务端错误，与"空"区分开，并提供重试 -->
    <UiAppEmpty v-else-if="refundsError" variant="error">
      <template #action>
        <UiButton variant="outline" size="sm" @click="refundsQuery.refetch()">
          {{ t('ui.button.retry') }}
        </UiButton>
      </template>
    </UiAppEmpty>

    <template v-else>
      <!-- 筛选栏 + 总数 -->
      <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-2">
          <button
            v-for="tab in FILTER_TABS"
            :key="tab.key"
            type="button"
            :class="[
              'whitespace-nowrap rounded-full border px-3 py-1 text-xs transition-colors',
              activeFilter === tab.key
                ? 'border-primary bg-primary-soft font-medium text-primary-soft-foreground'
                : 'border-border bg-card text-muted-foreground hover:text-foreground',
            ]"
            @click="activeFilter = tab.key"
          >
            {{ tab.label }}
          </button>
        </div>
        <span v-if="totalCount > 0" class="shrink-0 text-xs tabular-nums text-muted-foreground">
          {{ t('refunds.totalCount', { count: totalCount }) }}
        </span>
      </div>

      <UiAppEmpty
        v-if="filteredRefunds.length === 0"
        variant="noData"
        :description="activeFilter === 'all' ? t('refunds.empty') : t('refunds.emptyFiltered')"
      />

      <div v-else class="overflow-hidden rounded-xl border border-border bg-card shadow-card">
        <div
          class="hidden grid-cols-[1.8fr_0.8fr_0.9fr_1.1fr] items-center gap-4 border-b border-border bg-secondary/25 px-5 py-3 text-xs font-medium text-muted-foreground md:grid"
        >
          <span>{{ t('refunds.infoCol') }}</span>
          <span>{{ t('refunds.table.status') }}</span>
          <span class="text-right">{{ t('refunds.table.amount') }}</span>
          <span class="text-right">{{ t('refunds.table.createdAt') }}</span>
        </div>

        <div
          v-for="refund in filteredRefunds"
          :key="refund.id"
          class="grid grid-cols-[1fr_auto] items-center gap-x-3 gap-y-2 border-b border-border px-4 py-3.5 transition-colors last:border-b-0 hover:bg-secondary/40 md:grid-cols-[1.8fr_0.8fr_0.9fr_1.1fr] md:gap-x-4 md:px-5"
        >
          <div class="flex min-w-0 items-start gap-3">
            <span
              :class="['mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-full', statusVisual(refund.status).cls]"
            >
              <XIcon :icon="statusVisual(refund.status).icon" :size="16" />
            </span>
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-semibold tabular-nums text-foreground">
                  {{ t('refunds.refundNo', { id: refund.id ?? '—' }) }}
                </span>
                <span class="text-xs tabular-nums text-muted-foreground">
                  {{ t('refunds.table.transactionId') }} #{{ refund.transactionId ?? '—' }}
                </span>
              </div>
              <p
                v-if="refund.reason"
                class="mt-0.5 line-clamp-2 break-words text-xs text-muted-foreground"
              >
                {{ t('refunds.table.reason') }}：{{ refund.reason }}
              </p>
            </div>
          </div>

          <div class="hidden md:block">
            <UiStatusBadge size="sm" dot :tone="statusTone(refund.status)" :label="statusLabel(refund.status)" />
          </div>

          <div class="flex flex-col items-end gap-1">
            <UiPriceTag v-if="toFen(refund.amount) > 0" :amount="toFen(refund.amount)" size="sm" />
            <span v-else class="text-sm tabular-nums text-muted-foreground">¥0.00</span>
            <UiStatusBadge
              class="md:hidden"
              size="sm"
              dot
              :tone="statusTone(refund.status)"
              :label="statusLabel(refund.status)"
            />
          </div>

          <p class="col-span-2 text-[11px] tabular-nums text-muted-foreground md:col-span-1 md:text-right md:text-xs">
            {{ formatCreatedAt(refund.createdAt) }}
          </p>
        </div>
      </div>

      <UiPager
        v-if="totalPages > 1"
        :page="page"
        :total-pages="totalPages"
        class="mt-5"
        @update:page="goToPage"
      />
    </template>
  </LayoutSectionContainer>
</template>
