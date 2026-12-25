<template>
  <div class="product-detail-page min-h-screen bg-background pb-16 pt-22 text-foreground">
    <div class="container mx-auto px-4">
      <!-- Loading Skeleton -->
      <div v-if="loading" class="space-y-6" aria-hidden="true">
        <div class="h-5 w-48 rounded theme-skeleton"></div>
        <div class="grid gap-6 lg:grid-cols-12 lg:gap-10">
          <div class="space-y-4 lg:col-span-7">
            <div class="h-10 w-2/3 theme-skeleton"></div>
            <div class="h-6 w-48 theme-skeleton"></div>
            <div class="h-5 w-full theme-skeleton"></div>
          </div>
          <div class="theme-float space-y-5 rounded-2xl bg-card p-6 md:p-7 lg:col-span-5">
            <div class="h-3 w-24 rounded theme-skeleton"></div>
            <div class="h-8 w-3/4 rounded theme-skeleton"></div>
            <div class="h-14 w-full rounded-xl theme-skeleton"></div>
            <div class="h-12 w-full rounded-xl theme-skeleton"></div>
          </div>
        </div>
      </div>

      <!-- Product Content -->
      <div v-else-if="product">
        <BreadcrumbNav
          class="mb-5"
          :items="[
            { label: t('nav.home'), to: '/' },
            { label: t('nav.products'), to: '/products' },
            { label: getLocalizedText(product.title) },
          ]"
        />

        <!-- 大屏：左列商品信息 + 保障 + 详情，右列直购面板跟随滚动；小屏按 信息 → 直购 → 详情 顺序堆叠 -->
        <div class="grid gap-6 lg:grid-cols-12 lg:grid-rows-[auto_1fr] lg:gap-x-10 lg:gap-y-8">
          <div class="min-w-0 lg:col-span-7">
            <ProductStage
              v-if="images.length"
              class="mb-6"
              :images="images"
              :current-image="currentImage"
              :product-title="getLocalizedText(product.title)"
              :product-id="product.id"
              @update:current-image="currentImage = $event"
            />

            <header>
              <div v-if="categoryName" class="mb-1.5 text-xs font-semibold uppercase tracking-wider text-muted-foreground">{{ categoryName }}</div>
              <h1 class="text-balance text-[26px] font-bold leading-tight tracking-tight md:text-4xl">{{ titleParts.name }}</h1>
              <div class="mt-3.5 flex flex-wrap items-center gap-1.5">
                <Badge variant="neutral">
                  <Zap v-if="product.fulfillment_type === 'auto'" class="h-3 w-3 text-success" />
                  <Clock v-else class="h-3 w-3" aria-hidden="true" />
                  {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
                </Badge>
                <Badge :variant="product.stock_status === 'in_stock' ? 'neutral' : getStockBadgeVariant(product.stock_status)">
                  {{ getStockStatusLabel(product) }}
                </Badge>
                <Badge variant="neutral">
                  <UserPlus v-if="product.purchase_type === 'guest'" class="h-3 w-3" />
                  <Lock v-else class="h-3 w-3" />
                  {{ getPurchaseTypeLabel(product.purchase_type) }}
                </Badge>
                <Badge v-for="note in titleParts.notes" :key="note" variant="neutral">{{ note }}</Badge>
                <Badge v-for="(tag, index) in product.tags || []" :key="index" variant="neutral">{{ tag }}</Badge>
              </div>
              <p v-if="getLocalizedText(product.description)" class="mt-4 max-w-[65ch] text-[15px] leading-relaxed text-ink-secondary">
                {{ getLocalizedText(product.description) }}
              </p>

              <!-- 人工交付商品常驻三项保障卡 -->
              <div
                v-if="product.fulfillment_type !== 'auto'"
                class="mt-5 grid grid-cols-1 gap-2.5"
                :class="product.purchase_type === 'member' ? 'sm:grid-cols-2' : 'sm:grid-cols-3'"
              >
                <div class="rounded-xl border bg-card px-3.5 py-3">
                  <div class="flex items-center gap-1.5 text-xs font-semibold text-foreground">
                    <ShieldCheck class="h-3.5 w-3.5 shrink-0 text-success" aria-hidden="true" />
                    <span>{{ t('storefront.trust.item1Title') }}</span>
                  </div>
                  <p class="mt-1 text-xs leading-relaxed text-muted-foreground">{{ t('storefront.trust.item1Desc') }}</p>
                </div>
                <div v-if="product.purchase_type !== 'member'" class="rounded-xl border bg-card px-3.5 py-3">
                  <div class="flex items-center gap-1.5 text-xs font-semibold text-foreground">
                    <Check class="h-3.5 w-3.5 shrink-0 text-success" aria-hidden="true" />
                    <span>{{ t('storefront.trust.item2Title') }}</span>
                  </div>
                  <p class="mt-1 text-xs leading-relaxed text-muted-foreground">{{ t('storefront.trust.item2Desc') }}</p>
                </div>
                <div class="rounded-xl border bg-card px-3.5 py-3">
                  <div class="flex items-center gap-1.5 text-xs font-semibold text-foreground">
                    <Check class="h-3.5 w-3.5 shrink-0 text-success" aria-hidden="true" />
                    <span>{{ t('storefront.trust.item3Title') }}</span>
                  </div>
                  <p class="mt-1 text-xs leading-relaxed text-muted-foreground">{{ t('storefront.trust.item3Desc') }}</p>
                </div>
              </div>
            </header>
          </div>

          <div
            ref="buyPanelRef"
            class="buy-panel theme-float rounded-2xl bg-card p-5 md:p-7 lg:sticky lg:top-22 lg:col-span-5 lg:row-span-2 lg:self-start lg:overflow-y-auto"
          >
            <!-- 价格头部 -->
            <div :class="price.tone">
              <div class="flex flex-wrap items-baseline gap-x-2.5 gap-y-1">
                <span class="text-4xl font-extrabold leading-none tracking-tight tabular-nums" :class="!price.tone && 'text-foreground'">
                  {{ formatPrice(price.final, '') }}<span class="ml-1.5 text-sm font-medium text-muted-foreground">{{ siteCurrency }}</span>
                </span>
                <span v-if="price.original" class="theme-price-original text-sm">{{ formatPrice(price.original, siteCurrency) }}</span>
                <Badge v-if="(selectedSku && hasSkuPromotionPrice(selectedSku)) || (!selectedSku && hasPromotionPrice(product))" variant="danger">
                  {{ t('products.promotionTag') }}
                </Badge>
                <Badge v-if="showSelectedSkuMemberBadge" variant="warning">{{ t('products.memberPriceTag') }}</Badge>
                <Badge v-if="hasSelectedSkuWholesalePrice" variant="success">{{ t('products.wholesaleTag') }}</Badge>
              </div>
              <p v-if="price.note" class="mt-1.5 text-xs font-semibold">{{ price.note }}</p>
            </div>

            <!-- 批发价规则展示 -->
            <div v-if="selectedSkuWholesaleRules.length" class="mt-4 rounded-xl border border-emerald-200 bg-emerald-50/50 px-3.5 py-2.5 dark:border-emerald-800/50 dark:bg-emerald-950/20">
              <h2 class="mb-1.5 flex items-center gap-1.5 text-xs font-bold text-emerald-700 dark:text-emerald-300">
                {{ t('products.wholesaleRulesTitle') }}
              </h2>
              <div class="flex flex-wrap gap-1.5">
                <Badge v-for="tier in selectedSkuWholesaleRules" :key="`${tier.sku_id || tier.sku_code || 'all'}-${tier.min_quantity}`" variant="success" size="xs" class="rounded-full">
                  {{ formatWholesaleTier(tier) }}
                </Badge>
              </div>
            </div>

            <!-- 活动规则展示 -->
            <div v-if="hasPromotionRules(product)" class="mt-4 rounded-xl border border-orange-200 bg-orange-50/50 px-3.5 py-2.5 dark:border-orange-800/50 dark:bg-orange-950/20">
              <h2 class="mb-1 flex items-center gap-1.5 text-xs font-bold text-orange-700 dark:text-orange-300">
                <Tag class="h-3.5 w-3.5" />
                {{ t('products.promotionRulesTitle') }}
              </h2>
              <ul class="space-y-0.5">
                <li v-for="rule in getPromotionRules(product)" :key="rule.id" class="flex items-center gap-1.5 text-xs text-orange-600 dark:text-orange-300/90">
                  <span class="h-1 w-1 shrink-0 rounded-full bg-orange-400 dark:bg-orange-500"></span>
                  <span>{{ formatPromotionRule(rule) }}</span>
                </li>
              </ul>
            </div>

            <!-- 规格选择：带价格与库存状态的选配行 -->
            <p v-if="onlyDefaultSku" class="mt-3 text-xs text-muted-foreground">{{ skuStockText(activeSkus[0]) }}</p>
            <div v-else-if="activeSkus.length" class="mt-5">
              <h2 class="mb-2 text-xs font-semibold text-muted-foreground">{{ t('productDetail.skuTitle') }}</h2>
              <div class="space-y-2">
                <button
                  v-for="sku in activeSkus"
                  :key="sku.id"
                  type="button"
                  class="flex min-h-[46px] w-full items-center justify-between gap-3 rounded-xl border px-3.5 py-2.5 text-left text-sm transition-all focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                  :class="[
                    normalizeSkuId(sku.id) === selectedSkuId
                      ? 'border-primary bg-primary-soft ring-1 ring-primary/20'
                      : 'bg-secondary/60 hover:border-hairline-strong hover:bg-secondary',
                    isSkuPurchasable(sku) ? 'cursor-pointer' : 'cursor-not-allowed border-dashed opacity-45',
                  ]"
                  :disabled="!isSkuPurchasable(sku)"
                  :aria-pressed="normalizeSkuId(sku.id) === selectedSkuId"
                  @click="selectedSkuId = normalizeSkuId(sku.id)"
                >
                  <div class="min-w-0">
                    <div class="font-semibold leading-snug text-foreground">{{ skuDisplayText(sku) }}</div>
                    <div class="mt-0.5 text-xs text-muted-foreground">{{ skuStockText(sku) }}</div>
                  </div>
                  <div class="shrink-0 text-right tabular-nums">
                    <div class="text-sm font-bold text-foreground">{{ formatPrice(skuOptionFinalPrice(sku), siteCurrency) }}</div>
                    <div v-if="skuOptionHasDiscount(sku)" class="text-[11px] text-muted-foreground line-through">
                      {{ formatPrice(sku.price_amount, siteCurrency) }}
                    </div>
                  </div>
                </button>
              </div>
              <p v-if="requiresSKUSelection" class="mt-2 text-xs text-amber-600">{{ t('productDetail.skuRequired') }}</p>
            </div>

            <!-- 前置订单信息填写与安全提示 -->
            <div v-if="manualFields.length > 0" ref="manualSectionRef" class="mt-5">
              <ProductDirectManualFields
                v-model="manualFormValues"
                :fields="manualFields"
                :errors="manualValidation.errors"
                :show-errors="manualSubmitAttempted"
              />
            </div>
            <div
              v-else-if="product.fulfillment_type === 'auto'"
              class="mt-5 flex items-start gap-2 rounded-lg bg-success-soft px-3 py-2 text-xs leading-relaxed text-success"
            >
              <Zap class="mt-0.5 h-3.5 w-3.5 shrink-0" aria-hidden="true" />
              <span>{{ t('storefront.directBuy.autoDeliveryHint') }}</span>
            </div>

            <!-- 数量（紧凑同行） -->
            <div class="mt-5 flex items-center justify-between gap-4">
              <h2 class="text-xs font-semibold text-muted-foreground">{{ t('productDetail.quantity') }}</h2>
              <div class="flex items-center overflow-hidden rounded-lg border bg-card">
                <button
                  type="button"
                  class="flex h-8 w-8 items-center justify-center text-foreground transition-colors hover:bg-secondary disabled:opacity-30"
                  :aria-label="t('productDetail.decrease')"
                  :disabled="quantity <= quantityEffectiveMin"
                  @click="quantity = Math.max(quantityEffectiveMin, quantity - 1)"
                >
                  <Minus class="h-3.5 w-3.5" :stroke-width="2.5" />
                </button>
                <input
                  type="text"
                  inputmode="numeric"
                  class="h-8 w-11 border-x bg-transparent text-center text-sm font-semibold tabular-nums text-foreground outline-none"
                  :aria-label="t('productDetail.quantity')"
                  :value="quantity"
                  @change="handleQuantityInput($event)"
                  @keydown.enter.prevent="($event.target as HTMLInputElement)?.blur()"
                />
                <button
                  type="button"
                  class="flex h-8 w-8 items-center justify-center text-foreground transition-colors hover:bg-secondary disabled:opacity-30"
                  :aria-label="t('productDetail.increase')"
                  :disabled="quantityEffectiveLimit !== null && quantity >= quantityEffectiveLimit"
                  @click="quantity = quantity + 1"
                >
                  <Plus class="h-3.5 w-3.5" :stroke-width="2.5" />
                </button>
              </div>
            </div>

            <!-- 行动按钮：极速直购主按钮占 85%，加购退为右侧小图标 -->
            <div ref="purchaseActionsRef" class="mt-5 space-y-2.5 border-t pt-5">
              <Alert v-if="cannotPurchaseReason" variant="destructive">
                <AlertDescription class="font-semibold">{{ cannotPurchaseReason }}</AlertDescription>
              </Alert>
              <Alert v-if="purchaseWarning" class="border-warning/40 text-warning">
                <AlertDescription class="font-semibold text-warning">{{ purchaseWarning }}</AlertDescription>
              </Alert>

              <Button v-if="requiresLogin" :class="[buyButton, 'w-full']" @click="goLogin">
                {{ t('productDetail.loginToBuy') }}
              </Button>
              <div v-else class="flex items-center gap-2.5">
                <Button :class="[buyButton, 'flex-1 gap-1.5']" :disabled="!canPurchase" @click="handleDirectBuy">
                  <span>{{ directPayButtonLabel }}</span>
                  <ArrowRight class="h-4 w-4" />
                </Button>
                <Button
                  variant="secondary"
                  class="h-12 w-12 shrink-0 rounded-xl px-0"
                  :disabled="!canPurchase"
                  :title="t('storefront.directBuy.addToCartHint')"
                  :aria-label="t('storefront.directBuy.addToCartHint')"
                  @click="addToCart"
                >
                  <ShoppingCart class="h-4 w-4" />
                </Button>
              </div>

              <p
                v-if="product.purchase_type === 'guest' && !requiresLogin"
                class="text-center text-xs text-muted-foreground"
              >
                {{ t('storefront.directBuy.guestFriendlyHint') }}
              </p>

              <AfterSalesNotice :titles="[product.title]" />

              <div v-if="canShareAffiliateLink" class="space-y-1 pt-1">
                <Button variant="ghost" size="sm" class="w-full" @click="copyAffiliateLink">
                  <Link2 class="h-3.5 w-3.5" /> {{ t('productDetail.copyAffiliateLink') }}
                </Button>
                <p v-if="affiliateRateHint" class="text-center text-xs text-muted-foreground">{{ affiliateRateHint }}</p>
              </div>
            </div>
          </div>

          <div v-if="contentHtml || relatedPosts.length" class="min-w-0 space-y-5 lg:col-span-7 lg:space-y-6">
            <section v-if="contentHtml" class="theme-float rounded-2xl bg-card p-5 md:p-8">
              <h2 class="mb-5 text-lg font-bold tracking-tight md:text-xl">{{ t('productDetail.details') }}</h2>
              <div
                v-html="contentHtml"
                class="prose prose-gray max-w-none theme-prose dark:prose-invert"
              ></div>
            </section>

            <section v-if="relatedPosts.length">
              <h2 class="mb-4 text-lg font-bold tracking-tight md:text-xl">{{ t('productDetail.relatedPosts') }}</h2>
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <router-link
                  v-for="rp in relatedPosts"
                  :key="rp.id"
                  :to="`/blog/${rp.slug}`"
                  class="theme-float group flex flex-col overflow-hidden rounded-2xl bg-card p-1.5"
                >
                  <div v-if="rp.thumbnail" class="h-32 overflow-hidden rounded-xl">
                    <img :src="getImageUrl(rp.thumbnail)" :alt="getLocalizedText(rp.title)" loading="lazy" class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105" />
                  </div>
                  <div class="flex flex-1 flex-col p-3.5">
                    <h3 class="mb-1.5 line-clamp-2 text-sm font-semibold">{{ getLocalizedText(rp.title) }}</h3>
                    <p v-if="rp.summary" class="mb-3 line-clamp-2 text-xs leading-relaxed text-muted-foreground">
                      {{ getLocalizedText(rp.summary) }}
                    </p>
                    <time class="mt-auto text-xs text-muted-foreground">{{ formatRelatedPostDate(rp.published_at) }}</time>
                  </div>
                </router-link>
              </div>
            </section>
          </div>
        </div>

        <div class="mt-8">
          <router-link :to="backToListTo" class="theme-pill-link gap-1">
            <ArrowLeft class="h-3.5 w-3.5" aria-hidden="true" />
            {{ t('productDetail.backToProducts') }}
          </router-link>
        </div>

        <!-- Mobile Fixed Purchase Bar -->
        <ProductMobileBar
          :visible="showMobileBar && !!product && !loading"
          :requires-login="requiresLogin"
          :can-purchase="canPurchase"
          :show-member-price="mobileBarShowMemberPrice"
          :member-price-display="mobileBarMemberPriceDisplay"
          :show-sku-promotion-price="mobileBarShowSkuPromotionPrice"
          :sku-promotion-price-display="mobileBarSkuPromotionPriceDisplay"
          :show-sku-price="mobileBarShowSkuPrice"
          :sku-price-display="mobileBarSkuPriceDisplay"
          :show-product-promotion-price="mobileBarShowProductPromotionPrice"
          :product-promotion-price-display="mobileBarProductPromotionPriceDisplay"
          :product-price-display="mobileBarProductPriceDisplay"
          @add-to-cart="addToCart"
          @buy-now="handleMobileBuyNow"
          @go-login="goLogin"
        />
      </div>

      <!-- Error State -->
      <EmptyState
        v-else
        size="lg"
        icon="alert"
        :title="t('productDetail.notFound')"
      >
        <template #action>
          <Button class="h-10 rounded-xl" @click="loadProduct">
            <RotateCw />
            {{ t('errorBoundary.retry') }}
          </Button>
          <Button variant="secondary" as-child class="h-10 rounded-xl">
            <router-link :to="backToListTo">{{ t('productDetail.backToProducts') }}</router-link>
          </Button>
        </template>
      </EmptyState>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowLeft, ArrowRight, Check, Clock, Link2, Lock, Minus, Plus, RotateCw, ShieldCheck, ShoppingCart, Tag, UserPlus, Zap } from 'lucide-vue-next'
