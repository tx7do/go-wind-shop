<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH } }"
    :close-guard="guard.allowClose"
  >
    <ElForm
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form space-y-4"
    >
      <!-- 卡片 1：发票基础信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
        >
          {{ $t("pages.trade.invoice.sectionInfo") }}
        </div>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="$t('pages.mall.invoice.orderId')" prop="orderId">
            <ElInputNumber v-model="formData.orderId" :min="0" style="width: 100%" />
          </ElFormItem>

          <ElFormItem :label="$t('pages.mall.invoice.userId')" prop="userId">
            <ElInputNumber v-model="formData.userId" :min="0" style="width: 100%" />
          </ElFormItem>
        </div>

        <ElFormItem :label="$t('pages.mall.invoice.invoiceNumber')" prop="invoiceNumber">
          <ElInput v-model="formData.invoiceNumber" :placeholder="$t('pages.trade.invoice.invoiceNumberPlaceholder')" clearable />
        </ElFormItem>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="$t('pages.mall.invoice.invoiceType')" prop="invoiceType">
            <ElSelect v-model="formData.invoiceType" style="width: 100%">
              <ElOption :label="$t('pages.mall.invoice.typeLabel.VAT_GENERAL')" value="VAT_GENERAL" />
              <ElOption :label="$t('pages.mall.invoice.typeLabel.VAT_SPECIAL')" value="VAT_SPECIAL" />
              <ElOption :label="$t('pages.mall.invoice.typeLabel.ELECTRONIC')" value="ELECTRONIC" />
            </ElSelect>
          </ElFormItem>

          <ElFormItem :label="$t('pages.trade.invoice.amountYuan')" prop="amountYuan">
            <ElInputNumber
              v-model="formData.amountYuan"
              :min="0"
              :precision="2"
              style="width: 100%"
            />
          </ElFormItem>
        </div>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="$t('pages.mall.invoice.status')" prop="status">
            <ElSelect v-model="formData.status" style="width: 100%">
              <ElOption :label="$t('pages.mall.invoice.statusLabel.PENDING')" value="PENDING" />
              <ElOption :label="$t('pages.mall.invoice.statusLabel.ISSUED')" value="ISSUED" />
              <ElOption :label="$t('pages.mall.invoice.statusLabel.CANCELLED')" value="CANCELLED" />
            </ElSelect>
          </ElFormItem>

          <ElFormItem :label="$t('pages.mall.invoice.currency')" prop="currency">
            <ElSelect v-model="formData.currency" style="width: 100%">
              <ElOption label="CNY (¥)" value="CNY" />
              <ElOption label="USD ($)" value="USD" />
              <ElOption label="EUR (€)" value="EUR" />
            </ElSelect>
          </ElFormItem>
        </div>
      </div>

      <!-- 卡片 2：购方抬头信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
        >
          {{ $t("pages.trade.invoice.sectionBuyer") }}
        </div>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="$t('pages.mall.invoice.buyerName')" prop="buyerName">
            <ElInput v-model="formData.buyerName" :placeholder="$t('pages.trade.invoice.buyerNamePlaceholder')" clearable />
          </ElFormItem>

          <ElFormItem :label="$t('pages.mall.invoice.buyerPhone')" prop="buyerPhone">
            <ElInput v-model="formData.buyerPhone" :placeholder="$t('pages.trade.invoice.buyerPhonePlaceholder')" clearable />
          </ElFormItem>
        </div>

        <ElFormItem :label="$t('pages.mall.invoice.buyerTaxId')" prop="buyerTaxId">
          <ElInput v-model="formData.buyerTaxId" :placeholder="$t('pages.trade.invoice.buyerTaxIdPlaceholder')" clearable />
        </ElFormItem>

        <ElFormItem :label="$t('pages.mall.invoice.buyerAddress')" prop="buyerAddress">
          <ElInput v-model="formData.buyerAddress" :placeholder="$t('pages.trade.invoice.buyerAddressPlaceholder')" clearable />
        </ElFormItem>
      </div>
    </ElForm>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="guard.requestClose(handleClose)">
          {{ $t("common.button.cancel") }}
        </ElButton>
        <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ isCreate ? $t("pages.trade.invoice.createButton") : $t("pages.trade.common.saveChanges") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, watch } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";

