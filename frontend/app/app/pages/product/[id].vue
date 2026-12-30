<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { cn } from '@/lib/utils';
import { XIcon } from '@/plugins/xicon';
import {
  useGetProduct,
  useListProductAttributes,
  useListProductAttributeValues,
  useListSkus,
  fetchListSkuAttributeCombinationsStore,
  fetchListSkuPricesStore,
  useListCarts,
  useCreateCart,
  useCreateCartItem,
  useListWishlist,
  useCreateWishlist,
  useDeleteWishlist,
  useGetProductRating,
  useGetProductReviewSummary,
  useListActivePromotions,
  useListActiveSeckills,
  useListActiveGroupons,
  useListComments,
  useCreateComment,
  useGetInteractionStatus,
  useGetCounts,
  useLike,
  useUnlike,
} from '@/api/composables';
import { pickTranslation } from '@/utils/translation';
import { formatFen } from '@/utils/money';
import { useAccessStore } from '@/stores/modules/core/access.state';
import { useUserStore } from '@/stores/modules/core/user.state';
import { queryClient } from '@/plugins/vue-query';
import type {
  commentservicev1_Comment,
  commentservicev1_CreateCommentRequest,
} from '@/api/generated/app/service/v1';

const route = useRoute();
const { t } = useI18n();
const localePath = useLocalePath();

const productId = computed(() => Number(route.params.id));

// ---------- 登录态 / 当前用户 ----------
const accessStore = useAccessStore();
const userStore = useUserStore();
const isLogin = computed(() => {
  const token = accessStore.accessToken;
  return !!token?.value && !accessStore.loginExpired;
});
const currentUserId = computed(() => userStore.user?.id ?? 0);
const currentTenantId = computed(() => userStore.tenantId ?? 0);

// ---------- 类型 ----------
type ProductTranslation = {
  name?: string;
  shortDescription?: string;
  longDescription?: string;
  languageCode?: string;
};
type ProductEntity = {
  id?: number;
  imageUrl?: string;
  translations?: ProductTranslation[];
};
type AttributeTranslation = {
  name?: string;
  languageCode?: string;
};
type AttributeEntity = {
  id?: number;
  translations?: AttributeTranslation[];
};
type AttributeValueTranslation = {
  displayName?: string;
  languageCode?: string;
};
type AttributeValueEntity = {
  id?: number;
  attributeId?: number;
  translations?: AttributeValueTranslation[];
};
type SkuEntity = {
  id?: number;
  productId?: number;
  stockQty?: number;
};
type SkuPriceEntity = {
  skuId?: number;
  currency?: string;
  amount?: string;
};
type SkuCombinationEntity = {
  skuId?: number;
  attributeId?: number;
  attributeValueId?: number;
};

const DISPLAY_CURRENCY = 'CNY';

// ---------- 商品详情 ----------
const productQuery = useGetProduct(computed(() => productId.value), {
  enabled: computed(() => productId.value > 0),
});
const product = computed<ProductEntity | undefined>(() => {
  return productQuery.data?.value as ProductEntity | undefined;
});
const productLoading = computed(() => productQuery.isPending.value);
const productError = computed(() => productQuery.isError.value);
const productTranslation = computed(() => pickTranslation(product.value?.translations));

// 详情渲染模式自适应：富文本编辑器落库的是 HTML（<p>/<h2>/<img>…），走 html 分支
// 直接消毒渲染；历史纯文本/Markdown 数据不含标签，回落 markdown 分支保持段落换行
const detailContentType = computed<'html' | 'markdown'>(() => {
  const content = productTranslation.value?.longDescription ?? '';
  return /<\/?[a-z][^>]*>/i.test(content) ? 'html' : 'markdown';
});

useHead({ title: () => productTranslation.value?.name || '' });

// ---------- SKU 列表 ----------
const skusQuery = useListSkus(
  computed(() => ({
    page: 1,
    pageSize: 100,
    noPaging: false,
    query: JSON.stringify({ productId: productId.value }),
  })),
  { enabled: computed(() => productId.value > 0) },
);
const skus = computed<SkuEntity[]>(() => {
  const items = (skusQuery.data?.value as any)?.items ?? [];
  return (items as SkuEntity[]) ?? [];
});

// ---------- 收藏状态 ----------
// 查询当前 viewer 对此商品是否已收藏。后端 UserPrivacy 自动注入 user_id=viewer，
// 故返回的 items 即当前用户对 productId 的收藏记录（至多 1 条，由唯一索引保证）。
const favoriteQuery = useListWishlist(
  computed(() => ({
    page: 1,
    pageSize: 10,
    noPaging: false,
    query: JSON.stringify({ productId: productId.value }),
  })),
  { enabled: computed(() => isLogin.value && productId.value > 0) },
);

// 当前用户对此商品的收藏记录 id（存在即已收藏）。
const favoriteRecordId = computed<number | undefined>(() => {
  const items = (favoriteQuery.data?.value as any)?.items ?? [];
  return (items as Array<{ id?: number }>)[0]?.id;
});
const isFavorited = computed(() => favoriteRecordId.value !== undefined);

const createFavoriteMutation = useCreateWishlist({
  onSuccess: () => {
    favoriteQuery.refetch();
  },
});
const deleteFavoriteMutation = useDeleteWishlist({
  onSuccess: () => {
    favoriteQuery.refetch();
  },
});

async function toggleFavorite() {
  if (!isLogin.value) {
    navigateTo(localePath('/login'));
    return;
  }
  if (isFavorited.value && favoriteRecordId.value !== undefined) {
    try {
      await deleteFavoriteMutation.mutateAsync(favoriteRecordId.value);
    } catch {
      toast.error(t('mall.wishlist.errors.removeFailed'));
    }
  } else {
    try {
      // 仅传 productId；user_id 由后端 UserPrivacy 强制覆盖为 viewer，不可伪造。
      await createFavoriteMutation.mutateAsync({ productId: productId.value } as any);
    } catch {
      // 忽略——状态由 query 体现
    }
  }
}

// ---------- 商品评分聚合（匿名可读）----------
const ratingQuery = useGetProductRating(
  computed(() => ({ productId: productId.value })),
  { enabled: computed(() => productId.value > 0) },
);
// wire 上的 int64 是字符串（count 返回 "5"），不能按 typeof number 判断
const ratingAverage = computed<number>(() => {
  const v = Number((ratingQuery.data?.value as any)?.average);
  return Number.isFinite(v) ? v : 0;
});
const ratingCount = computed<number>(() => {
  const v = Number((ratingQuery.data?.value as any)?.count);
  return Number.isFinite(v) ? v : 0;
});
const hasRating = computed(() => ratingCount.value > 0 && ratingAverage.value > 0);

// ---------- 评论 AI 摘要（匿名可读；LLM 生成，服务端缓存 6h） ----------
const reviewSummaryQuery = useGetProductReviewSummary(productId, {
  enabled: computed(() => productId.value > 0),
});
const reviewSummary = computed<string>(() => {
  const d = reviewSummaryQuery.data?.value as any;
  return d?.available && d?.summary ? String(d.summary) : '';
});

// ---------- 属性 & 属性值 ----------
const attributesQuery = useListProductAttributes({
  page: 1,
  pageSize: 100,
  noPaging: false,
});
const attributes = computed<AttributeEntity[]>(() => {
  const items = (attributesQuery.data?.value as any)?.items ?? [];
  return (items as AttributeEntity[]) ?? [];
});

