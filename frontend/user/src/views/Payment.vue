<template>
  <div class="min-h-screen bg-background text-foreground pt-24 pb-16">
    <div class="container mx-auto px-4">
      <div class="mb-6 flex flex-wrap items-end justify-between gap-x-8 gap-y-4">
        <div>
          <h1 class="flex flex-wrap items-center gap-3 text-[28px] font-bold tracking-tight">
            {{ t('payment.title') }}
            <router-link :to="backLink" class="theme-pill-link tracking-normal">{{ t('payment.backToOrders') }}<ChevronRight class="h-3.5 w-3.5" aria-hidden="true" /></router-link>
          </h1>
          <p class="mt-1 text-sm text-muted-foreground max-sm:hidden">{{ t('payment.subtitle') }}</p>
        </div>
        <CheckoutSteps plain class="max-sm:hidden sm:w-[18rem]" current-step="payment" :step-keys="['checkout', 'payment']" />
      </div>

      <!-- Loading Skeleton -->
      <div v-if="loading" class="space-y-6">
        <div class="theme-float rounded-2xl bg-card p-5 md:p-6 space-y-4">
          <div class="flex items-center justify-between gap-4">
            <div class="space-y-2">
              <div class="h-5 w-40 rounded theme-skeleton"></div>
              <div class="h-3 w-56 rounded theme-skeleton"></div>
            </div>
            <div class="h-7 w-20 rounded-full theme-skeleton"></div>
          </div>
          <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 pt-4 border-t">
            <div class="lg:col-span-2 space-y-3">
              <div class="w-full max-w-[260px] aspect-square rounded-xl theme-skeleton mx-auto lg:mx-0"></div>
              <div class="h-3 w-48 rounded theme-skeleton"></div>
            </div>
            <div class="space-y-3">
              <div class="h-4 w-24 rounded theme-skeleton"></div>
              <div class="h-4 w-32 rounded theme-skeleton"></div>
              <div class="h-4 w-28 rounded theme-skeleton"></div>
            </div>
          </div>
        </div>
      </div>

      <div v-else-if="showGuestAuthForm"
        class="theme-float rounded-2xl bg-card p-5 md:p-6">
        <h2 class="mb-2 text-[17px] font-bold">{{ t('payment.guestAuthTitle') }}</h2>
        <p class="text-xs text-muted-foreground mb-4">{{ t('payment.guestAuthHint') }}</p>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <Input v-model="guestAuth.email" type="email"
            class="h-11"
            :placeholder="t('guestOrders.emailPlaceholder')" />
          <Input v-model="guestAuth.order_password" type="password"
            class="h-11"
            :placeholder="t('guestOrders.passwordPlaceholder')" />
        </div>
        <Alert v-if="guestAuthError" variant="destructive" class="mt-4">
          <AlertDescription>{{ guestAuthError }}</AlertDescription>
        </Alert>
        <Button class="mt-4 h-11 px-6 rounded-xl bg-primary font-semibold text-primary-foreground hover:bg-primary-hover" @click="handleGuestAuthSubmit">
          {{ t('payment.guestAuthSubmit') }}
        </Button>
      </div>

      <EmptyState
        v-else-if="!order"
        icon="alert"
        :title="t('payment.orderNotFound')"
        :action-label="t('payment.backToOrders')"
        :action-to="backLink"
      />

      <template v-else>
      <!-- 跳转付款：一屏只做一件事，付款按钮放在最显眼的位置 -->
      <div v-if="showResultView && !showQRCode" class="mx-auto max-w-md space-y-4">
        <div class="theme-float rounded-2xl bg-card p-6 text-center">
          <p class="text-sm text-muted-foreground">
            {{ t('storefront.payment.waiting') }}
            <span v-if="showCountdown"> · {{ t('payment.countdownLabel') }} <span class="font-semibold tabular-nums text-foreground">{{ countdownText }}</span></span>
          </p>
          <p class="mt-2 text-[42px] font-extrabold leading-tight tracking-tight tabular-nums">{{ payableAmountDisplay }}</p>
          <p v-if="customerFeeApplied" class="mt-1 text-xs text-muted-foreground">{{ t('payment.feeLabel') }} {{ customerFeeAmountDisplay }}</p>

          <Button variant="default" class="mt-5 h-13 w-full rounded-xl text-base font-semibold" @click="handleOpenPayLink">
            <PaymentChannelIcon :type="paymentResult?.channel_type" />
            {{ t(openedPayWindow ? 'storefront.payment.reopen' : 'storefront.payment.open', { name: resultChannelName }) }}
          </Button>

          <Alert v-if="paymentAlert" class="mt-3 text-left" :variant="pageAlertVariant(paymentAlert.level)" :class="pageAlertToneClass(paymentAlert.level)">
            <AlertDescription>{{ paymentAlert.message }}</AlertDescription>
          </Alert>

          <p class="mt-3 text-[13px] leading-relaxed text-muted-foreground">
            {{ showTelegramPayHint ? t('payment.telegramExternalHint') : t(openedPayWindow ? 'storefront.payment.openedHint' : 'storefront.payment.openHint') }}
          </p>

          <div class="mt-5 grid grid-cols-2 gap-2 border-t pt-4">
            <Button variant="secondary" class="h-10 rounded-lg text-[13px] font-semibold" :disabled="loading" @click="handleRefresh">{{ t('storefront.payment.paidRefresh') }}</Button>
            <Button variant="secondary" class="h-10 rounded-lg text-[13px] font-semibold" @click="handleChangePaymentMethod">{{ t('payment.changeMethod') }}</Button>
          </div>
          <Button variant="outline" class="mt-2 h-10 w-full rounded-lg text-[13px] font-medium" @click="handleCopyPayLink">
            {{ copied ? t('payment.copied') : t('payment.copyPayLink') }}
          </Button>
        </div>

        <div class="flex items-center justify-between gap-3 px-1 text-xs text-muted-foreground">
          <span class="min-w-0 truncate">{{ t('payment.orderNo') }} <span class="font-mono text-foreground">{{ order.order_no }}</span></span>
          <button type="button" class="shrink-0 font-semibold text-foreground underline underline-offset-4" @click="handleCopyOrderBackup">{{ t('storefront.payment.copyOrderNo') }}</button>
        </div>
        <GuestLookupCard v-if="showGuestLookup" :order-no="order.order_no" :auth="guestAuth" />
      </div>

      <template v-else>
      <GuestLookupCard v-if="showGuestLookup" class="mb-5" :order-no="order.order_no" :auth="guestAuth" />

      <div v-if="showResultView" class="space-y-6">
        <Alert
          v-if="paymentAlert"
          :variant="pageAlertVariant(paymentAlert.level)"
          :class="pageAlertToneClass(paymentAlert.level)"
        >
          <AlertDescription>{{ paymentAlert.message }}</AlertDescription>
        </Alert>
        <div class="theme-float rounded-2xl bg-card p-5 md:p-7">
          <div class="flex flex-col gap-4 border-b pb-5 md:flex-row md:items-center md:justify-between">
            <div>
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="text-xl font-bold text-foreground">{{ paymentResultTitle }}</h2>
                <Badge v-if="showCountdown" :variant="countdownExpired ? 'danger' : 'warning'" size="sm" class="tabular-nums">
                  {{ t('payment.countdownLabel') }} {{ countdownText }}
                </Badge>
              </div>
              <p class="mt-1 text-sm text-muted-foreground">{{ paymentGuideTip }}</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <Button variant="secondary" size="sm" class="h-9 rounded-lg font-semibold" :disabled="loading" @click="handleRefresh">
                {{ t('payment.refreshStatus') }}
              </Button>
              <Button variant="outline" size="sm" class="h-9 rounded-lg font-semibold" @click="handleChangePaymentMethod">
                {{ t('payment.changeMethod') }}
              </Button>
            </div>
          </div>

          <div class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-12">
            <div class="lg:col-span-7">
              <div
                class="flex flex-col items-center justify-center rounded-2xl border bg-secondary/45 p-5 text-center sm:p-7"
              >
                <div class="text-xs font-medium text-muted-foreground">{{ resultChannelName }} · {{ paymentGuideTitle }}</div>
                <div class="mt-1.5 text-3xl font-extrabold tracking-tight tabular-nums text-foreground sm:text-4xl">
                  {{ payableAmountDisplay }}
                </div>

                <div class="mt-4 aspect-square w-full max-w-[232px] overflow-hidden rounded-2xl border border-neutral-200 bg-white p-3 shadow-xs">
                  <img :src="qrImageUrl" alt="QR Code" class="h-full w-full object-contain" />
                </div>

                <div v-if="pollingActive" class="mt-4 inline-flex items-center gap-2 rounded-full bg-card px-3.5 py-1.5 text-xs font-medium text-muted-foreground">
                  <span class="h-2 w-2 animate-pulse rounded-full bg-success" aria-hidden="true"></span>
                  <span>{{ t('payment.pollingHint') }}</span>
                </div>

                <div v-if="qrUsingPayLinkFallback" class="mt-2.5 text-xs text-muted-foreground">
                  {{ t('payment.qrFallbackHint') }}
                </div>
                <div v-if="hasCryptoPaymentDetails" class="mt-4 w-full max-w-xl space-y-2 rounded-xl border bg-card p-3.5 text-left">
                  <div
                    v-for="item in cryptoPaymentDetails"
                    :key="item.key"
                    class="flex flex-col gap-1 border-b pb-2 last:border-b-0 last:pb-0 sm:flex-row sm:items-start sm:justify-between sm:gap-4"
                  >
                    <span class="shrink-0 text-xs text-muted-foreground">{{ item.label }}</span>
                    <span class="min-w-0 break-all text-sm font-semibold text-foreground sm:text-right">
                      {{ item.value }}
                      <span v-if="item.detail" class="ml-1 font-normal text-muted-foreground">({{ item.detail }})</span>
                    </span>
                  </div>
                  <div v-if="cryptoWalletAddress" class="flex flex-wrap items-center justify-end gap-2 pt-1">
                    <Button variant="secondary" size="sm" class="rounded-lg font-semibold" @click="handleCopyWalletAddress">
                      {{ t('payment.copyWalletAddress') }}
                    </Button>
                    <span v-if="walletAddressCopied" class="text-xs text-success">{{ t('payment.copied') }}</span>
                  </div>
                </div>
              </div>
            </div>

            <div class="space-y-4 lg:col-span-5">
              <div class="rounded-xl bg-secondary/60 p-4">
                <div class="text-xs text-muted-foreground">{{ t('payment.orderNo') }}</div>
                <div class="mt-1 font-mono text-sm font-semibold text-foreground">{{ order.order_no }}</div>
                <div class="mt-2.5 text-xs text-muted-foreground">{{ t('payment.orderStatus') }}：{{ statusLabel(order.status) }}</div>
                <div class="mt-1.5 text-xs text-muted-foreground">
                  {{ t('payment.methodLabel') }}：{{ resultChannelName }}
                </div>
              </div>
              <PaymentAmountBreakdown
                class="border-0!"
                :order="order"
                :payment-result="paymentResult"
                :customer-fee-applied="customerFeeApplied"
                :customer-fee-amount-display="customerFeeAmountDisplay"
                :payable-amount-display="payableAmountDisplay"
                :wallet-paid-display="paymentWalletPaidDisplay"
                :online-pay-display="paymentOnlinePayDisplay"
                :show-countdown="showCountdown"
                :countdown-text="countdownText"
                :polling-active="pollingActive"
                :format-money="formatMoney"
                :format-discount-money="formatDiscountMoney"
                :has-discount-amount="hasDiscountAmount"
              />
              <div v-if="paymentResult.expires_at" class="rounded-xl bg-secondary/60 p-4 text-xs text-muted-foreground">
                {{ t('payment.expiresAt') }}：{{ formatDate(paymentResult.expires_at) }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <div v-else-if="orderExpired || orderCanceled" class="space-y-6">
        <div class="theme-float rounded-2xl bg-card p-5 md:p-6">
          <div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
            <div>
              <h2 class="text-xl font-bold text-foreground">
                {{ orderCanceled ? t('payment.orderCanceled') : t('payment.orderExpired') }}
              </h2>
              <p class="text-sm text-muted-foreground mt-1">{{ order.order_no }}</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <Button as-child variant="secondary" class="rounded-xl font-semibold">
                <router-link :to="backLink">
                  {{ t('payment.backToOrders') }}
                </router-link>
              </Button>
            </div>
          </div>
          <div class="mt-6 grid grid-cols-1 sm:grid-cols-3 gap-3 text-sm">
            <div class="rounded-2xl bg-secondary/60 p-3">
              <div class="text-xs text-muted-foreground">{{ t('payment.orderNo') }}</div>
              <div class="text-foreground tabular-nums mt-1">{{ order.order_no }}</div>
            </div>
            <div class="rounded-2xl bg-secondary/60 p-3">
              <div class="text-xs text-muted-foreground">{{ t('payment.orderStatus') }}</div>
              <div class="text-foreground tabular-nums mt-1">{{ statusLabel(order.status) }}</div>
            </div>
            <div class="rounded-2xl bg-secondary/60 p-3">
              <div class="text-xs text-muted-foreground">{{ t('orderDetail.amountTotal') }}</div>
              <div class="text-foreground tabular-nums mt-1">{{ formatMoney(order.total_amount, order.currency) }}</div>
            </div>
          </div>
        </div>
      </div>

      <div v-else class="grid grid-cols-1 lg:grid-cols-3 gap-5 lg:gap-6">
        <!-- 小屏先选支付方式再付款，订单信息放后面 -->
        <div class="max-lg:contents lg:col-span-2 lg:space-y-5">
          <div class="theme-float rounded-2xl bg-card p-5 max-lg:order-3 md:p-6">
            <h2 class="mb-4 text-[17px] font-bold">{{ t('payment.orderInfo') }}</h2>
            <div class="flex flex-col md:flex-row md:items-start md:justify-between gap-4">
              <div>
                <div class="text-xs text-muted-foreground">{{ t('payment.orderNo') }}</div>
                <div class="text-sm font-semibold text-foreground mt-1">{{ order.order_no }}</div>
              <div class="text-xs text-muted-foreground mt-2">{{ t('orderDetail.createdAtLabel') }}：{{
                  formatDate(order.created_at) }}</div>
            </div>
            <div class="w-full md:w-auto md:min-w-[280px] rounded-2xl bg-secondary/60 p-4">
              <div class="text-xs text-muted-foreground md:text-right">{{ t('payment.payableAmountLabel') }}</div>
              <div class="mt-1 text-[28px] font-bold leading-tight tracking-tight tabular-nums md:text-right">{{ payableAmountDisplay }}</div>
              <div class="mt-4 space-y-2 text-xs">
                <div class="flex items-center justify-between gap-4">
                  <span class="text-muted-foreground">{{ t('orderDetail.amountTotal') }}</span>
                  <span class="font-semibold text-foreground">{{ formatMoney(order.total_amount, order.currency) }}</span>
                </div>
                <div v-if="showBalanceOption && useBalance" class="flex items-center justify-between gap-4">
                  <span class="text-muted-foreground">{{ t('payment.walletDeductLabel') }}</span>
                  <span class="font-medium text-foreground">{{ expectedWalletPaidDisplay }}</span>
                </div>
                <div v-if="showBalanceOption && useBalance" class="flex items-center justify-between gap-4">
                  <span class="text-muted-foreground">{{ t('payment.onlinePayLabel') }}</span>
                  <span class="font-medium text-foreground">{{ expectedOnlinePayDisplay }}</span>
                </div>
              </div>
              <div class="mt-4 border-t pt-3 text-xs">
                <div class="flex items-center justify-between gap-4">
                  <span class="text-muted-foreground">{{ t('payment.orderStatus') }}</span>
                  <span class="font-medium text-foreground">{{ statusLabel(order.status) }}</span>
                </div>
              </div>
            </div>
            </div>
            <div class="mt-4 grid grid-cols-1 sm:grid-cols-3 gap-3 text-sm">
              <div class="rounded-2xl bg-secondary/60 p-3">
                <div class="text-xs text-muted-foreground">{{ t('orderDetail.amountOriginal') }}</div>
                <div class="text-foreground tabular-nums mt-1">{{ formatMoney(order.original_amount,
                  order.currency) }}</div>
              </div>
              <div class="rounded-2xl bg-secondary/60 p-3">
                <div class="text-xs text-muted-foreground">{{ t('orderDetail.amountDiscount') }}</div>
                <div
                  class="tabular-nums mt-1"
                  :class="hasDiscountAmount(order.discount_amount) ? 'text-rose-600 dark:text-rose-300' : 'text-foreground'"
                >
                  {{ formatDiscountMoney(order.discount_amount, order.currency) }}
                </div>
              </div>
              <div class="rounded-2xl bg-secondary/60 p-3">
                <div class="text-xs text-muted-foreground">{{ t('orderDetail.promotionDiscountLabel') }}</div>
                <div
                  class="tabular-nums mt-1"
                  :class="hasDiscountAmount(order.promotion_discount_amount) ? 'text-rose-600 dark:text-rose-300' : 'text-foreground'"
                >
                  {{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}
                </div>
              </div>
              <div v-if="hasDiscountAmount(order.wholesale_discount_amount)" class="border-emerald-200 bg-emerald-50/50 dark:border-emerald-800 dark:bg-emerald-950/30 rounded-xl p-3">
                <div class="text-xs text-emerald-700 dark:text-emerald-400">{{ t('orderDetail.amountWholesaleDiscount') }}</div>
                <div class="text-emerald-700 dark:text-emerald-400 tabular-nums mt-1">
                  {{ formatDiscountMoney(order.wholesale_discount_amount, order.currency) }}
                </div>
              </div>
            </div>
            <div class="mt-3 text-sm text-muted-foreground">
              <span v-if="order.expires_at">{{ t('payment.expiresAt') }}：{{ formatDate(order.expires_at) }}</span>
            </div>
            <Badge
              v-if="showCountdown"
              :variant="countdownExpired ? 'danger' : 'success'"
              class="mt-3 gap-2"
            >
              <span>{{ t('payment.countdownLabel') }}</span>
              <span class="tabular-nums">{{ countdownText }}</span>
            </Badge>
            <div v-if="pollingActive" class="mt-3 text-xs text-muted-foreground">{{ t('payment.pollingHint') }}</div>
          </div>

          <div v-if="orderItems.length"
            class="theme-float rounded-2xl bg-card p-5 max-lg:order-3 md:p-6">
            <h2 class="mb-4 text-[17px] font-bold">{{ t('payment.itemsTitle') }}</h2>
            <div class="space-y-3 text-sm text-muted-foreground">
              <div v-for="(item, idx) in orderItems" :key="idx"
                class="flex flex-col md:flex-row md:items-center md:justify-between gap-2 border-b pb-3 last:border-b-0 last:pb-0">
                <div>
                  <div class="text-foreground font-medium">{{ getLocalizedText(item.title) }}</div>
                  <div class="text-xs text-muted-foreground mt-1">
                    {{ t('orderDetail.quantityLabel') }}：{{ item.quantity }} · {{ t('orderDetail.itemFulfillmentLabel') }}：{{
                      fulfillmentTypeLabelText(item.fulfillment_type) }}
                  </div>
                  <div v-if="orderItemSkuText(item)" class="text-xs text-muted-foreground mt-1">
                    {{ t('orderDetail.itemSkuLabel') }}：{{ orderItemSkuText(item) }}
                  </div>
                </div>
                <div class="text-[15px] font-bold tabular-nums text-foreground">
                  {{ formatMoney(item.total_price, order.currency) }}
                </div>
              </div>
            </div>
          </div>

          <div class="theme-float rounded-2xl bg-card p-5 max-lg:order-1 md:p-6">
            <h2 class="mb-4 text-[17px] font-bold">{{ t('payment.channelTitle') }}</h2>
            <div v-if="!configReady" class="text-sm text-muted-foreground">
              {{ t('common.loading') }}
            </div>
            <template v-else>
              <div
                v-if="showBalanceOption"
                class="mb-4 rounded-2xl bg-secondary/60 p-4"
              >
                <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                  <div>
                    <div class="text-xs text-muted-foreground">{{ t('payment.walletBalanceLabel') }}</div>
                    <div class="mt-1 text-sm font-semibold text-foreground">
                      {{ walletLoading ? t('common.loading') : walletBalanceDisplay }}
                    </div>
                  </div>
                  <label class="inline-flex items-center gap-2 text-xs text-muted-foreground">
                    <Checkbox v-model="useBalance" class="bg-card" :disabled="walletOnlyPayment" />
                    <span>{{ t('payment.useBalance') }}</span>
                  </label>
                </div>
                <div v-if="walletOnlyPayment" class="mt-3 text-xs text-warning">
                  {{ t('payment.walletOnlyHint') }}
                </div>
                <div v-if="useBalance" class="mt-3 space-y-1 text-xs text-muted-foreground">
                  <div>{{ t('payment.walletDeductLabel') }}：{{ expectedWalletPaidDisplay }}</div>
                  <div v-if="!walletOnlyPayment">{{ t('payment.onlinePayLabel') }}：{{ expectedOnlinePayDisplay }}</div>
                  <div v-if="walletOnlyPayment && expectedOnlinePayCents > 0" class="text-warning">
                    {{ t('payment.walletInsufficientHint') }}
                  </div>
                </div>
              </div>
              <div v-if="cachedPayment"
                class="mb-4 rounded-xl border-warning/40 bg-warning/10 p-4 text-sm space-y-2 text-warning">
                <div class="font-semibold">{{ t('payment.cachedTitle') }}</div>
                <div>
                  {{ t('payment.cachedHint', {
                    channel: cachedChannelName,
                  }) }}
                </div>
                <div class="flex flex-wrap items-center gap-2">
                  <Button variant="secondary" size="sm" class="rounded-xl font-semibold" @click="restoreCachedPayment">
                    {{ t('payment.useCached') }}
                  </Button>
                  <span class="text-xs opacity-80">
                    {{ t('payment.cachedCreateHint') }}
                  </span>
                </div>
              </div>
              <PaymentChannelSelector
                v-if="!walletOnlyPayment"
                :channels="channels"
                :model-value="selectedChannelId"
                :show-balance-option="showBalanceOption"
                ink
                :is-channel-disabled-for-amount="isChannelDisabledForAmount"
                :channel-amount-limit-hint="channelAmountLimitHint"
                @update:model-value="selectedChannelId = $event"
              />
            </template>
          </div>

          <div v-if="paymentResult"
            class="theme-float rounded-2xl bg-card p-5 max-lg:order-3 md:p-6">
            <h2 class="mb-4 text-[17px] font-bold">{{ t('payment.infoTitle') }}</h2>
            <div class="text-sm text-muted-foreground space-y-2">
              <div>{{ t('payment.methodLabel') }}：{{ resultChannelName }}</div>
              <div>{{ t('payment.interactionLabel') }}：{{ interactionLabel }}</div>
              <div v-if="paymentResult.expires_at">{{ t('payment.expiresAt') }}：{{ formatDate(paymentResult.expires_at)
                }}</div>
            </div>

            <div v-if="showQRCode" class="mt-6 grid grid-cols-1 md:grid-cols-2 gap-6 items-center">
              <div
                class="rounded-2xl bg-secondary/60 p-4 flex items-center justify-center">
                <img :src="qrImageUrl" alt="QR Code" class="w-48 h-48 object-contain" />
              </div>
              <div class="text-sm text-muted-foreground space-y-3">
                <div class="text-foreground font-semibold">{{ paymentGuideTitle }}</div>
                <div>{{ paymentGuideTip }}</div>
                <div v-if="qrUsingPayLinkFallback" class="text-xs text-muted-foreground">
                  {{ t('payment.qrFallbackHint') }}
                </div>
                <div v-if="hasCryptoPaymentDetails" class="space-y-2 rounded-2xl bg-card p-3">
                  <div
                    v-for="item in cryptoPaymentDetails"
                    :key="item.key"
                    class="flex flex-col gap-1 border-b pb-2 last:border-b-0 last:pb-0"
                  >
                    <span class="text-xs text-muted-foreground">{{ item.label }}</span>
                    <span class="min-w-0 font-semibold text-foreground break-all">
                      {{ item.value }}
                      <span v-if="item.detail" class="ml-1 font-normal text-muted-foreground">({{ item.detail }})</span>
                    </span>
                  </div>
                  <div v-if="cryptoWalletAddress" class="flex flex-wrap items-center gap-2 pt-1">
                    <Button variant="secondary" size="sm" class="rounded-xl font-semibold" @click="handleCopyWalletAddress">
                      {{ t('payment.copyWalletAddress') }}
                    </Button>
                    <span v-if="walletAddressCopied" class="text-xs text-success">{{ t('payment.copied') }}</span>
                  </div>
                </div>
                <div v-if="paymentResult.pay_url" class="pt-2 flex flex-wrap items-center gap-2">
                  <Button type="button" variant="outline" size="sm" class="rounded-xl font-semibold" @click="handleCopyPayLink">
                    <Copy class="h-4 w-4" aria-hidden="true" />
                    {{ t('payment.copyPayLink') }}
                  </Button>
                  <span v-if="copied" class="text-xs text-success">{{ t('payment.copied') }}</span>
                </div>
              </div>
            </div>

            <div v-if="showPayLink" class="mt-6 flex flex-col md:flex-row md:items-center gap-3">
              <Button type="button" variant="default" class="h-11 px-5 rounded-xl bg-primary font-semibold text-primary-foreground hover:bg-primary-hover" @click="handleOpenPayLink">
                <ExternalLink class="h-4 w-4" aria-hidden="true" />
                {{ t('payment.openPayLink') }}
              </Button>
              <Button type="button" variant="outline" class="rounded-xl font-semibold" @click="handleCopyPayLink">
                <Copy class="h-4 w-4" aria-hidden="true" />
                {{ t('payment.copyPayLink') }}
              </Button>
              <div v-if="showTelegramPayHint" class="text-xs text-muted-foreground">
                {{ t('payment.telegramExternalHint') }}
              </div>
            </div>
          </div>
        </div>

        <div class="theme-float h-fit rounded-2xl bg-card p-5 max-lg:order-2 md:p-6 lg:sticky lg:top-24">
          <h2 class="mb-4 text-[17px] font-bold">{{ t('payment.actionTitle') }}</h2>
          <div v-if="showCountdown" class="text-xs text-muted-foreground mb-3">
            {{ t('payment.countdownLabel') }}：<span class="tabular-nums">{{ countdownText }}</span>
          </div>
          <Alert
            v-if="paymentAlert"
            :variant="pageAlertVariant(paymentAlert.level)"
            :class="['mb-4', pageAlertToneClass(paymentAlert.level)]"
          >
            <AlertDescription>{{ paymentAlert.message }}</AlertDescription>
          </Alert>

          <div
            v-if="selectedChannel"
            class="mb-4 rounded-xl border-success/40 bg-success/10 p-3 text-xs text-success"
          >
            <div class="font-semibold">{{ t('payment.methodLabel') }}：{{ selectedChannelName }}</div>
          </div>
          <div
            v-else-if="!requiresOnlineChannel && !orderExpired && !orderCanceled"
            class="mb-4 rounded-xl border-success/40 bg-success/10 p-3 text-xs text-success"
          >
            {{ t('payment.walletPayOnly') }}
          </div>
          <div
            v-else-if="walletOnlyPayment && expectedOnlinePayCents > 0 && !orderExpired && !orderCanceled"
            class="mb-4 rounded-xl border-warning/40 bg-warning/10 p-3 text-xs text-warning"
          >
            {{ t('payment.walletInsufficientHint') }}
          </div>
          <div
            v-else-if="!walletOnlyPayment && requiresOnlineChannel && !orderExpired && !orderCanceled"
            class="mb-4 rounded-xl border-warning/40 bg-warning/10 p-3 text-xs text-warning"
          >
            {{ t('payment.selectChannelError') }}
          </div>

          <Button class="h-12 w-full rounded-xl bg-primary font-semibold text-primary-foreground hover:bg-primary-hover" :disabled="!canSubmitPayment" @click="handlePayment">
            {{ submitting ? t('payment.submitting') : t('payment.submitButton') }}
          </Button>
          <Button variant="secondary" class="mt-2 h-12 w-full rounded-xl font-semibold" :disabled="loading" @click="handleRefresh">
            {{ t('payment.refreshStatus') }}
          </Button>
        </div>
      </div>
      </template>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronRight, Copy, ExternalLink } from 'lucide-vue-next'
import { useUserAuthStore } from '../stores/userAuth'
import { pageAlertVariant, pageAlertToneClass } from '../utils/alerts'
import { copyText } from '../utils/clipboard'
import { toast } from '../composables/useToast'
import PaymentAmountBreakdown from '../components/payment/PaymentAmountBreakdown.vue'
import PaymentChannelSelector from '../components/payment/PaymentChannelSelector.vue'
import PaymentChannelIcon from '../components/payment/PaymentChannelIcon.vue'
import GuestLookupCard from '../components/order/GuestLookupCard.vue'
import EmptyState from '../components/EmptyState.vue'
import CheckoutSteps from '../components/checkout/CheckoutSteps.vue'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Badge } from '@/components/ui/badge'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { usePayment } from '../composables/usePayment'

