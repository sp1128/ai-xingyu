<template>
  <div ref="rootRef">
    <div class="container mx-auto px-4">
      <!-- 工具栏：大屏分类胶囊在左、轻量搜索在右并吸顶；小屏分类吸顶 -->
      <div class="catalog-toolbar lg:sticky lg:top-16 lg:z-20 lg:flex lg:items-center lg:gap-6 lg:bg-background/92 lg:py-3 lg:backdrop-blur-md" :class="showFilters ? 'contents' : 'hidden'">
        <div class="relative lg:order-2 lg:ml-auto lg:w-64 lg:shrink-0">
          <Search class="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          <input
            v-model="searchQuery"
            type="search"
            class="catalog-search theme-float h-10 w-full rounded-lg bg-card pl-9 pr-10 text-base text-foreground placeholder:text-muted-foreground focus:outline-2 focus:outline-primary lg:h-9 lg:text-sm"
            :placeholder="t('products.searchPlaceholder')"
            :aria-label="t('products.searchPlaceholder')"
            @keydown.enter="onSearch"
          />
          <button
            v-if="searchQuery"
            type="button"
            class="absolute inset-y-0 right-0 flex w-10 items-center justify-center text-muted-foreground transition-colors hover:text-foreground"
            :aria-label="t('products.clearFilters')"
            @click="clearSearch"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

        <nav
          class="sticky top-16 z-20 -mx-4 mt-1 bg-background/92 px-4 pb-2.5 pt-2 backdrop-blur-md lg:static lg:mt-0 lg:mx-0 lg:min-w-0 lg:flex-1 lg:bg-transparent lg:p-0 lg:backdrop-blur-none"
          :aria-label="t('products.categoryLabel')"
        >
          <div ref="tabsRef" class="catalog-tabs flex gap-1.5 overflow-x-auto lg:flex-wrap lg:overflow-visible">
            <button type="button" :class="tabClass(selectedCategory === null)" :aria-pressed="selectedCategory === null" @click="selectCategory(null)">
              {{ t('products.allCategories') }}
            </button>
            <button
              v-for="group in categoryGroups"
              :key="group.id"
              type="button"
              :class="tabClass(activeGroup?.id === group.id)"
              :aria-pressed="activeGroup?.id === group.id"
              @click="selectCategory(group.id)"
            >
              <img v-if="group.icon" :src="getImageUrl(group.icon)" alt="" loading="lazy" class="h-4 w-4 shrink-0 rounded object-cover" />
              {{ getLocalizedText(group.name) }}
            </button>
          </div>
          <!-- 当前一级分类的子分类 -->
          <div v-if="activeGroup?.children.length" class="catalog-tabs mt-2 flex gap-4 overflow-x-auto lg:flex-wrap lg:overflow-visible">
            <button
              v-for="child in activeGroup.children"
              :key="child.id"
              type="button"
              class="h-7 shrink-0 whitespace-nowrap text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary"
              :class="selectedCategory === child.id ? 'font-semibold text-primary underline underline-offset-4' : 'text-muted-foreground hover:text-foreground'"
              :aria-pressed="selectedCategory === child.id"
              @click="selectCategory(child.id)"
            >
              {{ getLocalizedText(child.name) }}
            </button>
          </div>
        </nav>
      </div>

      <div class="min-w-0 pt-2 lg:pt-4">
        <div v-if="loading" :class="isList ? 'theme-float rounded-2xl bg-card p-2 md:p-3' : gridClass" aria-hidden="true">
          <template v-if="isList">
            <div v-for="i in 6" :key="i" class="flex items-center gap-3 px-2 py-2 md:px-3">
              <div class="h-12 w-12 shrink-0 rounded-xl theme-skeleton"></div>
              <div class="h-4 w-1/3 rounded theme-skeleton"></div>
              <div class="ml-auto h-5 w-20 rounded theme-skeleton"></div>
            </div>
          </template>
          <div v-for="i in 4" v-else :key="i" class="theme-float rounded-2xl bg-card p-5 sm:p-6">
            <div class="flex items-center gap-3">
              <div class="h-12 w-12 shrink-0 rounded-xl theme-skeleton"></div>
              <div class="flex-1 space-y-2">
                <div class="h-5 w-2/3 theme-skeleton"></div>
                <div class="h-3.5 w-1/3 theme-skeleton"></div>
              </div>
            </div>
            <div class="mt-4 h-4 w-full theme-skeleton"></div>
            <div class="mt-5 flex items-end justify-between border-t pt-4">
              <div class="h-7 w-24 theme-skeleton"></div>
              <div class="h-9 w-24 rounded-lg theme-skeleton"></div>
            </div>
          </div>
        </div>

        <template v-else-if="groups.length > 0">
          <!-- 列表模式：每个分类是一张价目表，表头一行、商品一行一条 -->
          <template v-if="isList">
            <section v-for="group in groups" :key="group.categoryId ?? 'uncategorized'" class="theme-float mb-5 rounded-2xl bg-card p-2 last:mb-0 md:p-3">
              <div class="flex items-center gap-3 px-2 pb-2 pt-1.5 md:px-3 md:pt-2">
                <img v-if="group.categoryIcon" :src="getImageUrl(group.categoryIcon)" alt="" loading="lazy" class="h-7 w-7 shrink-0 rounded-lg object-cover" />
                <h2 class="min-w-0 truncate text-base font-bold tracking-tight md:text-lg">{{ group.categoryName }}</h2>
                <span class="shrink-0 rounded-full bg-secondary px-2 text-xs font-semibold leading-[22px] tabular-nums text-muted-foreground">{{ group.products.length }}</span>
                <button
                  v-if="group.categoryId && selectedCategory !== group.categoryId"
                  type="button"
                  class="theme-pill-link ml-auto"
                  @click="selectCategory(group.categoryId)"
                >
                  {{ t('home.featured.viewAll') }}
                  <ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
                </button>
              </div>
              <div class="hidden items-center gap-x-4 px-3 pb-2 text-xs text-muted-foreground" :class="rowColsClass" aria-hidden="true">
                <span>{{ t('bottomNav.products') }}</span>
                <span>{{ t('productDetail.fulfillmentLabel') }}</span>
                <span>{{ t('quickBuy.stock') }}</span>
                <span class="text-right">{{ t('products.price') }}</span>
                <span></span>
              </div>
              <div class="flex flex-col gap-1.5">
                <ProductCard
                  v-for="product in group.products"
                  :key="product.id"
                  :product="product"
                  row
                  @click="goToProduct"
                  @quick-buy="openQuickBuy"
                />
              </div>
            </section>
          </template>

          <template v-else>
            <section v-for="group in groups" :key="group.categoryId ?? 'uncategorized'" class="mb-9 last:mb-0">
              <div v-if="groups.length > 1 || selectedCategory !== null" class="mb-3.5 flex items-center gap-2.5">
                <img v-if="group.categoryIcon" :src="getImageUrl(group.categoryIcon)" alt="" loading="lazy" class="h-7 w-7 shrink-0 rounded-lg object-cover" />
                <h2 class="min-w-0 truncate text-lg font-bold tracking-tight md:text-xl">{{ group.categoryName }}</h2>
                <span class="rounded-md bg-secondary px-2 py-0.5 text-xs font-medium tabular-nums text-muted-foreground">{{ group.products.length }}</span>
                <button
                  v-if="group.categoryId && selectedCategory !== group.categoryId"
                  type="button"
                  class="theme-pill-link ml-auto"
                  @click="selectCategory(group.categoryId)"
                >
                  {{ t('home.featured.viewAll') }}
                  <ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
                </button>
              </div>
              <div :class="gridClass">
                <ProductCard
                  v-for="product in group.products"
                  :key="product.id"
                  :product="product"
                  @click="goToProduct"
                  @quick-buy="openQuickBuy"
                />
              </div>
            </section>
          </template>

          <PaginationNav
            :current-page="currentPage"
            :total-pages="totalPages"
            :loading="loading"
            compact
            :scroll-top="false"
            @change-page="changePage"
          />
        </template>

        <EmptyState
          v-else
          size="lg"
          :icon="(searchQuery || selectedCategory) ? 'search' : 'package'"
          :title="(searchQuery || selectedCategory) ? t('products.emptyFiltered') : t('products.empty')"
        >
          <template v-if="searchQuery || selectedCategory" #action>
            <Button variant="secondary" @click="clearSearch(); selectCategory(null)">
              {{ t('products.clearFilters') }}
            </Button>
          </template>
        </EmptyState>
      </div>
    </div>

    <ProductQuickBuy
      v-if="quickBuyProduct"
      :product="quickBuyProduct"
      :initial-sku-id="quickBuyInitialSkuId"
      :visible="quickBuyVisible"
      direct
      @update:visible="quickBuyVisible = $event"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChevronRight, Search, X } from 'lucide-vue-next'
