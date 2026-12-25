<template>
  <!-- row：列表模式的表格行。列宽与 ProductCatalog 里的表头保持一致（见 rowColsClass） -->
  <article
    v-if="row"
    class="prow group relative cursor-pointer items-center gap-x-4 rounded-2xl bg-secondary/60 p-2 md:pr-3 focus-visible:outline-2 focus-visible:outline-primary max-md:flex max-md:gap-3 md:px-3"
    :class="[rowColsClass, soldOut && 'opacity-55']"
    :style="{ '--h': hue }"
    role="link"
    tabindex="0"
    @click="$emit('click', product.slug)"
    @keydown.enter="$emit('click', product.slug)"
  >
    <div class="flex min-w-0 items-center gap-3 max-md:flex-1">
      <div
        class="relative grid h-14 w-14 shrink-0 place-items-center overflow-hidden rounded-xl md:h-16 md:w-16"
        :class="[hasImage ? 'bg-muted' : 'bg-[hsl(var(--h)_62%_94%)] dark:bg-[hsl(var(--h)_32%_17%)]', soldOut && 'grayscale']"
      >
        <template v-if="hasImage">
          <img :src="displayImageSrc" alt="" aria-hidden="true" loading="lazy" decoding="async" class="absolute inset-0 h-full w-full scale-150 object-cover opacity-60 blur-lg saturate-150" />
          <img :src="displayImageSrc" :alt="title" loading="lazy" decoding="async" class="relative h-9 w-9 rounded-lg object-cover md:h-10 md:w-10" @error="handleImageError" />
        </template>
        <span v-else aria-hidden="true" class="text-xl font-extrabold text-[hsl(var(--h)_55%_38%)] dark:text-[hsl(var(--h)_55%_76%)]">{{ monogram }}</span>
      </div>
      <div class="min-w-0">
        <h3 class="flex items-center gap-2 text-sm font-semibold leading-snug md:text-[15px]">
          <span class="line-clamp-2 md:line-clamp-1">{{ title }}</span>
          <span v-if="flag" class="pcard-flag shrink-0 max-md:hidden" :class="flag.class">{{ flag.label }}</span>
        </h3>
        <!-- 小屏没有独立的列，交付方式和库存并到标题下面 -->
        <p v-if="description" class="mt-0.5 truncate text-[13px] text-muted-foreground max-md:hidden">{{ description }}</p>
        <p class="mt-1 flex items-center gap-1.5 truncate text-xs text-muted-foreground empty:hidden">
          <span class="inline-flex min-w-0 items-center gap-1 overflow-hidden whitespace-nowrap md:hidden">
            <Zap v-if="product.fulfillment_type === 'auto'" class="h-3 w-3 shrink-0 fill-current text-info" aria-hidden="true" />
            <Clock v-else class="h-3 w-3 shrink-0 text-amber-600 dark:text-amber-300" aria-hidden="true" />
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
      <span
        class="inline-flex h-6 items-center gap-1 rounded-full bg-card px-2.5 text-xs font-medium text-foreground"
      >
        <Zap v-if="product.fulfillment_type === 'auto'" class="h-3 w-3 shrink-0 fill-current text-info" aria-hidden="true" />
        <Clock v-else class="h-3 w-3 shrink-0 text-amber-600 dark:text-amber-300" aria-hidden="true" />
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
        <b class="text-[19px] font-bold leading-tight tracking-tight">{{ formatPrice(price.amount, '') }}</b>
        <span v-if="siteCurrency" class="text-[11px] font-semibold text-muted-foreground">{{ siteCurrency }}</span>
      </span>
    </div>

    <button
      type="button"
      class="prow-buy inline-flex h-9 shrink-0 items-center justify-center gap-1.5 rounded-lg bg-primary text-[13px] font-semibold text-primary-foreground hover:bg-primary-hover disabled:pointer-events-none disabled:bg-secondary disabled:text-muted-foreground max-md:w-9"
      :aria-label="t('products.quickBuyAria')"
      :disabled="soldOut"
      @click.stop="$emit('quickBuy', product)"
      @keydown.enter.stop
    >
      <ShoppingCart v-if="!soldOut" class="h-4 w-4 md:h-3.5 md:w-3.5" />
      <span class="max-md:hidden">{{ soldOut ? t('quickBuy.soldOut') : t('products.quickBuy') }}</span>
    </button>
  </article>

  <!-- 卡片：先套餐名，再地区 / 质保等差异，最后价格。小屏压成一行，一屏能多看几个 -->
  <article
    v-else
    class="pcard theme-float relative flex h-full cursor-pointer items-center gap-3 rounded-2xl bg-card p-4 text-card-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary sm:flex-col sm:items-stretch sm:gap-0 sm:p-5"
    :class="soldOut && 'pcard-soldout'"
    role="link"
    tabindex="0"
    @click="$emit('click', product.slug)"
    @keydown.enter="$emit('click', product.slug)"
  >
    <div class="flex min-w-0 flex-1 items-start gap-3">
      <img
        v-if="hasImage"
        :src="displayImageSrc"
        alt=""
        loading="lazy"
        decoding="async"
        class="h-12 w-12 shrink-0 rounded-xl object-cover sm:h-14 sm:w-14"
        :class="soldOut && 'grayscale'"
        @error="handleImageError"
      />
      <div class="min-w-0 flex-1">
        <h3 class="text-[15px] font-semibold leading-snug sm:text-[17px]">{{ titleParts.name }}</h3>
        <p v-if="chips.length || flag || lowStock" class="mt-2 flex flex-wrap items-center gap-1.5 text-xs">
          <span v-if="flag" class="pcard-chip font-semibold" :class="flag.class">{{ flag.label }}</span>
          <span v-for="chip in chips" :key="chip" class="pcard-chip bg-secondary text-ink-secondary">{{ chip }}</span>
          <span v-if="lowStock" class="font-medium text-warning">{{ getStockStatusLabel(product) }}</span>
        </p>
        <p v-if="description" class="mt-2 line-clamp-2 text-[13px] leading-relaxed text-muted-foreground max-sm:hidden">{{ description }}</p>
      </div>
    </div>

    <div class="flex shrink-0 flex-col items-end gap-2 sm:mt-5 sm:flex-row sm:items-end sm:justify-between">
      <div class="flex flex-col tabular-nums max-sm:items-end">
        <span v-if="price.discounted" class="theme-price-original text-xs leading-tight"
          :aria-label="t('products.originalPriceAria', { price: formatPrice(product.price_amount, siteCurrency) })">
          {{ formatPrice(product.price_amount, siteCurrency) }}
        </span>
        <span class="flex items-baseline gap-1 whitespace-nowrap" :class="price.class" :aria-label="price.aria">
          <b class="text-lg font-bold leading-tight tracking-tight sm:text-2xl">{{ formatPrice(price.amount, '') }}</b>
          <span v-if="siteCurrency" class="text-xs font-medium text-muted-foreground">{{ siteCurrency }}</span>
        </span>
      </div>
      <button
        type="button"
        class="pcard-buy h-9 shrink-0 whitespace-nowrap rounded-lg bg-primary-soft px-4 text-sm font-semibold text-primary transition-colors hover:bg-primary hover:text-primary-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:pointer-events-none disabled:bg-secondary disabled:text-muted-foreground"
        :aria-label="soldOut ? undefined : `${t('products.quickBuy')} ${title}`"
        :disabled="soldOut"
        @click.stop="$emit('quickBuy', product)"
        @keydown.enter.stop
      >
        {{ soldOut ? t('quickBuy.soldOut') : t('products.quickBuy') }}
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
import { Clock, ShoppingCart, Zap } from 'lucide-vue-next'
import { getFirstImageUrl, getImageUrl, placeholderHue } from '../utils/image'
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
  quickBuy: [product: any]
}>()

