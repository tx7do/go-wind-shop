<template>
  <ProModal
    v-model:visible="visible"
    :title="$t('pages.mall.groupon.groupsOf', { name: activityName })"
    :config="{ component: 'drawer', drawer: { size: '680px' } }"
  >
    <div
      class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div
        class="mb-3 flex items-center justify-between border-b border-slate-200 pb-2 dark:border-[#243247]"
      >
        <span class="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400">
          {{ $t("pages.trade.groupon.groupsTitle") }}
        </span>
        <span class="text-xs text-slate-400 tabular-nums">
          {{ $t("pages.trade.groupon.groupsCount", { count: groups.length }) }}
        </span>
      </div>

      <div v-if="groupsQuery.isPending.value" class="p-8 text-center" v-loading="true" />
      <el-alert
        v-else-if="groupsQuery.isError.value"
        :title="$t('pages.trade.groupon.groupsLoadError')"
        type="error"
        :closable="false"
        show-icon
      />
      <ElEmpty v-else-if="groups.length === 0" :description="$t('pages.mall.groupon.noGroups')" />
      <vxe-table
        v-else
        :data="groups"
        border
        size="small"
        :row-config="{ isHover: true, keyField: 'id' }"
        class="gg-table"
      >
        <vxe-column field="id" title="ID" width="78" align="center">
          <template #default="{ row }">
            <span class="gg-id tabular-nums">#{{ row.id }}</span>
          </template>
        </vxe-column>
        <vxe-column field="leaderOrderId" :title="$t('pages.mall.groupon.leaderOrder')" width="112" align="center">
          <template #default="{ row }">
            <button
              v-if="row.leaderOrderId"
              type="button"
              class="gg-link tabular-nums"
              @click="router.push('/trade/fulfillment/orders')"
            >
              #{{ row.leaderOrderId }}
            </button>
            <span v-else class="gg-muted">—</span>
          </template>
        </vxe-column>
        <vxe-column :title="$t('pages.mall.groupon.paidProgress')" width="128" align="center">
          <template #default="{ row }">
            <div class="gg-progress">
              <span class="tabular-nums text-xs font-semibold">
                {{ row.paidCount ?? 0 }} / {{ row.targetSize ?? 0 }}
              </span>
              <div class="gg-progress__track">
                <div
                  class="gg-progress__bar"
                  :class="`is-${groupTagType(row.status)}`"
                  :style="{ width: `${calcPct(row)}%` }"
                />
              </div>
            </div>
          </template>
        </vxe-column>
        <vxe-column :title="$t('pages.mall.groupon.groupStatus')" width="102" align="center">
          <template #default="{ row }">
            <ElTag :type="groupTagType(row.status)" size="small" effect="plain">
              {{ groupStatusLabel(row.status) }}
            </ElTag>
          </template>
        </vxe-column>
        <vxe-column field="expireAt" :title="$t('pages.mall.groupon.expireAt')" min-width="150" align="center">
          <template #default="{ row }">
            <span class="gg-muted tabular-nums">{{ formatTime(row.expireAt) }}</span>
          </template>
        </vxe-column>
      </vxe-table>
    </div>

    <template #footer>
      <div class="flex justify-end">
        <ElButton @click="visible = false">{{ $t("common.button.close") }}</ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { useRouter } from "vue-router";

import ProModal from "@/components/Pro/ProModal/index.vue";
import { useListGrouponGroups } from "@/api/composables";
import { $t } from "@/core/i18n";

const router = useRouter();
const visible = ref(false);
const activity = ref<any>(null);
const activityName = computed(() => activity.value?.name ?? "");

const groupsQuery = useListGrouponGroups(
  () => ({ activityId: activity.value?.id ?? 0 }),
  { enabled: computed(() => visible.value && !!activity.value?.id) } as any
);
const groups = computed(() =>
  ((groupsQuery.data.value as any)?.items ?? []).map((row: any) => ({ ...row }))
);

function formatTime(ts?: string): string {
  if (!ts) return "—";
  return String(ts).replace("T", " ").slice(0, 16);
}

function calcPct(row: any): number {
  const paid = Number(row.paidCount ?? 0);
  const target = Number(row.targetSize ?? 0);
  if (target <= 0) return 0;
  return Math.min(100, Math.round((paid / target) * 100));
}

function groupTagType(status: string): "success" | "danger" | "warning" | "info" {
  switch (String(status || "").toUpperCase()) {
    case "SUCCESS":
      return "success";
    case "FAILED":
      return "danger";
    case "OPENING":
      return "warning";
    default:
      return "info";
  }
}

function groupStatusLabel(status?: string): string {
  if (!status) return "—";
  const key = `pages.mall.groupon.groupStatusLabel.${String(status).toLowerCase()}`;
  const translated = $t(key);
  return translated === key ? status : translated;
}

function open(row: any) {
  activity.value = row;
  visible.value = true;
}

defineExpose({ open });
</script>

<style lang="scss" scoped>
.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.gg-table {
  border-radius: 6px;
  overflow: hidden;
  border: 1px solid var(--el-border-color-lighter);
}

.gg-id {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.gg-link {
  padding: 0;
  border: none;
  background: transparent;
  cursor: pointer;
  font-size: 13px;
  font-weight: 600;
  color: var(--gowind-primary-text);

  &:hover {
    text-decoration: underline;
  }
}

.gg-progress {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;

  &__track {
    width: 72px;
    height: 4px;
    border-radius: 999px;
    background: rgba(148, 163, 184, 0.2);
    overflow: hidden;
  }

  &__bar {
    height: 100%;
    border-radius: 999px;

    &.is-warning {
      background: #f59e0b;
    }
    &.is-success {
      background: #10b981;
    }
    &.is-danger {
      background: #f43f5e;
    }
    &.is-info {
      background: #94a3b8;
    }
  }
}

.gg-muted {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}
</style>
