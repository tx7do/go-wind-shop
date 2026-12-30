<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH } }"
    :close-guard="guard.allowClose"
  >
    <div class="space-y-4">
      <!-- 卡片 1：SKU 概览与库存变动预览 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 flex items-center justify-between border-b border-slate-200 pb-2 dark:border-[#243247]"
        >
          <span class="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400">
            {{ $t("pages.mall.stockAdjust.preview") }}
          </span>
          <code v-if="formData.skuCode" class="sku-pill">{{ formData.skuCode }}</code>
        </div>

        <div class="stock-preview-grid">
          <div class="stock-stat">
            <span class="stock-stat__label">SKU ID</span>
            <span class="stock-stat__val tabular-nums">#{{ formData.skuId ?? "—" }}</span>
          </div>
          <div class="stock-stat">
            <span class="stock-stat__label">{{ $t("pages.mall.stockAdjust.currentStock") }}</span>
            <span class="stock-stat__val tabular-nums">{{ formData.stockQty ?? 0 }}</span>
          </div>
          <div class="stock-stat">
            <span class="stock-stat__label">{{ $t("pages.mall.stockAdjust.expectedStock") }}</span>
            <span
              class="stock-stat__val tabular-nums"
              :class="{
                'is-danger': expectedStock < 0,
                'is-success': formData.delta > 0 && expectedStock >= 0,
                'is-warning': formData.delta < 0 && expectedStock >= 0,
              }"
            >
              {{ expectedStock }}
            </span>
          </div>
        </div>
      </div>

      <!-- 卡片 2：调整操作表单 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
        >
          {{ $t("pages.mall.stockAdjust.sectionTitle") }}
        </div>

        <ElForm
          ref="formRef"
          :model="formData"
          :rules="formRules"
          label-position="top"
          class="drawer-form"
        >
          <ElFormItem :label="$t('pages.mall.stockAdjust.delta')" prop="delta">
            <ElInputNumber
              v-model="formData.delta"
              :min="-100000"
              :max="100000"
              style="width: 100%"
            />

            <!-- 快捷增减按钮 -->
            <div class="quick-deltas">
              <button
                v-for="n in [-50, -10, -1, 1, 10, 50, 100]"
                :key="n"
                type="button"
                class="quick-delta-btn tabular-nums"
                :class="n > 0 ? 'is-plus' : 'is-minus'"
                @click="addDelta(n)"
              >
                {{ n > 0 ? `+${n}` : n }}
              </button>
              <button
                type="button"
                class="quick-delta-btn"
                @click="formData.delta = 0"
              >
                {{ $t("pages.mall.stockAdjust.clear") }}
              </button>
            </div>

            <div class="form-tip" :class="{ 'is-error': expectedStock < 0 }">
              {{
                expectedStock < 0
                  ? $t("pages.mall.stockAdjust.negativeError")
                  : $t("pages.mall.stockAdjust.deltaTip")
              }}
            </div>
          </ElFormItem>

          <ElFormItem :label="$t('pages.mall.stockAdjust.remark')" prop="remark">
            <ElInput
              v-model="formData.remark"
              type="textarea"
              :rows="3"
              :maxlength="200"
              :placeholder="$t('pages.mall.stockAdjust.remarkPlaceholder')"
              show-word-limit
            />
          </ElFormItem>
        </ElForm>
      </div>
    </div>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="guard.requestClose(handleClose)">
          {{ $t("common.button.cancel") }}
        </ElButton>
        <ElButton
          type="primary"
          :loading="submitLoading"
          :disabled="!formData.delta || expectedStock < 0"
          @click="handleSubmit"
        >
          {{
            formData.delta > 0
              ? $t("pages.mall.stockAdjust.confirmInbound", { delta: formData.delta })
              : formData.delta < 0
                ? $t("pages.mall.stockAdjust.confirmOutbound", { delta: formData.delta })
                : $t("common.button.confirm")
          }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, watch } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";

import { useAdjustSkuStock } from "@/api/composables";
import { $t } from "@/core/i18n";
import { DRAWER_WIDTH } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: adjustStock } = useAdjustSkuStock();

const visible = ref(false);
const submitLoading = ref(false);
const formRef = ref<FormInstance>();

