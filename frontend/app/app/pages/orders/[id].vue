<script setup lang="ts">
definePageMeta({
  layout: 'account',
  middleware: 'auth',
})
import { computed } from 'vue';
import { toast } from 'vue-sonner';
import { XIcon } from '@/plugins/xicon';
import {
  useGetOrder,
  useListOrderItems,
  useCancelOrder,
  useConfirmReceipt,
  useCreatePaymentTransaction,
  useListPaymentTransactions,
  useCreatePaymentRefund,
  useListPaymentRefunds,
  useListShipments,
} from '@/api/composables';
import { queryClient } from '@/plugins/vue-query';
import { useAccessStore } from '@/stores/modules/core/access.state';
import type {
  paymentservicev1_PaymentTransaction,
  paymentservicev1_PaymentMethod,
  paymentservicev1_BusinessType,
} from '@/api/generated/app/service/v1';

const route = useRoute();
const { t } = useI18n();
const localePath = useLocalePath();

useHead({ title: t('orderDetail.title') });

const accessStore = useAccessStore();

const isLogin = computed(() => {
  const token = accessStore.accessToken;
  return !!token?.value && !accessStore.loginExpired;
});

const orderId = computed(() => Number(route.params.id));

type OrderStatus =
  | 'STATUS_UNSPECIFIED'
  | 'PENDING_PAYMENT'
  | 'PAID'
  | 'CANCELLED'
  | 'FULFILLED'
  | 'CLOSED';

type OrderEntity = {
  id?: number;
  status?: OrderStatus;
  currency?: string;
  totalAmount?: number;
  recipientName?: string;
  recipientPhone?: string;
  shippingAddress?: string;
  createdAt?: string;
};

type OrderItemEntity = {
  id?: number;
  orderId?: number;
  skuId?: number;
  quantity?: number;
  unitPrice?: number;
  subtotal?: number;
};

// 传响应式 orderId（computed）：Nuxt 在 /orders/1 → /orders/2 间复用本组件，
// 响应式 id 使 queryKey 自动变化并重新请求，避免显示上一个订单。
const orderQuery = useGetOrder(orderId, {
  enabled: computed(() => isLogin.value && orderId.value > 0),
});
const order = computed<OrderEntity | undefined>(() => {
  return orderQuery.data?.value as OrderEntity | undefined;
});
const orderLoading = computed(() => orderQuery.isPending.value);
const orderError = computed(() => orderQuery.isError.value);

const orderItemsQuery = useListOrderItems(
  computed(() => ({
    page: 1,
    pageSize: 100,
    noPaging: false,
    query:
      orderId.value > 0 ? JSON.stringify({ orderId: orderId.value }) : undefined,
  })),
  { enabled: computed(() => isLogin.value && orderId.value > 0) },
);
const orderItems = computed<OrderItemEntity[]>(() => {
  const items = (orderItemsQuery.data?.value as any)?.items ?? [];
  return (items as OrderItemEntity[]) ?? [];
});
const itemsLoading = computed(() => orderItemsQuery.isPending.value);
const itemsError = computed(() => orderItemsQuery.isError.value);

// ---------- 物流信息 ----------
// 按 orderId 查询关联物流单（app 侧只读）。仅当订单已发货(FULFILLED/CLOSED)时展示。
const shipmentQuery = useListShipments(
  computed(() => ({
    page: 1,
    pageSize: 10,
    noPaging: false,
    query:
      orderId.value > 0 ? JSON.stringify({ orderId: orderId.value }) : undefined,
  })),
  { enabled: computed(() => isLogin.value && orderId.value > 0) },
);
type ShipmentEntity = {
  id?: number;
  carrier?: string;
  trackingNumber?: string;
  trackingEvents?: string;
};
const shipment = computed<ShipmentEntity | undefined>(() => {
  const items = (shipmentQuery.data?.value as any)?.items ?? [];
  return (items as ShipmentEntity[])[0];
});
// 物流轨迹（trackingEvents 是 JSON 字符串，解析为时间线数组）
type TrackingEvent = { timestamp?: string; location?: string; description?: string };
const trackingEvents = computed<TrackingEvent[]>(() => {
  const raw = shipment.value?.trackingEvents;
  if (!raw) return [];
  try {
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? (parsed as TrackingEvent[]) : [];
  } catch {
    return [];
  }
});
const showShipment = computed(() => {
  const st = order.value?.status;
  return (st === 'FULFILLED' || st === 'CLOSED') && shipment.value !== undefined;
});