import { getImageUrl } from '../utils/image'
import { useLocalized } from '../composables/useProduct'
import { useProductList } from '../composables/useProductList'
import { useProductListGroups } from '../composables/useProductListGroups'
import ProductCard, { rowColsClass } from './ProductCard.vue'
import ProductQuickBuy from './ProductQuickBuy.vue'
import PaginationNav from './PaginationNav.vue'
import EmptyState from './EmptyState.vue'
import { Button } from '@/components/ui/button'

const props = withDefaults(defineProps<{
  /** 取消分类筛选后回到的路由 */
  homeRouteName?: string
  /** grid：卡片网格；list：紧凑的横条，一屏能看更多商品 */
  layout?: 'grid' | 'list'
}>(), {
  homeRouteName: 'home',
  layout: 'grid',
})

const emit = defineEmits<{
  /** 当前选中分类的本地化名称（未选为空串），供页面设置 SEO 标题 */
  categoryName: [name: string]
}>()

const router = useRouter()
const { t } = useI18n()
const rootRef = ref<HTMLElement | null>(null)
const { getLocalizedText } = useLocalized()

const {
  loading,
  products,
  selectedCategory,
  searchQuery,
  currentPage,
  totalPages,
  categoryGroups,
  categoryMap,
  selectCategory,
  changePage,
  clearSearch,
  onSearch,
  initialize,
  cleanup,
} = useProductList({
  pageSize: 24,
  homeRouteName: props.homeRouteName,
  getScrollTop: () => Math.max(0, (rootRef.value?.getBoundingClientRect().top ?? 0) + window.scrollY - 96),
})