const formData = reactive<{
  skuId: number | undefined;
  skuCode: string;
  stockQty: number | undefined;
  delta: number;
  remark: string;
}>({
  skuId: undefined,
  skuCode: "",
  stockQty: undefined,
  delta: 0,
  remark: "",
});

const expectedStock = computed(() => Number(formData.stockQty ?? 0) + Number(formData.delta ?? 0));

const formRules = computed<FormRules>(() => ({
  delta: [
    { required: true, message: $t("common.validate.required"), trigger: "blur" },
    {
      validator: (_rule: any, value: number, callback: (err?: Error) => void) => {
        if (!value || value === 0) {
          callback(new Error($t("pages.mall.stockAdjust.deltaZero")));
        } else if (Number(formData.stockQty ?? 0) + Number(value) < 0) {
          callback(new Error($t("pages.mall.stockAdjust.negativeRuleError")));
        } else {
          callback();
        }
      },
      trigger: "change",
    },
  ],
}));

const title = computed(() => $t("pages.mall.stockAdjust.title"));

const guard = useDrawerCloseGuard(() => ({ ...formData }));

function addDelta(n: number) {
  formData.delta = Number(formData.delta ?? 0) + n;
}

function open(row?: any) {
  if (!row) return;
  visible.value = true;
  formData.skuId = row.id;
  formData.skuCode = row.skuCode ?? "";
  formData.stockQty = row.stockQty ?? 0;
  formData.delta = 0;
  formData.remark = "";

  guard.syncBaseline();
}

function handleClose() {
  visible.value = false;
  resetForm();
}

function resetForm() {
  formData.skuId = undefined;
  formData.skuCode = "";
  formData.stockQty = undefined;
  formData.delta = 0;
  formData.remark = "";
  formRef.value?.clearValidate();
}

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    await adjustStock({
      id: formData.skuId!,
      values: { delta: formData.delta, remark: formData.remark },
    });
    ElMessage.success($t("common.notification.updateSuccess"));

    emit("success");
    handleClose();
  } catch (error) {
    if (error !== false) {
      ElMessage.error($t("common.notification.updateFailed"));
    }
  } finally {
    submitLoading.value = false;
  }
}

watch(visible, (val) => {
  if (!val) resetForm();
});

defineExpose({
  open,
});
</script>

<style lang="scss" scoped>
.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.sku-pill {
  padding: 2px 7px;
  border-radius: 4px;
  font-size: 11.5px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-light);

  html.dark & {
    background: #161f30;
  }
}

.stock-preview-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.stock-stat {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 12px;
  border-radius: 8px;
  background: var(--el-fill-color-blank);
  border: 1px solid var(--el-border-color-lighter);

  html.dark & {
    background: #161f30;
    border-color: #243247;
  }

  &__label {
    font-size: 11.5px;
    color: var(--el-text-color-secondary);
  }

  &__val {
    font-size: 18px;
    font-weight: 700;
    color: var(--el-text-color-primary);

    &.is-success {
      color: #4ade80;
    }

    &.is-warning {
      color: #fbbf24;
    }

    &.is-danger {
      color: #fb7185;
    }
  }
}

.drawer-form {
  :deep(.el-form-item:last-child) {
    margin-bottom: 0;
  }

  :deep(.el-form-item__label) {
    font-size: 12.5px;
    font-weight: 500;
    color: var(--el-text-color-regular);
    padding-bottom: 6px;
  }
}

.quick-deltas {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}

.quick-delta-btn {
  padding: 3px 9px;
  border-radius: 6px;
  border: 1px solid var(--el-border-color-lighter);
  background: transparent;
  font-size: 12px;
  font-weight: 500;
  color: var(--el-text-color-regular);
  cursor: pointer;
  transition: all 0.15s ease;

  html.dark & {
    border-color: #243247;
  }

  &:hover {
    border-color: var(--el-color-primary-light-5);
    background: rgba(59, 130, 246, 0.08);
  }

  &.is-plus {
    color: #4ade80;
  }

  &.is-minus {
    color: #fbbf24;
  }
}

.form-tip {
  width: 100%;
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--el-text-color-secondary);

  &.is-error {
    color: #fb7185;
  }
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