const attributeValuesQuery = useListProductAttributeValues({
  page: 1,
  pageSize: 200,
  noPaging: false,
});
const allAttributeValues = computed<AttributeValueEntity[]>(() => {
  const items = (attributeValuesQuery.data?.value as any)?.items ?? [];
  return (items as AttributeValueEntity[]) ?? [];
});

const valuesByAttribute = computed(() => {
  const map = new Map<number, AttributeEntity[]>();
  for (const v of allAttributeValues.value) {
    const attrId = Number(v.attributeId);
    if (!Number.isFinite(attrId) || attrId <= 0) continue;
    const arr = map.get(attrId) ?? [];
    arr.push(v);
    map.set(attrId, arr);
  }
  return map;
});

// SKU 组合与价格：先声明，供下面的「本品可售规格」推导使用（由 skus watch 填充）。
const combosReady = ref(false);
const skuCombinationsMap = reactive<Record<number, Map<number, number>>>({});
const skuPricesMap = reactive<Record<number, SkuPriceEntity[]>>({});

// 属性表是全局数据（无 product_id）：每个详情页都能拿到「颜色/配色/版本/存储/尺码/套餐」。
// 不按本品 SKU 组合收口的话，耳机页会冒出尺码 S/M/L；而且默认选中取的是全局第一个值，
// 凑不出任何组合 ⇒ matchedSku 为空 ⇒ 价格卡片 v-if=hasPrice 整块不渲染、两个购买按钮禁用。
// 所以属性与属性值都以本品组合里真实出现过的 id 为准；没有组合的商品视为单 SKU。
const productAttributeIds = computed(() => {
  const ids = new Set<number>();
  for (const combos of Object.values(skuCombinationsMap)) {
    for (const attrId of combos.keys()) ids.add(attrId);
  }
  return ids;
});
const productValueIds = computed(() => {
  const ids = new Set<number>();
  for (const combos of Object.values(skuCombinationsMap)) {
    for (const valId of combos.values()) ids.add(valId);
  }
  return ids;
});

const selectableAttributes = computed<AttributeEntity[]>(() => {
  if (!combosReady.value) return [];
  const attrIds = productAttributeIds.value;
  const valIds = productValueIds.value;
  if (attrIds.size === 0 || valIds.size === 0) return [];
  return attributes.value.filter((attr) => {
    const attrId = Number(attr.id);
    return (
      Number.isFinite(attrId)
      && attrId > 0
      && attrIds.has(attrId)
      && (valuesByAttribute.value.get(attrId) ?? []).some((v) => {
        const valId = Number(v.id);
        return Number.isFinite(valId) && valId > 0 && valIds.has(valId);
      })
    );
  });
});

const productValuesByAttribute = computed(() => {
  const valIds = productValueIds.value;
  const map = new Map<number, AttributeEntity[]>();
  for (const [attrId, vals] of valuesByAttribute.value) {
    const kept = vals.filter((v) => {
      const valId = Number(v.id);
      return Number.isFinite(valId) && valId > 0 && valIds.has(valId);
    });
    if (kept.length > 0) map.set(attrId, kept);
  }
  return map;
});

// ---------- 用户选择 ----------
// 注意：reka-ui Select 使用字符串值，因此选择以字符串存储，匹配时转为数字。
const selections = reactive<Record<number, string | undefined>>({});

function clearSelections() {
  for (const k of Object.keys(selections)) {
    delete selections[Number(k)];
  }
}

// 为每个可选属性设置默认值；已选值若不属于本品可售集合（例如来自全局属性表的旧值），
// 改选本品第一个可用值，保证首屏就能匹配到 SKU 并展示价格。
function applyDefaultSelections() {
  for (const attr of selectableAttributes.value) {
    const attrId = Number(attr.id);
    if (!Number.isFinite(attrId) || attrId <= 0) continue;
    const vals = productValuesByAttribute.value.get(attrId);
    if (!vals || vals.length === 0) continue;
    if (vals.some((v) => String(v.id) === selections[attrId])) continue;
    const first = vals[0];
    if (first?.id !== undefined) {
      selections[attrId] = String(first.id);
    }
  }
}

// 组合数据到达后：先清掉已不在可选集合里的选择，再补默认值。
watch(
  [selectableAttributes, productValuesByAttribute],
  () => {
    const available = new Set(selectableAttributes.value.map((a) => Number(a.id)));
    for (const key of Object.keys(selections)) {
      if (!available.has(Number(key))) delete selections[Number(key)];
    }
    applyDefaultSelections();
  },
  { immediate: true },
);

// ---------- 每个 SKU 的属性组合 & 价格（通过 fetch*Store 在 watch 中拉取） ----------
watch(
  skus,
  async (list) => {
    combosReady.value = false;
    for (const k of Object.keys(skuCombinationsMap)) delete skuCombinationsMap[Number(k)];
    for (const k of Object.keys(skuPricesMap)) delete skuPricesMap[Number(k)];
    if (!list || list.length === 0) {
      combosReady.value = true;
      return;
    }
    await Promise.all(
      list.map(async (sku) => {
        if (sku.id === undefined) return;
        const skuIdNum = Number(sku.id);
        try {
          const combosResp: any = await fetchListSkuAttributeCombinationsStore({
            page: 1,
            pageSize: 100,
            noPaging: false,
            query: JSON.stringify({ skuId: skuIdNum }),
          });
          const combos = (combosResp?.items ?? []) as SkuCombinationEntity[];
          const map = new Map<number, number>();
          for (const c of combos) {
            const attrId = Number(c.attributeId);
            const valId = Number(c.attributeValueId);
            if (Number.isFinite(attrId) && attrId > 0 && Number.isFinite(valId) && valId > 0) {
              map.set(attrId, valId);
            }
          }
          skuCombinationsMap[skuIdNum] = map;
        } catch (e) {
          // ignore
        }
        try {
          const pricesResp: any = await fetchListSkuPricesStore({
            page: 1,
            pageSize: 100,
            noPaging: false,
            query: JSON.stringify({ skuId: skuIdNum }),
          });
          const prices = (pricesResp?.items ?? []) as SkuPriceEntity[];
          skuPricesMap[skuIdNum] = prices;
        } catch (e) {
          // ignore
        }
      }),
    );
    combosReady.value = true;
  },
  { immediate: true },
);

const allAttributesSelected = computed(() => {
  // 无可选属性（单 SKU / 属性未配值）：无可选项，视为已满足选择前提。
  if (selectableAttributes.value.length === 0) return true;
  for (const attr of selectableAttributes.value) {
    if (attr.id === undefined) continue;
    if (selections[Number(attr.id)] === undefined) return false;
  }
  return true;
});

// ---------- 匹配 SKU ----------
const matchedSku = computed<SkuEntity | undefined>(() => {
  if (!allAttributesSelected.value) return undefined;

  // 无可选属性（单 SKU / 属性未配值）：无属性组合可匹配，
  // 优先取有库存的第一个 SKU，否则退回第一个 SKU，保证价格与购买可用。
  if (selectableAttributes.value.length === 0) {
    const inStock = skus.value.find((s) => (s.stockQty ?? 0) > 0) ?? skus.value[0];
    if (inStock && inStock.id !== undefined) return inStock;
    return undefined;
  }

  const selectionEntries: { attrId: number; valId: number }[] = [];
  for (const [attrIdStr, valIdStr] of Object.entries(selections)) {
    if (valIdStr === undefined) continue;
    const attrId = Number(attrIdStr);
    const valId = Number(valIdStr);
    if (Number.isNaN(attrId) || Number.isNaN(valId)) continue;
    selectionEntries.push({ attrId, valId });
  }
  if (selectionEntries.length === 0) return undefined;
  for (const sku of skus.value) {
    if (sku.id === undefined) continue;
    const combos = skuCombinationsMap[sku.id];
    if (!combos || combos.size === 0) continue;
    if (combos.size !== selectionEntries.length) continue;
    let matches = true;
    for (const { attrId, valId } of selectionEntries) {
      if (combos.get(attrId) !== valId) {
        matches = false;
        break;
      }
    }
    if (matches) return sku;
  }
  return undefined;
});

