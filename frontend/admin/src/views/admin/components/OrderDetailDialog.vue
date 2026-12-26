<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronDown } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import type { AdminOrder, AdminOrderItem, AdminFulfillment, AdminProcurementOrder, AdminPayment } from '@/api/types'
import CopyButton from '@/components/CopyButton.vue'
import ManualSubmission from '@/components/admin/ManualSubmission.vue'
import OrderMoreMenu from '@/components/admin/OrderMoreMenu.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Checkbox } from '@/components/ui/checkbox'
import { useOrderActions } from '@/composables/useOrderActions'
import { canCompleteOrder, deliverableOrders } from '@/utils/orderActions'
import {
  extractPaymentIPCheck,
  orderStatusClass,
  orderStatusLabel,
  paymentExceptionLabel as paymentExceptionLabelMap,
  paymentIPCheckReasonLabel as paymentIPCheckReasonLabelMap,
  paymentStatusClass as paymentStatusClassMap,
  paymentStatusLabel as paymentStatusLabelMap,
} from '@/utils/status'
import {
  fulfillmentStatusLabel as fulfillmentStatusLabelMap,
  fulfillmentTypeLabel as fulfillmentTypeLabelMap,
} from '@/utils/fulfillment'
import { formatDate, formatMoney, formatShortDate, getLocalizedText, hasPositiveAmount } from '@/utils/format'
import { providerTypeLabel as providerTypeLabelMap, paymentChannelTypeLabel as paymentChannelTypeLabelMap, formatFeeRate } from '@/utils/paymentChannelDisplay'
import { resolveSkuCodeFromSnapshot, resolveSkuSpecFromSnapshot } from '@/utils/sku'
import { adminUrl } from '@/utils/adminBase'
import { confirmAction } from '@/utils/confirm'
import { buildItemRefundAllocation, calcItemProfit, toNumber } from '@/utils/orderProfit'

const props = defineProps<{
  modelValue: boolean
  order: AdminOrder | null
  siteCurrency: string
  maxRefundDays: number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'refresh'): void
  (e: 'openFulfillment', order: AdminOrder, parentId?: number): void
}>()

const { t, locale } = useI18n()

const detailLoading = ref(false)
const detailError = ref('')
const selectedOrder = ref<AdminOrder | null>(null)
const procurementOrder = ref<AdminProcurementOrder | null | undefined>(null)

const refundSubmitting = ref(false)
const refundError = ref('')
const refundSuccess = ref('')
const refundOpen = ref(false)
const refundTab = ref<'manual' | 'wallet'>('wallet')
const refundForm = reactive({
  amount: '',
  remark: '',
})
const manualRefundSubmitting = ref(false)
const manualRefundError = ref('')
const manualRefundSuccess = ref('')
const manualRefundForm = reactive({
  amount: '',
  reason: '',
  paymentFeeRefunded: true,
})
const manualConfirmSubmitting = ref(false)
const manualConfirmError = ref('')
const manualConfirmSuccess = ref('')
const manualConfirmForm = reactive({
  providerRef: '',
  remark: '',
})
// 管理员必须明确选择要确认的那一条支付记录，不再默认取最新一条。
const manualConfirmPaymentId = ref<number | null>(null)


const userDetailLink = (userId: number) => adminUrl(`/users/${userId}`)
const productLink = (productId: number) => adminUrl(`/products?product_id=${productId}`)
const couponCodeLink = (code: string) => adminUrl(`/coupons?code=${encodeURIComponent(code)}`)
const promotionLink = (promotionId: number) => adminUrl(`/promotions?id=${promotionId}`)
const paymentLink = (paymentId: number) => adminUrl(`/payments?payment_id=${paymentId}`)

const statusLabel = (status: string) => orderStatusLabel(t, status)
const statusClass = (status: string) => orderStatusClass(status)
const fulfillmentTypeLabel = (type: string) => fulfillmentTypeLabelMap(t, type, 'admin.orders')
const fulfillmentStatusLabel = (status: string) => fulfillmentStatusLabelMap(t, status, 'admin.orders')
const paymentStatusLabel = (status: string) => paymentStatusLabelMap(t, status)
const paymentStatusClass = (status: string) => paymentStatusClassMap(status)

const providerTypeLabel = (value?: string) => providerTypeLabelMap(t, value)
const paymentChannelTypeLabel = (payment: AdminPayment) => paymentChannelTypeLabelMap(t, payment)

// 退款分摊按订单缓存；父订单的分摊同时覆盖其子订单项（按 item.id 查）。
const refundAllocationCache = new WeakMap<AdminOrder, Map<number, number>>()

const refundAllocationOf = (order: AdminOrder) => {
  let allocation = refundAllocationCache.get(order)
  if (!allocation) {
    allocation = buildItemRefundAllocation(order)
    refundAllocationCache.set(order, allocation)
  }
  return allocation
}

const itemRefundAmount = (order: AdminOrder | null, item: AdminOrderItem) => {
  if (!order) return 0
  return refundAllocationOf(order).get(item.id) || 0
}

const itemProfit = (order: AdminOrder | null, item: AdminOrderItem) => {
  if (!order) return 0
  return calcItemProfit(order, item, refundAllocationOf(order), order.refund_reverses_cost === true)
}

const orderPaymentFee = (order: AdminOrder | null) => {
  if (!order?.payments?.length) return 0
  const fee = order.payments.reduce((sum, payment) => {
    if (payment.status !== 'success' || payment.fee_policy !== 'merchant_absorbed') return sum
    return sum + Math.max(toNumber(payment.fee_amount), 0)
  }, 0)
  return Number(fee.toFixed(2))
}

const orderProfit = (order: AdminOrder | null) => {
  if (!order?.items?.length) return 0
  const itemTotal = order.items.reduce((sum, item) => sum + itemProfit(order, item), 0)
  return Number((itemTotal - orderPaymentFee(order)).toFixed(2))
}

const hasWalletPayment = (order: AdminOrder) => hasPositiveAmount(order?.wallet_paid_amount)
const hasOnlinePayment = (order: AdminOrder) => hasPositiveAmount(order?.online_paid_amount)
const formatDiscountMoney = (amount?: string | number, currency?: string) => {
  return hasPositiveAmount(amount) ? `-${formatMoney(amount, currency)}` : formatMoney(amount, currency)
}