import { getImageUrl } from '../utils/image'
import { processHtmlForDisplay } from '../utils/content'
import { useProductDetail } from '../composables/useProductDetail'
import ProductStage from '../components/product/ProductStage.vue'
import ProductDirectManualFields from '../components/product/ProductDirectManualFields.vue'
import { amountToCents, centsToAmount } from '../utils/money'
import { splitProductTitle } from '../utils/productTitle'
import { resolveDetailPrice } from '../utils/detailPrice'
import ProductMobileBar from '../components/product/ProductMobileBar.vue'
import BreadcrumbNav from '../components/BreadcrumbNav.vue'
import AfterSalesNotice from '../components/AfterSalesNotice.vue'
import EmptyState from '../components/EmptyState.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'

const { t } = useI18n()

const purchaseActionsRef = ref<HTMLElement | null>(null)
const buyPanelRef = ref<HTMLElement | null>(null)
const manualSectionRef = ref<HTMLElement | null>(null)
const showMobileBar = ref(false)
let observer: IntersectionObserver | null = null

const setupMobileBarObserver = () => {
  if (observer) observer.disconnect()
  if (!purchaseActionsRef.value) return
  observer = new IntersectionObserver(
    (entries) => {
      const entry = entries[0]
      if (entry) {
        showMobileBar.value = !entry.isIntersecting
      }
    },
    { threshold: 0.1 }
  )
  observer.observe(purchaseActionsRef.value)
}