const STATUS_LABEL_KEY: Record<OrderStatus, string> = {
  STATUS_UNSPECIFIED: 'orderStatus.status_unspecified',
  PENDING_PAYMENT: 'orderStatus.pending_payment',
  PAID: 'orderStatus.paid',
  CANCELLED: 'orderStatus.cancelled',
  FULFILLED: 'orderStatus.fulfilled',
  CLOSED: 'orderStatus.closed',
};
type BadgeTone = 'neutral' | 'primary' | 'success' | 'warning' | 'danger';
const STATUS_TONE: Record<OrderStatus, BadgeTone> = {
  STATUS_UNSPECIFIED: 'neutral',
  PENDING_PAYMENT: 'warning',
  PAID: 'primary',
  FULFILLED: 'success',
  CANCELLED: 'danger',
  CLOSED: 'neutral',
};
function statusLabel(s: OrderStatus | undefined): string {
  return t('mall.' + STATUS_LABEL_KEY[s ?? 'STATUS_UNSPECIFIED']);
}
function statusTone(s: OrderStatus | undefined): BadgeTone {
  return STATUS_TONE[s ?? 'STATUS_UNSPECIFIED'];
}

function formatCreatedAt(ts: string | undefined): string {
  if (!ts) return '—';
  return String(ts).replace('T', ' ').slice(0, 16);
}

// PII 脱敏：手机号中间四位、地址只保留前段
function maskPhone(phone: string | undefined): string {
  if (!phone) return '—';
  const s = String(phone);
  if (s.length < 7) return s.replace(/\d/g, '*');
  return s.slice(0, 3) + '****' + s.slice(-4);
}
function maskAddress(addr: string | undefined): string {
  if (!addr) return '—';
  return addr.length > 12 ? addr.slice(0, 12) + '…' : addr;
}

// 后端金额单位是「分」，uint64 经 protobuf JSON 下成字符串，先 Number 再交给价格标签。
function toFen(v: number | undefined): number {
  const fen = Number(v ?? 0);
  return Number.isFinite(fen) ? fen : 0;
}

const orderTotalFen = computed(() => toFen(order.value?.totalAmount));
const itemsSubtotalFen = computed(() =>
  orderItems.value.reduce((sum, item) => sum + toFen(item.subtotal), 0),
);
const discountFen = computed(() =>
  itemsSubtotalFen.value > orderTotalFen.value && orderTotalFen.value > 0
    ? itemsSubtotalFen.value - orderTotalFen.value
    : 0,
);

// ---------- 订单操作 ----------
// 状态机：PENDING_PAYMENT → PAID → FULFILLED → CLOSED；PENDING_PAYMENT → CANCELLED
// 买家可执行：去支付 / 取消（待付款）；申请退款（已付款）；确认收货（已履约）
const orderIdValue = computed(() => order.value?.id ?? 0);

// 该订单的支付流水（用于「申请退款」拿到 transactionId/amount/currency，
// 以及判断订单是否已有成功支付可退款）。
// enabled 守卫：订单未加载完（id=0）时不发起请求，避免无过滤条件拉全租户流水。
const transactionsQuery = useListPaymentTransactions(
  computed(() => ({
    page: 1,
    pageSize: 20,
    noPaging: false,
    query:
      orderIdValue.value > 0 ? JSON.stringify({ orderId: orderIdValue.value }) : undefined,
  })),
  { enabled: computed(() => isLogin.value && orderIdValue.value > 0) },
);
type TxnEntity = {
  id?: number;
  amount?: number;
  currency?: string;
  status?: 'PENDING' | 'SUCCEEDED' | 'FAILED' | 'REFUNDED' | 'STATUS_UNSPECIFIED';
};
const transactions = computed<TxnEntity[]>(() => {
  const items = (transactionsQuery.data?.value as any)?.items ?? [];
  return (items as TxnEntity[]) ?? [];
});
// 取已成功的支付流水作为退款来源（一笔订单正常只有一笔 SUCCEEDED）。
const succeededTxn = computed<TxnEntity | undefined>(() =>
  transactions.value.find((t) => t.status === 'SUCCEEDED'),
);