const matchedSkuPrice = computed<SkuPriceEntity | undefined>(() => {
  const sku = matchedSku.value;
  if (!sku || sku.id === undefined) return undefined;
  const prices = skuPricesMap[sku.id];
  if (!prices || prices.length === 0) return undefined;
  return prices.find((p) => p.currency === DISPLAY_CURRENCY) ?? prices[0];
});

const isOutOfStock = computed(() => {
  const sku = matchedSku.value;
  if (!sku) return false;
  return (sku.stockQty ?? 0) <= 0;
});

const canAddToCart = computed(() => {
  return matchedSku.value !== undefined && !isOutOfStock.value;
});

// 后端金额一律是「分」且经 protobuf 序列化成字符串：先 Number() 再比较/展示。
const basePriceFen = computed<number>(() => {
  const fen = Number(matchedSkuPrice.value?.amount ?? 0);
  return Number.isFinite(fen) && fen > 0 ? fen : 0;
});
const hasPrice = computed(() => basePriceFen.value > 0);

// ---------- 秒杀（最高优先级价格展示） ----------
// ListActiveSeckills 返回当前生效中且未售罄的秒杀，这里按当前商品的 SKU 匹配。
type SeckillEntity = {
  id?: number;
  name?: string;
  skuId?: number;
  seckillPrice?: number;
  totalStock?: number;
  soldCount?: number;
  validUntil?: string;
};

const seckillsQuery = useListActiveSeckills();
const activeSeckills = computed(() => {
  const items = ((seckillsQuery.data?.value as any)?.items ?? []) as SeckillEntity[];
  return items;
});

// ---------- 拼团（最高优先级价格展示） ----------
type GrouponEntity = {
  id?: number;
  name?: string;
  skuId?: number;
  groupPrice?: number;
  groupSize?: number;
};

const grouponsQuery = useListActiveGroupons();
const activeGroupons = computed(() => {
  const items = ((grouponsQuery.data?.value as any)?.items ?? []) as GrouponEntity[];
  return items;
});

// ---------- 促销活动（专价划线价/满减角标） ----------
// ListActivePromotions 返回当前租户全部生效活动，这里按当前商品过滤。
type PromotionEntity = {
  id?: number;
  name?: string;
  promoType?: string;
  productId?: number;
  specialPrice?: number;
  thresholdAmount?: number;
  reductionAmount?: number;
  priority?: number;
};

const promotionsQuery = useListActivePromotions();

const productPromotions = computed(() => {
  const items = ((promotionsQuery.data?.value as any)?.items ?? []) as PromotionEntity[];
  return items.filter((p) => p.productId === productId.value);
});

// 专价活动：priority 最大者优先；仅当专价低于现价时生效（与服务端同语义）。
const specialPricePromo = computed(() => {
  const list = productPromotions.value.filter(
    (p) => p.promoType === 'SPECIAL_PRICE' && Number(p.specialPrice ?? 0) > 0,
  );
  return list.reduce<PromotionEntity | undefined>(
    (best, p) => (!best || (p.priority ?? 0) > (best.priority ?? 0) ? p : best),
    undefined,
  );
});

const specialPriceFen = computed<number | null>(() => {
  const base = basePriceFen.value;
  const fen = Number(specialPricePromo.value?.specialPrice ?? 0);
  return base > 0 && fen > 0 && fen < base ? fen : null;
});

// 秒杀（最高优先级）：当前选中 SKU 的生效秒杀，秒杀价低于现价时覆盖展示
const activeSeckillForSku = computed(() => {
  const sid = matchedSku.value?.id;
  if (!sid) return undefined;
  return activeSeckills.value.find((k) => k.skuId === sid);
});
const seckillPriceFen = computed<number | null>(() => {
  const base = basePriceFen.value;
  const fen = Number(activeSeckillForSku.value?.seckillPrice ?? 0);
  return base > 0 && fen > 0 && fen < base ? fen : null;
});

// 拼团（最高优先级）：当前选中 SKU 的生效拼团，拼团价低于现价时覆盖展示
const activeGrouponForSku = computed(() => {
  const sid = matchedSku.value?.id;
  if (!sid) return undefined;
  return activeGroupons.value.find((g) => g.skuId === sid);
});
const grouponPriceFen = computed<number | null>(() => {
  const base = basePriceFen.value;
  const fen = Number(activeGrouponForSku.value?.groupPrice ?? 0);
  return base > 0 && fen > 0 && fen < base ? fen : null;
});

// 满减角标：取减让最大的店铺级活动展示「满 X 减 Y」。
const fullReductionPromo = computed(() => {
  const list = productPromotions.value.filter((p) => p.promoType === 'FULL_REDUCTION');
  return list.reduce<PromotionEntity | undefined>(
    (best, p) => (!best || (p.reductionAmount ?? 0) > (best.reductionAmount ?? 0) ? p : best),
    undefined,
  );
});

const effectivePriceFen = computed(
  () => grouponPriceFen.value ?? seckillPriceFen.value ?? specialPriceFen.value ?? basePriceFen.value,
);
const hasActivePrice = computed(() => hasPrice.value && effectivePriceFen.value < basePriceFen.value);

const grouponBadgeLabel = computed(() => {
  const g = activeGrouponForSku.value;
  if (!g) return '';
  const name = g.name || t('mall.groupon.tag');
  return g.groupSize ? `${name} · ${t('mall.groupon.tagSize', { size: g.groupSize })}` : name;
});
const seckillBadgeLabel = computed(() => activeSeckillForSku.value?.name || t('mall.seckill.tag'));
const specialBadgeLabel = computed(
  () => specialPricePromo.value?.name || t('mall.promotion.specialPriceTag'),
);
const fullReductionLabel = computed(() => {
  const p = fullReductionPromo.value;
  if (!p) return '';
  return t('mall.promotion.fullReductionTag', {
    threshold: formatFen(p.thresholdAmount),
    reduction: formatFen(p.reductionAmount),
  });
});

const servicePromises = computed(() => [
  { icon: 'lucide:shield-check', label: t('mall.product.serviceAuthentic') },
  { icon: 'lucide:truck', label: t('mall.product.serviceShipping') },
  { icon: 'lucide:rotate-ccw', label: t('mall.product.serviceReturn') },
]);

// ---------- 主图 / 缩略图 ----------
const galleryImages = computed<string[]>(() => {
  const url = product.value?.imageUrl;
  return url ? [url] : [];
});
const activeImageIndex = ref(0);
const activeImage = computed(() => galleryImages.value[activeImageIndex.value]);

// ---------- 当前用户的购物车（与 cart.vue 同样的按 userId 过滤逻辑） ----------
type CartEntity = { id?: number; userId?: number };