const positiveAmountValue = (amount?: string | number) => {
  const value = Number(amount)
  return Number.isFinite(value) && value > 0 ? value : 0
}

const itemPaidAmount = (item: AdminOrderItem) => {
  const paid = positiveAmountValue(item.total_price) - positiveAmountValue(item.coupon_discount_amount)
  return Number(Math.max(0, paid).toFixed(2))
}

const formatItemPaidAmount = (item: AdminOrderItem, currency?: string) => {
  return formatMoney(itemPaidAmount(item).toFixed(2), currency)
}

const orderPaymentMethodLabel = (order: AdminOrder) => {
  if (hasWalletPayment(order) && hasOnlinePayment(order)) {
    return t('admin.orders.paymentMethodMixed')
  }
  if (hasWalletPayment(order)) {
    return t('admin.orders.paymentMethodWalletOnly')
  }
  if (hasOnlinePayment(order)) {
    return t('admin.orders.paymentMethodOnlineOnly')
  }
  return t('admin.orders.paymentMethodUnknown')
}

// 交付以子订单为单位；没有子订单时订单本身就是唯一的交付单元。
const orderUnits = computed(() => {
  const order = selectedOrder.value
  if (!order) return []
  return order.children?.length ? order.children : [order]
})
const isMultiUnit = computed(() => orderUnits.value.length > 1)
const deliverable = computed(() => deliverableOrders(selectedOrder.value))
const isDeliverableUnit = (unit: AdminOrder) => deliverable.value.some((item) => item.id === unit.id)

// 单规格商品没有可读的规格名，不显示占位文案
const itemSkuText = (item: AdminOrderItem) => {
  const spec = resolveSkuSpecFromSnapshot(item.sku_snapshot, locale.value)
  const code = resolveSkuCodeFromSnapshot(item.sku_snapshot, { defaultLabel: '' })
  return [spec, code].filter(Boolean).join(' · ')
}

const fulfillmentDeliveryLines = (fulfillment: AdminFulfillment & Record<string, unknown>) => {
  const lines: string[] = []
  const logistics = (fulfillment?.delivery_data || fulfillment?.logistics) as Record<string, unknown> | undefined
  if (logistics && typeof logistics === 'object') {
    const note = String(logistics.note || '').trim()
    if (note) {
      lines.push(note)
    }
    const entries = Array.isArray(logistics.entries) ? logistics.entries : []
    entries.forEach((item: Record<string, unknown>) => {
      const key = String(item?.key || '').trim()
      const value = String(item?.value || '').trim()
      if (!key && !value) {
        return
      }
      if (!key) {
        lines.push(value)
      } else if (!value) {
        lines.push(key)
      } else {
        lines.push(`${key}: ${value}`)
      }
    })

    Object.entries(logistics).forEach(([key, value]) => {
      if (key === 'note' || key === 'entries') return
      const text = String(value ?? '').trim()
      if (!text) return
      lines.push(`${key}: ${text}`)
    })
  }
  return lines
}

const fulfillmentDownloading = ref(false)

const isFulfillmentTruncated = (fulfillment: any) => {
  return fulfillment?.payload_line_count > 100
}