const {
  getLocalizedText, siteCurrency, formatPrice,
  getPurchaseTypeLabel, getFulfillmentTypeLabel, getStockBadgeVariant, getStockStatusLabel,
  hasPromotionPrice, getPromotionPriceAmount, getPromotionSaveAmount,
  hasSkuPromotionPrice, getSkuPromotionSaveAmount,
  hasPromotionRules, getPromotionRules,
  formatPromotionRule, formatWholesaleTier, formatRelatedPostDate, normalizeSkuId,
  loading, product, relatedPosts, currentImage, selectedSkuId, quantity, purchaseWarning,
  activeSkus, selectedSku,
  selectedSkuMemberPrice, hasMemberPrice,
  hasSelectedSkuWholesalePrice, selectedSkuWholesaleFinalIsMember, selectedSkuWholesaleFinalPrice,
  selectedSkuWholesaleRules,
  selectedSkuPromotionPrice, selectedSkuPromotionFinalIsMember, selectedSkuPromotionFinalPrice,
  showSelectedSkuMemberBadge,
  isSkuPurchasable, skuDisplayText, skuStockText,
  skuOptionFinalPrice, skuOptionHasDiscount,
  manualFields, manualFormValues, manualSubmitAttempted, manualValidation,
  quantityEffectiveLimit, quantityEffectiveMin, handleQuantityInput,
  requiresLogin, requiresSKUSelection, canPurchase, cannotPurchaseReason,
  categoryName, images,
  backToListTo,
  addToCart, buyNow, goLogin, loadProduct,
  canShareAffiliateLink, copyAffiliateLink, affiliateRateHint,
  mobileBarShowMemberPrice, mobileBarMemberPriceDisplay,
  mobileBarShowSkuPromotionPrice, mobileBarSkuPromotionPriceDisplay,
  mobileBarShowSkuPrice, mobileBarSkuPriceDisplay,
  mobileBarShowProductPromotionPrice, mobileBarProductPromotionPriceDisplay, mobileBarProductPriceDisplay,
} = useProductDetail({
  onLoaded: () => setupMobileBarObserver(),
  validateInlineManualForm: true,
})

