<template>
  <div class="checkout-page min-h-screen bg-background pb-20 pt-22 text-foreground">
    <div class="container mx-auto px-4">
      <div class="mb-6 flex flex-wrap items-end justify-between gap-x-8 gap-y-4">
        <div>
          <h1 class="text-[26px] font-bold tracking-tight sm:text-[28px]">{{ t('checkout.title') }}</h1>
          <p class="mt-1 text-sm text-muted-foreground">{{ t('checkout.subtitle') }}</p>
        </div>
        <CheckoutSteps
          plain
          class="w-full sm:w-[24rem]"
          current-step="checkout"
          :step-keys="isBuyNowMode ? ['checkout', 'payment'] : ['cart', 'checkout', 'payment']"
        />
      </div>

      <EmptyState
        v-if="cartItems.length === 0"
        icon="cart"
        :title="t('checkout.empty')"
        :action-label="t('checkout.emptyAction')"
        action-to="/products"
      />

      <div v-else class="grid grid-cols-1 gap-5 lg:grid-cols-12 lg:gap-6">
        <div class="flex flex-col gap-5 lg:col-span-7">
          <!-- 商品清单 + 前置已填订单信息核对卡 -->
          <section :class="panel">
            <h2 :class="panelTitle">{{ t('checkout.itemsTitle') }}</h2>
            <div class="mt-4 flex flex-col gap-2">
              <div
                v-for="item in cartItems"
                :key="cartItemKey(item)"
                class="flex items-center gap-3 rounded-xl px-4 py-3"
                :class="itemStockExceeded(item) ? 'bg-warning/10' : 'bg-secondary/60'"
              >
                <div v-if="checkoutItemImage(item)" class="h-13 w-13 shrink-0 overflow-hidden rounded-xl border bg-secondary md:h-14 md:w-14">
                  <SmartImage :src="checkoutItemImage(item)" alt="" img-class="h-full w-full object-cover" />
                </div>
                <div class="min-w-0 flex-1">
                  <router-link :to="`/products/${item.slug}`" class="line-clamp-2 text-sm font-semibold leading-snug hover:underline md:text-[15px]">
                    {{ getLocalizedText(item.title) }}
                  </router-link>
                  <p class="mt-0.5 truncate text-xs text-muted-foreground">
                    <template v-if="itemSkuDisplay(item)">{{ itemSkuDisplay(item) }} · </template>× {{ item.quantity }}
                  </p>
                  <p v-if="itemStockHint(item)" class="mt-0.5 text-xs" :class="itemStockExceeded(item) ? 'text-warning' : 'text-muted-foreground'">
                    {{ itemStockHint(item) }}
                  </p>
                </div>
                <div class="shrink-0 text-right">
                  <p
                    class="whitespace-nowrap text-[17px] font-bold leading-tight tracking-tight tabular-nums"
                    :class="checkoutItemHasPriceDiscount(item) && 'text-rose-600 dark:text-rose-300'"
                  >
                    {{ checkoutItemPriceParts(item).integer }}{{ checkoutItemPriceParts(item).decimal }}<span class="ml-1 text-xs font-medium text-muted-foreground">{{ checkoutItemCurrency }}</span>
                  </p>
                  <p v-if="checkoutItemHasPriceDiscount(item)" class="whitespace-nowrap text-xs text-muted-foreground">
                    <span class="line-through">{{ checkoutItemOriginalPriceParts(item).integer }}{{ checkoutItemOriginalPriceParts(item).decimal }}</span>
                    {{ t('checkout.discountedPriceLabel') }}
                  </p>
                </div>
              </div>
            </div>

            <!-- 前置订单信息已填妥时：合并展示高可读性的只读核对条，免去重复认表单 -->
            <div v-if="showPrefilledSummary" class="mt-4 rounded-xl border bg-secondary/45 p-4">
              <div class="flex flex-wrap items-start justify-between gap-2">
                <div>
                  <div class="flex items-center gap-1.5 text-sm font-semibold text-foreground">
                    <Check class="h-4 w-4 text-success" aria-hidden="true" />
                    <span>{{ t('storefront.checkout.prefilledSummaryTitle') }}</span>
                  </div>
                  <p class="mt-0.5 text-xs text-muted-foreground">{{ t('storefront.checkout.prefilledSummaryHint') }}</p>
                </div>
                <Button variant="secondary" size="sm" class="h-8 rounded-lg px-3 text-xs font-semibold" @click="editingManualInfo = true">
                  {{ t('storefront.checkout.editManualInfo') }}
                </Button>
              </div>

              <dl class="mt-3 space-y-1.5 border-t pt-3 text-xs">
                <div
                  v-for="row in prefilledSummaryRows"
                  :key="row.key"
                  class="flex flex-col gap-0.5 sm:flex-row sm:items-baseline sm:justify-between sm:gap-4"
                >
                  <dt class="shrink-0 text-muted-foreground">{{ row.label }}</dt>
                  <dd class="break-all font-mono text-sm font-bold text-foreground">{{ row.value }}</dd>
                </div>
              </dl>
            </div>
          </section>

          <!-- 未前置填写或点击「修改信息」时：展开完整交付信息表单 -->
          <div v-if="manualFormProducts.length > 0 && !showPrefilledSummary" class="relative">
            <div v-if="hasPrefilledBuyNow && manualFormValid" class="mb-2 flex justify-end">
              <Button variant="secondary" size="sm" class="h-8 rounded-lg px-3 text-xs font-semibold" @click="editingManualInfo = false">
                {{ t('storefront.checkout.doneEditingManualInfo') }}
              </Button>
            </div>
            <CheckoutManualForm
              class="theme-float rounded-2xl! border-0!"
              :manual-form-products="manualFormProducts"
              v-model="manualFormData"
              :submit-attempted="submitAttempted"
              :get-manual-field-label="getManualFieldLabel"
              :get-manual-field-placeholder="getManualFieldPlaceholder"
              :manual-field-error="manualFieldError"
            />
          </div>

          <!-- 免登录查单凭证（自动同步上方填写的邮箱，避免填两次邮箱） -->
          <section v-if="!userAuthStore.isAuthenticated" :class="panel">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <h2 :class="panelTitle">{{ t('storefront.checkout.guestCredentialTitle') }}</h2>
              <div class="flex rounded-lg bg-secondary p-0.5 text-xs font-semibold">
                <button
                  type="button"
                  class="h-8 rounded-md px-3 transition-colors"
                  :class="checkoutMode === 'guest' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'"
                  :aria-pressed="checkoutMode === 'guest'"
                  @click="checkoutMode = 'guest'"
                >
                  {{ t('checkout.guestPurchase') }}
                </button>
                <router-link to="/auth/login" class="flex h-8 items-center rounded-md px-3 text-muted-foreground transition-colors hover:text-foreground">
                  {{ t('checkout.memberPurchase') }}
                </router-link>
              </div>
            </div>

            <template v-if="checkoutMode === 'guest'">
              <label
                v-if="detectedManualEmail"
                class="mt-3 inline-flex cursor-pointer items-center gap-2 text-xs font-medium text-foreground"
              >
                <Checkbox
                  :model-value="syncGuestEmailWithManual"
                  @update:model-value="handleToggleSyncGuestEmail($event === true)"
                />
                <span>{{ t('storefront.checkout.syncGuestEmail') }}</span>
              </label>

              <div class="mt-3.5 grid grid-cols-1 gap-3 md:grid-cols-2">
                <div>
                  <label for="checkout-guest-email" class="mb-1.5 block text-xs font-semibold text-muted-foreground">{{ t('checkout.guestEmailLabel') }}</label>
                  <Input
                    id="checkout-guest-email"
                    :model-value="guestEmail"
                    type="email"
                    autocomplete="email"
                    class="h-10 rounded-lg text-base md:text-sm"
                    :placeholder="t('checkout.guestEmailPlaceholder')"
                    :aria-invalid="showEmailError"
                    aria-describedby="checkout-guest-email-error"
                    @update:model-value="handleGuestEmailInput(String($event ?? ''))"
                    @blur="emailTouched = true"
                  />
                  <p v-if="showEmailError" id="checkout-guest-email-error" class="mt-1.5 text-xs text-destructive">{{ t('error.email_invalid') }}</p>
                </div>
                <div>
                  <label for="checkout-guest-password" class="mb-1.5 block text-xs font-semibold text-muted-foreground">{{ t('checkout.guestPasswordLabel') }}</label>
                  <Input
                    id="checkout-guest-password"
                    v-model="guestPassword"
                    type="password"
                    autocomplete="new-password"
                    class="h-10 rounded-lg text-base md:text-sm"
                    :placeholder="t('checkout.errors.guestPasswordTooShort')"
                  />
                </div>
              </div>

              <div v-if="guestCaptchaEnabled" class="mt-4 space-y-2">
                <p class="text-xs font-semibold text-muted-foreground">{{ t('auth.common.captchaLabel') }}</p>
                <ImageCaptcha
                  v-if="captchaProvider === 'image'"
                  ref="guestImageCaptchaRef"
                  v-model="guestCaptchaPayload"
                  :disabled="submitting"
                  @config-stale="handleGuestCaptchaConfigStale"
                />
                <TurnstileCaptcha
                  v-else-if="captchaProvider === 'turnstile'"
                  ref="guestTurnstileRef"
                  v-model="guestTurnstileToken"
                  :site-key="guestTurnstileSiteKey"
                />
              </div>

              <div class="mt-4 flex items-start gap-2 rounded-lg bg-success-soft px-3.5 py-2.5 text-xs leading-relaxed text-success">
                <ShieldCheck class="mt-0.5 h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                <span>{{ t('storefront.checkout.guestAutoSaveHint') }}</span>
              </div>
            </template>
          </section>
        </div>

        <aside class="theme-float h-fit rounded-2xl bg-card p-5 md:p-6 lg:sticky lg:top-22 lg:col-span-5">
          <h2 :class="panelTitle">{{ t('checkout.submitTitle') }}</h2>

          <dl class="mt-4 space-y-2 text-sm text-muted-foreground">
            <div class="flex items-center justify-between">
              <dt>{{ t('cart.itemsCount') }}</dt>
              <dd class="tabular-nums text-foreground">{{ totalItems }}</dd>
            </div>
            <div class="flex items-center justify-between">
              <dt>{{ t('checkout.previewOriginal') }}</dt>
              <dd class="tabular-nums text-foreground">{{ formatPrice(previewOriginal, previewCurrency) }}</dd>
            </div>
            <template v-if="!isResellerTenant">
              <div v-if="hasPositiveAmount(previewCoupon)" class="flex items-center justify-between">
                <dt>{{ t('checkout.previewCoupon') }}</dt>
                <dd class="tabular-nums text-rose-600 dark:text-rose-300">{{ formatDiscountPrice(previewCoupon, previewCurrency) }}</dd>
              </div>
              <div v-if="hasPositiveAmount(previewPromotion)" class="flex items-center justify-between">
                <dt>{{ t('checkout.previewPromotion') }}</dt>
                <dd class="tabular-nums text-rose-600 dark:text-rose-300">{{ formatDiscountPrice(previewPromotion, previewCurrency) }}</dd>
              </div>
              <div v-if="hasPositiveAmount(previewWholesale)" class="flex items-center justify-between">
                <dt>{{ t('checkout.previewWholesale') }}</dt>
                <dd class="tabular-nums text-emerald-600 dark:text-emerald-300">{{ formatDiscountPrice(previewWholesale, previewCurrency) }}</dd>
              </div>
            </template>
            <div v-if="Number(previewMemberDiscount) > 0" class="flex items-center justify-between">
              <dt>{{ t('checkout.previewMemberDiscount') }}</dt>
              <dd class="tabular-nums text-amber-700 dark:text-amber-300">-{{ formatPrice(previewMemberDiscount, previewCurrency) }}</dd>
            </div>
          </dl>

          <!-- 折叠式优惠码：默认收起不占大卡片，点击原地展开 -->
          <div v-if="!isResellerTenant" class="mt-3 pt-2 border-t border-dashed">
            <button
              type="button"
              class="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground"
              @click="couponExpanded = !couponExpanded"
            >
              <Tag class="h-3.5 w-3.5" aria-hidden="true" />
              <span v-if="couponCode.trim() && !couponExpanded">{{ t('storefront.checkout.couponAppliedBadge', { code: couponCode.trim() }) }}</span>
              <span v-else>{{ couponExpanded ? t('storefront.checkout.toggleCouponClose') : t('storefront.checkout.toggleCouponOpen') }}</span>
            </button>
            <div v-if="couponExpanded" class="mt-2">
              <Input
                v-model="couponCode"
                type="text"
                class="h-9 rounded-lg text-sm"
                :placeholder="t('checkout.couponPlaceholder')"
              />
            </div>
          </div>

          <div class="mt-4 flex items-baseline justify-between border-t pt-4">
            <span class="text-sm font-medium text-muted-foreground">{{ t('checkout.previewTotal') }}</span>
            <span class="text-3xl font-extrabold leading-none tracking-tight tabular-nums" :class="(previewLoading || couponRefreshing) && 'opacity-40'">
              {{ formatPrice(previewTotal, '') }}<span class="ml-1.5 text-sm font-medium text-muted-foreground">{{ previewCurrency }}</span>
            </span>
          </div>
          <p v-if="previewLoading || couponRefreshing" class="mt-1.5 text-right text-xs text-muted-foreground">{{ previewStatusText }}</p>

          <Alert
            v-if="visibleAlert"
            ref="alertRef"
            role="alert"
            :variant="pageAlertVariant(visibleAlert.level)"
            :class="['mt-4', pageAlertToneClass(visibleAlert.level)]"
          >
            <AlertDescription>{{ visibleAlert.message }}</AlertDescription>
          </Alert>

          <!-- Payment Channel Selection -->
          <div class="mt-5">
            <h3 class="mb-2.5 text-xs font-semibold text-muted-foreground">{{ t('checkout.paymentMethod') }}</h3>

            <!-- Wallet Balance -->
            <div v-if="showBalanceOption" class="mb-2.5 rounded-xl bg-secondary/70 px-3.5 py-3">
              <label class="flex cursor-pointer items-center justify-between gap-3">
                <span>
                  <span class="block text-xs text-muted-foreground">{{ t('payment.walletBalanceLabel') }}</span>
                  <span class="mt-0.5 block text-sm font-semibold tabular-nums">
                    {{ walletLoading ? t('common.loading') : formatPrice(walletBalance, previewCurrency) }}
                  </span>
                </span>
                <span class="inline-flex items-center gap-2 text-xs font-medium">
                  {{ t('payment.useBalance') }}
                  <Checkbox v-model="useBalance" class="bg-card" :disabled="walletOnlyPayment" />
                </span>
              </label>
              <div v-if="walletOnlyPayment" class="mt-2 text-xs text-warning">
                {{ t('payment.walletOnlyHint') }}
              </div>
              <div v-if="useBalance" class="mt-2 space-y-1 text-xs text-muted-foreground">
                <div>{{ t('payment.walletDeductLabel') }}：{{ expectedWalletPaidDisplay }}</div>
                <div v-if="!walletOnlyPayment">{{ t('payment.onlinePayLabel') }}：{{ expectedOnlinePayDisplay }}</div>
                <div v-if="walletOnlyPayment && expectedOnlinePayCents > 0" class="text-warning">
                  {{ t('payment.walletInsufficientHint') }}
                </div>
              </div>
            </div>

            <!-- Channel Grid -->
            <template v-if="!walletOnlyPayment">
              <div v-if="requiresOnlineChannel && paymentChannels.length > 0" class="grid grid-cols-2 gap-2">
                <button
                  v-for="channel in paymentChannels"
                  :key="channel.id"
                  type="button"
                  :disabled="isChannelDisabledForAmount(channel)"
                  :title="isChannelDisabledForAmount(channel) ? channelAmountLimitHint(channel) : ''"
                  :aria-pressed="selectedChannelId === channel.id"
                  class="min-h-[46px] rounded-xl border px-3 py-2 text-left transition-all focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:cursor-not-allowed disabled:opacity-50"
                  :class="selectedChannelId === channel.id && !isChannelDisabledForAmount(channel) ? 'border-primary bg-primary-soft ring-1 ring-primary/20' : 'bg-secondary/60 hover:border-hairline-strong hover:bg-secondary'"
                  @click="handleSelectChannel(channel)"
                >
                  <div class="flex items-center gap-2">
                    <img v-if="channel.icon" :src="getImageUrl(channel.icon)" alt="" loading="lazy" class="h-5 w-5 shrink-0 rounded object-contain" />
                    <div class="truncate text-[13.5px] font-semibold">{{ channel.name }}</div>
                  </div>
                  <div v-if="channel.fee_policy === 'customer_surcharge'" class="mt-1 space-y-0.5 text-xs text-warning">
                    <div>{{ t('payment.feeLabel') }}：{{ formatChannelFeeRate(channel) }}</div>
                    <div>{{ t('payment.fixedFeeLabel') }}：{{ formatChannelFixedFee(channel) }}</div>
                  </div>
                  <div v-if="isChannelDisabledForAmount(channel)" class="mt-1 text-xs text-warning">
                    {{ channelAmountLimitHint(channel) }}
                  </div>
                </button>
              </div>
              <div v-else-if="requiresOnlineChannel && paymentChannels.length === 0" class="text-xs text-muted-foreground">
                {{ t('checkout.noPaymentChannels') }}
              </div>
            </template>
            <div v-if="!requiresOnlineChannel" class="text-xs text-success">
              {{ t('checkout.walletCoversAll') }}
            </div>
          </div>

          <AfterSalesNotice class="mt-5" :titles="cartItems.map((item) => item.title)" />

          <Button
            class="mt-4 h-12 w-full rounded-xl bg-primary font-semibold text-primary-foreground hover:bg-primary-hover max-lg:hidden"
            :disabled="submitting"
            @click="submitOrder"
          >
            {{ submitting ? t('checkout.submitting') : t('checkout.submitButton') }}
          </Button>
          <p class="mt-3 text-xs leading-relaxed text-muted-foreground">{{ t('checkout.submitHint') }}</p>
        </aside>
      </div>
    </div>

    <!-- 小屏：应付金额和提交按钮固定在底部 -->
    <div v-if="cartItems.length" class="theme-safe-bottom fixed inset-x-0 bottom-0 z-[45] border-t bg-card/95 backdrop-blur-md lg:hidden">
      <div class="flex items-center justify-between gap-4 px-4 py-3">
        <div class="min-w-0">
          <p class="text-xs text-muted-foreground">{{ t('checkout.previewTotal') }}</p>
          <p class="truncate text-xl font-bold leading-tight tabular-nums">{{ formatPrice(previewTotal, previewCurrency) }}</p>
        </div>
        <Button class="h-11 shrink-0 rounded-xl px-5 font-semibold" :disabled="submitting" @click="submitOrder">
          {{ submitting ? t('checkout.submitting') : t('checkout.submitButton') }}
        </Button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, ShieldCheck, Tag } from 'lucide-vue-next'