const handleDownloadFulfillment = async (orderId: number, orderNo: string) => {
  if (fulfillmentDownloading.value) return
  fulfillmentDownloading.value = true
  try {
    const res = await adminAPI.downloadFulfillment(orderId)
    const blob = new Blob([res.data], { type: 'text/plain; charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `fulfillment-${orderNo}.txt`
    a.click()
    URL.revokeObjectURL(url)
  } catch {} finally {
    fulfillmentDownloading.value = false
  }
}

const isPaidOrder = (order: AdminOrder | null) => {
  if (!order) return false
  return Boolean(order.paid_at)
}

const normalizedMaxRefundDays = () => {
  const parsed = Number(props.maxRefundDays)
  if (!Number.isFinite(parsed)) return 30
  const normalized = Math.trunc(parsed)
  if (normalized < 0) return 30
  if (normalized > 3650) return 3650
  return normalized
}

const isOrderRefundWindowExpired = (order: AdminOrder | null) => {
  if (!order || !isPaidOrder(order)) return false
  if (normalizedMaxRefundDays() === 0) return false
  const baseAtRaw = order.paid_at || order.created_at
  if (!baseAtRaw) return false
  const baseAtMs = Date.parse(baseAtRaw)
  if (Number.isNaN(baseAtMs)) return false
  const nowMs = Date.now()
  if (!Number.isFinite(nowMs) || nowMs <= baseAtMs) return false
  const diffDays = (nowMs - baseAtMs) / (1000 * 60 * 60 * 24)
  return diffDays > normalizedMaxRefundDays()
}

const refundableAmountValue = (order: AdminOrder | null) => {
  if (!order) return 0
  if (!isPaidOrder(order)) return 0
  const total = toNumber(order.total_amount)
  const refunded = toNumber(order.refunded_amount)
  const value = total - refunded
  if (!Number.isFinite(value)) return 0
  return Number(Math.max(value, 0).toFixed(2))
}

const refundableAmountDisplay = (order: AdminOrder | null) => formatMoney(refundableAmountValue(order).toFixed(2), order?.currency)

const canRefundToWallet = (order: AdminOrder | null) => {
  if (!order) return false
  if (!order.user_id) return false
  if (!isPaidOrder(order)) return false
  if (isOrderRefundWindowExpired(order)) return false
  return refundableAmountValue(order) > 0
}

const canManualRefund = (order: AdminOrder | null) => {
  if (!order) return false
  if (!isPaidOrder(order)) return false
  if (isOrderRefundWindowExpired(order)) return false
  return refundableAmountValue(order) > 0
}

const shouldShowRefundCard = (order: AdminOrder | null) => {
  if (!order) return false
  if (!isPaidOrder(order)) return false
  if (order.status === 'canceled') return false
  if (isOrderRefundWindowExpired(order)) return false
  return true
}

const canSelectWalletRefundTab = (order: AdminOrder | null) => Boolean(order?.user_id)

const defaultRefundTab = (order: AdminOrder | null): 'manual' | 'wallet' => (canSelectWalletRefundTab(order) ? 'wallet' : 'manual')

const ensureRefundTabAvailable = (order: AdminOrder | null) => {
  refundTab.value = defaultRefundTab(order)
}

const resetRefundForm = () => {
  refundOpen.value = false
  refundForm.amount = ''
  refundForm.remark = ''
  refundError.value = ''
  refundSuccess.value = ''
}

const resetManualRefundForm = () => {
  manualRefundForm.amount = ''
  manualRefundForm.reason = ''
  manualRefundForm.paymentFeeRefunded = true
  manualRefundError.value = ''
  manualRefundSuccess.value = ''
}

const resetManualConfirmForm = () => {
  manualConfirmForm.providerRef = ''
  manualConfirmForm.remark = ''
  manualConfirmPaymentId.value = null
  manualConfirmError.value = ''
  manualConfirmSuccess.value = ''
}

const paymentExceptionLabel = (code?: string) => paymentExceptionLabelMap(t, code)
const paymentIPCheck = (payment: AdminPayment) => extractPaymentIPCheck(payment)
const paymentIPCheckReason = (payment: AdminPayment) => paymentIPCheckReasonLabelMap(t, paymentIPCheck(payment))

// 欠付款项已转入用户余额，不能再拿来确认履约（后端同样会拒绝）。
const isManualConfirmSelectable = (payment: AdminPayment) =>
  payment.exception_code !== 'underpaid_payment_succeeded'

// 仅未支付的父订单（待支付，或已被超时取消）才允许人工确认支付。
const canManualConfirmPayment = (order: AdminOrder | null) => {
  if (!order || order.parent_id) return false
  if (order.paid_at) return false
  return order.status === 'pending_payment' || order.status === 'canceled'
}

const submitManualConfirm = async () => {
  if (!selectedOrder.value || !canManualConfirmPayment(selectedOrder.value)) return
  manualConfirmError.value = ''
  manualConfirmSuccess.value = ''
  if (!manualConfirmPaymentId.value) {
    manualConfirmError.value = t('admin.orders.manualConfirmSelectRequired')
    return
  }
  const confirmed = await confirmAction({
    title: t('admin.orders.manualConfirmTitle'),
    description: t('admin.orders.manualConfirmPrompt'),
    variant: 'destructive',
  })
  if (!confirmed) return

  manualConfirmSubmitting.value = true
  try {
    await adminAPI.manualConfirmOrderPayment(Number(selectedOrder.value.id), {
      payment_id: manualConfirmPaymentId.value,
      provider_ref: manualConfirmForm.providerRef.trim() || undefined,
      remark: manualConfirmForm.remark.trim() || undefined,
    })
    manualConfirmSuccess.value = t('admin.orders.manualConfirmSuccess')
    manualConfirmForm.providerRef = ''
    manualConfirmForm.remark = ''
    manualConfirmPaymentId.value = null
    await fetchOrderDetail(Number(selectedOrder.value.id))
    emit('refresh')
  } catch (err: any) {
    manualConfirmError.value = err?.message || t('admin.orders.manualConfirmFailed')
  } finally {
    manualConfirmSubmitting.value = false
  }
}

const fetchOrderDetail = async (orderId: number) => {
  detailLoading.value = true
  detailError.value = ''
  selectedOrder.value = null
  procurementOrder.value = null
  try {
    const response = await adminAPI.getOrder(orderId)
    selectedOrder.value = response.data.data
    ensureRefundTabAvailable(selectedOrder.value)
    try {
      const procRes = await adminAPI.getProcurementOrders({ order_no: selectedOrder.value?.order_no, page_size: 1 })
      const procList = procRes.data.data
      if (Array.isArray(procList) && procList.length > 0) {
        procurementOrder.value = procList[0]
      }
    } catch {
      // silently ignore - procurement order may not exist
    }
  } catch (err: any) {
    detailError.value = err?.message || t('admin.orders.detailFetchFailed')
  } finally {
    detailLoading.value = false
  }
}

const reloadDetail = async () => {
  emit('refresh')
  if (selectedOrder.value) await fetchOrderDetail(Number(selectedOrder.value.id))
}

const { acting, startProcessing, complete, cancel, markRefunded } = useOrderActions(reloadDetail)

const submitRefundToWallet = async () => {
  if (!selectedOrder.value) return
  refundError.value = ''
  refundSuccess.value = ''
  if (!canRefundToWallet(selectedOrder.value)) {
    refundError.value = t('admin.orders.refundNoRemaining')
    return
  }
  const amount = refundForm.amount.trim()
  const value = Number(amount)
  if (!amount || Number.isNaN(value) || value <= 0) {
    refundError.value = t('admin.orders.refundInvalidAmount')
    return
  }
  if (value > refundableAmountValue(selectedOrder.value)) {
    refundError.value = t('admin.orders.refundExceeded')
    return
  }

  refundSubmitting.value = true
  try {
    await adminAPI.refundOrderToWallet(Number(selectedOrder.value.id), {
      amount,
      remark: refundForm.remark.trim() || undefined,
    })
    refundSuccess.value = t('admin.orders.refundSuccess')
    refundForm.amount = ''
    refundForm.remark = ''
    await fetchOrderDetail(Number(selectedOrder.value.id))
    emit('refresh')
  } catch (err: any) {
    refundError.value = err?.message || t('admin.orders.refundFailed')
  } finally {
    refundSubmitting.value = false
  }
}

const submitManualRefund = async () => {
  if (!selectedOrder.value) return
  manualRefundError.value = ''
  manualRefundSuccess.value = ''
  if (!canManualRefund(selectedOrder.value)) {
    manualRefundError.value = t('admin.orders.refundNoRemaining')
    return
  }
  const amount = manualRefundForm.amount.trim()
  const value = Number(amount)
  if (!amount || Number.isNaN(value) || value <= 0) {
    manualRefundError.value = t('admin.orders.refundInvalidAmount')
    return
  }
  if (value > refundableAmountValue(selectedOrder.value)) {
    manualRefundError.value = t('admin.orders.refundExceeded')
    return
  }

  manualRefundSubmitting.value = true
  try {
    await adminAPI.manualRefundOrder(Number(selectedOrder.value.id), {
      amount,
      remark: manualRefundForm.reason.trim() || undefined,
      payment_fee_refunded: manualRefundForm.paymentFeeRefunded,
    })
    manualRefundSuccess.value = t('admin.orders.manualRefundSuccess')
    manualRefundForm.amount = ''
    manualRefundForm.reason = ''
    manualRefundForm.paymentFeeRefunded = true
    await fetchOrderDetail(Number(selectedOrder.value.id))
    emit('refresh')
  } catch (err: any) {
    manualRefundError.value = err?.message || t('admin.orders.refundFailed')
  } finally {
    manualRefundSubmitting.value = false
  }
}

const handleClose = () => {
  emit('update:modelValue', false)
  selectedOrder.value = null
  detailError.value = ''
  refundTab.value = 'wallet'
  resetRefundForm()
  resetManualRefundForm()
  resetManualConfirmForm()
}

// 还有其他待交付商品时带上父订单 ID，交付完回到详情继续处理
const handleOpenFulfillment = (order: AdminOrder) => {
  const parentId = deliverable.value.length > 1 ? selectedOrder.value?.id : undefined
  handleClose()
  emit('openFulfillment', order, parentId)
}

// Watch for the order prop to trigger detail fetch
watch(
  () => props.order,
  (newOrder) => {
    if (newOrder && props.modelValue) {
      refundTab.value = defaultRefundTab(newOrder)
      resetRefundForm()
      resetManualRefundForm()
      resetManualConfirmForm()
      fetchOrderDetail(newOrder.id)
    }
  }
)

watch(
  () => props.modelValue,
  (open) => {
    if (open && props.order) {
      refundTab.value = defaultRefundTab(props.order)
      resetRefundForm()
      resetManualRefundForm()
      resetManualConfirmForm()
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
    <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-4xl p-4 sm:p-6">
      <DialogHeader class="pr-8 text-left">
        <DialogTitle>{{ t('admin.orders.detailTitle') }}</DialogTitle>
      </DialogHeader>
      <div v-if="detailLoading" class="h-64 animate-pulse rounded-lg bg-muted"></div>
      <div v-else-if="detailError" class="rounded-lg border border-destructive/30 bg-destructive/10 p-3 text-sm text-destructive">
        {{ detailError }}
      </div>
      <div v-else-if="selectedOrder" class="space-y-5">
        <div class="flex flex-col gap-3 border-b border-border pb-4 sm:flex-row sm:items-center sm:justify-between">
          <div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
            <span class="inline-flex shrink-0 rounded-full border px-2.5 py-0.5 text-xs" :class="statusClass(selectedOrder.status)">{{ statusLabel(selectedOrder.status) }}</span>
            <span class="flex min-w-0 items-center gap-0.5">
              <span class="break-all font-mono text-sm">{{ selectedOrder.order_no }}</span>
              <CopyButton :value="selectedOrder.order_no" />
            </span>
          </div>
          <div class="flex shrink-0 items-center gap-2">
            <Button v-if="!isMultiUnit && deliverable[0]" @click="handleOpenFulfillment(deliverable[0])">{{ t('admin.orders.deliver') }}</Button>
            <Button v-if="canCompleteOrder(selectedOrder)" :disabled="acting" @click="complete(selectedOrder)">{{ t('admin.orders.markCompleted') }}</Button>
            <OrderMoreMenu
              :order="selectedOrder"
              :disabled="acting"
              @start="startProcessing(selectedOrder)"
              @cancel="cancel(selectedOrder)"
              @refunded="markRefunded(selectedOrder, 'refunded')"
              @partially-refunded="markRefunded(selectedOrder, 'partially_refunded')"
            />
          </div>
        </div>

        <div class="grid grid-cols-1 gap-6 md:grid-cols-[minmax(0,1fr)_260px]">
          <div class="min-w-0 space-y-5">
            <section v-for="unit in orderUnits" :key="unit.id" class="rounded-lg border border-border">
              <div v-if="isMultiUnit" class="flex flex-wrap items-center justify-between gap-2 border-b border-border px-4 py-2.5">
                <span class="break-all font-mono text-xs text-muted-foreground">{{ unit.order_no }}</span>
                <div class="flex items-center gap-2">
                  <span class="inline-flex rounded-full border px-2 py-0.5 text-xs" :class="statusClass(unit.status)">{{ statusLabel(unit.status) }}</span>
                  <Button v-if="isDeliverableUnit(unit)" size="sm" @click="handleOpenFulfillment(unit)">{{ t('admin.orders.deliver') }}</Button>
                </div>
              </div>
              <div class="divide-y divide-border px-4">
                <div v-for="item in unit.items || []" :key="item.id" class="space-y-3 py-4">
                  <div class="flex items-start justify-between gap-4">
                    <div class="min-w-0">
                      <a :href="productLink(item.product_id)" target="_blank" rel="noopener" class="break-words font-medium underline-offset-4 hover:text-primary hover:underline">{{ getLocalizedText(item.title) }}</a>
                      <div v-if="itemSkuText(item)" class="mt-0.5 break-words text-sm text-muted-foreground">{{ itemSkuText(item) }}</div>
                      <div v-if="item.tags && item.tags.length" class="mt-1 text-xs text-muted-foreground">{{ item.tags.join(' · ') }}</div>
                    </div>
                    <div class="shrink-0 text-right text-sm tabular-nums">
                      <div class="font-medium">{{ formatItemPaidAmount(item, selectedOrder.currency) }}</div>
                      <div class="text-xs text-muted-foreground">{{ formatMoney(item.original_unit_price, selectedOrder.currency) }} × {{ item.quantity }}</div>
                    </div>
                  </div>
                  <ManualSubmission :item="item" class="rounded-md bg-secondary/70 px-3 py-2" />
                  <div class="flex flex-wrap gap-x-4 gap-y-1 text-xs tabular-nums text-muted-foreground">
                    <span>{{ t('admin.orders.costPrice') }} {{ formatMoney(item.cost_price, selectedOrder.currency) }}</span>
                    <span v-if="hasPositiveAmount(item.coupon_discount_amount)">{{ t('orderDetail.couponDiscountLabel') }} {{ formatDiscountMoney(item.coupon_discount_amount, selectedOrder.currency) }}</span>
                    <span v-if="hasPositiveAmount(item.promotion_discount_amount)">{{ t('orderDetail.promotionDiscountLabel') }} {{ formatDiscountMoney(item.promotion_discount_amount, selectedOrder.currency) }}</span>
                    <span v-if="hasPositiveAmount(item.wholesale_discount_amount)">{{ t('orderDetail.wholesaleDiscountLabel') }} {{ formatDiscountMoney(item.wholesale_discount_amount, selectedOrder.currency) }}</span>
                    <span v-if="hasPositiveAmount(item.member_discount_amount)">{{ t('orderDetail.memberDiscountLabel') }} {{ formatDiscountMoney(item.member_discount_amount, selectedOrder.currency) }}</span>
                    <a v-if="item.promotion_id" :href="promotionLink(item.promotion_id)" target="_blank" rel="noopener" class="text-primary underline-offset-4 hover:underline">{{ item.promotion_name || `${t('admin.orders.itemPromotionName')} #${item.promotion_id}` }}</a>
                    <span v-if="hasPositiveAmount(itemRefundAmount(selectedOrder, item))" class="text-blue-700">{{ t('admin.orders.itemRefund') }} {{ formatMoney(itemRefundAmount(selectedOrder, item).toFixed(2), selectedOrder.currency) }}</span>
                    <span v-if="selectedOrder.paid_at" class="text-emerald-700">{{ t('admin.orders.itemProfit') }} {{ formatMoney(itemProfit(selectedOrder, item).toFixed(2), selectedOrder.currency) }}</span>
                  </div>
                </div>
                <div v-if="!unit.items || unit.items.length === 0" class="py-4 text-sm text-muted-foreground">{{ t('orderDetail.noItems') }}</div>
                <div v-if="unit.fulfillment" class="py-4">
                  <h3 class="mb-1 text-sm font-semibold">{{ t('admin.orders.detailFulfillmentTitle') }}</h3>
                  <div class="text-xs text-muted-foreground">
                    {{ fulfillmentTypeLabel(unit.fulfillment.type) }} · {{ fulfillmentStatusLabel(unit.fulfillment.status) }}
                    · {{ formatDate(unit.fulfillment.created_at) }}
                  </div>
                  <template v-if="isFulfillmentTruncated(unit.fulfillment)">
                    <div class="mt-2 flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
                      <span>{{ t('admin.orders.fulfillmentTotalLines', { count: unit.fulfillment.payload_line_count }) }} · {{ t('admin.orders.fulfillmentTruncatedHint') }}</span>
                      <Button size="xs" variant="outline" :disabled="fulfillmentDownloading" @click="handleDownloadFulfillment(unit.id, unit.order_no)">
                        {{ fulfillmentDownloading ? t('admin.orders.fulfillmentDownloading') : t('admin.orders.fulfillmentDownload') }}
                      </Button>
                    </div>
                    <div class="mt-2 max-h-64 overflow-y-auto whitespace-pre-wrap break-all rounded-md bg-secondary/70 p-3 text-sm">{{ unit.fulfillment.payload }}</div>
                  </template>
                  <div v-else class="mt-2 whitespace-pre-wrap break-all rounded-md bg-secondary/70 p-3 text-sm">{{ fulfillmentDeliveryLines(unit.fulfillment).join('\n') || unit.fulfillment.payload }}</div>
                </div>
              </div>
            </section>

            <div v-if="procurementOrder" class="rounded-xl border border-indigo-200 bg-indigo-50/50 p-4">
              <h3 class="text-sm font-semibold text-indigo-800 mb-3">{{ t('orderDetail.procurementTitle') }}</h3>
              <div class="grid grid-cols-1 gap-3 text-sm sm:grid-cols-2">
                <div>
                  <span class="text-xs text-muted-foreground">{{ t('procurement.columns.id') }}:</span>
                  <span class="ml-1 font-mono">{{ procurementOrder.id }}</span>
                </div>
                <div>
                  <span class="text-xs text-muted-foreground">{{ t('procurement.columns.status') }}:</span>
                  <span
                    class="ml-1 inline-flex rounded-full border px-2 py-0.5 text-xs"
                    :class="{
                      'text-yellow-700 border-yellow-200 bg-yellow-50': procurementOrder.status === 'pending',
                      'text-blue-700 border-blue-200 bg-blue-50': ['submitted', 'accepted', 'refunded'].includes(procurementOrder.status),
                      'text-emerald-700 border-emerald-200 bg-emerald-50': ['fulfilled', 'completed'].includes(procurementOrder.status),
                      'text-orange-700 border-orange-200 bg-orange-50': procurementOrder.status === 'partially_refunded',
                      'text-red-700 border-red-200 bg-red-50': ['failed', 'rejected'].includes(procurementOrder.status),
                      'text-muted-foreground border-border bg-muted/30': procurementOrder.status === 'canceled',
                    }"
                  >
                    {{ t('procurement.status.' + procurementOrder.status) }}
                  </span>
                </div>
                <div>
                  <span class="text-xs text-muted-foreground">{{ t('procurement.columns.connection') }}:</span>
                  <span class="ml-1 break-words">{{ procurementOrder.connection?.name || procurementOrder.connection_id || '-' }}</span>
                </div>
                <div>
                  <span class="text-xs text-muted-foreground">{{ t('procurement.columns.upstreamOrderNo') }}:</span>
                  <span class="ml-1 break-all font-mono">{{ procurementOrder.upstream_order_no || '-' }}</span>
                </div>
                <div>
                  <span class="text-xs text-muted-foreground">{{ t('procurement.columns.upstreamAmount') }}:</span>
                  <span class="ml-1">{{ procurementOrder.upstream_amount || '-' }}</span>
                </div>
                <div v-if="procurementOrder.error_message">
                  <span class="text-xs text-muted-foreground">{{ t('procurement.columns.errorMessage') }}:</span>
                  <span class="ml-1 break-words text-xs text-red-600">{{ procurementOrder.error_message }}</span>
                </div>
              </div>
            </div>

            <section>
              <h3 class="mb-2 text-sm font-semibold">{{ t('admin.orders.detailPayments') }}</h3>
              <ul v-if="selectedOrder.payments && selectedOrder.payments.length" class="divide-y divide-border rounded-lg border border-border">
                <li v-for="payment in selectedOrder.payments" :key="payment.id" class="flex items-start justify-between gap-3 px-4 py-3 text-sm">
                  <div class="min-w-0">
                    <a :href="paymentLink(payment.id)" target="_blank" rel="noopener" class="font-medium underline-offset-4 hover:text-primary hover:underline">{{ payment.channel_name || `#${payment.id}` }}</a>
                    <div class="text-xs text-muted-foreground">{{ providerTypeLabel(payment.provider_type) }} / {{ paymentChannelTypeLabel(payment) }} · #{{ payment.id }} · {{ formatDate(payment.created_at) }}</div>
                    <div v-if="payment.exception_code" class="text-xs text-warning">{{ paymentExceptionLabel(payment.exception_code) }}</div>
                  </div>
                  <div class="shrink-0 text-right">
                    <div class="tabular-nums">{{ formatMoney(payment.amount, payment.currency) }}</div>
                    <span class="mt-1 inline-flex rounded-full border px-2 py-0.5 text-xs" :class="paymentStatusClass(payment.status)">{{ paymentStatusLabel(payment.status) }}</span>
                    <div class="mt-0.5 text-xs text-muted-foreground">{{ t('admin.payments.table.feeRate') }} {{ formatFeeRate(payment) }}</div>
                  </div>
                </li>
              </ul>
              <p v-else class="text-sm text-muted-foreground">
                {{ hasWalletPayment(selectedOrder) ? t('admin.orders.detailWalletOnlyNoOnlinePayments') : t('admin.payments.empty') }}
              </p>
            </section>

            <!-- 只有回调失败时才用得上，默认收起 -->
            <details
              v-if="canManualConfirmPayment(selectedOrder)"
              class="rounded-xl border border-warning/40 bg-warning/5 p-4"
            >
              <summary class="cursor-pointer text-sm font-semibold text-foreground">{{ t('admin.orders.manualConfirmTitle') }}</summary>
              <div class="mt-3">
              <p class="mb-3 text-xs text-muted-foreground">{{ t('admin.orders.manualConfirmHint') }}</p>
              <div class="mb-3">
                <div class="mb-2 text-xs font-medium text-foreground">{{ t('admin.orders.manualConfirmSelectPayment') }}</div>
                <div v-if="selectedOrder.payments && selectedOrder.payments.length" class="space-y-2" role="radiogroup">
                  <label
                    v-for="payment in selectedOrder.payments"
                    :key="payment.id"
                    class="flex items-start gap-3 rounded-lg border p-3 text-xs"
                    :class="[
                      manualConfirmPaymentId === payment.id ? 'border-primary bg-primary/5' : 'border-border',
                      isManualConfirmSelectable(payment) ? 'cursor-pointer' : 'cursor-not-allowed opacity-60',
                    ]"
                  >
                    <input
                      v-model="manualConfirmPaymentId"
                      type="radio"
                      class="mt-0.5"
                      name="manual-confirm-payment"
                      :value="payment.id"
                      :disabled="!isManualConfirmSelectable(payment) || manualConfirmSubmitting"
                    />
                    <div class="min-w-0 flex-1 space-y-1">
                      <div class="flex flex-wrap items-center gap-2">
                        <span class="font-mono text-foreground">#{{ payment.id }}</span>
                        <span class="text-foreground">{{ payment.channel_name || '-' }}</span>
                        <span class="inline-flex rounded-full border px-2 py-0.5" :class="paymentStatusClass(payment.status)">
                          {{ paymentStatusLabel(payment.status) }}
                        </span>
                        <span class="font-mono text-foreground">{{ formatMoney(payment.amount, payment.currency) }}</span>
                      </div>
                      <div v-if="payment.exception_code" class="text-warning space-y-0.5">
                        <div>{{ paymentExceptionLabel(payment.exception_code) }}</div>
                        <template v-if="paymentIPCheck(payment) && !paymentIPCheck(payment)?.matched">
                          <div class="text-muted-foreground">{{ t('admin.payments.ipCheckReason') }}：{{ paymentIPCheckReason(payment) }}</div>
                          <div class="font-mono text-muted-foreground">
                            {{ t('admin.payments.ipCheckOrderIP') }}：{{ paymentIPCheck(payment)?.orderIP || t('admin.payments.ipCheckEmpty') }}
                            · {{ t('admin.payments.ipCheckPayerIP') }}：{{ paymentIPCheck(payment)?.payerIP || t('admin.payments.ipCheckEmpty') }}
                          </div>
                        </template>
                      </div>
                      <div v-if="!isManualConfirmSelectable(payment)" class="text-muted-foreground">
                        {{ t('admin.orders.manualConfirmUnderpaidDisabled') }}
                      </div>
                    </div>
                  </label>
                </div>
                <div v-else class="text-xs text-muted-foreground">{{ t('admin.orders.manualConfirmNoPayments') }}</div>
              </div>
              <form
                class="grid grid-cols-1 gap-3 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto]"
                @submit.prevent="submitManualConfirm"
              >
                <Input
                  class="min-w-0"
                  v-model="manualConfirmForm.providerRef"
                  maxlength="255"
                  :placeholder="t('admin.orders.manualConfirmProviderRefPlaceholder')"
                  :disabled="manualConfirmSubmitting"
                />
                <Input
                  class="min-w-0"
                  v-model="manualConfirmForm.remark"
                  maxlength="500"
                  :placeholder="t('admin.orders.manualConfirmRemarkPlaceholder')"
                  :disabled="manualConfirmSubmitting"
                />
                <Button class="w-full md:w-auto" type="submit" :disabled="manualConfirmSubmitting || !manualConfirmPaymentId">
                  {{ manualConfirmSubmitting ? t('admin.orders.manualConfirmSubmitting') : t('admin.orders.manualConfirmSubmit') }}
                </Button>
              </form>
              <div
                v-if="manualConfirmError"
                class="mt-3 rounded-lg border border-destructive/30 bg-destructive/10 p-3 text-sm text-destructive"
              >
                {{ manualConfirmError }}
              </div>
              <div
                v-if="manualConfirmSuccess"
                class="mt-3 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-700"
              >
                {{ manualConfirmSuccess }}
              </div>
            </div>
            </details>

            <details v-if="shouldShowRefundCard(selectedOrder)" :open="refundOpen" class="group rounded-lg border border-border" @toggle="(event) => { refundOpen = (event.target as HTMLDetailsElement).open }">
              <summary class="flex cursor-pointer list-none items-center justify-between gap-3 rounded-lg p-4 text-sm hover:bg-secondary/50 [&::-webkit-details-marker]:hidden">
                <span class="font-semibold">{{ t('admin.orders.refundCardTitle') }}</span>
                <span class="flex items-center gap-2 text-muted-foreground">
                  {{ t('admin.orders.refundableAmount') }} {{ refundableAmountDisplay(selectedOrder) }}
                  <ChevronDown class="h-4 w-4 transition-transform group-open:rotate-180" />
                </span>
              </summary>
              <div class="px-4 pb-4">
              <div class="mb-4 inline-flex rounded-lg border border-border bg-background p-1">
                <button
                  v-if="canSelectWalletRefundTab(selectedOrder)"
                  type="button"
                  class="rounded-md px-3 py-1.5 text-xs transition-colors"
                  :class="refundTab === 'wallet' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'"
                  @click="refundTab = 'wallet'"
                >
                  {{ t('admin.orders.refundTabWallet') }}
                </button>
                <button
                  type="button"
                  class="rounded-md px-3 py-1.5 text-xs transition-colors"
                  :class="refundTab === 'manual' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'"
                  @click="refundTab = 'manual'"
                >
                  {{ t('admin.orders.refundTabManual') }}
                </button>
              </div>

              <form
                v-if="refundTab === 'wallet' && canSelectWalletRefundTab(selectedOrder)"
                class="grid grid-cols-1 gap-3 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)_auto]"
                @submit.prevent="submitRefundToWallet"
              >
                <Input
                  class="min-w-0"
                  v-model="refundForm.amount"
                  :placeholder="t('admin.orders.refundAmountPlaceholder')"
                  :disabled="refundSubmitting || !canRefundToWallet(selectedOrder)"
                />
                <Input
                  class="min-w-0"
                  v-model="refundForm.remark"
                  :placeholder="t('admin.orders.refundRemarkPlaceholder')"
                  :disabled="refundSubmitting || !canRefundToWallet(selectedOrder)"
                />
                <Button
                  class="w-full md:w-auto"
                  type="submit"
                  :disabled="refundSubmitting || !canRefundToWallet(selectedOrder)"
                >
                  {{ refundSubmitting ? t('admin.orders.refunding') : t('admin.orders.refundSubmit') }}
                </Button>
              </form>
              <form
                v-else
                class="space-y-3"
                @submit.prevent="submitManualRefund"
              >
                <div class="grid grid-cols-1 gap-3 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)_auto]">
                  <Input
                    class="min-w-0"
                    v-model="manualRefundForm.amount"
                    :placeholder="t('admin.orders.refundAmountPlaceholder')"
                    :disabled="manualRefundSubmitting || !canManualRefund(selectedOrder)"
                  />
                  <Input
                    class="min-w-0"
                    v-model="manualRefundForm.reason"
                    :placeholder="t('admin.orders.manualRefundReasonPlaceholder')"
                    :disabled="manualRefundSubmitting || !canManualRefund(selectedOrder)"
                  />
                  <Button
                    class="w-full md:w-auto"
                    type="submit"
                    :disabled="manualRefundSubmitting || !canManualRefund(selectedOrder)"
                  >
                    {{ manualRefundSubmitting ? t('admin.orders.refunding') : t('admin.orders.manualRefundSubmit') }}
                  </Button>
                </div>
                <label class="flex cursor-pointer items-start gap-2 rounded-lg border border-border bg-background px-3 py-2">
                  <Checkbox
                    v-model="manualRefundForm.paymentFeeRefunded"
                    class="mt-0.5"
                    :disabled="manualRefundSubmitting || !canManualRefund(selectedOrder)"
                  />
                  <span class="space-y-0.5">
                    <span class="block text-sm font-medium text-foreground">{{ t('admin.orders.paymentFeeRefunded') }}</span>
                    <span class="block text-xs text-muted-foreground">{{ t('admin.orders.paymentFeeRefundedHint') }}</span>
                  </span>
                </label>
              </form>
              <div
                v-if="refundTab === 'wallet' && canSelectWalletRefundTab(selectedOrder) && !canRefundToWallet(selectedOrder)"
                class="mt-3 text-xs text-muted-foreground"
              >
                {{ t('admin.orders.refundNoRemaining') }}
              </div>
              <div
                v-if="(refundTab !== 'wallet' || !canSelectWalletRefundTab(selectedOrder)) && !canManualRefund(selectedOrder)"
                class="mt-3 text-xs text-muted-foreground"
              >
                {{ t('admin.orders.refundNoRemaining') }}
              </div>
              <div
                v-if="refundTab === 'wallet' && canSelectWalletRefundTab(selectedOrder) && refundError"
                class="mt-3 rounded-lg border border-destructive/30 bg-destructive/10 p-3 text-sm text-destructive"
              >
                {{ refundError }}
              </div>
              <div
                v-if="refundTab === 'wallet' && canSelectWalletRefundTab(selectedOrder) && refundSuccess"
                class="mt-3 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-700"
              >
                {{ refundSuccess }}
              </div>
              <div
                v-if="(refundTab !== 'wallet' || !canSelectWalletRefundTab(selectedOrder)) && manualRefundError"
                class="mt-3 rounded-lg border border-destructive/30 bg-destructive/10 p-3 text-sm text-destructive"
              >
                {{ manualRefundError }}
              </div>
              <div
                v-if="(refundTab !== 'wallet' || !canSelectWalletRefundTab(selectedOrder)) && manualRefundSuccess"
                class="mt-3 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-700"
              >
                {{ manualRefundSuccess }}
              </div>
              </div>
            </details>
          </div>

          <aside class="space-y-5 text-sm md:border-l md:border-border md:pl-6">
            <section>
              <h3 class="mb-2 font-semibold">{{ t('orderDetail.amountTitle') }}</h3>
              <dl class="space-y-2">
                <div class="flex justify-between gap-3">
                  <dt class="text-muted-foreground">{{ t('orderDetail.amountOriginal') }}</dt>
                  <dd class="text-right tabular-nums">{{ formatMoney(selectedOrder.original_amount, selectedOrder.currency) }}</dd>
                </div>
                <div v-if="hasPositiveAmount(selectedOrder.discount_amount)" class="flex justify-between gap-3">
                  <dt class="text-muted-foreground">{{ t('admin.orders.detailCouponDiscount') }}</dt>
                  <dd class="text-right tabular-nums">{{ formatDiscountMoney(selectedOrder.discount_amount, selectedOrder.currency) }}</dd>
                </div>
                <div v-if="hasPositiveAmount(selectedOrder.promotion_discount_amount)" class="flex justify-between gap-3">
                  <dt class="text-muted-foreground">{{ t('admin.orders.detailPromotionDiscount') }}</dt>
                  <dd class="text-right tabular-nums">{{ formatDiscountMoney(selectedOrder.promotion_discount_amount, selectedOrder.currency) }}</dd>
                </div>
                <div v-if="hasPositiveAmount(selectedOrder.member_discount_amount)" class="flex justify-between gap-3">
                  <dt class="text-muted-foreground">{{ t('admin.orders.detailMemberDiscount') }}</dt>
                  <dd class="text-right tabular-nums">{{ formatDiscountMoney(selectedOrder.member_discount_amount, selectedOrder.currency) }}</dd>
                </div>
                <div v-if="hasPositiveAmount(selectedOrder.wholesale_discount_amount)" class="flex justify-between gap-3">
                  <dt class="text-muted-foreground">{{ t('admin.orders.detailWholesaleDiscount') }}</dt>
                  <dd class="text-right tabular-nums">{{ formatDiscountMoney(selectedOrder.wholesale_discount_amount, selectedOrder.currency) }}</dd>
                </div>
                <div class="flex justify-between gap-3 border-t border-border pt-2 text-base font-semibold">
                  <dt>{{ t('orderDetail.amountTotal') }}</dt>
                  <dd class="text-right tabular-nums">{{ formatMoney(selectedOrder.total_amount, selectedOrder.currency) }}</dd>
                </div>
                <div class="flex justify-between gap-3">
                  <dt class="text-muted-foreground">{{ t('admin.orders.detailPaymentMethod') }}</dt>
                  <dd class="text-right tabular-nums">{{ orderPaymentMethodLabel(selectedOrder) }}</dd>
                </div>
                <div v-if="hasWalletPayment(selectedOrder) && hasOnlinePayment(selectedOrder)" class="flex justify-between gap-3">
                  <dt class="text-muted-foreground">{{ t('admin.orders.detailWalletPaid') }}</dt>
                  <dd class="text-right tabular-nums">{{ formatMoney(selectedOrder.wallet_paid_amount, selectedOrder.currency) }}</dd>
                </div>
                <div v-if="hasWalletPayment(selectedOrder) && hasOnlinePayment(selectedOrder)" class="flex justify-between gap-3">
                  <dt class="text-muted-foreground">{{ t('admin.orders.detailOnlinePaid') }}</dt>
                  <dd class="text-right tabular-nums">{{ formatMoney(selectedOrder.online_paid_amount, selectedOrder.currency) }}</dd>
                </div>
                <div v-if="hasPositiveAmount(selectedOrder.refunded_amount)" class="flex justify-between gap-3 text-blue-700">
                  <dt class="text-muted-foreground">{{ t('admin.orders.detailRefunded') }}</dt>
                  <dd class="text-right tabular-nums">{{ formatMoney(selectedOrder.refunded_amount, selectedOrder.currency) }}</dd>
                </div>
                <div v-if="hasPositiveAmount(orderPaymentFee(selectedOrder))" class="flex justify-between gap-3">
                  <dt class="text-muted-foreground">{{ t('admin.payments.table.feeAmount') }}</dt>
                  <dd class="text-right tabular-nums">{{ formatMoney(orderPaymentFee(selectedOrder).toFixed(2), selectedOrder.currency) }}</dd>
                </div>
                <div v-if="selectedOrder.paid_at" class="flex justify-between gap-3 font-medium text-emerald-700">
                  <dt>{{ t('admin.orders.orderProfit') }}</dt>
                  <dd class="text-right tabular-nums">{{ formatMoney(orderProfit(selectedOrder).toFixed(2), selectedOrder.currency) }}</dd>
                </div>
              </dl>
            </section>
            <section class="border-t border-border pt-4">
              <h3 class="mb-2 font-semibold">{{ t('admin.orders.customerSection') }}</h3>
              <dl class="space-y-2">
                <div>
                  <dt class="text-xs text-muted-foreground">{{ selectedOrder.user_id ? t('admin.orders.userLabel') : t('admin.orders.guestLabel') }}</dt>
                  <dd class="break-all">
                    <a v-if="selectedOrder.user_id" :href="userDetailLink(selectedOrder.user_id)" target="_blank" rel="noopener" class="text-primary underline-offset-4 hover:underline">{{ selectedOrder.user_display_name || selectedOrder.user_email || `#${selectedOrder.user_id}` }}</a>
                    <span v-else class="inline-flex items-center gap-0.5">{{ selectedOrder.guest_email || '-' }}<CopyButton v-if="selectedOrder.guest_email" :value="selectedOrder.guest_email" /></span>
                  </dd>
                </div>
                <div>
                  <dt class="text-xs text-muted-foreground">{{ t('admin.orders.detailClientIp') }}</dt>
                  <dd class="break-all">{{ selectedOrder.client_ip || '-' }}</dd>
                </div>
                <div v-if="selectedOrder.coupon_code">
                  <dt class="text-xs text-muted-foreground">{{ t('admin.orders.itemCouponCode') }}</dt>
                  <dd><a :href="couponCodeLink(selectedOrder.coupon_code)" target="_blank" rel="noopener" class="break-all text-primary underline-offset-4 hover:underline">{{ selectedOrder.coupon_code }}</a></dd>
                </div>
                <div>
                  <dt class="text-xs text-muted-foreground">{{ t('admin.orders.placedAt') }}</dt>
                  <dd class="tabular-nums" :title="formatDate(selectedOrder.created_at)">{{ formatShortDate(selectedOrder.created_at) }}</dd>
                </div>
                <div v-if="selectedOrder.paid_at">
                  <dt class="text-xs text-muted-foreground">{{ t('admin.orders.paidAt') }}</dt>
                  <dd class="tabular-nums" :title="formatDate(selectedOrder.paid_at)">{{ formatShortDate(selectedOrder.paid_at) }}</dd>
                </div>
              </dl>
            </section>
          </aside>
        </div>
      </div>
    </DialogScrollContent>
  </Dialog>
</template>
