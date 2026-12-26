<template>
  <!-- row：列表模式的表格行。列宽与 ProductCatalog 里的表头保持一致（见 rowColsClass） -->
  <article
    v-if="row"
    class="prow group relative cursor-pointer items-center gap-x-4 rounded-xl bg-secondary/60 p-2.5 md:pr-3 focus-visible:outline-2 focus-visible:outline-primary max-md:flex max-md:gap-3 md:px-3"
    :class="[rowColsClass, soldOut && 'opacity-55']"
    role="link"
    tabindex="0"
    @click="$emit('click', product.slug)"
    @keydown.enter="$emit('click', product.slug)"
  >
    <div class="flex min-w-0 items-center gap-3 max-md:flex-1">
      <div
        class="relative grid h-12 w-12 shrink-0 place-items-center overflow-hidden rounded-xl border bg-secondary md:h-13 md:w-13"
        :class="soldOut && 'grayscale'"
      >
        <img v-if="hasImage" :src="displayImageSrc" :alt="title" loading="lazy" decoding="async" class="h-full w-full object-cover" @error="handleImageError" />
        <span v-else aria-hidden="true" class="text-base font-bold text-foreground">{{ monogram }}</span>
      </div>
      <div class="min-w-0">
        <h3 class="flex items-center gap-2 text-sm font-semibold leading-snug md:text-[15px]">
          <span class="line-clamp-2 md:line-clamp-1">{{ title }}</span>
          <span v-if="flag" class="pcard-flag shrink-0 max-md:hidden" :class="flag.class">{{ flag.label }}</span>
        </h3>
        <p v-if="description" class="mt-0.5 truncate text-[13px] text-muted-foreground max-md:hidden">{{ description }}</p>
        <p class="mt-1 flex items-center gap-1.5 truncate text-xs text-muted-foreground empty:hidden">
          <span class="inline-flex min-w-0 items-center gap-1 overflow-hidden whitespace-nowrap md:hidden">
            <Zap v-if="product.fulfillment_type === 'auto'" class="h-3 w-3 shrink-0 text-success" aria-hidden="true" />
            <Clock v-else class="h-3 w-3 shrink-0 text-muted-foreground" aria-hidden="true" />
            {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
          </span>
          <span class="shrink-0 md:hidden" :class="stock.text">{{ getStockStatusLabel(product) }}</span>
          <span v-for="(tag, tagIndex) in (product.tags ?? []).slice(0, maxTags)" :key="tagIndex" class="truncate rounded bg-card px-1.5 leading-5 max-md:hidden">
            {{ tag }}
          </span>
        </p>
      </div>
    </div>

    <span class="max-md:hidden">
      <span class="inline-flex h-6 items-center gap-1 rounded-md border bg-card px-2 text-xs font-medium text-foreground">
        <Zap v-if="product.fulfillment_type === 'auto'" class="h-3 w-3 shrink-0 text-success" aria-hidden="true" />
        <Clock v-else class="h-3 w-3 shrink-0 text-muted-foreground" aria-hidden="true" />
        {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
      </span>
    </span>

    <span class="flex min-w-0 items-center gap-1.5 text-[13px] max-md:hidden" :class="stock.text">
      <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="stock.dot" aria-hidden="true"></span>
      <span class="truncate">{{ getStockStatusLabel(product) }}</span>
    </span>

    <div class="flex shrink-0 flex-col items-end tabular-nums">
      <span v-if="price.discounted" class="theme-price-original text-[11px] leading-tight"
        :aria-label="t('products.originalPriceAria', { price: formatPrice(product.price_amount, siteCurrency) })">
        {{ formatPrice(product.price_amount, siteCurrency) }}
      </span>
      <span class="flex items-baseline gap-1 whitespace-nowrap" :class="price.class" :aria-label="price.aria">
        <b class="text-[18px] font-bold leading-tight tracking-tight">{{ formatPrice(price.amount, siteCurrency) }}</b>
      </span>
    </div>

    <button
      type="button"
      class="inline-flex h-9 shrink-0 items-center justify-center gap-1.5 rounded-lg bg-primary px-3 text-[13px] font-semibold text-primary-foreground transition-colors hover:bg-primary-hover disabled:pointer-events-none disabled:bg-secondary disabled:text-muted-foreground max-md:w-9 max-md:px-0"
      :aria-label="t('products.quickBuyAria')"
      :disabled="soldOut"
      @click.stop="$emit('quickBuy', product)"
      @keydown.enter.stop
    >
      <ArrowRight v-if="!soldOut" class="h-4 w-4 md:hidden" />
      <span class="max-md:hidden">{{ soldOut ? t('quickBuy.soldOut') : t('products.quickBuy') }}</span>
    </button>
  </article>

  <!-- 极简纯白旗舰套餐大卡：品牌图标 + 标题/交付标签 + 一句话简介 + 直露多规格价格胶囊 + 单一主行动按钮 -->
  <article
    v-else
    class="pcard theme-float relative flex h-full cursor-pointer flex-col justify-between rounded-2xl bg-card p-5 text-card-foreground max-sm:flex-row max-sm:items-center max-sm:gap-3 max-sm:p-4 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary sm:p-6"
    :class="soldOut && 'pcard-soldout'"
    role="link"
    tabindex="0"
    @click="$emit('click', product.slug)"
    @keydown.enter="$emit('click', product.slug)"
  >
    <div class="min-w-0 space-y-3.5 max-sm:flex-1">
      <!-- 顶栏：图标 + 套餐主名称 + 交付方式与库存状态 -->
      <div class="flex items-start gap-3.5">
        <div
          class="grid h-12 w-12 shrink-0 place-items-center overflow-hidden rounded-xl border bg-secondary sm:h-13 sm:w-13"
          :class="[soldOut && 'grayscale', !hasImage && 'max-sm:hidden']"
        >
          <img
            v-if="hasImage"
            :src="displayImageSrc"
            alt=""
            loading="lazy"
            decoding="async"
            class="h-full w-full object-cover"
            @error="handleImageError"
          />
          <span v-else aria-hidden="true" class="text-lg font-bold text-foreground">{{ monogram }}</span>
        </div>

        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-base font-bold leading-snug tracking-tight text-foreground sm:text-[18px]">
              {{ titleParts.name }}
            </h3>
            <span v-if="flag" class="pcard-chip font-semibold" :class="flag.class">{{ flag.label }}</span>
          </div>

          <div class="mt-1.5 flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs">
            <span class="inline-flex items-center gap-1 rounded-md bg-secondary px-2 py-0.5 font-medium text-foreground">
              <Zap v-if="product.fulfillment_type === 'auto'" class="h-3 w-3 shrink-0 text-success" aria-hidden="true" />
              <Clock v-else class="h-3 w-3 shrink-0 text-muted-foreground" aria-hidden="true" />
              {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
            </span>

            <span class="inline-flex items-center gap-1.5 font-medium" :class="stock.text">
              <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="stock.dot" aria-hidden="true"></span>
              <span>{{ getStockStatusLabel(product) }}</span>
            </span>

            <span
              v-for="chip in chips"
              :key="chip"
              class="pcard-chip bg-secondary/70 text-ink-secondary"
            >
              {{ chip }}
            </span>
          </div>
        </div>
      </div>

      <!-- 简介摘要 -->
      <p v-if="description" class="line-clamp-2 max-sm:hidden text-[13.5px] leading-relaxed text-muted-foreground">
        {{ description }}
      </p>

      <!-- 核心升级：多规格商品在卡片上直露各规格名称与单价，点击即带入该规格打开直购面板 -->
      <div v-if="previewSkus.length > 1" class="space-y-1.5 pt-0.5 max-sm:hidden">
        <div class="text-xs font-medium text-muted-foreground">{{ t('storefront.card.skuPreviewLabel') }}</div>
        <div class="flex flex-wrap gap-1.5">
          <button
            v-for="sku in previewSkus.slice(0, 4)"
            :key="sku.id"
            type="button"
            class="inline-flex items-center gap-1.5 rounded-lg border bg-secondary/60 px-2.5 py-1.5 text-xs transition-colors hover:border-hairline-strong hover:bg-secondary focus-visible:outline-2 focus-visible:outline-primary"
            @click.stop="$emit('quickBuy', product, normalizeSkuId(sku.id))"
            @keydown.enter.stop
          >
            <span class="max-w-[11rem] truncate font-medium text-foreground">{{ skuLabel(sku) }}</span>
            <span class="font-bold tabular-nums text-foreground">{{ formatPrice(skuPriceAmount(sku), siteCurrency) }}</span>
          </button>
          <button
            v-if="previewSkus.length > 4"
            type="button"
            class="inline-flex items-center rounded-lg border bg-card px-2.5 py-1.5 text-xs font-medium text-muted-foreground transition-colors hover:border-hairline-strong hover:text-foreground"
            @click.stop="$emit('quickBuy', product)"
            @keydown.enter.stop
          >
            {{ t('storefront.card.moreSkus', { count: previewSkus.length - 4 }) }}
          </button>
        </div>
      </div>
    </div>

    <!-- 底栏：起始价格 + 单一高对比主行动按钮 -->
    <div class="mt-5 flex items-end justify-between gap-3 border-t pt-4 max-sm:mt-0 max-sm:shrink-0 max-sm:flex-col max-sm:gap-2 max-sm:border-0 max-sm:pt-0">
      <div class="flex flex-col tabular-nums max-sm:items-end">
        <span v-if="price.discounted" class="theme-price-original text-xs leading-tight"
          :aria-label="t('products.originalPriceAria', { price: formatPrice(product.price_amount, siteCurrency) })">
          {{ formatPrice(product.price_amount, siteCurrency) }}
        </span>
        <span class="flex items-baseline gap-1 whitespace-nowrap" :class="price.class" :aria-label="price.aria">
          <b class="text-xl font-extrabold leading-tight tracking-tight sm:text-2xl">{{ formatPrice(price.amount, siteCurrency) }}</b>
          <span v-if="hasMultipleSkuPrices" class="ml-0.5 text-xs font-medium text-muted-foreground">{{ t('storefront.card.priceFrom') }}</span>
        </span>
      </div>

      <button
        type="button"
        class="pcard-buy inline-flex h-9 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg bg-primary px-4 text-[13.5px] font-semibold text-primary-foreground transition-colors hover:bg-primary-hover focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:pointer-events-none disabled:bg-secondary disabled:text-muted-foreground"
        :aria-label="soldOut ? undefined : `${t('storefront.card.selectPlan')} ${title}`"
        :disabled="soldOut"
        @click.stop="$emit('quickBuy', product)"
        @keydown.enter.stop
      >
        <span>{{ soldOut ? t('quickBuy.soldOut') : t('storefront.card.selectPlan') }}</span>
        <ArrowRight v-if="!soldOut" class="h-3.5 w-3.5 max-sm:hidden" aria-hidden="true" />
      </button>
    </div>
  </article>
</template>

<script lang="ts">
/** 列表模式的列：商品 | 交付方式 | 库存 | 价格 | 购买。表头和每一行共用，才能对齐 */
export const rowColsClass = 'md:grid md:grid-cols-[minmax(0,1fr)_6.5rem_8.5rem_8rem_5.25rem]'
</script>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { computed, ref, watch } from 'vue'
import { ArrowRight, Clock, Zap } from 'lucide-vue-next'
import { useAppStore } from '../stores/app'
import { getFirstImageUrl, getImageUrl } from '../utils/image'
import { buildSkuDisplayText, normalizeSkuId } from '../utils/sku'
import { splitProductTitle } from '../utils/productTitle'
import { useLocalized, useProductLabels } from '../composables/useProduct'

const props = withDefaults(defineProps<{
  product: any
  maxTags?: number
  /** 列表模式的表格行，需放在使用 rowColsClass 表头的容器里 */
  row?: boolean
}>(), {
  maxTags: 2,
  row: false,
})

defineEmits<{
  click: [slug: string]
  quickBuy: [product: any, skuId?: number]
}>()

const { t } = useI18n()
const appStore = useAppStore()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const {
  getFulfillmentTypeLabel,
  getStockStatusLabel,
  isSoldOut,
  hasPromotionPrice,
  getPromotionPriceAmount,
  hasSkuPromotionPrice,
  getSkuPromotionPriceAmount,
  hasPromotionRules,
  hasWholesalePrices,
  getCardExclusivePrice,
} = useProductLabels()
const exclusivePrice = computed(() => getCardExclusivePrice(props.product))

const title = computed(() => getLocalizedText(props.product.title))
const titleParts = computed(() => splitProductTitle(title.value))
const chips = computed(() => [...new Set([...titleParts.value.notes, ...(props.product.tags ?? []).slice(0, props.maxTags)])])
const soldOut = computed(() => isSoldOut(props.product))
const description = computed(() => getLocalizedText(props.product.description))

const previewSkus = computed(() => {
  const rows = Array.isArray(props.product?.skus) ? props.product.skus : []
  return rows.filter((sku: any) => Boolean(sku?.is_active))
})

const skuLabel = (sku: any) => buildSkuDisplayText({
  skuCode: sku?.sku_code,
  specValues: sku?.spec_values,
  fallback: t('productDetail.skuFallback'),
  locale: appStore.locale,
})

const skuPriceAmount = (sku: any) => {
  if (hasSkuPromotionPrice(sku)) {
    return getSkuPromotionPriceAmount(sku)
  }
  return sku?.price_amount ?? props.product?.price_amount
}

const hasMultipleSkuPrices = computed(() => {
  if (previewSkus.value.length <= 1) return false
  const distinct = new Set(previewSkus.value.map((sku: any) => String(skuPriceAmount(sku))))
  return distinct.size > 1
})

const price = computed(() => {
  const p = props.product
  if (exclusivePrice.value !== null) {
    return { amount: exclusivePrice.value, discounted: true, class: 'text-amber-700 dark:text-amber-300', aria: undefined }
  }
  if (hasPromotionPrice(p)) {
    const amount = getPromotionPriceAmount(p)
    return { amount, discounted: true, class: 'theme-price-promotion', aria: t('products.promotionPriceAria', { price: formatPrice(amount, siteCurrency.value) }) }
  }
  return { amount: p.price_amount, discounted: false, class: soldOut.value ? 'text-muted-foreground' : '', aria: t('products.priceAria', { price: formatPrice(p.price_amount, siteCurrency.value) }) }
})

const deal = computed(() => {
  const p = props.product
  if (exclusivePrice.value !== null) return { label: t('products.memberPriceTag'), class: 'bg-amber-500/15 text-amber-700 dark:text-amber-300' }
  if (hasPromotionPrice(p)) return { label: t('products.promotionTag'), class: 'bg-danger-soft text-danger' }
  if (hasWholesalePrices(p)) return { label: t('products.wholesaleTag'), class: 'bg-success-soft text-success' }
  if (hasPromotionRules(p)) return { label: t('products.promotionBadge'), class: 'bg-warm-soft text-warm' }
  return null
})

const flag = computed(() => soldOut.value && props.row
  ? { label: t('products.stockStatus.outOfStock'), class: 'bg-foreground text-background' }
  : deal.value)

const stock = computed(() => ({
  low_stock: { text: 'text-warning', dot: 'bg-warning' },
  out_of_stock: { text: 'text-muted-foreground', dot: 'bg-muted-foreground/45' },
} as Record<string, { text: string; dot: string }>)[props.product?.stock_status] ?? { text: 'text-ink-secondary', dot: 'bg-success' })

const monogram = computed(() => Array.from(title.value.trim())[0] ?? '')

const imageErrored = ref(false)
const attemptIdx = ref(0)

const imageCandidates = computed<string[]>(() => {
  const arr: string[] = []
  const primary = getFirstImageUrl(props.product?.images)
  if (primary) arr.push(primary)
  const categoryIcon = props.product?.category?.icon
  if (categoryIcon) {
    const resolved = getImageUrl(categoryIcon)
    if (resolved && resolved !== primary) arr.push(resolved)
  }
  return arr
})

const displayImageSrc = computed(() => imageCandidates.value[attemptIdx.value] ?? '')
const hasImage = computed(() => Boolean(displayImageSrc.value) && !imageErrored.value)

watch(imageCandidates, () => {
  attemptIdx.value = 0
  imageErrored.value = false
}, { deep: true })

const handleImageError = () => {
  if (attemptIdx.value < imageCandidates.value.length - 1) {
    attemptIdx.value++
  } else {
    imageErrored.value = true
  }
}
</script>

<style scoped>
.pcard {
  transition: box-shadow 180ms ease, transform 180ms ease;
}
.pcard-soldout h3,
.pcard-soldout b {
  color: var(--ui-text-muted);
}
.pcard-chip {
  border-radius: 6px;
  padding: 0 0.4375rem;
  font-size: 12px;
  line-height: 22px;
}

@media (hover: hover) {
  .pcard:not(.pcard-soldout):hover {
    box-shadow: 0 0 0 1px var(--ui-border-strong), var(--ui-shadow-soft);
    transform: translateY(-1px);
  }
}

.prow {
  transition: background-color 180ms ease;
}
@media (hover: hover) {
  .prow:hover {
    background: var(--ui-bg-muted);
  }
}

.pcard-flag {
  border-radius: 6px;
  padding: 0 0.45rem;
  font-size: 11px;
  font-weight: 700;
  line-height: 20px;
}
</style>