import { useBuyNowStore } from '../stores/buyNow'
import { pageAlertVariant, pageAlertToneClass } from '../utils/alerts'
import ImageCaptcha from '../components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from '../components/captcha/TurnstileCaptcha.vue'
import CheckoutManualForm from '../components/checkout/CheckoutManualForm.vue'
import AfterSalesNotice from '../components/AfterSalesNotice.vue'
import EmptyState from '../components/EmptyState.vue'
import SmartImage from '../components/SmartImage.vue'
import CheckoutSteps from '../components/checkout/CheckoutSteps.vue'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { useCheckout } from '../composables/useCheckout'

const { t } = useI18n()
const buyNowStore = useBuyNowStore()

const panel = 'theme-float rounded-2xl bg-card p-5 md:p-6'
const panelTitle = 'text-base font-bold'

const {
  userAuthStore, getLocalizedText, formatPrice, getImageUrl,
  isBuyNowMode, cartItems, totalItems, cartItemKey, checkoutItemImage, itemSkuDisplay,
  itemStockExceeded, itemStockHint,
  checkoutItemCurrency, checkoutItemPriceParts, checkoutItemOriginalPriceParts, checkoutItemHasPriceDiscount,
  manualFormProducts, manualFormData, manualFormValid, detectedManualEmail, syncGuestEmailWithManual,
  submitAttempted, getManualFieldLabel, getManualFieldPlaceholder, manualFieldError,
  couponCode, isResellerTenant,
  checkoutMode, guestEmail, guestPassword, guestEmailValid,
  guestCaptchaEnabled, captchaProvider, guestCaptchaPayload, guestTurnstileToken, guestTurnstileSiteKey,
  guestImageCaptchaRef, guestTurnstileRef, handleGuestCaptchaConfigStale,
  previewCurrency, previewOriginal, previewCoupon, previewPromotion, previewWholesale, previewMemberDiscount, previewTotal,
  previewLoading, couponRefreshing, previewStatusText, hasPositiveAmount, formatDiscountPrice, checkoutAlert,
  showBalanceOption, walletLoading, walletBalance, useBalance, walletOnlyPayment,
  expectedWalletPaidDisplay, expectedOnlinePayDisplay, expectedOnlinePayCents,
  requiresOnlineChannel, paymentChannels, selectedChannelId, isChannelDisabledForAmount, channelAmountLimitHint,
  handleSelectChannel, formatChannelFeeRate, formatChannelFixedFee,
  submitting, handleSubmit,
} = useCheckout()