// 注：user_id 行级隔离由后端 UserPrivacy 策略强制（钉定为当前登录用户），
// 前端 userId 值会被服务端忽略。enabled 守卫避免未登录/未 hydrate 发请求。
const cartsQuery = useListCarts(
  computed(() => ({
    page: 1,
    pageSize: 1,
    noPaging: false,
    query: JSON.stringify({ userId: currentUserId.value }),
  })),
  { enabled: isLogin },
);
const cart = computed<CartEntity | undefined>(() => {
  const items = ((cartsQuery.data?.value as any)?.items ?? []) as CartEntity[];
  return items[0];
});

const createCartMutation = useCreateCart({
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['listCarts'] });
  },
  onError: (err: any) => {
    toast.error(err?.message || t('cart.errors.updateFailed'));
  },
});
const createCartItemMutation = useCreateCartItem({
  onSuccess: () => {
    // 购物车内容已变，刷新购物车项与购物车列表缓存
    queryClient.invalidateQueries({ queryKey: ['listCartItems'] });
    queryClient.invalidateQueries({ queryKey: ['listCarts'] });
    toast.success(t('mall.product.addToCart'));
  },
  onError: (err: any) => {
    toast.error(err?.message || t('cart.errors.updateFailed'));
  },
});

// ---------- 数量与库存 ----------
const quantity = ref(1);

// 当前匹配 SKU 的库存上限（无匹配 SKU 时回落 1，此时数量框禁用）
const matchedSkuStock = computed(() => {
  const sku = matchedSku.value;
  if (!sku || sku.id === undefined) return 1;
  const s = sku.stockQty ?? 1;
  return s < 1 ? 1 : s;
});

function incrementQty() {
  if (quantity.value < matchedSkuStock.value) {
    quantity.value++;
  }
}

function decrementQty() {
  if (quantity.value > 1) {
    quantity.value--;
  }
}

// 路由 id 变化（同组件复用 /product/1→/product/2）：清除上一商品的属性选择并
// 重置数量，再按当前（全局）属性表重新应用默认选中，避免旧选择残留导致
// matchedSku 误配、quantity 越过新 SKU 库存上限；同时滚回顶部，避免停留于
// 前一商品页底的滚动位置。
watch(productId, () => {
  clearSelections();
  applyDefaultSelections();
  quantity.value = 1;
  activeImageIndex.value = 0;
  closeReply();
  for (const k of Object.keys(likeState)) delete likeState[Number(k)];
  if (import.meta.client) scrollToTop();
});

// ---------- 添加购物车 ----------
async function addToCartWithQty(qty: number) {
  if (!canAddToCart.value) return;
  if (!isLogin.value) {
    toast.error(t('authentication.login.please_login'));
    navigateTo(localePath('/login'));
    return;
  }
  const sku = matchedSku.value;
  if (sku?.id === undefined) return;

  let targetCartId = cart.value?.id;

  // 新用户尚无购物车：先创建
  if (targetCartId === undefined) {
    try {
      const created: any = await createCartMutation.mutateAsync({
        userId: currentUserId.value,
        tenantId: currentTenantId.value,
      } as any);
      targetCartId = created?.id;
    } catch {
      return;
    }
  }

  if (targetCartId === undefined) {
    toast.error(t('cart.errors.updateFailed'));
    return;
  }

  await createCartItemMutation.mutateAsync({
    cartId: targetCartId,
    skuId: sku.id,
    quantity: qty,
    tenantId: currentTenantId.value,
  } as any);
}

// ---------- 立即购买：加购后跳转结算页（拼团单带拼团参数） ----------
async function buyNow() {
  if (!canAddToCart.value) return;
  await addToCartWithQty(quantity.value);
  const g = activeGrouponForSku.value;
  if (g?.id) {
    navigateTo(localePath('/checkout') + `?grouponActivityId=${g.id}`);
    return;
  }
  navigateTo(localePath('/checkout'));
}

// ---------- SKU 卡片选择器：键盘方向键在当前组内切换 ----------
function onRadioKeydown(e: KeyboardEvent, attrId: number) {
  const vals = productValuesByAttribute.value.get(attrId) ?? [];
  if (vals.length === 0) return;
  const cur = selections[attrId];
  let idx = vals.findIndex((v) => v.id !== undefined && String(v.id) === cur);
  if (idx < 0) idx = -1;
  let next = idx;
  if (e.key === 'ArrowRight' || e.key === 'ArrowDown') {
    next = (idx + 1) % vals.length;
  } else if (e.key === 'ArrowLeft' || e.key === 'ArrowUp') {
    next = (idx - 1 + vals.length) % vals.length;
  } else {
    return;
  }
  e.preventDefault();
  const nv = vals[next];
  if (nv?.id !== undefined) {
    selections[attrId] = String(nv.id);
  }
}

// ---------- 评价：评论列表 / 点赞 / 回复 / 发表 ----------
// 评论列表接口不在白名单，匿名请求会 401；未登录时只渲染空态，避免打红控制台。
const commentQueryParams = computed(() => ({
  objectId: productId.value,
  contentType: 'CONTENT_TYPE_PRODUCT',
  page: 1,
  pageSize: 50,
  noPaging: true,
  sorting: [{ field: 'id', direction: 'DESC' }],
}));
const commentsQuery = useListComments(commentQueryParams, {
  enabled: computed(() => productId.value > 0),
});
const commentsLoading = computed(() => commentsQuery.isPending.value);
const commentsError = computed(() => commentsQuery.isError.value);
const topLevelComments = computed<commentservicev1_Comment[]>(() => {
  const items = (commentsQuery.data?.value as any)?.items ?? [];
  return (items as commentservicev1_Comment[]).filter((c) => !c.parentId || Number(c.parentId) === 0);
});

// 评论星级筛选与分布条
const commentFilter = ref<'all' | 'positive' | 'negative'>('all');

const positiveCount = computed(() =>
  topLevelComments.value.filter((c) => Number(c.rating ?? 0) >= 4).length,
);
const negativeCount = computed(() =>
  topLevelComments.value.filter((c) => Number(c.rating ?? 0) > 0 && Number(c.rating ?? 0) <= 3).length,
);

const COMMENT_PAGE_STEP = 5;
const visibleCommentCount = ref(COMMENT_PAGE_STEP);

const filteredComments = computed(() => {
  if (commentFilter.value === 'positive') {
    return topLevelComments.value.filter((c) => Number(c.rating ?? 0) >= 4);
  }
  if (commentFilter.value === 'negative') {
    return topLevelComments.value.filter((c) => Number(c.rating ?? 0) > 0 && Number(c.rating ?? 0) <= 3);
  }
  return topLevelComments.value;
});

const displayedComments = computed(() =>
  filteredComments.value.slice(0, visibleCommentCount.value),
);
const remainingCommentCount = computed(() =>
  Math.max(0, filteredComments.value.length - visibleCommentCount.value),
);

watch([productId, commentFilter], () => {
  visibleCommentCount.value = COMMENT_PAGE_STEP;
});

const ratingHistogram = computed(() => {
  const counts = [0, 0, 0, 0, 0]; // index 0 = 5★, index 4 = 1★
  let total = 0;
  for (const c of topLevelComments.value) {
    const r = Math.round(Number(c.rating ?? 0));
    if (r >= 1 && r <= 5) {
      counts[5 - r] += 1;
      total += 1;
    }
  }
  return [5, 4, 3, 2, 1].map((star, idx) => ({
    star,
    count: counts[idx],
    pct: total > 0 ? Math.round((counts[idx] / total) * 100) : 0,
  }));
});

