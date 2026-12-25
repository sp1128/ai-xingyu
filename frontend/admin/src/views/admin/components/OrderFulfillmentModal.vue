<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plus, X } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import type { AdminOrder } from '@/api/types'
import CopyButton from '@/components/CopyButton.vue'
import ManualSubmission from '@/components/admin/ManualSubmission.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { notifySuccess } from '@/utils/notify'
import { getLocalizedText } from '@/utils/format'
import { formatSkuDisplayLabel } from '@/utils/sku'

const props = defineProps<{
  modelValue: boolean
  order: AdminOrder | null
  siteCurrency: string
  parentId?: number | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success', parentId?: number | null): void
}>()

const { t, locale } = useI18n()

const detailLoading = ref(false)
const detailError = ref('')
const selectedOrder = ref<AdminOrder | null>(null)
const fulfillmentSubmitting = ref(false)
const fulfillmentError = ref('')
const fulfillmentForm = reactive({
  note: '',
  entries: [] as Array<{ key: string; value: string }>,
})

const createEmptyDeliveryEntry = () => ({ key: '', value: '' })

const addDeliveryEntry = () => {
  fulfillmentForm.entries.push(createEmptyDeliveryEntry())
}

const removeDeliveryEntry = (index: number) => {
  fulfillmentForm.entries.splice(index, 1)
}

// 卡密类商品每单回复基本相同，一键填入后仍可修改
const fillQuickNote = () => {
  fulfillmentForm.note = t('admin.orders.fulfillmentQuickNote')
}

const buildDeliveryDataPayload = () => {
  const note = String(fulfillmentForm.note || '').trim()
  const entries = fulfillmentForm.entries
    .map((item) => ({
      key: String(item.key || '').trim(),
      value: String(item.value || '').trim(),
    }))
    .filter((item) => item.key || item.value)

  const payload: Record<string, unknown> = {}
  if (note) {
    payload.note = note
  }
  if (entries.length) {
    payload.entries = entries
  }
  return payload
}

const hasFulfillmentSubmitData = () => {
  const data = buildDeliveryDataPayload()
  return Object.keys(data).length > 0
}

const resetFulfillmentForm = () => {
  fulfillmentForm.note = ''
  fulfillmentForm.entries = []
  fulfillmentError.value = ''
}

const fetchOrderDetail = async (orderId: number) => {
  detailLoading.value = true
  detailError.value = ''
  selectedOrder.value = null
  try {
    const response = await adminAPI.getOrder(orderId)
    selectedOrder.value = response.data.data
  } catch (err: any) {
    detailError.value = err?.message || t('admin.orders.detailFetchFailed')
  } finally {
    detailLoading.value = false
  }
}

const submitFulfillment = async () => {
  if (!selectedOrder.value) return
  fulfillmentError.value = ''
  if (!hasFulfillmentSubmitData()) {
    fulfillmentError.value = t('admin.orders.fulfillmentSubmitRequired')
    return
  }
  fulfillmentSubmitting.value = true
  try {
    await adminAPI.createFulfillment({
      order_id: Number(selectedOrder.value.id),
      delivery_data: buildDeliveryDataPayload(),
    })
    notifySuccess(t('admin.orders.fulfillmentSuccess'))
    emit('success', props.parentId)
  } catch (err: any) {
    fulfillmentError.value = err?.message || t('admin.orders.fulfillmentFailed')
  } finally {
    fulfillmentSubmitting.value = false
  }
}

const handleClose = () => {
  emit('update:modelValue', false)
  selectedOrder.value = null
  detailError.value = ''
  resetFulfillmentForm()
}

// Watch for the order prop to trigger detail fetch
watch(
  () => props.order,
  (newOrder) => {
    if (newOrder && props.modelValue) {
      resetFulfillmentForm()
      fetchOrderDetail(newOrder.id)
    }
  }
)