// 已存在的退款单（按 transactionId 查）。若已有一笔 PENDING/SUCCEEDED 退款，
// 则隐藏「申请退款」按钮，防止重复申请造成多笔退款。
const refundQuery = useListPaymentRefunds(
  computed(() => ({
    page: 1,
    pageSize: 10,
    noPaging: false,
    query: succeededTxn.value?.id
      ? JSON.stringify({ transactionId: succeededTxn.value.id })
      : undefined,
  })),
  { enabled: computed(() => isLogin.value && !!succeededTxn.value?.id) },
);
type RefundEntity = {
  id?: number;
  status?: 'PENDING' | 'SUCCEEDED' | 'FAILED' | 'STATUS_UNSPECIFIED';
};
const existingRefunds = computed<RefundEntity[]>(() => {
  const items = (refundQuery.data?.value as any)?.items ?? [];
  return (items as RefundEntity[]) ?? [];
});
// 是否存在未完结的退款（PENDING 处理中 / SUCCEEDED 已到账）。
const hasActiveRefund = computed(() =>
  existingRefunds.value.some((r) => r.status === 'PENDING' || r.status === 'SUCCEEDED'),
);

const cancelOrderMutation = useCancelOrder();
const confirmReceiptMutation = useConfirmReceipt();
const payMutation = useCreatePaymentTransaction();
const refundMutation = useCreatePaymentRefund();

const anyActionPending = computed(
  () =>
    cancelOrderMutation.isPending.value ||
    confirmReceiptMutation.isPending.value ||
    payMutation.isPending.value ||
    refundMutation.isPending.value,
);

function refreshOrderAndList() {
  queryClient.invalidateQueries({ queryKey: ['getOrder'] });
  queryClient.invalidateQueries({ queryKey: ['listOrders'] });
  queryClient.invalidateQueries({ queryKey: ['listPaymentTransactions'] });
  queryClient.invalidateQueries({ queryKey: ['listPaymentRefunds'] });
}

// 取消订单：专用 RPC，服务端事务内释放库存/清理孤儿支付/返还优惠券
async function handleCancel() {
  if (!order.value?.id) return;
  if (anyActionPending.value) return;
  if (!window.confirm(t('orderDetail.confirm.cancel'))) return;
  try {
    await cancelOrderMutation.mutateAsync({ id: order.value.id });
    toast.success(t('orderDetail.result.cancelled'));
    refreshOrderAndList();
  } catch (err: any) {
    toast.error(err?.message || t('orderDetail.errors.cancelFailed'));
  }
}

// 确认收货：专用 RPC（FULFILLED → CLOSED）
async function handleConfirmReceipt() {
  if (!order.value?.id) return;
  if (anyActionPending.value) return;
  if (!window.confirm(t('orderDetail.confirm.confirmReceipt'))) return;
  try {
    await confirmReceiptMutation.mutateAsync({ id: order.value.id });
    toast.success(t('orderDetail.result.confirmed'));
    refreshOrderAndList();
  } catch (err: any) {
    toast.error(err?.message || t('orderDetail.errors.confirmFailed'));
  }
}

// 立即支付：订单处于待付款时，创建一笔支付流水（余额支付，与结算页一致）
async function handlePayNow() {
  const o = order.value;
  if (!o?.id) return;
  if (anyActionPending.value) return;
  const cryptoObj = (globalThis as unknown as { crypto?: { randomUUID?: () => string } }).crypto;
  const paymentIdempotencyKey = cryptoObj?.randomUUID?.() ?? '';
  if (!paymentIdempotencyKey) {
    toast.error(t('orderDetail.errors.payFailed'));
    return;
  }
  const paymentData: paymentservicev1_PaymentTransaction = {
    userId: o.userId,
    tenantId: o.tenantId,
    orderId: o.id,
    amount: o.totalAmount ?? 0,
    currency: o.currency || 'CNY',
    paymentMethod: 'BALANCE' as paymentservicev1_PaymentMethod,
    businessType: 'BUSINESS_TYPE_CONSUME' as paymentservicev1_BusinessType,
    idempotencyKey: paymentIdempotencyKey,
    businessRefId: o.businessRefId,
  } as paymentservicev1_PaymentTransaction;
  try {
    await payMutation.mutateAsync(paymentData);
    toast.success(t('orderDetail.result.paid'));
    refreshOrderAndList();
  } catch (err: any) {
    toast.error(err?.message || t('orderDetail.errors.payFailed'));
  }
}

