<script setup lang="ts">
import { computed, ref } from 'vue'
import { toast } from 'vue-sonner'
import {
  useListCouponTemplates,
  useExchangePointsForCoupon,
  useGetMyPointsBalance,
} from '@/api/composables'
import { useAccessStore } from '@/stores/modules/core/access.state'
import { queryClient } from '@/plugins/vue-query'
import { formatFen } from '@/utils/money'

definePageMeta({
  layout: 'account',
  middleware: 'auth',
})

const { t } = useI18n()
const localePath = useLocalePath()
const accessStore = useAccessStore()

const isLogin = computed(() => {
  const token = accessStore.accessToken
  return !!token?.value && !accessStore.loginExpired
})

type CouponTemplate = {
  id?: number | string
  name?: string
  discountType?: string
  discountValue?: number | string
  discountPercentage?: number
  validFrom?: string
  validUntil?: string
  pointsPrice?: number | string
  maxRedemptions?: number | string
  redeemedCount?: number | string
  currency?: string
  status?: string
}

const couponTemplatesQuery = useListCouponTemplates({ page: 1, pageSize: 50, noPaging: false } as any)
const couponsLoading = computed(() => couponTemplatesQuery.isPending.value)
const couponsError = computed(() => couponTemplatesQuery.isError.value)
const coupons = computed(() => {
  const items = ((couponTemplatesQuery.data?.value as any)?.items ?? []) as CouponTemplate[]
  return items.filter((c) => c.status === 'ACTIVE')
})

const filterTab = ref<'all' | 'points' | 'fixed' | 'percent'>('all')
const filteredCoupons = computed(() => {
  if (filterTab.value === 'points') return coupons.value.filter((c) => pointsPriceOf(c) > 0)
  if (filterTab.value === 'fixed') return coupons.value.filter((c) => c.discountType === 'FIXED_AMOUNT')
  if (filterTab.value === 'percent') return coupons.value.filter((c) => c.discountType !== 'FIXED_AMOUNT')
  return coupons.value
})

function isFixed(c: CouponTemplate): boolean {
  return c.discountType === 'FIXED_AMOUNT'
}

// 面额：固定金额券按「分」转元（最多两位），折扣券按百分比
function faceValue(c: CouponTemplate): string {
  return isFixed(c)
    ? `${t('mall.product.currencyCny')}${formatFen(c.discountValue, 0)}`
    : `${c.discountPercentage ?? 0}%`
}

// uint64 字段在 JSON 里是字符串，比较前一律 Number()
const maxOf = (c: CouponTemplate) => Number(c.maxRedemptions ?? 0)
const redeemedOf = (c: CouponTemplate) => Number(c.redeemedCount ?? 0)
const pointsPriceOf = (c: CouponTemplate) => Number(c.pointsPrice ?? 0)
const isSoldOut = (c: CouponTemplate) => maxOf(c) > 0 && redeemedOf(c) >= maxOf(c)

function claimPercent(c: CouponTemplate): number {
  const max = maxOf(c)
  if (max <= 0) return 0
  return Math.min(100, Math.round((redeemedOf(c) / max) * 100))
}

function couponTitle(c: CouponTemplate): string {
  if (c.name && c.name.trim()) return c.name
  return isFixed(c) ? t('coupons.fixedTitle') : t('coupons.percentTitle')
}

const pointsBalanceQuery = useGetMyPointsBalance({}, { enabled: isLogin } as any)
const pointsBalance = computed(() => Number(pointsBalanceQuery.data.value?.balance ?? 0))

const exchangeMutation = useExchangePointsForCoupon({
  onSuccess: () => {
    toast.success(t('coupons.exchangeSuccess'))
    queryClient.invalidateQueries({ queryKey: ['myPointsBalance'] })
    queryClient.invalidateQueries({ queryKey: ['listUserCoupons'] })
    queryClient.invalidateQueries({ queryKey: ['listCouponTemplates'] })
  },
  onError: (err: any) => {
    toast.error(err?.message || t('coupons.exchangeFailed'))
  },
})
const exchangingId = ref<number | undefined>(undefined)

async function handleExchange(id: number | string | undefined) {
  const numId = Number(id)
  if (!Number.isFinite(numId) || numId <= 0) return
  if (!isLogin.value) {
    navigateTo(localePath('/login'))
    return
  }
  exchangingId.value = numId
  try {
    await exchangeMutation.mutateAsync(numId)
  } finally {
    exchangingId.value = undefined
  }
}

const FILTER_TABS = computed<Array<{ key: 'all' | 'points' | 'fixed' | 'percent'; label: string }>>(() => [
  { key: 'all', label: t('coupons.filterAll') },
  { key: 'points', label: t('coupons.filterPoints') },
  { key: 'fixed', label: t('coupons.filterFixed') },
  { key: 'percent', label: t('coupons.filterPercent') },
])
</script>