const buyButton = 'h-12 rounded-xl bg-primary font-semibold text-primary-foreground hover:bg-primary-hover'

const TONE = {
  member: 'text-amber-700 dark:text-amber-300',
  wholesale: 'text-emerald-700 dark:text-emerald-300',
  promotion: 'text-rose-600 dark:text-rose-300',
}

const titleParts = computed(() => splitProductTitle(getLocalizedText(product.value?.title)))
const contentHtml = computed(() => processHtmlForDisplay(getLocalizedText(product.value?.content)))
const onlyDefaultSku = computed(() => activeSkus.value.length === 1 && skuDisplayText(activeSkus.value[0]) === t('productDetail.skuFallback'))

const price = computed(() => {
  const sku = selectedSku.value
  const item = product.value
  const resolved = resolveDetailPrice({
    skuPrice: sku?.price_amount,
    wholesale: sku && hasSelectedSkuWholesalePrice.value
      ? { final: selectedSkuWholesaleFinalPrice.value, isMember: selectedSkuWholesaleFinalIsMember.value }
      : undefined,
    skuPromotion: sku && hasSkuPromotionPrice(sku)
      ? {
          price: selectedSkuPromotionPrice.value,
          save: getSkuPromotionSaveAmount(sku),
          memberFinal: selectedSkuPromotionFinalIsMember.value ? selectedSkuPromotionFinalPrice.value : undefined,
        }
      : undefined,
    memberPrice: hasMemberPrice.value ? selectedSkuMemberPrice.value : undefined,
    productPrice: item?.price_amount,
    productPromotion: hasPromotionPrice(item)
      ? { price: getPromotionPriceAmount(item), save: getPromotionSaveAmount(item) }
      : undefined,
  })
  const saved = `${t('products.saveAmount')} ${formatPrice(resolved.saved, siteCurrency.value)}`
  const tag = { member: t('products.memberPriceTag'), wholesale: t('products.wholesaleTag') }[resolved.kind as 'member' | 'wholesale']
  return {
    final: resolved.final,
    original: resolved.original,
    tone: resolved.kind ? TONE[resolved.kind] : '',
    note: resolved.kind ? (tag ? `${tag} · ${saved}` : saved) : '',
  }
})

const directPayButtonLabel = computed(() => {
  const cents = amountToCents(price.value.final)
  if (cents === null) return t('storefront.directBuy.proceedToPay')
  const totalDisplay = formatPrice(centsToAmount(cents * quantity.value), siteCurrency.value)
  return t('storefront.directBuy.proceedToPayWithAmount', { amount: totalDisplay })
})

const handleDirectBuy = () => {
  buyNow()
}

const handleMobileBuyNow = () => {
  const ok = buyNow()
  if (!ok && manualFields.value.length > 0 && !manualValidation.value.valid) {
    const target = manualSectionRef.value ?? buyPanelRef.value
    target?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  }
}

onUnmounted(() => {
  if (observer) {
    observer.disconnect()
    observer = null
  }
})
</script>

<style scoped>
@media (min-width: 1024px) {
  .buy-panel {
    max-height: calc(100vh - 7rem);
  }
}
</style>
