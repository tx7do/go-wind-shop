import {
  useMutation,
  useQuery,
  type UseMutationOptions,
  type UseQueryOptions,
} from '@tanstack/vue-query';
import { unref, type ComputedRef, type Ref } from 'vue';
import { apiClient } from '@/api/client';
import { queryClient } from '@/plugins/vue-query';
import { makeUpdateMask } from '@/core/transport/rest';
import { getCurrentLocale } from '@/utils/locale';
import type {
  orderservicev1_Order,
  orderservicev1_Order_Status,
  orderservicev1_CreateOrderRequest,
  orderservicev1_CancelOrderRequest,
  orderservicev1_ConfirmReceiptRequest,
} from '@/api/generated/app/service/v1';

// ==============================
// 订单列表（Query）
// ==============================
export async function fetchListOrders(params: any) {
  return await apiClient.orderService.List(params);
}
export function useListOrders(
  params: any,
  options?: UseQueryOptions<Awaited<ReturnType<typeof fetchListOrders>>, Error>,
) {
  return useQuery({
    queryKey: ['listOrders', params, getCurrentLocale()],
    queryFn: () => fetchListOrders(unref(params)),
    ...options,
  });
}
export async function fetchListOrdersStore(params: any) {
  return queryClient.fetchQuery({
    queryKey: ['listOrders', params, getCurrentLocale()],
    queryFn: () => fetchListOrders(unref(params)),
    retry: 0,
  });
}

// ==============================
// 订单详情（Query）
// id 支持响应式（Ref/Computed）或普通数值：传响应式源时，Nuxt 复用同一组件
// 在 /orders/1 → /orders/2 间导航会触发 queryKey 变化自动重新请求，避免显示旧订单。
// ==============================
export async function fetchGetOrder(id: number) {
  return await apiClient.orderService.Get({ id } as any);
}
type OrderIdSource = number | Ref<number> | ComputedRef<number>;
export function useGetOrder(
  id: OrderIdSource,
  options?: UseQueryOptions<Awaited<ReturnType<typeof fetchGetOrder>>, Error>,
) {
  // queryKey 含响应式源（若传入 ref/computed），vue-query 会订阅其变化，
  // 在 id 改变时自动失效旧查询并发起新请求。
  return useQuery({
    queryKey: ['getOrder', id, getCurrentLocale()],
    queryFn: () => fetchGetOrder(unref(id)),
    ...options,
  });
}
export async function fetchGetOrderStore(id: number) {
  return queryClient.fetchQuery({
    queryKey: ['getOrder', id, getCurrentLocale()],
    queryFn: () => fetchGetOrder(id),
    retry: 0,
  });
}

// ==============================
// 按 idempotency_key + tenant_id 查询订单（下单后回查 orderId 用）
//
// 注意：不能用 orderService.Get——生成的 TS 客户端对 Get 强制要求 id
//（缺 id 直接 throw），而按幂等键查询必须走 oneof 的另一个分支。
// 改用 List + query 字符串过滤（go-crud 把 JSON 字段映射到实体列，
// 与购物车/流水的 query 过滤同机制），tenant 过滤由后端隐私层按 viewer 注入。
// ==============================
export async function fetchGetOrderByIdempotencyKey(
  idempotencyKey: string,
  tenantId: number,
) {
  const resp: any = await apiClient.orderService.List({
    page: 1,
    pageSize: 1,
    noPaging: false,
    query: JSON.stringify({ idempotency_key: idempotencyKey, tenant_id: tenantId }),
  } as any);
  const items = (resp?.items ?? []) as orderservicev1_Order[];
  return items[0] ?? null;
}