const { t } = useI18n()
const userAuthStore = useUserAuthStore()

const {
  loading, submitting, order, paymentResult, selectedChannelId, copied, walletAddressCopied,
  openedPayWindow, cachedPayment, guestAuth, guestAuthError, walletLoading, useBalance,
  backLink, showGuestAuthForm, walletOnlyPayment, showBalanceOption, configReady, channels,
  selectedChannel, selectedChannelName, cachedChannelName, resultChannelName, interactionLabel,
  paymentResultTitle, paymentGuideTitle, paymentGuideTip, showPayLink, showTelegramPayHint,
  cryptoWalletAddress, cryptoPaymentDetails, hasCryptoPaymentDetails, qrUsingPayLinkFallback, showQRCode, qrImageUrl,
  orderExpired, orderCanceled, paymentAlert, countdownExpired, countdownText, showCountdown, showResultView, pollingActive, orderItems,
  customerFeeApplied, customerFeeAmountDisplay, payableAmountDisplay, walletBalanceDisplay,
  expectedWalletPaidDisplay, expectedOnlinePayDisplay, expectedOnlinePayCents, requiresOnlineChannel,
  paymentWalletPaidDisplay, paymentOnlinePayDisplay, isChannelDisabledForAmount, channelAmountLimitHint, canSubmitPayment,
  formatDate, statusLabel, formatMoney, hasDiscountAmount, formatDiscountMoney, getLocalizedText, orderItemSkuText, fulfillmentTypeLabelText,
  handleCopyPayLink, handleCopyWalletAddress, handleOpenPayLink, restoreCachedPayment, handleChangePaymentMethod,
  handlePayment, handleGuestAuthSubmit, handleRefresh,
} = usePayment()

const showGuestLookup = computed(() => !userAuthStore.isAuthenticated && Boolean(guestAuth.value.email && guestAuth.value.order_password))

const handleCopyOrderBackup = async () => {
  const orderNo = String(order.value?.order_no || '').trim()
  if (!orderNo) return
  try {
    await copyText(orderNo)
    toast.success(t('storefront.payment.orderNoCopied', { orderNo }))
  } catch {
    /* ignore */
  }
}
</script>