<template>
  <LayoutPageHero
    :title="t('mall.coupons.title')"
    :description="t('coupons.subtitle')"
    icon="lucide:ticket"
    size="sm"
  >
    <UiStatusBadge
      v-if="isLogin"
      tone="primary"
      dot
      :label="`${t('mall.coupons.myPoints')} ${pointsBalance}`"
    />
  </LayoutPageHero>

  <LayoutSectionContainer>
    <UiListSkeleton v-if="couponsLoading" :rows="3" :header="false" />

    <UiAppEmpty
      v-else-if="couponsError"
      variant="error"
    >
      <template #action>
        <UiButton variant="outline" size="sm" @click="couponTemplatesQuery.refetch()">
          {{ t('ui.button.retry') }}
        </UiButton>
      </template>
    </UiAppEmpty>

    <template v-else>
      <!-- 筛选栏 -->
      <div v-if="coupons.length > 0" class="mb-4 flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-2">
          <button
            v-for="tab in FILTER_TABS"
            :key="tab.key"
            type="button"
            :class="[
              'whitespace-nowrap rounded-full border px-3 py-1 text-xs transition-colors',
              filterTab === tab.key
                ? 'border-primary bg-primary-soft font-medium text-primary-soft-foreground'
                : 'border-border bg-card text-muted-foreground hover:text-foreground',
            ]"
            @click="filterTab = tab.key"
          >
            {{ tab.label }}
          </button>
        </div>
        <span class="shrink-0 text-xs tabular-nums text-muted-foreground">
          {{ t('coupons.totalCount', { count: filteredCoupons.length }) }}
        </span>
      </div>

      <UiAppEmpty
        v-if="filteredCoupons.length === 0"
        variant="noData"
        :description="filterTab === 'all' ? t('mall.coupons.empty') : t('coupons.emptyFiltered')"
      />

      <div v-else class="grid gap-4 md:grid-cols-2">
        <article
          v-for="c in filteredCoupons"
          :key="c.id"
          class="relative flex min-h-[128px] overflow-hidden rounded-xl border border-border bg-card shadow-card transition-colors hover:border-primary/35"
        >
          <!-- 左侧券面区 -->
          <div class="relative flex w-28 shrink-0 flex-col items-center justify-center gap-1 border-r border-dashed border-border bg-primary-soft p-3 text-primary-soft-foreground md:w-32">
            <span class="text-2xl font-extrabold tracking-tight tabular-nums">{{ faceValue(c) }}</span>
            <span class="text-[11px] font-medium opacity-80">
              {{ isFixed(c) ? t('coupons.filterFixed') : t('coupons.filterPercent') }}
            </span>
            <!-- 票券上下半圆缺口 -->
            <span class="pointer-events-none absolute -right-1.5 -top-1.5 h-3 w-3 rounded-full border border-border bg-background" />
            <span class="pointer-events-none absolute -bottom-1.5 -right-1.5 h-3 w-3 rounded-full border border-border bg-background" />
          </div>

          <!-- 右侧信息与操作 -->
          <div class="flex min-w-0 flex-1 flex-col gap-1.5 p-4">
            <div class="flex items-start justify-between gap-2">
              <p class="min-w-0 flex-1 truncate text-sm font-semibold leading-snug text-foreground">
                {{ couponTitle(c) }}
              </p>
              <UiStatusBadge
                :tone="isSoldOut(c) ? 'warning' : (isFixed(c) ? 'primary' : 'warning')"
                size="sm"
                :label="isSoldOut(c) ? t('mall.coupons.redeemed') : (isFixed(c) ? t('mall.coupons.off') : t('coupons.discountTag'))"
                class="shrink-0"
              />
            </div>

            <p class="text-[11px] tabular-nums text-muted-foreground">
              {{ t('mall.coupons.validUntil') }} {{ c.validUntil?.slice(0, 10) || '—' }}
            </p>

            <!-- 领取进度 -->
            <div v-if="maxOf(c) > 0" class="mt-0.5 flex items-center gap-2">
              <div class="h-1.5 w-24 overflow-hidden rounded-full bg-secondary">
                <div
                  class="h-full rounded-full bg-primary/70 transition-all"
                  :style="{ width: `${claimPercent(c)}%` }"
                />
              </div>
              <span class="text-[11px] tabular-nums text-muted-foreground">
                {{ t('mall.coupons.redeemed') }} {{ redeemedOf(c) }}/{{ maxOf(c) }}
              </span>
            </div>

            <!-- 底部操作对齐 -->
            <div class="mt-auto flex items-center justify-end gap-2 pt-2">
              <template v-if="pointsPriceOf(c) > 0">
                <span
                  v-if="isLogin && !isSoldOut(c) && pointsBalance < pointsPriceOf(c)"
                  class="text-[11px] text-muted-foreground"
                >
                  {{ t('coupons.pointsShort', { count: pointsPriceOf(c) - pointsBalance }) }}
                </span>
                <UiButton
                  size="sm"
                  :disabled="!isLogin || exchangingId === Number(c.id) || isSoldOut(c) || pointsBalance < pointsPriceOf(c)"
                  @click="handleExchange(c.id)"
                >
                  {{ exchangingId === Number(c.id) ? t('mall.coupons.exchanging') : t('mall.coupons.exchange', { points: c.pointsPrice }) }}
                </UiButton>
              </template>
              <span v-else class="rounded-full bg-secondary/70 px-2.5 py-0.5 text-[11px] text-muted-foreground">
                {{ t('coupons.autoApplyHint') }}
              </span>
            </div>
          </div>
        </article>
      </div>
    </template>
  </LayoutSectionContainer>
</template>
