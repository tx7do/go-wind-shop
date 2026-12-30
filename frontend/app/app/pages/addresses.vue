<script setup lang="ts">
definePageMeta({
  layout: 'account',
  middleware: 'auth',
})
import { computed, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { XIcon } from '@/plugins/xicon';
import {
  useListShippingAddresses,
  useCreateShippingAddress,
  useUpdateShippingAddress,
  useDeleteShippingAddress,
  invalidateShippingAddresses,
} from '@/api/composables';
import { useAccessStore } from '@/stores/modules/core/access.state';

const { t } = useI18n();

useHead({ title: t('addresses.title') });

const accessStore = useAccessStore();
const isLogin = computed(() => {
  const token = accessStore.accessToken;
  return !!token?.value && !accessStore.loginExpired;
});

type AddressEntity = {
  id?: number;
  recipientName?: string;
  recipientPhone?: string;
  region?: string;
  detailAddress?: string;
  postalCode?: string;
  tag?: string;
  isDefault?: boolean;
};

// 列表查询：后端 UserPrivacy 策略 + 网关注入 userId 做行级隔离，
// 前端 query 无需带 userId，仅返回当前用户自己的地址。
// 注：user_id 行级隔离由后端 UserPrivacy 策略 + 网关注入 recipientUserId 强制，
// 前端无需带 userId。enabled 守卫：未登录时不发请求，避免预 hydrate 闪空。
const addressesQuery = useListShippingAddresses(
  computed(() => ({
    page: 1,
    pageSize: 50,
    noPaging: false,
    sorting: [{ field: 'id', direction: 'DESC' }],
  })),
  { enabled: isLogin },
);
const addresses = computed<AddressEntity[]>(() => {
  const items = (addressesQuery.data?.value as any)?.items ?? [];
  return (items as AddressEntity[]) ?? [];
});
const loading = computed(() => addressesQuery.isPending.value);
const loadError = computed(() => addressesQuery.isError.value);

// 默认地址置顶显示
const sortedAddresses = computed(() => {
  return [...addresses.value].sort((a, b) => {
    if (a.isDefault && !b.isDefault) return -1;
    if (!a.isDefault && b.isDefault) return 1;
    return 0;
  });
});

// ---------- 表单（新增/编辑） ----------
const showForm = ref(false);
const editingId = ref<number | null>(null);

const emptyForm = () => ({
  recipientName: '',
  recipientPhone: '',
  region: '',
  detailAddress: '',
  postalCode: '',
  tag: '',
  isDefault: false,
});
const form = reactive(emptyForm());

const formTitle = computed(() =>
  editingId.value === null ? t('addresses.form.titleAdd') : t('addresses.form.titleEdit'),
);

const formValid = computed(() => {
  const name = form.recipientName.trim();
  const phone = form.recipientPhone.trim();
  const addr = form.detailAddress.trim();
  const postal = form.postalCode.trim();

  // 基本非空 + 长度上限（防超长写入）
  if (name.length === 0 || name.length > 32) return false;
  if (addr.length === 0 || addr.length > 200) return false;

  // 中国大陆手机号：11 位、1 开头
  if (!/^1[3-9]\d{9}$/.test(phone)) return false;

  // 邮编可选；若填则必须 6 位数字
  if (postal.length > 0 && !/^\d{6}$/.test(postal)) return false;

  return true;
});

function openCreate() {
  editingId.value = null;
  Object.assign(form, emptyForm());
  showForm.value = true;
}

function openEdit(addr: AddressEntity) {
  editingId.value = addr.id ?? null;
  Object.assign(form, emptyForm(), {
    recipientName: addr.recipientName ?? '',
    recipientPhone: addr.recipientPhone ?? '',
    region: addr.region ?? '',
    detailAddress: addr.detailAddress ?? '',
    postalCode: addr.postalCode ?? '',
    tag: addr.tag ?? '',
    isDefault: addr.isDefault ?? false,
  });
  showForm.value = true;
}

function closeForm() {
  showForm.value = false;
}

const createMutation = useCreateShippingAddress({
  onSuccess: () => {
    toast.success(t('addresses.result.created'));
    invalidateShippingAddresses();
    closeForm();
  },
  onError: (err: any) => toast.error(err?.message || t('addresses.errors.createFailed')),
});

const updateMutation = useUpdateShippingAddress({
  onSuccess: () => {
    toast.success(t('addresses.result.updated'));
    invalidateShippingAddresses();
    closeForm();
  },
  onError: (err: any) => toast.error(err?.message || t('addresses.errors.updateFailed')),
});

const deleteMutation = useDeleteShippingAddress({
  onSuccess: () => {
    toast.success(t('addresses.result.deleted'));
    invalidateShippingAddresses();
  },
  onError: (err: any) => toast.error(err?.message || t('addresses.errors.deleteFailed')),
});

const setDefaultMutation = useUpdateShippingAddress({
  onSuccess: () => {
    toast.success(t('addresses.result.defaultSet'));
    invalidateShippingAddresses();
  },
  onError: (err: any) => toast.error(err?.message || t('addresses.errors.updateFailed')),
});

function submitForm() {
  if (!formValid.value) {
    toast.error(t('addresses.errors.invalidForm'));
    return;
  }
  const payload = {
    recipientName: form.recipientName.trim(),
    recipientPhone: form.recipientPhone.trim(),
    region: form.region.trim(),
    detailAddress: form.detailAddress.trim(),
    postalCode: form.postalCode.trim(),
    tag: form.tag.trim(),
    isDefault: form.isDefault,
  };
  if (editingId.value === null) {
    createMutation.mutate(payload as any);
  } else {
    updateMutation.mutate({ id: editingId.value, values: payload });
  }
}

function handleDelete(addr: AddressEntity) {
  if (!addr.id) return;
  if (!window.confirm(t('addresses.confirm.delete'))) return;
  deleteMutation.mutate(addr.id);
}

function handleSetDefault(addr: AddressEntity) {
  if (!addr.id || addr.isDefault) return;
  // 后端会自动清理同用户其它默认地址（互斥），前端只更新这一条。
  setDefaultMutation.mutate({ id: addr.id, values: { isDefault: true } });
}

const anyPending = computed(
  () =>
    createMutation.isPending.value ||
    updateMutation.isPending.value ||
    deleteMutation.isPending.value ||
    setDefaultMutation.isPending.value,
);

// 手机号脱敏（与订单详情一致）
function maskPhone(phone: string | undefined): string {
  if (!phone) return '—';
  const s = String(phone);
  if (s.length < 7) return s.replace(/\d/g, '*');
  return s.slice(0, 3) + '****' + s.slice(-4);
}
</script>

<template>
  <LayoutPageHero
    :title="t('addresses.title')"
    :description="t('addresses.subtitle')"
    icon="carbon:location"
    size="sm"
  >
    <UiButton v-if="isLogin" size="sm" @click="openCreate">
      <XIcon icon="carbon:add" :size="16" />
      {{ t('addresses.add') }}
    </UiButton>
  </LayoutPageHero>

  <LayoutSectionContainer>
    <UiAuthGate v-if="!isLogin" />

    <div v-else class="flex flex-col gap-4">
      <!-- 加载中 -->
      <UiListSkeleton v-if="loading" :rows="3" :header="false" />

      <!-- 错误态 -->
      <UiAppEmpty
        v-else-if="loadError"
        variant="error"
      >
        <template #action>
          <UiButton variant="outline" size="sm" @click="addressesQuery.refetch()">
            {{ t('ui.button.retry') }}
          </UiButton>
        </template>
      </UiAppEmpty>

      <!-- 空列表 -->
      <UiAppEmpty
        v-else-if="sortedAddresses.length === 0"
        variant="noData"
        :description="t('addresses.empty')"
      >
        <template #action>
          <UiButton variant="outline" @click="openCreate">
            {{ t('addresses.add') }}
          </UiButton>
        </template>
      </UiAppEmpty>

      <!-- 地址列表 -->
      <div v-else class="grid gap-4 md:grid-cols-2">
        <article
          v-for="addr in sortedAddresses"
          :key="addr.id"
          class="flex flex-col gap-3 rounded-xl border bg-card p-5 shadow-card transition-colors"
          :class="addr.isDefault ? 'border-primary/45' : 'border-border hover:border-border/80'"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-sm font-semibold text-foreground">
                {{ addr.recipientName || '—' }}
              </span>
              <span class="text-xs tabular-nums text-muted-foreground">
                {{ maskPhone(addr.recipientPhone) }}
              </span>
            </div>
            <div class="flex items-center gap-1.5">
              <UiStatusBadge
                v-if="addr.tag"
                tone="neutral"
                size="sm"
                :label="addr.tag"
              />
              <UiStatusBadge
                v-if="addr.isDefault"
                tone="primary"
                size="sm"
                dot
                :label="t('addresses.defaultBadge')"
              />
            </div>
          </div>

          <p class="text-sm leading-relaxed text-foreground">
            <span v-if="addr.region" class="text-muted-foreground">{{ addr.region }}</span>
            {{ addr.detailAddress }}
          </p>
          <p v-if="addr.postalCode" class="text-[11px] tabular-nums text-muted-foreground">
            {{ t('addresses.form.postalCode') }} {{ addr.postalCode }}
          </p>

          <!-- 操作 -->
          <div class="mt-auto flex flex-wrap items-center justify-end gap-1 border-t border-border pt-3">
            <button
              v-if="!addr.isDefault"
              type="button"
              :disabled="anyPending"
              class="rounded-md px-2.5 py-1 text-xs text-muted-foreground transition-colors hover:bg-primary-soft hover:text-primary"
              @click="handleSetDefault(addr)"
            >
              {{ t('addresses.setDefault') }}
            </button>
            <button
              type="button"
              :disabled="anyPending"
              class="rounded-md px-2.5 py-1 text-xs text-foreground transition-colors hover:bg-secondary"
              @click="openEdit(addr)"
            >
              {{ t('addresses.edit') }}
            </button>
            <button
              type="button"
              :disabled="anyPending"
              class="rounded-md px-2.5 py-1 text-xs text-muted-foreground transition-colors hover:bg-destructive-soft hover:text-destructive"
              @click="handleDelete(addr)"
            >
              {{ t('addresses.delete') }}
            </button>
          </div>
        </article>

        <!-- 新增地址虚线占位卡 -->
        <button
          type="button"
          class="flex min-h-[160px] flex-col items-center justify-center gap-2 rounded-xl border border-dashed border-border bg-card/40 p-5 text-muted-foreground transition-colors hover:border-primary/50 hover:bg-primary-soft/30 hover:text-primary"
          @click="openCreate"
        >
          <span class="flex h-10 w-10 items-center justify-center rounded-full bg-secondary/70">
            <XIcon icon="carbon:add" :size="20" />
          </span>
          <span class="text-xs font-medium">{{ t('addresses.add') }}</span>
        </button>
      </div>
    </div>

    <!-- 表单弹层：统一走 UiSheet 基元 -->
    <UiSheet :open="showForm" @update:open="(v: boolean) => (showForm = v)">
      <UiSheetContent
        side="right"
        class="flex w-full flex-col gap-0 p-0 sm:max-w-md"
      >
        <UiSheetHeader class="shrink-0 border-b border-border px-5 py-4 text-left md:px-6">
          <UiSheetTitle class="text-base font-bold text-foreground">{{ formTitle }}</UiSheetTitle>
        </UiSheetHeader>

        <div class="flex flex-1 flex-col gap-4 overflow-y-auto px-5 py-5 md:px-6">
          <div class="flex flex-col gap-1.5">
            <UiLabel class="text-xs font-medium text-foreground">
              {{ t('addresses.form.recipientName') }} <span class="text-destructive">*</span>
            </UiLabel>
            <UiInput
              v-model="form.recipientName"
              class="bg-secondary/35"
              :placeholder="t('addresses.form.recipientNamePlaceholder')"
            />
          </div>
          <div class="flex flex-col gap-1.5">
            <UiLabel class="text-xs font-medium text-foreground">
              {{ t('addresses.form.recipientPhone') }} <span class="text-destructive">*</span>
            </UiLabel>
            <UiInput
              v-model="form.recipientPhone"
              class="bg-secondary/35"
              :placeholder="t('addresses.form.recipientPhonePlaceholder')"
            />
          </div>
          <div class="flex flex-col gap-1.5">
            <UiLabel class="text-xs font-medium text-foreground">{{ t('addresses.form.region') }}</UiLabel>
            <UiInput
              v-model="form.region"
              class="bg-secondary/35"
              :placeholder="t('addresses.form.regionPlaceholder')"
            />
          </div>
          <div class="flex flex-col gap-1.5">
            <UiLabel class="text-xs font-medium text-foreground">
              {{ t('addresses.form.detailAddress') }} <span class="text-destructive">*</span>
            </UiLabel>
            <UiTextarea
              v-model="form.detailAddress"
              class="min-h-[88px] resize-none bg-secondary/35"
              :placeholder="t('addresses.form.detailAddressPlaceholder')"
            />
          </div>
          <div class="flex flex-col gap-1.5">
            <UiLabel class="text-xs font-medium text-foreground">{{ t('addresses.form.postalCode') }}</UiLabel>
            <UiInput
              v-model="form.postalCode"
              class="bg-secondary/35"
              :placeholder="t('addresses.form.postalCodePlaceholder')"
            />
          </div>
          <div class="flex flex-col gap-1.5">
            <UiLabel class="text-xs font-medium text-foreground">{{ t('addresses.form.tag') }}</UiLabel>
            <UiInput
              v-model="form.tag"
              class="bg-secondary/35"
              :placeholder="t('addresses.form.tagPlaceholder')"
            />
            <div class="mt-0.5 flex flex-wrap items-center gap-1.5">
              <button
                v-for="preset in [t('addresses.tagPresets.home'), t('addresses.tagPresets.company'), t('addresses.tagPresets.school')]"
                :key="preset"
                type="button"
                class="rounded-full border px-2.5 py-0.5 text-[11px] transition-colors"
                :class="form.tag === preset
                  ? 'border-primary bg-primary-soft font-medium text-primary-soft-foreground'
                  : 'border-border bg-secondary/35 text-muted-foreground hover:text-foreground'"
                @click="form.tag = form.tag === preset ? '' : preset"
              >
                {{ preset }}
              </button>
            </div>
          </div>
          <div class="flex items-center justify-between gap-3 rounded-lg border border-border bg-secondary/35 p-3">
            <span class="text-sm text-foreground">{{ t('addresses.form.isDefault') }}</span>
            <UiSwitch v-model="form.isDefault" />
          </div>
        </div>

        <div class="shrink-0 flex justify-end gap-3 border-t border-border px-5 py-4 md:px-6">
          <UiButton variant="outline" :disabled="anyPending" @click="closeForm">
            {{ t('addresses.form.cancel') }}
          </UiButton>
          <UiButton :disabled="!formValid || anyPending" @click="submitForm">
            {{ t('addresses.form.save') }}
          </UiButton>
        </div>
      </UiSheetContent>
    </UiSheet>
  </LayoutSectionContainer>
</template>
