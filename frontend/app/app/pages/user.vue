<script setup lang="ts">
definePageMeta({
  layout: 'account',
  middleware: 'auth',
})
import { XIcon } from '@/plugins/xicon'
import { useUserStore } from '@/stores/modules/core/user.state'
import { useAccessStore } from '@/stores/modules/core/access.state'
import { useGetMe } from '@/api/composables/user-profile'
import { useGetMyPointsBalance, useListMyPointsLedgers, useCheckIn, useGetCheckInStatus } from '@/api/composables'
import { toast } from 'vue-sonner'
import { computed, ref } from 'vue'

const { t } = useI18n()

useHead({ title: t('menu.my_profile') })
const localePath = useLocalePath()
const userStore = useUserStore()
const accessStore = useAccessStore()

const isLogin = computed(() => {
  const token = accessStore.accessToken
  return !!token?.value && !accessStore.loginExpired
})

const { data: me, isPending, isError, refetch } = useGetMe({ enabled: isLogin })

const userInfo = computed(() => me.value || userStore.user)
const displayName = computed(
  () => userInfo.value?.realname || userInfo.value?.nickname || userInfo.value?.username || '—',
)

const quickLinks = [
  { to: '/orders', icon: 'carbon:document', labelKey: 'mall.orders.title' },
  { to: '/messages', icon: 'lucide:message-square', labelKey: 'messages.title' },
  { to: '/addresses', icon: 'carbon:location', labelKey: 'addresses.title' },
  { to: '/wishlist', icon: 'lucide:heart', labelKey: 'mall.wishlist.title' },
  { to: '/coupons', icon: 'lucide:ticket', labelKey: 'mall.coupons.title' },
  { to: '/settings', icon: 'carbon:settings', labelKey: 'settings.preference.title' },
] as const

const orderShortcuts = [
  { to: '/orders?status=PENDING_PAYMENT', icon: 'lucide:wallet', labelKey: 'orders.filter.pending_payment' },
  { to: '/orders?status=FULFILLED', icon: 'lucide:truck', labelKey: 'orders.filter.fulfilled' },
  { to: '/refunds', icon: 'lucide:rotate-ccw', labelKey: 'refunds.title' },
] as const

// ---------- 会员积分 ----------
const pointsBalanceQuery = useGetMyPointsBalance({}, { enabled: isLogin } as any)
const pointsBalance = computed(() => Number(pointsBalanceQuery.data.value?.balance ?? 0))
const ledgersQuery = useListMyPointsLedgers(
  { page: 1, pageSize: 8, noPaging: false, sorting: [{ field: 'id', direction: 'DESC' }] },
  { enabled: isLogin } as any,
)
const pointsLedgers = computed(() => (((ledgersQuery.data?.value as any)?.items ?? []) as Array<{
  id?: number | string
  delta?: number | string
  reason?: string
  createdAt?: string
}>).map((l) => ({ ...l, deltaNum: Number(l.delta ?? 0) })))

function ledgerVisual(reason?: string, delta = 0): { icon: string; cls: string } {
  const s = reason || ''
  if (/签到/.test(s)) return { icon: 'lucide:calendar-check', cls: 'bg-emerald-500/12 text-emerald-600 dark:text-emerald-400' }
  if (/优惠券|兑换/.test(s)) return { icon: 'lucide:ticket', cls: 'bg-amber-500/12 text-amber-600 dark:text-amber-400' }
  if (/退款|取消/.test(s)) return { icon: 'lucide:rotate-ccw', cls: 'bg-rose-500/12 text-rose-500 dark:text-rose-400' }
  if (delta >= 0) return { icon: 'lucide:plus-circle', cls: 'bg-primary-soft text-primary-soft-foreground' }
  return { icon: 'lucide:minus-circle', cls: 'bg-destructive-soft text-destructive-soft-foreground' }
}

function formatTime(ts?: string): string {
  if (!ts) return ''
  return String(ts).replace('T', ' ').slice(0, 16)
}