// ==============================
// 创建订单 / 结算（Mutation）
// couponId 为可选的优惠券核销指令，留空表示不使用优惠券。
// ==============================
export async function createOrder(
  data: orderservicev1_Order,
  couponId?: number,
  grouponActivityId?: number,
  grouponGroupId?: number,
  shippingAddressId?: number,
) {
  const request: orderservicev1_CreateOrderRequest = { data };
  if (couponId !== undefined) {
    request.couponId = couponId;
  }
  if (grouponActivityId !== undefined) {
    request.grouponActivityId = grouponActivityId;
  }
  if (grouponGroupId !== undefined) {
    request.grouponGroupId = grouponGroupId;
  }
  if (shippingAddressId !== undefined) {
    request.shippingAddressId = String(shippingAddressId);
  }
  return await apiClient.orderService.Create(request);
}
export function useCreateOrder(
  options?: UseMutationOptions<
    {},
    Error,
    {
      data: orderservicev1_Order;
      couponId?: number;
      grouponActivityId?: number;
      grouponGroupId?: number;
      shippingAddressId?: number;
    }
  >,
) {
  return useMutation({
    mutationFn: ({ data, couponId, grouponActivityId, grouponGroupId, shippingAddressId }: any) =>
      createOrder(data, couponId, grouponActivityId, grouponGroupId, shippingAddressId),
    ...options,
  });
}
export async function fetchCreateOrderStore(data: orderservicev1_Order) {
  return queryClient.fetchQuery({
    queryKey: ['createOrder', data],
    queryFn: () => createOrder(data),
    retry: 0,
  });
}

// ==============================
// 更新订单（Mutation）
// 用于买家侧的状态推进：取消订单（PENDING_PAYMENT → CANCELLED）、
// 确认收货（FULFILLED → CLOSED）等。借助乐观状态机 expectedStatus 防止终态被并发覆盖。
// ==============================
export async function updateOrder(
  id: number,
  values: Record<string, any> = {},
  expectedStatus?: orderservicev1_Order_Status[],
) {
  const updateMask = makeUpdateMask(Object.keys(values ?? {}));
  return await apiClient.orderService.Update({
    id,
    // @ts-ignore proto generated code is error.
    data: { ...values, id },
    // @ts-ignore proto generated code is error.
    updateMask,
    expectedStatus,
  });
}
export function useUpdateOrder(
  options?: UseMutationOptions<
    {},
    Error,
    { id: number; values: Record<string, any>; expectedStatus?: orderservicev1_Order_Status[] }
  >,
) {
  return useMutation({
    mutationFn: ({ id, values, expectedStatus }) =>
      updateOrder(id, values, expectedStatus),
    ...options,
  });
}
export async function fetchUpdateOrderStore(
  id: number,
  values: Record<string, any> = {},
  expectedStatus?: orderservicev1_Order_Status[],
) {
  return queryClient.fetchQuery({
    queryKey: ['updateOrder', id, values, expectedStatus],
    queryFn: () => updateOrder(id, values, expectedStatus),
    retry: 0,
  });
}

// ==============================
// 取消订单（Mutation）
// 专用 RPC：服务端事务内释放库存、清理孤儿支付、返还优惠券（与超时自动取消
// 同语义），仅限本人 PENDING_PAYMENT 订单。不要用通用 Update 推进状态。
// ==============================
export async function cancelOrder(id: number, reason?: string) {
  const request: orderservicev1_CancelOrderRequest = { id };
  if (reason !== undefined && reason !== '') {
    request.reason = reason;
  }
  return await apiClient.orderService.CancelOrder(request);
}
export function useCancelOrder(
  options?: UseMutationOptions<{}, Error, { id: number; reason?: string }>,
) {
  return useMutation({
    mutationFn: ({ id, reason }) => cancelOrder(id, reason),
    ...options,
  });
}

// ==============================
// 确认收货（Mutation）
// 专用 RPC：本人 FULFILLED 订单推进 CLOSED，服务端发送确认收货通知。
// ==============================
export async function confirmReceipt(id: number) {
  const request: orderservicev1_ConfirmReceiptRequest = { id };
  return await apiClient.orderService.ConfirmReceipt(request);
}
export function useConfirmReceipt(
  options?: UseMutationOptions<{}, Error, { id: number }>,
) {
  return useMutation({
    mutationFn: ({ id }) => confirmReceipt(id),
    ...options,
  });
}

// ==============================
// 订单项列表（Query，用于订单详情）
// ==============================
export async function fetchListOrderItems(params: any) {
  return await apiClient.orderItemService.List(params);
}
export function useListOrderItems(
  params: any,
  options?: UseQueryOptions<Awaited<ReturnType<typeof fetchListOrderItems>>, Error>,
) {
  return useQuery({
    queryKey: ['listOrderItems', params, getCurrentLocale()],
    queryFn: () => fetchListOrderItems(unref(params)),
    ...options,
  });
}
export async function fetchListOrderItemsStore(params: any) {
  return queryClient.fetchQuery({
    queryKey: ['listOrderItems', params, getCurrentLocale()],
    queryFn: () => fetchListOrderItems(unref(params)),
    retry: 0,
  });
}