const { t } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const { getFulfillmentTypeLabel, getStockStatusLabel, isSoldOut, hasPromotionPrice, getPromotionPriceAmount, hasPromotionRules, hasWholesalePrices, getCardExclusivePrice } = useProductLabels()
const exclusivePrice = computed(() => getCardExclusivePrice(props.product))

const title = computed(() => getLocalizedText(props.product.title))
const titleParts = computed(() => splitProductTitle(title.value))
const chips = computed(() => [...new Set([...titleParts.value.notes, ...(props.product.tags ?? []).slice(0, props.maxTags)])])
const lowStock = computed(() => props.product?.stock_status === 'low_stock')
const soldOut = computed(() => isSoldOut(props.product))
const description = computed(() => getLocalizedText(props.product.description))

const price = computed(() => {
  const p = props.product
  if (exclusivePrice.value !== null) {
    return { amount: exclusivePrice.value, discounted: true, class: 'text-amber-600 dark:text-amber-300', aria: undefined }
  }
  if (hasPromotionPrice(p)) {
    const amount = getPromotionPriceAmount(p)
    return { amount, discounted: true, class: 'theme-price-promotion', aria: t('products.promotionPriceAria', { price: formatPrice(amount, siteCurrency.value) }) }
  }
  return { amount: p.price_amount, discounted: false, class: soldOut.value ? 'text-muted-foreground' : '', aria: t('products.priceAria', { price: formatPrice(p.price_amount, siteCurrency.value) }) }
})

