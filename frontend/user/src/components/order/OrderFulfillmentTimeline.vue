<template>
  <section class="theme-float rounded-2xl bg-card p-5 md:p-6">
    <!-- 顶栏：状态徽标 + 单号 + 应付总额 + 操作按钮 -->
    <div class="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
      <div class="min-w-0 space-y-2">
        <div class="flex flex-wrap items-center gap-2">
          <Badge :variant="statusVariant" size="sm">
            {{ statusText }}
          </Badge>
          <span class="font-mono text-xs font-semibold text-muted-foreground">#{{ order.order_no }}</span>
          <span class="text-xs font-semibold tabular-nums text-foreground">
            · {{ totalAmountDisplay }}
          </span>
        </div>

        <h2 class="text-lg font-bold leading-snug tracking-tight text-foreground sm:text-xl">
          {{ headlineText }}
        </h2>
        <p class="max-w-2xl text-xs leading-relaxed text-muted-foreground sm:text-[13.5px]">
          {{ descriptionText }}
        </p>
      </div>

      <div class="flex shrink-0 flex-wrap items-center gap-2">
        <Button
          v-if="order.status === 'pending_payment' && payTo"
          as-child
          size="sm"
          class="h-9 rounded-lg bg-primary px-4 font-semibold text-primary-foreground hover:bg-primary-hover"
        >
          <router-link :to="payTo">{{ payLabel }}</router-link>
        </Button>

        <Button
          v-if="order.status === 'pending_payment' && canCancel"
          variant="outline"
          size="sm"
          class="h-9 rounded-lg text-destructive hover:bg-destructive/10 hover:text-destructive"
          @click="$emit('cancel')"
        >
          {{ cancelLabel }}
        </Button>

        <Button
          variant="secondary"
          size="sm"
          class="h-9 gap-1.5 rounded-lg px-3.5 text-xs font-semibold"
          @click="handleCopyAndContact"
        >
          <Headphones v-if="primarySupportUrl" class="h-3.5 w-3.5" aria-hidden="true" />
          <Copy v-else class="h-3.5 w-3.5" aria-hidden="true" />
          <span>{{ primarySupportUrl ? t('storefront.timeline.copyAndContact') : t('storefront.timeline.copyOrderOnly') }}</span>
        </Button>
      </div>
    </div>

    <!-- 4 节点可视化交付进度轴（已关闭且未支付的订单不展示后续交付节点） -->
    <ol
      v-if="!isClosedBeforePay"
      class="mt-5 grid grid-cols-2 gap-2.5 border-t pt-5 sm:grid-cols-4"
    >
      <li
        v-for="(node, idx) in steps"
        :key="node.key"
        class="rounded-xl border px-3.5 py-3 text-xs transition-colors"
        :class="[
          node.state === 'done'
            ? 'border-transparent bg-success-soft'
            : node.state === 'active'
              ? 'border-primary bg-primary-soft'
              : 'border-transparent bg-secondary/60',
        ]"
      >
        <div
          class="flex items-center gap-1.5 font-semibold"
          :class="[
            node.state === 'done'
              ? 'text-success'
              : node.state === 'active'
                ? 'text-foreground'
                : 'text-muted-foreground',
          ]"
        >
          <Check v-if="node.state === 'done'" class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
          <span
            v-else-if="node.state === 'active'"
            class="h-2 w-2 shrink-0 animate-pulse rounded-full bg-success"
            aria-hidden="true"
          />
          <span
            v-else
            class="inline-flex h-4 w-4 shrink-0 items-center justify-center rounded-full border text-[10px] font-mono"
            aria-hidden="true"
          >
            {{ idx + 1 }}
          </span>
          <span class="truncate">{{ node.title }}</span>
        </div>
        <div class="mt-1 truncate text-[11.5px] text-muted-foreground">
          {{ node.time }}
        </div>
      </li>
    </ol>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, Copy, Headphones } from 'lucide-vue-next'
import { useAppStore } from '../../stores/app'
import { copyText } from '../../utils/clipboard'
import { toast } from '../../composables/useToast'
import { resolveOrderProgress } from '../../utils/orderProgress'
import type { BadgeTone } from '../../utils/status'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'

const props = withDefaults(defineProps<{
  order: any
  statusText: string
  statusVariant: BadgeTone
  totalAmountDisplay: string
  createdAtText: string
  paidAtText?: string
  payTo?: string
  payLabel?: string
  canCancel?: boolean
  cancelLabel?: string
}>(), {
  paidAtText: '',
  payTo: '',
  payLabel: '',
  canCancel: false,
  cancelLabel: '',
})

defineEmits<{
  cancel: []
}>()

const { t } = useI18n()
const appStore = useAppStore()

