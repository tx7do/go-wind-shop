<script setup lang="ts">
definePageMeta({
  layout: 'account',
  middleware: 'auth',
});
import { computed, ref, watch, reactive } from 'vue';
import { XIcon } from '@/plugins/xicon';
import { useListWishlist, useDeleteWishlist, fetchGetProductStore } from '@/api/composables';
import { useProductPrices } from '@/api/composables/product-price';
import { useAccessStore } from '@/stores/modules/core/access.state';
import { translationName } from '@/utils/translation';

const { t } = useI18n();
const localePath = useLocalePath();

useHead({ title: t('mall.wishlist.title') });

const accessStore = useAccessStore();

const isLogin = computed(() => {
  const token = accessStore.accessToken;
  return !!token?.value && !accessStore.loginExpired;
});

type WishlistEntity = {
  id?: number | string;
  productId?: number | string;
  createdAt?: string;
};

const PAGE_SIZE = 12;
const page = ref(1);

const wishlistQuery = useListWishlist(
  computed(() => ({
    page: page.value,
    pageSize: PAGE_SIZE,
    noPaging: false,
    sorting: [{ field: 'id', direction: 'DESC' }],
  })),
  { enabled: isLogin },
);

const wishlistItems = computed<WishlistEntity[]>(() => {
  const items = (wishlistQuery.data?.value as any)?.items ?? [];
  return (items as WishlistEntity[]) ?? [];
});
const wishlistLoading = computed(() => wishlistQuery.isPending.value);
const wishlistError = computed(() => wishlistQuery.isError.value);

const totalCount = computed(() => Number((wishlistQuery.data?.value as any)?.total ?? wishlistItems.value.length));
const totalPages = computed(() => Math.max(1, Math.ceil(totalCount.value / PAGE_SIZE)));

const productIds = computed<number[]>(() =>
  wishlistItems.value
    .map((item) => Number(item.productId))
    .filter((id) => Number.isFinite(id) && id > 0),
);
const { priceByProductId } = useProductPrices(productIds);

// ---------- 商品名 / 商品图片：productId → Product ----------
const productInfoMap = reactive<Record<number, { name: string; imageUrl: string }>>({});

watch(
  wishlistItems,
  async (items) => {
    for (const k of Object.keys(productInfoMap)) delete productInfoMap[Number(k)];
    if (!items || items.length === 0) return;
    await Promise.all(
      items.map(async (item) => {
        const productId = Number(item.productId);
        if (!Number.isFinite(productId) || productId <= 0) return;
        try {
          const product: any = await fetchGetProductStore(productId);
          productInfoMap[productId] = {
            name: translationName(product?.translations),
            imageUrl: product?.imageUrl ?? '',
          };
        } catch {
          // ignore
        }
      }),
    );
  },
  { immediate: true },
);

const deleteMutation = useDeleteWishlist({
  onSuccess: () => {
    wishlistQuery.refetch();
  },
});

async function handleRemove(id: number | string | undefined) {
  const numId = Number(id);
  if (!Number.isFinite(numId) || numId <= 0) return;
  try {
    await deleteMutation.mutateAsync(numId);
  } catch {
    // 忽略——错误态由 query 的 error 体现
  }
}

function goToPage(p: number) {
  const clamped = Math.min(Math.max(1, p), totalPages.value);
  if (clamped !== page.value) {
    page.value = clamped;
  }
}
</script>

<template>
  <LayoutPageHero
    :title="t('mall.wishlist.title')"
    :description="t('mall.wishlist.subtitle')"
    icon="lucide:heart"
    size="sm"
  >
    <UiStatusBadge
      v-if="isLogin && !wishlistLoading && totalCount > 0"
      tone="neutral"
      :label="t('mall.wishlist.totalCount', { count: totalCount })"
    />
  </LayoutPageHero>

  <LayoutSectionContainer>
    <UiAuthGate v-if="!isLogin" />

    <!-- 加载中 -->
    <UiListSkeleton
      v-else-if="wishlistLoading"
      variant="card"
      :rows="8"
      :columns="4"
    />

    <!-- 错误态 -->
    <UiAppEmpty
      v-else-if="wishlistError"
      variant="error"
    >
      <template #action>
        <UiButton variant="outline" size="sm" @click="wishlistQuery.refetch()">
          {{ t('ui.button.retry') }}
        </UiButton>
      </template>
    </UiAppEmpty>

    <!-- 已加载 -->
    <template v-else>
      <!-- 空态 -->
      <UiAppEmpty
        v-if="wishlistItems.length === 0"
        variant="noData"
        :description="t('mall.wishlist.empty')"
      >
        <template #action>
          <UiButton variant="outline" @click="navigateTo(localePath('/'))">
            {{ t('navbar.top.home') }}
          </UiButton>
        </template>
      </UiAppEmpty>

      <!-- 收藏列表：移动 2 列 / 桌面 4 列 -->
      <div v-else class="flex flex-col gap-4">
        <div class="grid grid-cols-2 gap-3 md:grid-cols-3 md:gap-4 lg:grid-cols-4">
          <div
            v-for="item in wishlistItems"
            :key="item.id"
            class="group relative"
          >
            <UiProductCard
              :product-id="Number(item.productId)"
              :name="productInfoMap[Number(item.productId)]?.name"
              :image="productInfoMap[Number(item.productId)]?.imageUrl"
              :price-fen="priceByProductId.get(Number(item.productId))?.fen"
            />
            <button
              type="button"
              class="absolute right-2.5 top-2.5 flex h-8 w-8 items-center justify-center rounded-full border border-black/10 bg-white/85 text-slate-600 shadow-sm backdrop-blur-sm transition-colors hover:bg-rose-50 hover:text-rose-600"
              :aria-label="t('common.delete')"
              :title="t('common.delete')"
              @click.stop="handleRemove(item.id)"
            >
              <XIcon icon="lucide:trash-2" :size="14" />
            </button>
          </div>
        </div>

        <!-- 分页 -->
        <UiPager
          v-if="totalPages > 1"
          :page="page"
          :total-pages="totalPages"
          @update:page="goToPage"
        />
      </div>
    </template>
  </LayoutSectionContainer>
</template>