const groups = useProductListGroups(products, categoryMap)

// 小屏上商品少、又只有一个分类时，搜索和分类没有用处，收起来让商品直接出现在首屏
const showFilters = computed(() =>
  Boolean(searchQuery.value) || selectedCategory.value !== null
  || categoryGroups.value.length > 1 || totalPages.value > 1 || products.value.length > 8
)

const isList = computed(() => props.layout === 'list')
// 精选核心款（<=12 款）采用两列旗舰套餐大卡，充分展示规格价格对比；商品很多时自动扩展为三列
const gridClass = computed(() =>
  products.value.length > 12
    ? 'grid gap-4 sm:grid-cols-2 lg:grid-cols-3'
    : 'grid gap-4 md:grid-cols-2 lg:gap-5'
)

const activeGroup = computed(() => {
  const id = selectedCategory.value
  if (!id) return undefined
  return categoryGroups.value.find((group) => group.id === id || group.children.some((child) => child.id === id))
})

const tabClass = (active: boolean) => [
  'inline-flex h-9 shrink-0 items-center gap-2 whitespace-nowrap rounded-lg px-3.5 text-[13.5px] transition-colors focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary',
  active
    ? 'bg-primary font-semibold text-primary-foreground'
    : 'border bg-card font-medium text-ink-secondary hover:border-hairline-strong hover:text-foreground',
]

const selectedName = computed(() => {
  const category = selectedCategory.value ? categoryMap.value.get(selectedCategory.value) : undefined
  return category ? getLocalizedText(category.name) : ''
})
watch(selectedName, (name) => emit('categoryName', name))

const tabsRef = ref<HTMLElement | null>(null)
watch(activeGroup, async () => {
  await nextTick()
  const row = tabsRef.value
  const tab = row?.querySelector<HTMLElement>('[aria-pressed="true"]')
  if (row && tab) row.scrollLeft = tab.offsetLeft - (row.clientWidth - tab.clientWidth) / 2
})

const quickBuyProduct = ref<any>(null)
const quickBuyInitialSkuId = ref<number>(0)
const quickBuyVisible = ref(false)
const openQuickBuy = (product: any, skuId?: number) => {
  quickBuyProduct.value = product
  quickBuyInitialSkuId.value = skuId ? Number(skuId) : 0
  quickBuyVisible.value = true
}

const goToProduct = (slug: string) => {
  router.push(`/products/${slug}`)
}

onMounted(initialize)
onUnmounted(cleanup)
</script>

<style scoped>
.catalog-tabs {
  position: relative;
  scrollbar-width: none;
}
.catalog-tabs::-webkit-scrollbar {
  display: none;
}

/* 已有自绘的清除按钮 */
.catalog-search::-webkit-search-cancel-button {
  display: none;
}
</style>