const checkInStatusQuery = useGetCheckInStatus({ enabled: isLogin } as any)
const checkedInToday = computed(() => checkInStatusQuery.data.value?.checkedInToday ?? false)
const consecutiveDays = computed(() => Number(checkInStatusQuery.data.value?.consecutiveDays ?? 0))
const checkInMutation = useCheckIn()
const checkInLoading = ref(false)

async function handleCheckIn() {
  if (checkedInToday.value || checkInLoading.value) return
  checkInLoading.value = true
  try {
    const r = await checkInMutation.mutateAsync()
    if (r?.alreadyCheckedIn) {
      toast.info(t('mall.points.alreadyCheckedIn'))
    } else {
      toast.success(t('mall.points.checkInSuccess', { awarded: r?.awarded ?? 0 }))
    }
    checkInStatusQuery.refetch()
    pointsBalanceQuery.refetch()
    ledgersQuery.refetch()
  } catch {
    toast.error(t('mall.points.checkInFailed'))
  } finally {
    checkInLoading.value = false
  }
}
</script>

<template>
  <LayoutPageHero
    :title="t('menu.my_profile')"
    :description="t('mall.profile.subtitle')"
    icon="carbon:user"
    size="sm"
  >
    <UiButton
      v-if="isLogin && userInfo"
      :variant="checkedInToday ? 'outline' : 'default'"
      size="sm"
      :disabled="checkedInToday || checkInLoading"
      @click="handleCheckIn"
    >
      <XIcon :icon="checkedInToday ? 'lucide:check' : 'lucide:calendar-check'" :size="15" />
      {{ checkedInToday ? t('mall.points.checkedIn') : t('mall.points.checkIn') }}
    </UiButton>
  </LayoutPageHero>

  <LayoutSectionContainer>
    <UiAuthGate v-if="!isLogin" />

    <UiListSkeleton v-else-if="isPending" :rows="4" :header="false" />

    <UiAppEmpty v-else-if="isError" variant="error">
      <template #action>
        <UiButton variant="outline" size="sm" @click="refetch()">
          {{ t('ui.button.retry') }}
        </UiButton>
      </template>
    </UiAppEmpty>

    <div v-else-if="userInfo" class="flex flex-col gap-5">
      <!-- 身份概览卡 -->
      <section class="rounded-xl border border-border bg-card p-5 shadow-card md:p-6">
        <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div class="flex min-w-0 items-center gap-4">
            <UiAvatar class="h-16 w-16 shrink-0 border border-border bg-secondary/50">
              <UiImage
                v-if="userInfo.avatar"
                :src="userInfo.avatar"
                :alt="displayName"
                class="h-full w-full object-cover"
              />
              <span v-else class="flex h-full w-full items-center justify-center text-muted-foreground">
                <XIcon icon="carbon:user" :size="28" />
              </span>
            </UiAvatar>
            <div class="min-w-0">
              <h2 class="truncate text-lg font-bold text-foreground">{{ displayName }}</h2>
              <p class="mt-0.5 truncate text-sm text-muted-foreground">
                {{ userInfo.email || userInfo.username }}
              </p>
            </div>
          </div>

          <div class="flex shrink-0 flex-wrap items-center gap-2">
            <NuxtLink
              v-for="item in orderShortcuts"
              :key="item.to"
              :to="localePath(item.to as any)"
              class="inline-flex items-center gap-1.5 rounded-full border border-border bg-secondary/50 px-3.5 py-1.5 text-xs font-medium text-foreground transition-colors hover:border-primary/40 hover:bg-primary-soft hover:text-primary-soft-foreground"
            >
              <XIcon :icon="item.icon" :size="14" />
              {{ t(item.labelKey as any) }}
            </NuxtLink>
          </div>
        </div>
      </section>

      <!-- 主内容两栏：左积分与快捷入口 / 右积分明细 -->
      <div class="grid grid-cols-1 gap-5 lg:grid-cols-12">
        <div class="flex flex-col gap-5 lg:col-span-5">
          <!-- 会员积分卡片 -->
          <section class="rounded-xl border border-border bg-card p-5 shadow-card md:p-6">
            <div class="flex items-start justify-between gap-3">
              <div>
                <p class="text-xs font-medium text-muted-foreground">{{ t('mall.points.title') }}</p>
                <p class="mt-1.5 text-4xl font-extrabold tracking-tight tabular-nums text-foreground">
                  {{ pointsBalance }}
                </p>
              </div>
              <UiStatusBadge
                v-if="consecutiveDays > 0"
                tone="primary"
                size="sm"
                :label="t('mall.points.consecutiveDays', { days: consecutiveDays })"
              />
            </div>

            <div class="mt-5 flex items-center justify-between border-t border-border pt-4">
              <span class="text-xs text-muted-foreground">{{ t('mall.profile.pointsHint') }}</span>
              <NuxtLink
                :to="localePath('/coupons')"
                class="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline"
              >
                {{ t('mall.profile.goRedeem') }}
                <XIcon icon="lucide:arrow-right" :size="13" />
              </NuxtLink>
            </div>
          </section>

          <!-- 快捷入口 -->
          <section class="rounded-xl border border-border bg-card p-5 shadow-card">
            <h3 class="mb-3 text-sm font-semibold text-foreground">{{ t('mall.profile.quickServices') }}</h3>
            <div class="grid grid-cols-3 gap-2">
              <NuxtLink
                v-for="link in quickLinks"
                :key="link.to"
                :to="localePath(link.to as any)"
                class="flex min-w-0 flex-col items-center gap-2 rounded-lg border border-transparent bg-secondary/40 px-2 py-3 text-center transition-colors hover:border-primary/30 hover:bg-primary-soft/60"
              >
                <span class="flex h-8 w-8 items-center justify-center rounded-full bg-primary-soft text-primary-soft-foreground">
                  <XIcon :icon="link.icon" :size="16" />
                </span>
                <span class="w-full truncate text-xs font-medium text-foreground">{{ t(link.labelKey as any) }}</span>
              </NuxtLink>
            </div>
          </section>
        </div>

        <!-- 积分明细 -->
        <section class="rounded-xl border border-border bg-card shadow-card lg:col-span-7">
          <div class="flex items-center justify-between border-b border-border px-5 py-4">
            <h3 class="text-sm font-semibold text-foreground">{{ t('mall.profile.pointsLedger') }}</h3>
            <span class="text-xs text-muted-foreground">{{ t('mall.profile.recentCount', { count: pointsLedgers.length }) }}</span>
          </div>

          <UiAppEmpty
            v-if="pointsLedgers.length === 0"
            variant="noData"
            :description="t('mall.profile.emptyLedger')"
          />

          <ul v-else class="divide-y divide-border">
            <li
              v-for="l in pointsLedgers"
              :key="l.id"
              class="flex items-center justify-between gap-3 px-5 py-3 transition-colors hover:bg-secondary/35"
            >
              <div class="flex min-w-0 items-center gap-3">
                <span
                  :class="['flex h-8 w-8 shrink-0 items-center justify-center rounded-full', ledgerVisual(l.reason, l.deltaNum).cls]"
                >
                  <XIcon :icon="ledgerVisual(l.reason, l.deltaNum).icon" :size="15" />
                </span>
                <div class="min-w-0">
                  <p class="truncate text-sm font-medium text-foreground">
                    {{ l.reason || t('mall.points.reason') }}
                  </p>
                  <p v-if="formatTime(l.createdAt)" class="text-[11px] tabular-nums text-muted-foreground">
                    {{ formatTime(l.createdAt) }}
                  </p>
                </div>
              </div>
              <span
                class="shrink-0 text-sm font-semibold tabular-nums"
                :class="l.deltaNum >= 0 ? 'text-success' : 'text-destructive'"
              >
                {{ l.deltaNum >= 0 ? '+' : '' }}{{ l.deltaNum }}
              </span>
            </li>
          </ul>
        </section>
      </div>
    </div>

    <UiAppEmpty v-else variant="noData" :description="t('common.noData')" />
  </LayoutSectionContainer>
</template>