// 封面左上角只放一个最重要的优惠标记
const deal = computed(() => {
  const p = props.product
  if (exclusivePrice.value !== null) return { label: t('products.memberPriceTag'), class: 'bg-amber-400 text-black' }
  if (hasPromotionPrice(p)) return { label: t('products.promotionTag'), class: 'bg-danger text-white' }
  if (hasWholesalePrices(p)) return { label: t('products.wholesaleTag'), class: 'bg-success text-white dark:bg-emerald-950 dark:text-emerald-200' }
  if (hasPromotionRules(p)) return { label: t('products.promotionBadge'), class: 'bg-warm text-white dark:bg-amber-900 dark:text-amber-200' }
  return null
})

const flag = computed(() => soldOut.value && props.row
  ? { label: t('products.stockStatus.outOfStock'), class: 'bg-foreground text-background' }
  : deal.value)

const stock = computed(() => ({
  low_stock: { text: 'font-medium text-warning', dot: 'bg-warning' },
  out_of_stock: { text: 'text-muted-foreground', dot: 'bg-muted-foreground/50' },
} as Record<string, { text: string; dot: string }>)[props.product?.stock_status] ?? { text: 'text-muted-foreground', dot: 'bg-success' })

// 无图时用标题首字，托盘和字的色相由商品 id 派生
const monogram = computed(() => Array.from(title.value.trim())[0] ?? '')
const hue = computed(() => placeholderHue(props.product?.id))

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
  transition: box-shadow 200ms;
}
.pcard-soldout h3,
.pcard-soldout b {
  color: var(--ui-text-muted);
}
.pcard-chip {
  border-radius: 6px;
  padding: 0 0.4375rem;
  line-height: 22px;
}

@media (hover: hover) {
  .pcard:not(.pcard-soldout):hover {
    box-shadow: 0 0 0 1.5px var(--ui-accent);
  }
  .pcard:not(.pcard-soldout):hover .pcard-buy {
    background: var(--ui-accent);
    color: var(--ui-text-on-accent);
  }
}

.prow {
  transition: background-color 200ms;
}
@media (hover: hover) {
  .prow:hover {
    background: var(--ui-bg-muted);
  }
}

.pcard-flag {
  border-radius: 999px;
  padding: 0 0.5rem;
  font-size: 11px;
  font-weight: 700;
  line-height: 22px;
}

</style>
