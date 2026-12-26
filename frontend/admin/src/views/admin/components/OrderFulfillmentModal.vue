<script setup lang="ts">
import { nextTick, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { CircleCheck, Plus, X } from 'lucide-vue-next'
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
import { buildDeliveryData, hasDeliveryContent, isRedeemUrlValid, loadRedeemUrl, saveRedeemUrl, type DeliveryForm } from '@/utils/delivery'
import { deliverableOrders, ORDER_TODO_STATUS } from '@/utils/orderActions'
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
const fulfillmentForm = reactive<DeliveryForm>({ cardKey: '', redeemUrl: '', note: '', entries: [] })
const cardKeyRef = ref<InstanceType<typeof Textarea> | null>(null)

// 发完一单后留在窗口里，可以直接接着发下一单
const delivered = ref(false)
const nextOrder = ref<AdminOrder | null>(null)
const productId = () => selectedOrder.value?.items?.[0]?.product_id

const createEmptyDeliveryEntry = () => ({ key: '', value: '' })

const addDeliveryEntry = () => {
  fulfillmentForm.entries.push(createEmptyDeliveryEntry())
}

const removeDeliveryEntry = (index: number) => {
  fulfillmentForm.entries.splice(index, 1)
}

const resetFulfillmentForm = () => {
  fulfillmentForm.cardKey = ''
  fulfillmentForm.redeemUrl = ''
  fulfillmentForm.note = ''
  delivered.value = false
  nextOrder.value = null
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
    fulfillmentForm.redeemUrl = loadRedeemUrl(productId())
    await nextTick()
  } catch (err: any) {
    detailError.value = err?.message || t('admin.orders.detailFetchFailed')
  } finally {
    detailLoading.value = false
  }
  await nextTick()
  cardKeyRef.value?.$el?.focus?.()
}

// 先付款的先发；一单多件要逐件交付的留给订单详情处理
const loadNextOrder = async () => {
  try {
    const response = await adminAPI.getOrders({ status: ORDER_TODO_STATUS, sort_by: 'created_at', sort_order: 'asc', page: 1, page_size: 20 })
    const targets = (response.data.data || []).map(deliverableOrders).find((list: AdminOrder[]) => list.length === 1)
    nextOrder.value = targets?.[0] ?? null
  } catch {
    nextOrder.value = null
  }
}

const openNextOrder = () => {
  const next = nextOrder.value
  if (!next) return
  resetFulfillmentForm()
  void fetchOrderDetail(next.id)
}

const submitFulfillment = async () => {
  if (!selectedOrder.value) return
  fulfillmentError.value = ''
  if (!hasDeliveryContent(fulfillmentForm)) {
    fulfillmentError.value = t('admin.orders.fulfillmentSubmitRequired')
    return
  }
  if (!isRedeemUrlValid(fulfillmentForm.redeemUrl)) {
    fulfillmentError.value = t('admin.orders.redeemUrlInvalid')
    return
  }
  fulfillmentSubmitting.value = true
  try {
    await adminAPI.createFulfillment({
      order_id: Number(selectedOrder.value.id),
      delivery_data: buildDeliveryData(fulfillmentForm, {
        cardKey: t('admin.orders.cardKeyLabel'),
        redeemUrl: t('admin.orders.redeemUrlLabel'),
      }),
    })
    saveRedeemUrl(productId(), fulfillmentForm.redeemUrl)
    emit('success', props.parentId)
    if (props.parentId) {
      // 从订单详情进来的，父组件会回到详情继续处理其余商品
      notifySuccess(t('admin.orders.fulfillmentSuccess'))
      return
    }
    delivered.value = true
    void loadNextOrder()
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
      <div v-else-if="delivered" class="space-y-5 py-4 text-center">
        <CircleCheck class="mx-auto h-10 w-10 text-emerald-600" />
        <div class="space-y-1">
          <p class="font-medium">{{ t('admin.orders.fulfillmentSuccess') }}</p>
          <p class="text-sm text-muted-foreground">{{ nextOrder ? t('admin.orders.hasNextOrder') : t('admin.orders.noNextOrder') }}</p>
        </div>
        <div class="flex flex-col-reverse justify-center gap-2 sm:flex-row">
          <Button variant="outline" @click="handleClose">{{ t('admin.common.close') }}</Button>
          <Button v-if="nextOrder" @click="openNextOrder">{{ t('admin.orders.deliverNext') }}</Button>
        </div>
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
          <Label for="fulfillment-card-key">{{ t('admin.orders.cardKeyLabel') }}</Label>
          <Textarea id="fulfillment-card-key" ref="cardKeyRef" v-model="fulfillmentForm.cardKey" rows="2" class="font-mono" autocomplete="off" spellcheck="false" :placeholder="t('admin.orders.cardKeyPlaceholder')" />
        </div>

        <div class="space-y-2">
          <Label for="fulfillment-redeem-url">{{ t('admin.orders.redeemUrlLabel') }}</Label>
          <Input id="fulfillment-redeem-url" v-model="fulfillmentForm.redeemUrl" inputmode="url" autocomplete="off" placeholder="https://" />
          <p class="text-xs text-muted-foreground">{{ t('admin.orders.redeemUrlHint') }}</p>
        </div>

        <div class="space-y-2">
          <Label for="fulfillment-note">{{ t('admin.orders.fulfillmentNote') }}</Label>
          <Textarea id="fulfillment-note" v-model="fulfillmentForm.note" rows="2" :placeholder="t('admin.orders.fulfillmentNotePlaceholder')" />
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