watch(
  () => props.modelValue,
  (open) => {
    if (open && props.order) {
      resetFulfillmentForm()
      fetchOrderDetail(props.order.id)
    }
    if (!open) {
      handleClose()
    }
  }
)
</script>

<template>
  <Dialog :open="modelValue" @update:open="(value) => { if (!value) handleClose() }">
    <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-xl p-4 sm:p-6">
      <DialogHeader class="text-left">
        <DialogTitle>{{ t('admin.orders.fulfillmentModalTitle') }}</DialogTitle>
      </DialogHeader>
      <div v-if="detailLoading" class="h-24 animate-pulse rounded-lg bg-muted"></div>
      <div v-else-if="detailError" class="rounded-lg border border-destructive/30 bg-destructive/10 p-3 text-sm text-destructive">
        {{ detailError }}
      </div>
      <form v-else-if="selectedOrder" class="space-y-5" @submit.prevent="submitFulfillment">
        <div class="space-y-3 rounded-lg bg-secondary/70 p-4">
          <div v-for="item in selectedOrder.items || []" :key="item.id" class="space-y-1">
            <div class="font-medium">
              {{ getLocalizedText(item.title) }}
              <span class="font-normal text-muted-foreground">{{ formatSkuDisplayLabel(item.sku_snapshot, locale) }} ×{{ item.quantity }}</span>
            </div>
            <ManualSubmission :item="item" />
          </div>
          <div class="flex flex-wrap items-center gap-x-1 text-xs text-muted-foreground">
            <span class="break-all font-mono">{{ selectedOrder.order_no }}</span>
            <CopyButton :value="selectedOrder.order_no" />
          </div>
        </div>

        <div class="space-y-2">
          <div class="flex items-center justify-between gap-2">
            <Label for="fulfillment-note">{{ t('admin.orders.fulfillmentNote') }}</Label>
            <Button type="button" size="xs" variant="ghost" class="text-xs text-primary" @click="fillQuickNote">
              {{ t('admin.orders.fulfillmentQuickNoteAction') }}
            </Button>
          </div>
          <Textarea
            id="fulfillment-note"
            v-model="fulfillmentForm.note"
            rows="5"
            :placeholder="t('admin.orders.fulfillmentNotePlaceholder')"
          />
          <p class="text-xs text-muted-foreground">{{ t('admin.orders.fulfillmentNoteHint') }}</p>
        </div>

        <div class="space-y-2">
          <div v-for="(entry, entryIndex) in fulfillmentForm.entries" :key="entryIndex" class="flex items-center gap-2">
            <Input v-model="entry.key" class="w-2/5" :placeholder="t('admin.orders.fulfillmentDeliveryKeyPlaceholder')" />
            <Input v-model="entry.value" class="flex-1" :placeholder="t('admin.orders.fulfillmentDeliveryValuePlaceholder')" />
            <Button type="button" size="icon-sm" variant="ghost" :aria-label="t('admin.common.delete')" @click="removeDeliveryEntry(entryIndex)">
              <X />
            </Button>
          </div>
          <Button type="button" size="sm" variant="outline" @click="addDeliveryEntry">
            <Plus />
            {{ t('admin.orders.fulfillmentAddDeliveryField') }}
          </Button>
        </div>

        <div v-if="fulfillmentError" class="rounded-lg border border-destructive/30 bg-destructive/10 p-3 text-sm text-destructive">
          {{ fulfillmentError }}
        </div>

        <div class="flex justify-end gap-2 border-t border-border pt-4">
          <Button type="button" variant="outline" @click="handleClose">{{ t('admin.common.cancel') }}</Button>
          <Button type="submit" :disabled="fulfillmentSubmitting">
            {{ fulfillmentSubmitting ? t('admin.orders.fulfillmentSubmitting') : t('admin.orders.fulfillmentSubmit') }}
          </Button>
        </div>
      </form>
    </DialogScrollContent>
  </Dialog>
</template>
