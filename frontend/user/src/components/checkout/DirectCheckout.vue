<template>
  <div class="space-y-4">
    <!-- 商品表单里没有邮箱时，单独问一次收货邮箱 -->
    <div v-if="isGuest && !hasManualEmail">
      <label for="direct-guest-email" class="mb-1.5 block text-[13px] font-medium text-foreground">
        {{ t('checkout.guestEmailLabel') }}<span class="ml-0.5 text-destructive">*</span>
      </label>
      <Input
        id="direct-guest-email"
        v-model="guestEmail"
        type="email"
        autocomplete="email"
        class="h-11 bg-card text-base sm:text-sm"
        :placeholder="t('checkout.guestEmailPlaceholder')"
        :aria-invalid="showEmailError"
        aria-describedby="direct-guest-email-error"
      />
      <p v-if="showEmailError" id="direct-guest-email-error" data-field-error class="mt-1.5 text-xs font-medium text-destructive">{{ t('error.email_invalid') }}</p>
    </div>

    <div v-if="showBalanceOption" class="rounded-xl bg-secondary/70 px-3.5 py-3">
      <label class="flex cursor-pointer items-center justify-between gap-3 text-xs">
        <span class="text-muted-foreground">
          {{ t('payment.walletBalanceLabel') }}
          <span class="ml-1 text-sm font-semibold tabular-nums text-foreground">{{ walletLoading ? t('common.loading') : formatPrice(walletBalance, previewCurrency) }}</span>
        </span>
        <span class="inline-flex items-center gap-2 font-medium">
          {{ t('payment.useBalance') }}
          <Checkbox v-model="useBalance" class="bg-card" :disabled="walletOnlyPayment" />
        </span>
      </label>
      <p v-if="walletOnlyPayment && expectedOnlinePayCents > 0" class="mt-1.5 text-xs text-warning">{{ t('payment.walletInsufficientHint') }}</p>
    </div>

    <div v-if="!walletOnlyPayment && requiresOnlineChannel" role="radiogroup" :aria-label="t('checkout.paymentMethod')">
      <div class="mb-1.5 text-[13px] font-medium text-foreground">{{ t('checkout.paymentMethod') }}</div>
      <CheckoutChannelGrid
        :channels="paymentChannels"
        :selected-id="selectedChannelId"
        :is-disabled="isChannelDisabledForAmount"
        :limit-hint="channelAmountLimitHint"
        :fee-rate="formatChannelFeeRate"
        :fixed-fee="formatChannelFixedFee"
        @select="handleSelectChannel"
      />
    </div>

    <div v-if="!isResellerTenant">
      <button
        v-if="!couponExpanded"
        type="button"
        class="inline-flex min-h-8 items-center gap-1.5 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground"
        @click="couponExpanded = true"
      >
        <Tag class="h-3.5 w-3.5" aria-hidden="true" />
        {{ t('storefront.checkout.toggleCouponOpen') }}
      </button>
      <template v-else>
        <Input v-model="couponCode" type="text" class="h-10 bg-card text-base sm:text-sm" :placeholder="t('checkout.couponPlaceholder')" :aria-label="t('checkout.couponTitle')" />
        <p v-if="hasPositiveAmount(previewCoupon)" class="mt-1.5 text-xs font-medium text-success">{{ t('checkout.previewCoupon') }} {{ formatDiscountPrice(previewCoupon, previewCurrency) }}</p>
        <p v-else-if="couponError" role="alert" class="mt-1.5 text-xs text-destructive">{{ couponError }}</p>
        <p v-else-if="couponCode.trim() && !detectedManualEmail && !guestEmailValid" class="mt-1.5 text-xs text-muted-foreground">{{ t('storefront.directBuy.couponAfterEmail') }}</p>
      </template>
    </div>

    <AfterSalesNotice :titles="[item.title]" />

    <Alert v-if="visibleAlert" ref="alertRef" role="alert" :variant="pageAlertVariant(visibleAlert.level)" :class="pageAlertToneClass(visibleAlert.level)">
      <AlertDescription>{{ visibleAlert.message }}</AlertDescription>
    </Alert>

    <Teleport :to="actionTarget" :disabled="!actionTarget">
      <Button class="h-12 w-full rounded-xl text-base font-semibold" :disabled="submitting || disabled" @click="submit">
        {{ submitting ? t('checkout.submitting') : t('storefront.directBuy.pay', { amount: totalDisplay }) }}
      </Button>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { Tag } from 'lucide-vue-next'
import type { CartItem } from '../../stores/cart'
import { useCheckout } from '../../composables/useCheckout'
import { pageAlertVariant, pageAlertToneClass } from '../../utils/alerts'
import AfterSalesNotice from '../AfterSalesNotice.vue'
import CheckoutChannelGrid from './CheckoutChannelGrid.vue'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Alert, AlertDescription } from '@/components/ui/alert'

const props = defineProps<{
  item: CartItem
  manualValues: Record<string, any>
  /** 商品表单里带有邮箱字段 */
  hasManualEmail: boolean
  /** 服务端算出最终价格前先显示的金额（已含活动价、会员价） */
  estimatedTotal: string
  disabled: boolean
  /** 付款按钮所在的固定底栏 */
  actionTarget: HTMLElement | null
}>()

const emit = defineEmits<{
  /** 点了付款；父组件据此显示表单错误 */
  attempt: []
}>()

const { t } = useI18n()

const {
  userAuthStore, formatPrice, manualFormValid, submitAttempted, couponCode, isResellerTenant,
  guestEmail, guestEmailValid, detectedManualEmail,
  hasPreview, previewCurrency, previewCoupon, previewTotal, hasPositiveAmount, formatDiscountPrice, checkoutAlert,
  showBalanceOption, walletLoading, walletBalance, useBalance, walletOnlyPayment, expectedOnlinePayCents,
  requiresOnlineChannel, paymentChannels, selectedChannelId, isChannelDisabledForAmount, channelAmountLimitHint,
  handleSelectChannel, formatChannelFeeRate, formatChannelFixedFee,
  submitting, handleSubmit,
} = useCheckout({
  directItem: toRef(props, 'item'),
  directManualValues: toRef(props, 'manualValues'),
  express: true,
})

const isGuest = computed(() => !userAuthStore.isAuthenticated)
const couponExpanded = ref(false)
const alertRef = ref<{ $el: HTMLElement } | null>(null)

const totalDisplay = computed(() => formatPrice(hasPreview.value ? previewTotal.value : props.estimatedTotal, previewCurrency.value))
const showEmailError = computed(() => submitAttempted.value && !guestEmailValid.value)
// 填了优惠码后试算失败，提示紧跟在输入框下面，不用往下翻
const couponError = computed(() => couponExpanded.value && couponCode.value.trim() && !submitAttempted.value && checkoutAlert.value?.level === 'error' ? checkoutAlert.value.message : '')
const visibleAlert = computed(() => {
  // 字段旁边已经有提示时，不再重复显示一条
  if (!manualFormValid.value || showEmailError.value || couponError.value) return null
  return submitAttempted.value || checkoutAlert.value?.level === 'error' ? checkoutAlert.value : null
})

const submit = async () => {
  emit('attempt')
  // 表单邮箱和查单邮箱是同一个，提交前以表单为准
  if (props.hasManualEmail && detectedManualEmail.value) guestEmail.value = detectedManualEmail.value
  // 这里不能先 await：付款标签页必须在点击的同一时刻打开
  await handleSubmit()
  await nextTick()
  if (visibleAlert.value) alertRef.value?.$el?.scrollIntoView({ behavior: 'smooth', block: 'center' })
}
</script>