// 申请退款：基于该订单的成功支付流水创建退款单
async function handleRequestRefund() {
  const o = order.value;
  const txn = succeededTxn.value;
  if (!o?.id) return;
  if (anyActionPending.value) return;
  if (!txn?.id) {
    toast.error(t('orderDetail.errors.noTransaction'));
    return;
  }
  // 弹窗收集退款原因（可留空；管理端审核时可见）
  const reason = window.prompt(t('orderDetail.confirm.requestRefundReason'), '') ?? null;
  if (reason === null) return; // 取消
  const cryptoObj = (globalThis as unknown as { crypto?: { randomUUID?: () => string } }).crypto;
  const refundIdempotencyKey = cryptoObj?.randomUUID?.() ?? '';
  if (!refundIdempotencyKey) {
    toast.error(t('orderDetail.errors.refundFailed'));
    return;
  }
  try {
    await refundMutation.mutateAsync({
      userId: o.userId,
      tenantId: o.tenantId,
      transactionId: txn.id,
      amount: txn.amount ?? o.totalAmount ?? 0,
      currency: txn.currency ?? o.currency ?? 'CNY',
      idempotencyKey: refundIdempotencyKey,
      businessRefId: o.businessRefId,
      reason: reason.trim() || undefined,
    } as any);
    toast.success(t('orderDetail.result.refundRequested'));
    refreshOrderAndList();
  } catch (err: any) {
    toast.error(err?.message || t('orderDetail.errors.refundFailed'));
  }
}

// 各操作按钮是否可见（仅依据订单当前状态，终态不显示任何操作）。
// canRefund 额外校验：退款查询未完成时不显示按钮（避免 transactionsQuery 与
// refundQuery 两次加载之间按钮短暂闪烁后消失）；若已存在未完结退款
// （PENDING/SUCCEEDED）则隐藏，防止重复发起退款。
const canPay = computed(() => order.value?.status === 'PENDING_PAYMENT');
const canCancel = computed(() => order.value?.status === 'PENDING_PAYMENT');
const canRefund = computed(
  () =>
    order.value?.status === 'PAID' &&
    !!succeededTxn.value?.id &&
    !refundQuery.isLoading.value &&
    !hasActiveRefund.value,
);
const canConfirm = computed(() => order.value?.status === 'FULFILLED');
const hasAnyAction = computed(
  () => canPay.value || canCancel.value || canRefund.value || canConfirm.value,
);
</script>