const hasPrefilledBuyNow = computed(() => isBuyNowMode.value && Boolean(buyNowStore.manualFormValues))
const editingManualInfo = ref(false)
const couponExpanded = ref(Boolean(couponCode.value.trim()))

const showPrefilledSummary = computed(() =>
  hasPrefilledBuyNow.value &&
  manualFormProducts.value.length > 0 &&
  manualFormValid.value &&
  !editingManualInfo.value
)

const prefilledSummaryRows = computed(() => {
  const rows: Array<{ key: string; label: string; value: string }> = []
  manualFormProducts.value.forEach((product) => {
    const values = manualFormData.value[product.itemKey] || {}
    product.fields.forEach((field) => {
      const raw = values[field.key]
      const text = Array.isArray(raw) ? raw.join(', ') : String(raw ?? '').trim()
      if (!text) return
      rows.push({
        key: `${product.itemKey}-${field.key}`,
        label: getManualFieldLabel(field),
        value: text,
      })
    })
  })
  return rows
})

const handleToggleSyncGuestEmail = (checked: boolean) => {
  syncGuestEmailWithManual.value = checked
  if (checked && detectedManualEmail.value) {
    guestEmail.value = detectedManualEmail.value
  }
}

const handleGuestEmailInput = (val: string) => {
  guestEmail.value = val
  if (detectedManualEmail.value) {
    syncGuestEmailWithManual.value = val.trim() === detectedManualEmail.value
  }
}

const emailTouched = ref(false)
const showEmailError = computed(() => (emailTouched.value || submitAttempted.value) && !!guestEmail.value && !guestEmailValid.value)

const visibleAlert = computed(() => (submitAttempted.value || checkoutAlert.value?.level === 'error' ? checkoutAlert.value : null))
const alertRef = ref<{ $el: HTMLElement } | null>(null)

const submitOrder = async () => {
  await handleSubmit()
  await nextTick()
  if (!visibleAlert.value) return
  if (!manualFormValid.value) {
    editingManualInfo.value = true
    await nextTick()
  }
  const target = document.querySelector<HTMLElement>('.checkout-page [data-field-error]') ?? alertRef.value?.$el
  target?.scrollIntoView({ behavior: 'smooth', block: 'center' })
}

void guestImageCaptchaRef
void guestTurnstileRef
</script>