const status = computed(() => String(props.order?.status || ''))
const progress = computed(() => resolveOrderProgress(props.order))
const isPendingPay = computed(() => progress.value.phase === 'pending')
const isProcessing = computed(() => progress.value.phase === 'processing')
const isClosed = computed(() => progress.value.phase === 'closed')
const isRefunded = computed(() => status.value === 'refunded')
/** 已交付；退款前已经发货的订单也算，进度轴要如实显示 */
const isDone = computed(() => progress.value.delivered)
const isClosedBeforePay = computed(() => isClosed.value && !props.order?.paid_at)

const isManualFulfillment = computed(() => {
  if (props.order?.fulfillment?.type === 'manual') return true
  const directItems = Array.isArray(props.order?.items) ? props.order.items : []
  if (directItems.some((it: any) => it?.fulfillment_type === 'manual')) return true
  const children = Array.isArray(props.order?.children) ? props.order.children : []
  for (const child of children) {
    if (child?.fulfillment?.type === 'manual') return true
    const cItems = Array.isArray(child?.items) ? child.items : []
    if (cItems.some((it: any) => it?.fulfillment_type === 'manual')) return true
  }
  return false
})

const headlineText = computed(() => {
  if (isPendingPay.value) return t('storefront.timeline.headlinePendingPay')
  if (isRefunded.value) return t('storefront.timeline.headlineRefunded')
  if (isClosed.value) return t('storefront.timeline.headlineClosed')
  if (isDone.value) {
    return status.value === 'partially_refunded'
      ? t('storefront.timeline.headlinePartialRefundDone')
      : t('storefront.timeline.headlineDone')
  }
  return isManualFulfillment.value
    ? t('storefront.timeline.headlineProcessingManual')
    : t('storefront.timeline.headlineProcessingAuto')
})

const descriptionText = computed(() => {
  if (isPendingPay.value) return t('storefront.timeline.descPendingPay')
  if (isRefunded.value) return t('storefront.timeline.descRefunded')
  if (isClosed.value) return t('storefront.timeline.descClosed')
  if (isDone.value) return t('storefront.timeline.descDone')
  return isManualFulfillment.value
    ? t('storefront.timeline.descProcessingManual')
    : t('storefront.timeline.descProcessingAuto')
})

type StepState = 'done' | 'active' | 'idle'

const steps = computed<Array<{ key: string; title: string; time: string; state: StepState }>>(() => {
  const paidDone = isProcessing.value || isDone.value || Boolean(props.order?.paid_at)
  return [
    {
      key: 'placed',
      title: t('storefront.timeline.step1'),
      time: props.createdAtText || '-',
      state: 'done',
    },
    {
      key: 'paid',
      title: t('storefront.timeline.step2'),
      time: paidDone ? (props.paidAtText || t('order.status.paid')) : t('storefront.timeline.timePending'),
      state: paidDone ? 'done' : (isPendingPay.value ? 'active' : 'idle'),
    },
    {
      key: 'fulfill',
      title: isManualFulfillment.value
        ? t('storefront.timeline.step3Manual')
        : t('storefront.timeline.step3Auto'),
      time: isDone.value
        ? t('storefront.timeline.timeDelivered')
        : isClosed.value
          ? t('storefront.timeline.timeStopped')
          : isProcessing.value
            ? t('storefront.timeline.timeProcessing')
            : isManualFulfillment.value
              ? t('storefront.timeline.timeEta24h')
              : t('storefront.timeline.timePending'),
      state: isDone.value ? 'done' : (isProcessing.value ? 'active' : 'idle'),
    },
    {
      key: 'done',
      title: t('storefront.timeline.step4'),
      time: isDone.value
        ? t('storefront.timeline.timeDelivered')
        : isClosed.value
          ? t('storefront.timeline.timeStopped')
          : isManualFulfillment.value
            ? t('storefront.timeline.timeEta24h')
            : t('storefront.timeline.timePending'),
      state: isDone.value ? 'done' : 'idle',
    },
  ]
})

const primarySupportUrl = computed(() => {
  const c = appStore.config?.contact
  if (!c) return ''
  return String(c.support_url || c.telegram || c.whatsapp || (c.email ? `mailto:${c.email}` : '') || '').trim()
})

const handleCopyAndContact = async () => {
  const orderNo = String(props.order?.order_no || '').trim()
  if (orderNo) {
    try {
      await copyText(orderNo)
      toast.success(t('storefront.payment.orderNoCopied', { orderNo }))
    } catch {
      /* clipboard unavailable */
    }
  }
  const url = primarySupportUrl.value
  if (url) {
    if (url.startsWith('mailto:')) {
      window.location.href = url
    } else {
      window.open(url, '_blank', 'noopener,noreferrer')
    }
  }
}
</script>