<template>
  <LayoutPageHero
    :title="t('orderDetail.title')"
    :description="order?.id ? t('orderDetail.orderNoDesc', { id: order.id }) : undefined"
    icon="carbon:document"
    size="sm"
  >
    <UiButton variant="outline" size="sm" @click="navigateTo(localePath('/orders'))">
      <XIcon icon="lucide:arrow-left" :size="14" />
      {{ t('orderDetail.backToList') }}
    </UiButton>
  </LayoutPageHero>

  <LayoutSectionContainer>
    <UiAuthGate v-if="!isLogin" />

    <UiListSkeleton v-else-if="orderLoading" :rows="3" variant="row" />

    <!-- 错误态：订单详情加载失败（网络/服务端），与"订单不存在"区分并提供重试 -->
    <UiAppEmpty v-else-if="orderError" variant="error">
      <template #action>
        <UiButton variant="outline" size="sm" @click="orderQuery.refetch()">
          {{ t('ui.button.retry') }}
        </UiButton>
      </template>
    </UiAppEmpty>

    <UiAppEmpty
      v-else-if="!order"
      variant="noData"
      :description="t('orderDetail.notFound')"
    />

    <div v-else class="grid grid-cols-1 gap-5 lg:grid-cols-12">
      <!-- 左栏：订单状态 + 商品与金额明细 + 操作 -->
      <div class="flex flex-col gap-5 lg:col-span-7">
        <!-- 状态摘要 -->
        <section class="rounded-xl border border-border bg-card p-5 shadow-card">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="min-w-0">
              <p class="text-xs text-muted-foreground">{{ t('orderDetail.orderId') }}</p>
              <p class="mt-0.5 text-lg font-bold tabular-nums text-foreground">
                #{{ order.id ?? '—' }}
              </p>
            </div>
            <UiStatusBadge
              size="md"
              dot
              :tone="statusTone(order.status)"
              :label="statusLabel(order.status)"
            />
          </div>

          <div class="mt-4 flex items-center justify-between gap-3 border-t border-border pt-3.5 text-xs">
            <span class="text-muted-foreground">{{ t('orderDetail.createdAt') }}</span>
            <span class="tabular-nums text-foreground">{{ formatCreatedAt(order.createdAt) }}</span>
          </div>
        </section>

        <!-- 订单商品与金额汇总 -->
        <section class="overflow-hidden rounded-xl border border-border bg-card shadow-card">
          <div class="flex items-center justify-between border-b border-border px-5 py-3.5">
            <h2 class="text-sm font-semibold text-foreground">{{ t('orderDetail.table.item') }}</h2>
            <span v-if="orderItems.length > 0" class="text-xs text-muted-foreground tabular-nums">
              {{ t('orderDetail.itemCount', { count: orderItems.length }) }}
            </span>
          </div>

          <div v-if="itemsLoading" class="flex flex-col gap-3 p-5">
            <div v-for="i in 3" :key="i" class="flex items-center gap-3">
              <UiSkeleton class="size-12 shrink-0 rounded-lg" />
              <div class="flex-1 space-y-2">
                <UiSkeleton class="h-3.5 w-1/2" />
                <UiSkeleton class="h-3 w-1/3" />
              </div>
            </div>
          </div>

          <UiAppEmpty v-else-if="itemsError" variant="error" in-container>
            <template #action>
              <UiButton variant="outline" size="sm" @click="orderItemsQuery.refetch()">
                {{ t('ui.button.retry') }}
              </UiButton>
            </template>
          </UiAppEmpty>

          <UiAppEmpty
            v-else-if="orderItems.length === 0"
            variant="noData"
            :description="t('orderDetail.noItems')"
            class="py-8"
          />

          <ul v-else class="divide-y divide-border">
            <li
              v-for="item in orderItems"
              :key="item.id"
              class="flex items-center gap-3.5 px-5 py-4"
            >
              <span class="flex size-12 shrink-0 items-center justify-center rounded-lg border border-border bg-secondary/50 text-muted-foreground">
                <XIcon icon="lucide:package" :size="20" />
              </span>
              <div class="min-w-0 flex-1">
                <p class="truncate text-sm font-medium text-foreground">
                  {{ t('orderDetail.skuId') }} #{{ item.skuId ?? '—' }}
                </p>
                <div class="mt-1 flex items-center gap-2 text-xs text-muted-foreground">
                  <UiPriceTag v-if="toFen(item.unitPrice) > 0" :amount="toFen(item.unitPrice)" size="sm" />
                  <span v-else class="tabular-nums">¥0.00</span>
                  <span class="tabular-nums">× {{ item.quantity ?? 0 }}</span>
                </div>
              </div>
              <div class="shrink-0 text-right">
                <UiPriceTag v-if="toFen(item.subtotal) > 0" :amount="toFen(item.subtotal)" size="sm" />
                <span v-else class="text-sm tabular-nums text-muted-foreground">¥0.00</span>
              </div>
            </li>
          </ul>

          <!-- 金额明细（小计 / 优惠 / 实付） -->
          <div class="space-y-2 border-t border-border bg-secondary/25 px-5 py-4">
            <div v-if="itemsSubtotalFen > 0 && discountFen > 0" class="flex items-center justify-between text-xs">
              <span class="text-muted-foreground">{{ t('orderDetail.subtotal') }}</span>
              <UiPriceTag :amount="itemsSubtotalFen" size="sm" />
            </div>
            <div v-if="discountFen > 0" class="flex items-center justify-between text-xs">
              <span class="text-muted-foreground">{{ t('orderDetail.discount') }}</span>
              <span class="font-medium tabular-nums text-destructive">
                -¥{{ (discountFen / 100).toFixed(2) }}
              </span>
            </div>
            <div class="flex items-center justify-between gap-4 pt-1">
              <span class="text-sm font-medium text-foreground">{{ t('orderDetail.total') }}</span>
              <UiPriceTag v-if="orderTotalFen > 0" :amount="orderTotalFen" size="lg" />
              <span v-else class="text-lg font-bold tabular-nums text-muted-foreground">¥0.00</span>
            </div>
          </div>
        </section>

        <!-- 订单操作 -->
        <section
          v-if="hasAnyAction"
          class="rounded-xl border border-border bg-card p-5 shadow-card"
        >
          <p class="text-sm font-semibold text-foreground">{{ t('orderDetail.actions.title') }}</p>
          <div class="mt-3 flex flex-wrap items-center gap-2">
            <UiButton
              v-if="canPay"
              :disabled="anyActionPending"
              @click="handlePayNow"
            >
              {{ t('orderDetail.actions.payNow') }}
            </UiButton>
            <UiButton
              v-if="canConfirm"
              :disabled="anyActionPending"
              @click="handleConfirmReceipt"
            >
              {{ t('orderDetail.actions.confirmReceipt') }}
            </UiButton>
            <UiButton
              v-if="canRefund"
              variant="outline"
              :disabled="anyActionPending"
              @click="handleRequestRefund"
            >
              {{ t('orderDetail.actions.requestRefund') }}
            </UiButton>
            <UiButton
              v-if="canCancel"
              variant="ghost"
              class="text-destructive hover:text-destructive"
              :disabled="anyActionPending"
              @click="handleCancel"
            >
              {{ t('orderDetail.actions.cancel') }}
            </UiButton>
          </div>
        </section>
      </div>

      <!-- 右栏：收货信息 + 物流轨迹 -->
      <div class="flex flex-col gap-5 lg:col-span-5">
        <!-- 收货信息 -->
        <section class="rounded-xl border border-border bg-card p-5 shadow-card">
          <div class="flex items-center gap-2 border-b border-border pb-3">
            <XIcon icon="lucide:map-pin" :size="16" class="text-primary" />
            <h2 class="text-sm font-semibold text-foreground">{{ t('orderDetail.recipientTitle') }}</h2>
          </div>
          <dl class="mt-3.5 flex flex-col gap-3">
            <div class="flex items-start justify-between gap-4">
              <dt class="shrink-0 text-xs text-muted-foreground">{{ t('orderDetail.recipientName') }}</dt>
              <dd class="min-w-0 text-right text-sm text-foreground">{{ order.recipientName || '—' }}</dd>
            </div>
            <div class="flex items-start justify-between gap-4">
              <dt class="shrink-0 text-xs text-muted-foreground">{{ t('orderDetail.recipientPhone') }}</dt>
              <dd class="min-w-0 text-right text-sm tabular-nums text-foreground">{{ maskPhone(order.recipientPhone) }}</dd>
            </div>
            <div class="flex items-start justify-between gap-4">
              <dt class="shrink-0 text-xs text-muted-foreground">{{ t('orderDetail.shippingAddress') }}</dt>
              <dd class="min-w-0 break-words text-right text-sm text-foreground">{{ maskAddress(order.shippingAddress) }}</dd>
            </div>
          </dl>
        </section>

        <!-- 物流信息（仅已发货/已关闭订单展示） -->
        <section v-if="showShipment" class="rounded-xl border border-border bg-card p-5 shadow-card">
          <div class="flex items-center gap-2 border-b border-border pb-3">
            <XIcon icon="lucide:truck" :size="16" class="text-primary" />
            <h2 class="text-sm font-semibold text-foreground">{{ t('shipment.title') }}</h2>
          </div>

          <dl class="mt-3.5 flex flex-col gap-2.5">
            <div class="flex items-start justify-between gap-4">
              <dt class="shrink-0 text-xs text-muted-foreground">{{ t('shipment.carrier') }}</dt>
              <dd class="min-w-0 text-right text-sm text-foreground">{{ shipment?.carrier || '—' }}</dd>
            </div>
            <div class="flex items-start justify-between gap-4">
              <dt class="shrink-0 text-xs text-muted-foreground">{{ t('shipment.trackingNumber') }}</dt>
              <dd class="min-w-0 break-all text-right text-sm tabular-nums text-foreground">
                {{ shipment?.trackingNumber || '—' }}
              </dd>
            </div>
          </dl>

          <h3 class="mt-4 text-xs font-semibold text-muted-foreground">{{ t('shipment.timeline.title') }}</h3>

          <!-- 物流轨迹时间线 -->
          <ol v-if="trackingEvents.length > 0" class="mt-3">
            <li
              v-for="(ev, idx) in trackingEvents"
              :key="idx"
              class="flex gap-3"
            >
              <div class="flex flex-col items-center">
                <span
                  class="mt-1 size-2 shrink-0 rounded-full"
                  :class="idx === 0 ? 'bg-primary' : 'bg-border'"
                />
                <span v-if="idx < trackingEvents.length - 1" class="w-px flex-1 bg-border" />
              </div>
              <div class="min-w-0 flex-1 pb-4">
                <p class="text-[11px] tabular-nums text-muted-foreground">{{ ev.timestamp || '—' }}</p>
                <p class="mt-0.5 text-sm text-foreground">{{ ev.location || '—' }}</p>
                <p v-if="ev.description" class="mt-0.5 text-xs text-muted-foreground">{{ ev.description }}</p>
              </div>
            </li>
          </ol>

          <UiAppEmpty
            v-else
            variant="noData"
            :description="t('shipment.noTrackingDesc')"
            class="py-6"
          />
        </section>
      </div>
    </div>
  </LayoutSectionContainer>
</template>
