<template>
  <ProModal
    v-model:visible="visible"
    :title="isResolved ? $t('pages.trade.stockAlert.detailTitle') : $t('pages.mall.stockAlert.button.update')"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH } }"
  >
    <div v-loading="loading" class="space-y-4">
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 flex items-center justify-between border-b border-slate-200 pb-2 dark:border-[#243247]"
        >
          <span class="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400">
            {{ $t("pages.trade.stockAlert.snapshotTitle") }}
          </span>
          <el-tag size="small" effect="plain" :type="isResolved ? 'success' : 'warning'">
            {{ isResolved ? $t("pages.mall.stockAlert.statusLabel.RESOLVED") : $t("pages.mall.stockAlert.statusLabel.OPEN") }}
          </el-tag>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div class="snapshot-cell">
            <span class="snapshot-cell__label">SKU ID</span>
            <code class="snapshot-cell__value tabular-nums">#{{ formData.skuId || "—" }}</code>
          </div>
          <div class="snapshot-cell">
            <span class="snapshot-cell__label">{{ $t("pages.trade.stockAlert.stockAtTrigger") }}</span>
            <span class="snapshot-cell__value is-warning tabular-nums">
              {{ formData.stockQtyAtTrigger !== "" ? formData.stockQtyAtTrigger : "—" }}
            </span>
          </div>
          <div class="snapshot-cell">
            <span class="snapshot-cell__label">{{ $t("pages.trade.stockAlert.threshold") }}</span>
            <span class="snapshot-cell__value tabular-nums">
              ≤ {{ formData.threshold !== "" ? formData.threshold : "—" }}
            </span>
          </div>
        </div>

        <div class="mt-3 flex items-center justify-between border-t border-slate-200 pt-3 text-xs text-slate-500 dark:border-[#243247] dark:text-slate-400">
          <span>{{ $t("pages.trade.stockAlert.triggerTime") }}</span>
          <span class="tabular-nums">{{ formatTime(formData.createdAt) }}</span>
        </div>
      </div>

      <div
        v-if="!isResolved"
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
        >
          {{ $t("pages.trade.stockAlert.handleSection") }}
        </div>
        <p class="text-xs leading-relaxed text-slate-500 dark:text-slate-400">
          {{ $t("pages.trade.stockAlert.handleDesc") }}
        </p>
      </div>
    </div>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="handleClose">
          {{ isResolved ? $t("common.button.close") : $t("common.button.cancel") }}
        </ElButton>
        <ElButton
          v-if="!isResolved"
          type="primary"
          :loading="submitLoading"
          @click="handleResolve"
        >
          {{ $t("pages.trade.stockAlert.markResolved") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, watch } from "vue";
import { ElMessage } from "element-plus";

import { useUpdateStockAlert, fetchGetStockAlert } from "@/api/composables";
import { $t } from "@/core/i18n";
import { DRAWER_WIDTH } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: updateStockAlert } = useUpdateStockAlert();

const visible = ref(false);
const loading = ref(false);
const submitLoading = ref(false);
const currentId = ref<number>();

const formData = reactive<{
  skuId: number | string;
  stockQtyAtTrigger: number | string;
  threshold: number | string;
  createdAt: string;
  status: string;
}>({
  skuId: "",
  stockQtyAtTrigger: "",
  threshold: "",
  createdAt: "",
  status: "OPEN",
});

const isResolved = computed(() => formData.status === "RESOLVED");

function formatTime(ts?: string): string {
  if (!ts) return "—";
  return String(ts).replace("T", " ").slice(0, 16);
}

function open(row?: any) {
  if (!row) return;
  visible.value = true;
  currentId.value = row.id;
  formData.skuId = row.skuId ?? "";
  formData.stockQtyAtTrigger = row.stockQtyAtTrigger ?? "";
  formData.threshold = row.threshold ?? "";
  formData.createdAt = row.createdAt ?? "";
  formData.status = row.status ?? "OPEN";

  loading.value = true;
  fetchGetStockAlert({ id: row.id })
    .then((resp: any) => {
      formData.skuId = resp.skuId ?? "";
      formData.stockQtyAtTrigger = resp.stockQtyAtTrigger ?? "";
      formData.threshold = resp.threshold ?? "";
      formData.createdAt = resp.createdAt ?? "";
      formData.status = resp.status ?? "OPEN";
    })
    .catch(() => {
      ElMessage.error($t("common.message.error"));
    })
    .finally(() => {
      loading.value = false;
    });
}

function handleClose() {
  visible.value = false;
}

async function handleResolve() {
  if (!currentId.value) return;
  try {
    submitLoading.value = true;
    await updateStockAlert({ id: currentId.value, values: { status: "RESOLVED" } });
    ElMessage.success($t("common.notification.updateSuccess"));
    emit("success");
    handleClose();
  } catch {
    ElMessage.error($t("common.notification.updateFailed"));
  } finally {
    submitLoading.value = false;
  }
}

watch(visible, (val) => {
  if (!val) {
    formData.skuId = "";
    formData.stockQtyAtTrigger = "";
    formData.threshold = "";
    formData.createdAt = "";
    formData.status = "OPEN";
  }
});

defineExpose({
  open,
});
</script>

<style lang="scss" scoped>
.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.snapshot-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px;
  border-radius: 8px;
  background: rgba(148, 163, 184, 0.08);
  border: 1px solid var(--el-border-color-lighter);

  &__label {
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }

  &__value {
    font-size: 15px;
    font-weight: 700;
    color: var(--el-text-color-primary);

    &.is-warning {
      color: #f59e0b;
    }
  }
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