import { useCreateInvoice, useUpdateInvoice, fetchGetInvoice } from "@/api/composables";
import { $t } from "@/core/i18n";
import { DRAWER_WIDTH } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createInvoice } = useCreateInvoice();
const { mutateAsync: updateInvoice } = useUpdateInvoice();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<number>();
const formRef = ref<FormInstance>();

const formData = reactive<{
  orderId: number;
  userId: number;
  invoiceNumber: string;
  invoiceType: string;
  status: string;
  buyerName: string;
  buyerTaxId: string;
  buyerAddress: string;
  buyerPhone: string;
  amountYuan: number;
  currency: string;
}>({
  orderId: 0,
  userId: 0,
  invoiceNumber: "",
  invoiceType: "VAT_GENERAL",
  status: "PENDING",
  buyerName: "",
  buyerTaxId: "",
  buyerAddress: "",
  buyerPhone: "",
  amountYuan: 0,
  currency: "CNY",
});

const formRules = computed<FormRules>(() => ({
  invoiceNumber: [{ required: true, message: $t("pages.trade.invoice.invoiceNumberRequired"), trigger: "blur" }],
  invoiceType: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
  status: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
  currency: [{ required: true, message: $t("common.validate.required"), trigger: "change" }],
}));

const title = computed(() =>
  isCreate.value ? $t("pages.mall.invoice.button.create") : $t("pages.mall.invoice.button.update")
);

const guard = useDrawerCloseGuard(() => ({ ...formData }));

function open(row?: any) {
  visible.value = true;

  if (row) {
    isCreate.value = false;
    currentId.value = row.id;
    fetchGetInvoice({ id: row.id })
      .then((resp: any) => {
        Object.assign(formData, {
          orderId: Number(resp.orderId ?? 0),
          userId: Number(resp.userId ?? 0),
          invoiceNumber: resp.invoiceNumber ?? "",
          invoiceType: resp.invoiceType || "VAT_GENERAL",
          status: resp.status || "PENDING",
          buyerName: resp.buyerName ?? "",
          buyerTaxId: resp.buyerTaxId ?? "",
          buyerAddress: resp.buyerAddress ?? "",
          buyerPhone: resp.buyerPhone ?? "",
          amountYuan: Number(resp.amount ?? 0) / 100,
          currency: resp.currency || "CNY",
        });
        guard.syncBaseline();
      })
      .catch(() => {
        ElMessage.error($t("common.message.error"));
      });
  } else {
    isCreate.value = true;
    currentId.value = undefined;
    resetForm();
  }

  guard.syncBaseline();
}

function handleClose() {
  visible.value = false;
  resetForm();
}

function resetForm() {
  formData.orderId = 0;
  formData.userId = 0;
  formData.invoiceNumber = "";
  formData.invoiceType = "VAT_GENERAL";
  formData.status = "PENDING";
  formData.buyerName = "";
  formData.buyerTaxId = "";
  formData.buyerAddress = "";
  formData.buyerPhone = "";
  formData.amountYuan = 0;
  formData.currency = "CNY";
  formRef.value?.clearValidate();
}

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    const { amountYuan, ...rest } = formData;
    const values = {
      ...rest,
      amount: Math.round(Number(amountYuan ?? 0) * 100),
    };

    if (isCreate.value) {
      await createInvoice(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateInvoice({ id: currentId.value!, values });
      ElMessage.success($t("common.notification.updateSuccess"));
    }

    emit("success");
    handleClose();
  } catch (error) {
    if (error !== false) {
      ElMessage.error(
        isCreate.value
          ? $t("common.notification.createFailed")
          : $t("common.notification.updateFailed")
      );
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

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