const AVATAR_TONES = [
  'bg-emerald-500/15 text-emerald-400',
  'bg-blue-500/15 text-blue-400',
  'bg-amber-500/15 text-amber-400',
  'bg-violet-500/15 text-violet-400',
  'bg-rose-500/15 text-rose-400',
];
function avatarTone(userId?: number | string): string {
  const n = Math.abs(Number(userId ?? 0)) || 0;
  return AVATAR_TONES[n % AVATAR_TONES.length]!;
}
function avatarText(userId?: number | string): string {
  const id = String(userId ?? '').trim();
  return id ? id.slice(-2) : 'U';
}
function shortCommentTime(ts?: string): string {
  if (!ts) return '';
  return String(ts).replace('T', ' ').slice(0, 16);
}

const allCommentIds = computed<number[]>(() => {
  const ids: number[] = [];
  const walk = (list: commentservicev1_Comment[]) => {
    for (const c of list) {
      if (c.id) ids.push(c.id);
      if (c.children && c.children.length > 0) walk(c.children as commentservicev1_Comment[]);
    }
  };
  walk(topLevelComments.value);
  return ids;
});

const commentStatusQuery = useGetInteractionStatus(
  computed(() => ({
    targetType: 'TARGET_TYPE_COMMENT',
    targetIds: allCommentIds.value,
  })),
  {
    enabled: computed(() => isLogin.value && allCommentIds.value.length > 0),
    retry: false,
  },
);
const commentCountsQuery = useGetCounts(
  computed(() => ({
    targetType: 'TARGET_TYPE_COMMENT',
    targetIds: allCommentIds.value,
    metrics: ['COUNTER_METRIC_LIKE'],
  })),
  { enabled: computed(() => allCommentIds.value.length > 0) },
);

const likeStatusMap = computed<Record<number, boolean>>(() => {
  const map: Record<number, boolean> = {};
  const statuses = (commentStatusQuery.data?.value as any)?.statuses;
  if (statuses) {
    for (const [k, v] of Object.entries(statuses)) {
      map[Number(k)] = (v as any)?.liked ?? false;
    }
  }
  return map;
});

const likeCountMap = computed<Record<number, number>>(() => {
  const map: Record<number, number> = {};
  const counts = (commentCountsQuery.data?.value as any)?.counts;
  if (counts) {
    for (const [k, v] of Object.entries(counts)) {
      const targetId = Number(k);
      const cm = v as any;
      if (cm?.counts) {
        for (const mc of cm.counts) {
          if (mc.metric === 'COUNTER_METRIC_LIKE') {
            map[targetId] = Number(mc.count) || 0;
          }
        }
      }
    }
  }
  return map;
});

const likeState = reactive<Record<number, { liked: boolean; count: number }>>({});

function commentLiked(id?: number) {
  if (!id) return false;
  return likeState[id]?.liked ?? likeStatusMap.value[id] ?? false;
}
function commentLikeCount(id?: number) {
  if (!id) return 0;
  return likeState[id]?.count ?? likeCountMap.value[id] ?? 0;
}

const likeMutation = useLike();
const unlikeMutation = useUnlike();

async function toggleCommentLike(c: commentservicev1_Comment) {
  if (!isLogin.value) {
    toast.error(t('authentication.login.please_login'));
    navigateTo(localePath('/login'));
    return;
  }
  if (!c.id) return;
  const req = { targetId: c.id, targetType: 'TARGET_TYPE_COMMENT' } as any;
  try {
    const resp = commentLiked(c.id)
      ? await unlikeMutation.mutateAsync(req)
      : await likeMutation.mutateAsync(req);
    likeState[c.id] = { liked: !!resp?.liked, count: Number(resp?.likeCount ?? 0) };
    queryClient.invalidateQueries({ queryKey: ['interactionStatus'] });
    queryClient.invalidateQueries({ queryKey: ['interactionCounts'] });
  } catch {
    toast.error(t('common.operationFailed'));
  }
}

const replyToId = ref<number | null>(null);
const replyContent = ref('');
const replyMutation = useCreateComment();

function openReply(id?: number) {
  if (!id) return;
  replyToId.value = replyToId.value === id ? null : id;
  replyContent.value = '';
}
function closeReply() {
  replyToId.value = null;
  replyContent.value = '';
}

async function submitReply(parentId?: number) {
  if (parentId === undefined) return;
  if (!isLogin.value) {
    toast.error(t('authentication.login.please_login'));
    navigateTo(localePath('/login'));
    return;
  }
  if (!replyContent.value.trim()) return;
  const req: commentservicev1_CreateCommentRequest = {
    data: {
      content: replyContent.value,
      contentType: 'CONTENT_TYPE_PRODUCT' as any,
      objectId: productId.value,
      parentId,
    } as any,
  };
  try {
    await replyMutation.mutateAsync(req);
    toast.success(t('comment.pendingApproval'));
    closeReply();
    queryClient.invalidateQueries({ queryKey: ['listComments'] });
  } catch {
    toast.error(t('common.operationFailed'));
  }
}

const postContent = ref('');
const postRating = ref(0);
const postMutation = useCreateComment({
  onSuccess: () => {
    toast.success(t('comment.pendingApproval'));
    postContent.value = '';
    postRating.value = 0;
    queryClient.invalidateQueries({ queryKey: ['listComments'] });
  },
  onError: () => {
    toast.error(t('common.operationFailed'));
  },
});

async function submitComment() {
  if (!isLogin.value) {
    toast.error(t('authentication.login.please_login'));
    navigateTo(localePath('/login'));
    return;
  }
  if (!postContent.value.trim()) return;
  if (postRating.value < 1 || postRating.value > 5) return;

  const req: commentservicev1_CreateCommentRequest = {
    data: {
      content: postContent.value,
      rating: postRating.value,
      contentType: 'CONTENT_TYPE_PRODUCT' as any,
      objectId: productId.value,
      parentId: 0,
    } as any,
  };
  await postMutation.mutateAsync(req);
}

function formatCommentTime(ts: unknown): string {
  if (!ts) return '';
  const d = new Date(String(ts));
  if (Number.isNaN(d.getTime())) return '';
  const p = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
}

// 滚到页尾时收起吸底购买条，否则它会盖住站点页脚的链接。
// 商品数据是客户端到达的，哨兵节点晚于 mount 才渲染，所以观察器挂在 ref 上而不是 onMounted。
const endSentinel = ref<HTMLElement | null>(null);
const showStickyBar = ref(true);
let sentinelObserver: IntersectionObserver | undefined;

watch(endSentinel, (el) => {
  sentinelObserver?.disconnect();
  if (!el || !import.meta.client) return;
  sentinelObserver = new IntersectionObserver(
    (entries) => {
      const entry = entries[0];
      if (entry) showStickyBar.value = !entry.isIntersecting;
    },
    { rootMargin: '0px 0px 64px 0px' },
  );
  sentinelObserver.observe(el);
});

onBeforeUnmount(() => sentinelObserver?.disconnect());
</script>

<template>
  <LayoutSectionContainer class="!pt-4 md:!pt-6">
    <nav class="mb-4 flex items-center gap-2 overflow-hidden text-sm text-muted-foreground md:mb-5">
      <NuxtLink :to="localePath('/')" class="shrink-0 transition-colors hover:text-foreground">
        {{ t('mall.category.breadcrumbHome') }}
      </NuxtLink>
      <span class="shrink-0" aria-hidden="true">/</span>
      <span class="truncate text-foreground">
        {{ productTranslation?.name || t('mall.product.notFound') }}
      </span>
    </nav>

    <div v-if="productLoading" class="grid gap-6 md:grid-cols-12 md:gap-8">
      <div class="md:col-span-5">
        <UiSkeleton class="aspect-square w-full rounded-xl" />
      </div>
      <div class="flex flex-col gap-3 md:col-span-7">
        <UiSkeleton class="h-24 w-full rounded-xl" />
        <UiSkeleton class="h-8 w-3/4" />
        <UiSkeleton class="h-4 w-1/2" />
        <UiSkeleton class="h-16 w-full rounded-xl" />
        <UiSkeleton class="h-40 w-full rounded-xl" />
      </div>
    </div>

    <UiAppEmpty v-else-if="productError" variant="error">
      <template #action>
        <UiButton variant="outline" size="sm" @click="productQuery.refetch()">
          {{ t('ui.button.retry') }}
        </UiButton>
      </template>
    </UiAppEmpty>

    <UiAppEmpty v-else-if="!productTranslation" :description="t('mall.product.notFound')">
      <template #action>
        <UiButton variant="outline" size="sm" @click="navigateTo(localePath('/'))">
          {{ t('authentication.login.back_home') }}
        </UiButton>
      </template>
    </UiAppEmpty>

    <div v-else class="grid gap-6 md:grid-cols-12 md:gap-8">
      <div class="md:col-span-5">
        <div class="flex flex-col gap-3 md:sticky md:top-24">
          <div class="overflow-hidden rounded-xl border border-border bg-card shadow-card">
            <UiImage
              :src="activeImage"
              :alt="productTranslation.name || ''"
              class="aspect-square w-full object-cover"
            />
          </div>
          <div v-if="galleryImages.length > 0" class="flex flex-wrap gap-2">
            <button
              v-for="(img, i) in galleryImages"
              :key="img + i"
              type="button"
              class="size-16 shrink-0 overflow-hidden rounded-lg border bg-card transition-colors"
              :class="i === activeImageIndex ? 'border-primary' : 'border-border hover:border-primary'"
              :aria-label="`${productTranslation.name || ''} ${i + 1}`"
              :aria-current="i === activeImageIndex"
              @click="activeImageIndex = i"
            >
              <UiImage :src="img" alt="" class="size-full object-cover" />
            </button>
          </div>
        </div>
      </div>

      <div class="flex flex-col md:col-span-7">
        <div
          v-if="hasPrice"
          class="rounded-xl border border-border bg-card px-4 py-3 shadow-card md:px-5"
        >
          <div class="flex items-center justify-between gap-3">
            <UiPriceTag
              :amount="effectivePriceFen"
              :old-amount="hasActivePrice ? basePriceFen : null"
              size="lg"
            />
            <span
              v-if="matchedSku && !isOutOfStock"
              class="rounded-full bg-success-soft px-2.5 py-0.5 text-xs font-medium text-success-soft-foreground tabular-nums"
            >
              {{ t('mall.product.inStockCount', { count: matchedSku.stockQty }) }}
            </span>
            <span
              v-else-if="matchedSku && isOutOfStock"
              class="rounded-full bg-destructive-soft px-2.5 py-0.5 text-xs font-medium text-destructive-soft-foreground"
            >
              {{ t('mall.product.temporarilyOutOfStock') }}
            </span>
          </div>
          <div
            v-if="activeGrouponForSku || activeSeckillForSku || specialPricePromo || fullReductionPromo"
            class="mt-2 flex flex-wrap items-center gap-1.5"
          >
            <UiStatusBadge v-if="activeGrouponForSku" tone="warning" size="sm">
              {{ grouponBadgeLabel }}
            </UiStatusBadge>
            <UiStatusBadge v-else-if="activeSeckillForSku" tone="danger" size="sm">
              {{ seckillBadgeLabel }}
            </UiStatusBadge>
            <UiStatusBadge v-else-if="specialPricePromo" tone="primary" size="sm">
              {{ specialBadgeLabel }}
            </UiStatusBadge>
            <UiStatusBadge v-else-if="fullReductionPromo" tone="primary" size="sm">
              {{ fullReductionLabel }}
            </UiStatusBadge>
          </div>
        </div>

        <div class="mt-4 flex items-start justify-between gap-3">
          <h1 class="min-w-0 text-xl font-bold leading-snug text-foreground md:text-2xl">
            {{ productTranslation.name }}
          </h1>
          <button
            type="button"
            class="flex size-10 shrink-0 items-center justify-center rounded-full border bg-card transition-colors"
            :class="isFavorited
              ? 'border-primary text-primary'
              : 'border-border text-muted-foreground hover:border-primary hover:text-primary'"
            :aria-label="isFavorited ? t('mall.wishlist.table.action') : t('mall.wishlist.title')"
            :title="isFavorited ? t('mall.wishlist.table.action') : t('mall.wishlist.title')"
            @click="toggleFavorite"
          >
            <XIcon icon="lucide:heart" :size="18" :class="isFavorited ? 'fill-current' : ''" />
          </button>
        </div>

        <p
          v-if="productTranslation.shortDescription"
          class="mt-2 text-sm leading-relaxed text-muted-foreground"
        >
          {{ productTranslation.shortDescription }}
        </p>

        <a href="#reviews" class="mt-3 flex w-fit flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
          <UiRatingStars v-if="hasRating" :value="ratingAverage" />
          <span v-if="hasRating">
            {{ t('mall.productRating.average') }}
            <span class="font-semibold tabular-nums text-foreground">{{ ratingAverage.toFixed(1) }}</span>
            · {{ t('mall.productRating.count') }}
            <span class="tabular-nums text-foreground">{{ ratingCount }}</span>
          </span>
          <span v-else>{{ t('mall.productRating.noRating') }}</span>
        </a>

        <div class="mt-4 flex flex-wrap items-center gap-x-5 gap-y-2 border-y border-border py-3">
          <span
            v-for="service in servicePromises"
            :key="service.label"
            class="flex items-center gap-1.5 text-xs text-muted-foreground"
          >
            <XIcon :icon="service.icon" :size="14" class="text-primary" />
            {{ service.label }}
          </span>
        </div>

        <div class="mt-4 rounded-xl border border-border bg-card p-4 shadow-card md:p-5">
          <p class="text-sm font-medium text-foreground">{{ t('mall.product.selectSku') }}</p>

          <div v-if="selectableAttributes.length > 0" class="mt-3 flex flex-col gap-3">
            <div v-for="attr in selectableAttributes" :key="attr.id" class="flex flex-col gap-2">
              <span class="text-xs text-muted-foreground">
                {{ pickTranslation(attr.translations)?.name || '—' }}
              </span>
              <div
                role="radiogroup"
                :aria-label="pickTranslation(attr.translations)?.name || ''"
                class="flex flex-wrap gap-2"
                @keydown="onRadioKeydown($event, Number(attr.id))"
              >
                <button
                  v-for="val in productValuesByAttribute.get(Number(attr.id)) ?? []"
                  :key="val.id"
                  type="button"
                  role="radio"
                  :aria-checked="selections[Number(attr.id)] === String(val.id)"
                  :class="cn(
                    'min-w-16 rounded-lg border px-4 py-2 text-sm transition-colors',
                    selections[Number(attr.id)] === String(val.id)
                      ? 'border-primary bg-primary-soft font-medium text-primary-soft-foreground'
                      : 'border-border bg-secondary/50 text-foreground hover:border-primary/60 hover:bg-secondary/80',
                  )"
                  @click="selections[Number(attr.id)] = String(val.id)"
                >
                  {{ pickTranslation(val.translations)?.displayName || '—' }}
                </button>
              </div>
            </div>
          </div>

          <p v-if="allAttributesSelected && !matchedSku" class="mt-3 text-sm text-destructive">
            {{ t('mall.product.skuUnavailable') }}
          </p>
          <p v-else-if="matchedSku && isOutOfStock" class="mt-3 text-sm text-destructive">
            {{ t('mall.product.outOfStock') }}
          </p>

          <div class="mt-4 flex flex-wrap items-center gap-3">
            <div class="flex items-center rounded-lg border border-border bg-secondary/50">
              <button
                type="button"
                class="flex size-10 items-center justify-center text-foreground transition-colors hover:text-primary disabled:opacity-40"
                :disabled="quantity <= 1"
                aria-label="decrease quantity"
                @click="decrementQty"
              >
                <XIcon icon="carbon:subtract" :size="16" />
              </button>
              <input
                v-model.number="quantity"
                type="number"
                class="h-10 w-12 bg-transparent text-center text-sm tabular-nums text-foreground outline-none [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none"
                :min="1"
                :max="matchedSkuStock"
                readonly
              >
              <button
                type="button"
                class="flex size-10 items-center justify-center text-foreground transition-colors hover:text-primary disabled:opacity-40"
                :disabled="quantity >= matchedSkuStock"
                aria-label="increase quantity"
                @click="incrementQty"
              >
                <XIcon icon="carbon:add" :size="16" />
              </button>
            </div>
          </div>

          <div class="mt-4 hidden items-center gap-3 md:flex">
            <UiButton
              variant="outline"
              size="lg"
              class="flex-1"
              :disabled="!canAddToCart"
              @click="addToCartWithQty(quantity)"
            >
              <XIcon icon="carbon:shopping-cart" :size="16" class="mr-2" />
              {{ t('mall.product.addToCart') }}
            </UiButton>
            <UiButton size="lg" class="flex-1" :disabled="!canAddToCart" @click="buyNow">
              {{ t('mall.product.buyNow') }}
            </UiButton>
          </div>
        </div>
      </div>
    </div>
  </LayoutSectionContainer>

  <LayoutSectionContainer v-if="productTranslation?.longDescription">
    <UiSectionHeader :title="t('mall.product.description')" />
    <div class="rounded-xl border border-border bg-card p-4 shadow-card md:p-6">
      <ClientOnly>
        <ContentViewer :content="productTranslation.longDescription" :type="detailContentType" />
        <template #fallback>
          <UiSkeleton class="h-24 w-full" />
        </template>
      </ClientOnly>
    </div>
  </LayoutSectionContainer>

  <LayoutSectionContainer
    v-if="productTranslation"
    id="reviews"
    class="scroll-mt-24 border-t border-border"
  >
    <UiSectionHeader
      :title="t('comment.sectionTitle')"
      :description="hasRating ? undefined : t('mall.productRating.noRating')"
    />

    <div
      v-if="hasRating || reviewSummary"
      class="flex flex-col gap-5 rounded-xl border border-border bg-card p-4 shadow-card md:flex-row md:items-center md:gap-8 md:p-5"
    >
      <div v-if="hasRating" class="flex items-center gap-3.5 md:min-w-48 md:shrink-0">
        <span class="flex items-baseline gap-1 text-foreground">
          <span class="text-4xl font-bold leading-none tabular-nums">{{ ratingAverage.toFixed(1) }}</span>
          <span class="text-sm text-muted-foreground">/ 5</span>
        </span>
        <span class="flex flex-col gap-1.5">
          <UiRatingStars :value="ratingAverage" :size="15" />
          <span class="text-xs text-muted-foreground">
            {{ t('mall.productRating.count') }} <span class="font-medium tabular-nums text-foreground">{{ ratingCount }}</span>
          </span>
        </span>
      </div>

      <!-- 5★ -> 1★ 星级分布进度条 -->
      <div
        v-if="topLevelComments.length > 0"
        class="flex flex-1 flex-col gap-1.5 md:max-w-xs"
      >
        <div
          v-for="row in ratingHistogram"
          :key="row.star"
          class="flex items-center gap-2 text-[11px]"
        >
          <span class="w-6 shrink-0 text-right tabular-nums text-muted-foreground">{{ row.star }}★</span>
          <div class="h-1.5 flex-1 overflow-hidden rounded-full bg-secondary">
            <div
              class="h-full rounded-full bg-amber-400 transition-all"
              :style="{ width: `${row.pct}%` }"
            />
          </div>
          <span class="w-6 shrink-0 tabular-nums text-muted-foreground">{{ row.count }}</span>
        </div>
      </div>

      <div
        v-if="reviewSummary"
        class="flex items-start gap-2 rounded-lg bg-secondary/60 px-3.5 py-2.5 md:flex-1"
      >
        <XIcon icon="lucide:sparkles" :size="14" class="mt-0.5 shrink-0 text-primary" />
        <p class="text-xs leading-relaxed text-muted-foreground">
          <span class="font-medium text-foreground">{{ t('mall.productRating.aiSummary') }}：</span>{{ reviewSummary }}
        </p>
      </div>
    </div>

    <!-- 快捷筛选栏 -->
    <div v-if="topLevelComments.length > 0" class="mt-3 flex flex-wrap items-center gap-2">
      <button
        type="button"
        class="rounded-full border px-3 py-1 text-xs transition-colors"
        :class="commentFilter === 'all'
          ? 'border-primary bg-primary-soft font-medium text-primary-soft-foreground'
          : 'border-border bg-card text-muted-foreground hover:text-foreground'"
        @click="commentFilter = 'all'"
      >
        {{ t('comment.filterAll') }} <span class="ml-0.5 tabular-nums opacity-80">({{ topLevelComments.length }})</span>
      </button>
      <button
        type="button"
        class="rounded-full border px-3 py-1 text-xs transition-colors"
        :class="commentFilter === 'positive'
          ? 'border-primary bg-primary-soft font-medium text-primary-soft-foreground'
          : 'border-border bg-card text-muted-foreground hover:text-foreground'"
        @click="commentFilter = 'positive'"
      >
        {{ t('comment.filterPositive') }} <span class="ml-0.5 tabular-nums opacity-80">({{ positiveCount }})</span>
      </button>
      <button
        type="button"
        class="rounded-full border px-3 py-1 text-xs transition-colors"
        :class="commentFilter === 'negative'
          ? 'border-primary bg-primary-soft font-medium text-primary-soft-foreground'
          : 'border-border bg-card text-muted-foreground hover:text-foreground'"
        @click="commentFilter = 'negative'"
      >
        {{ t('comment.filterNegative') }} <span class="ml-0.5 tabular-nums opacity-80">({{ negativeCount }})</span>
      </button>
    </div>

    <div v-if="commentsLoading" class="mt-3">
      <UiListSkeleton :rows="3" :header="false" />
    </div>

    <div v-else-if="commentsError" class="mt-3 rounded-xl border border-border bg-card">
      <UiAppEmpty variant="error" class="py-8">
        <template #action>
          <UiButton variant="outline" size="sm" @click="commentsQuery.refetch()">
            {{ t('ui.button.retry') }}
          </UiButton>
        </template>
      </UiAppEmpty>
    </div>

    <div v-else-if="filteredComments.length === 0" class="mt-3 rounded-xl border border-border bg-card">
      <UiAppEmpty
        variant="noData"
        :description="commentFilter === 'all' ? t('comment.empty') : t('comment.emptyFiltered')"
        class="py-9"
      />
    </div>

    <ul v-else class="mt-3 divide-y divide-border overflow-hidden rounded-xl border border-border bg-card">
      <li v-for="c in displayedComments" :key="c.id" class="p-4 md:p-5">
        <div class="flex items-start gap-3.5">
          <span
            :class="cn(
              'flex size-9 shrink-0 items-center justify-center rounded-full text-xs font-semibold tabular-nums',
              avatarTone(c.createdBy),
            )"
          >
            {{ avatarText(c.createdBy) }}
          </span>
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-x-2.5 gap-y-0.5">
                <span class="text-sm font-medium text-foreground">
                  {{ t('comment.author') }} #{{ c.createdBy ?? '?' }}
                </span>
                <UiRatingStars v-if="c.rating && c.rating > 0" :value="c.rating" :size="12" />
              </div>
              <span class="text-xs tabular-nums text-muted-foreground">{{ shortCommentTime(c.createdAt) }}</span>
            </div>

            <p class="mt-2 whitespace-pre-wrap break-words text-sm leading-relaxed text-foreground">
              {{ c.content || '' }}
            </p>

            <div class="mt-2.5 flex items-center gap-4">
              <button
                type="button"
                class="inline-flex items-center gap-1.5 text-xs transition-colors"
                :class="commentLiked(c.id) ? 'text-rose-400' : 'text-muted-foreground hover:text-foreground'"
                :aria-pressed="commentLiked(c.id)"
                @click="toggleCommentLike(c)"
              >
                <svg
                  width="14"
                  height="14"
                  viewBox="0 0 24 24"
                  :fill="commentLiked(c.id) ? 'currentColor' : 'none'"
                  stroke="currentColor"
                  stroke-width="2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                >
                  <path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z" />
                </svg>
                <span class="tabular-nums">{{ commentLikeCount(c.id) }}</span>
              </button>
              <button
                v-if="isLogin"
                type="button"
                class="text-xs text-muted-foreground transition-colors hover:text-primary"
                @click="openReply(c.id)"
              >
                {{ t('comment.reply') }}
              </button>
            </div>

            <div v-if="replyToId === c.id" class="mt-3 flex flex-col gap-2">
              <UiTextarea v-model="replyContent" :placeholder="t('comment.replyPlaceholder')" rows="2" />
              <div class="flex justify-end gap-2">
                <UiButton variant="ghost" size="sm" @click="closeReply">
                  {{ t('common.cancel') }}
                </UiButton>
                <UiButton
                  size="sm"
                  :disabled="replyMutation.isPending.value || !replyContent.trim()"
                  @click="submitReply(c.id)"
                >
                  {{ replyMutation.isPending.value ? t('common.submitting') : t('comment.submit') }}
                </UiButton>
              </div>
            </div>

            <ul
              v-if="c.children && c.children.length > 0"
              class="mt-3 flex flex-col gap-2"
            >
              <li
                v-for="child in c.children"
                :key="child.id"
                class="min-w-0 rounded-lg border-l-2 border-primary/50 bg-secondary/45 px-3.5 py-2.5"
              >
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div class="flex items-center gap-2">
                    <span class="rounded bg-primary-soft px-1.5 py-0.5 text-[10px] font-semibold text-primary-soft-foreground">
                      {{ t('comment.replyTag') }}
                    </span>
                    <span class="text-xs font-medium text-foreground">
                      {{ t('comment.author') }} #{{ child.createdBy ?? '?' }}
                    </span>
                  </div>
                  <span class="text-[11px] tabular-nums text-muted-foreground">{{ shortCommentTime(child.createdAt) }}</span>
                </div>
                <p class="mt-1.5 whitespace-pre-wrap break-words text-sm leading-relaxed text-foreground/90">
                  {{ child.content || '' }}
                </p>
                <button
                  type="button"
                  class="mt-1.5 inline-flex items-center gap-1 text-xs transition-colors"
                  :class="commentLiked(child.id) ? 'text-rose-400' : 'text-muted-foreground hover:text-foreground'"
                  :aria-pressed="commentLiked(child.id)"
                  @click="toggleCommentLike(child)"
                >
                  <svg
                    width="13"
                    height="13"
                    viewBox="0 0 24 24"
                    :fill="commentLiked(child.id) ? 'currentColor' : 'none'"
                    stroke="currentColor"
                    stroke-width="2"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  >
                    <path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z" />
                  </svg>
                  <span class="tabular-nums">{{ commentLikeCount(child.id) }}</span>
                </button>
              </li>
            </ul>
          </div>
        </div>
      </li>
    </ul>

    <!-- 分批加载更多评论 -->
    <div
      v-if="!commentsLoading && !commentsError && filteredComments.length > COMMENT_PAGE_STEP"
      class="mt-3 flex items-center justify-center gap-3"
    >
      <UiButton
        v-if="remainingCommentCount > 0"
        variant="outline"
        size="sm"
        @click="visibleCommentCount += COMMENT_PAGE_STEP"
      >
        {{ t('comment.loadMore', { count: remainingCommentCount }) }}
      </UiButton>
      <UiButton
        v-else
        variant="ghost"
        size="sm"
        @click="visibleCommentCount = COMMENT_PAGE_STEP"
      >
        {{ t('comment.collapse') }}
      </UiButton>
    </div>

    <div
      v-if="isLogin"
      class="mt-4 rounded-xl border border-border bg-card p-4 shadow-card md:p-5"
    >
      <div class="flex flex-wrap items-center gap-3">
        <span class="text-xs text-muted-foreground">{{ t('mall.productRating.selectRating') }}</span>
        <UiRatingInput v-model="postRating" />
      </div>
      <UiTextarea
        v-model="postContent"
        :placeholder="t('comment.postPlaceholder')"
        class="mt-3"
        rows="3"
      />
      <div class="mt-3 flex justify-end">
        <UiButton
          size="sm"
          :disabled="postMutation.isPending.value || !postContent.trim() || postRating < 1 || postRating > 5"
          @click="submitComment"
        >
          {{ postMutation.isPending.value ? t('common.submitting') : t('comment.submit') }}
        </UiButton>
      </div>
    </div>

    <div
      v-else
      class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-card px-4 py-4"
    >
      <p class="text-sm text-muted-foreground">{{ t('comment.loginToPost') }}</p>
      <UiButton variant="outline" size="sm" @click="navigateTo(localePath('/login'))">
        {{ t('authentication.login.login') }}
      </UiButton>
    </div>
  </LayoutSectionContainer>

  <div v-if="productTranslation" ref="endSentinel" class="h-px w-full md:hidden" aria-hidden="true" />

  <UiStickyBar v-if="productTranslation && showStickyBar" above-tab-bar class="md:hidden">
    <button
      type="button"
      class="flex size-11 shrink-0 items-center justify-center rounded-full border bg-card transition-colors"
      :class="isFavorited
        ? 'border-primary text-primary'
        : 'border-border text-muted-foreground active:border-primary active:text-primary'"
      :aria-label="isFavorited ? t('mall.wishlist.table.action') : t('mall.wishlist.title')"
      @click="toggleFavorite"
    >
      <XIcon icon="lucide:heart" :size="18" :class="isFavorited ? 'fill-current' : ''" />
    </button>
    <UiButton
      variant="outline"
      class="flex-1"
      :disabled="!canAddToCart"
      @click="addToCartWithQty(quantity)"
    >
      <XIcon icon="carbon:shopping-cart" :size="16" class="mr-2" />
      {{ t('mall.product.addToCart') }}
    </UiButton>
    <UiButton class="flex-1" :disabled="!canAddToCart" @click="buyNow">
      {{ t('mall.product.buyNow') }}
    </UiButton>
  </UiStickyBar>
</template>
