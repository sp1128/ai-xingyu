<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch, nextTick } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ImageOff, ListFilter, Plus, Search, Trash2 } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import type { AdminProduct, AdminCategory, AdminProductSKU } from '@/api/types'
import { getFirstImageUrl } from '@/utils/image'
import { formatMoney, getLocalizedText } from '@/utils/format'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { notifyError, notifySuccess } from '@/utils/notify'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import type { ListFetchOptions } from '@/composables/useListRefresh'
import { confirmAction } from '@/utils/confirm'
import ProductEditModal from './components/ProductEditModal.vue'
import { buildAdminCategoryPath, createAdminCategoryMap, createAdminCategoryChildCountMap, flattenAdminCategories, isAdminProductCategorySelectable } from '@/utils/category'
import { formatWholesaleTierScopeLabel, wholesaleTierScopeValue } from '@/utils/wholesalePricing'

const { t, locale } = useI18n()
const loading = ref(false)
const searchQuery = ref('')
const stockStatus = ref('all')
const statusFilter = ref('all')
const wholesaleStatus = ref('all')
const categoryFilter = ref('all')
const route = useRoute()
const router = useRouter()

const showModal = ref(false)
const editingProductId = ref<number | null>(null)
const editingSortId = ref<number | null>(null)
const editingSortValue = ref('')
const editingCategoryId = ref<number | null>(null)

const products = ref<AdminProduct[]>([])
const categories = ref<AdminCategory[]>([])
const categoryMap = ref(new Map<number, AdminCategory>())
const categoryChildCountMap = ref(new Map<number, number>())
const orderedCategories = ref<AdminCategory[]>([])
const pagination = reactive({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 0,
})

// --- Batch ---
const selectedIds = ref<Set<number>>(new Set())
const batchOperating = ref(false)
const batchCategoryId = ref('')
const batchStockDisplayMode = ref('')
const stockDisplayModes = ['exact', 'status', 'range', 'hidden']
const batchPurchaseType = ref('')
const purchaseTypes = ['member', 'guest']

const allSelected = computed(() => products.value.length > 0 && products.value.every((p) => selectedIds.value.has(p.id)))

const toggleSelectAll = () => {
  selectedIds.value = allSelected.value ? new Set() : new Set(products.value.map((p) => p.id))
}

const toggleSelect = (id: number) => {
  const next = new Set(selectedIds.value)
  next.has(id) ? next.delete(id) : next.add(id)
  selectedIds.value = next
}

const runBatch = async (ids: number[], call: (ids: number[]) => Promise<any>, resultKey: string) => {
  batchOperating.value = true
  try {
    const res = await call(ids)
    const data = res.data.data as { success_count?: number } | null
    notifySuccess(t(resultKey, { success: data?.success_count || 0, total: ids.length }))
    selectedIds.value = new Set()
    fetchProducts()
  } catch (err: any) { notifyError(err?.response?.data?.message || err?.message) } finally { batchOperating.value = false }
}

const handleBatchStatus = async (isActive: boolean) => {
  const ids = Array.from(selectedIds.value)
  if (!ids.length) return
  await runBatch(ids, (ids) => adminAPI.batchUpdateProductStatus(ids, isActive), 'admin.products.batch.statusResult')
}

const handleBatchCategory = async () => {
  const ids = Array.from(selectedIds.value)
  if (!ids.length || !batchCategoryId.value) return
  await runBatch(ids, (ids) => adminAPI.batchUpdateProductCategory(ids, Number(batchCategoryId.value)), 'admin.products.batch.categoryResult')
  batchCategoryId.value = ''
}

const handleBatchStockDisplay = async () => {
  const ids = Array.from(selectedIds.value)
  if (!ids.length || !batchStockDisplayMode.value) return
  await runBatch(ids, (ids) => adminAPI.batchUpdateProductStockDisplay(ids, batchStockDisplayMode.value), 'admin.products.batch.stockDisplayResult')
  batchStockDisplayMode.value = ''
}

const handleBatchPurchaseType = async () => {
  const ids = Array.from(selectedIds.value)
  if (!ids.length || !batchPurchaseType.value) return
  await runBatch(ids, (ids) => adminAPI.batchUpdateProductPurchaseType(ids, batchPurchaseType.value), 'admin.products.batch.purchaseTypeResult')
  batchPurchaseType.value = ''
}

const handleBatchDelete = async () => {
  const ids = Array.from(selectedIds.value)
  if (!ids.length) return
  const confirmed = await confirmAction({ description: t('admin.products.batch.deleteConfirm', { count: ids.length }), confirmText: t('admin.common.delete'), variant: 'destructive' })
  if (!confirmed) return
  await runBatch(ids, adminAPI.batchDeleteProducts, 'admin.products.batch.deleteResult')
}

const siteCurrency = ref('CNY')

const formatPrice = (amount: number | string, currency: string) => {
  return formatMoney(amount, currency)
}

const formatWholesaleSummary = (product: AdminProduct) => {
  const tiers = Array.isArray(product.wholesale_prices) ? product.wholesale_prices : []
  if (!tiers.length) return ''
  return tiers
    .slice()
    .sort((a, b) => {
      const scopeA = wholesaleTierScopeValue(a)
      const scopeB = wholesaleTierScopeValue(b)
      if (scopeA !== scopeB) return scopeA.localeCompare(scopeB)
      return Number(a.min_quantity || 0) - Number(b.min_quantity || 0)
    })
    .map((tier) => {
      const scope = formatWholesaleTierScopeLabel(
        product,
        tier,
        String(locale.value || 'zh-CN'),
        t('admin.wholesalePrices.modal.skuAll'),
      )
      return `${scope} ≥${Number(tier.min_quantity || 0)} ${formatPrice(tier.unit_price, siteCurrency.value)}`
    })
    .join(' / ')
}

const toSafeInt = (value: unknown) => {
  const num = Number(value)
  if (!Number.isFinite(num)) return 0
  return Math.max(Math.floor(num), 0)
}

const toSafeStockTotal = (value: unknown) => {
  const num = Number(value)
  if (!Number.isFinite(num)) return 0
  const integer = Math.floor(num)
  if (integer === -1) return -1
  return Math.max(integer, 0)
}

const isNotifiedError = (error: unknown) => {
  return Boolean((error as { __notified?: boolean } | null)?.__notified)
}

const resolveManualStockMetrics = (product: AdminProduct) => {
  const skuRows = Array.isArray(product?.skus) ? product.skus : []
  const activeRows = skuRows.filter((item: AdminProductSKU) => Boolean(item?.is_active))
  if (!activeRows.length) {
    return {
      total: toSafeStockTotal(product?.manual_stock_total),
      locked: toSafeInt(product?.manual_stock_locked),
      sold: toSafeInt(product?.manual_stock_sold),
    }
  }

  const locked = activeRows.reduce((sum: number, item: AdminProductSKU) => sum + toSafeInt(item?.manual_stock_locked), 0)
  const sold = activeRows.reduce((sum: number, item: AdminProductSKU) => sum + toSafeInt(item?.manual_stock_sold), 0)
  if (activeRows.some((item: AdminProductSKU) => toSafeStockTotal(item?.manual_stock_total) === -1)) {
    return { total: -1, locked, sold }
  }
  const total = activeRows.reduce((sum: number, item: AdminProductSKU) => sum + toSafeStockTotal(item?.manual_stock_total), 0)
  return { total, locked, sold }
}

// 库存列：剩余数量是主信息，已售和锁定作为补充
const stockInfo = (product: AdminProduct) => {
  const auto = product.fulfillment_type === 'auto'
  const manual = resolveManualStockMetrics(product)
  const remaining = auto ? toSafeInt(product.auto_stock_available) : manual.total
  const sold = auto ? toSafeInt(product.auto_stock_sold) : manual.sold
  const locked = auto ? toSafeInt(product.auto_stock_locked) : manual.locked
  const notes = [t('admin.products.stock.sold', { count: sold })]
  if (locked > 0) notes.push(t('admin.products.stock.locked', { count: locked }))
  return {
    soldOut: remaining === 0,
    text: remaining === -1 ? t('admin.products.stock.unlimitedShort') : remaining === 0 ? t('admin.products.stock.soldOut') : String(remaining),
    note: notes.join(' · '),
  }
}

// 名称下方的一行说明，只列与默认值不同或影响履约的属性
const productMeta = (product: AdminProduct) => [
  `#${product.id}`,
  product.fulfillment_type === 'auto' ? t('admin.products.fulfillmentType.auto') : t('admin.products.fulfillmentType.manual'),
  product.purchase_type === 'guest' ? t('admin.products.purchaseType.guest') : t('admin.products.purchaseType.member'),
  product.is_mapped ? t('admin.products.mappedProduct') : '',
  resolveAffiliateRate(product) === 0 ? '' : affiliateBadgeText(product),
].filter(Boolean).join(' · ')

const statusTabs = computed(() => [
  { value: 'all', label: t('admin.products.tabs.all') },
  { value: 'active', label: t('admin.products.filters.statusActive') },
  { value: 'inactive', label: t('admin.products.filters.statusInactive') },
])

const selectStatusTab = (value: string) => {
  if (statusFilter.value === value) return
  statusFilter.value = value
  handleSearch()
}

const extraFilterCount = computed(() => [stockStatus.value, wholesaleStatus.value].filter((value) => value !== 'all').length)
const showMoreFilters = ref(false)
const hasAnyFilter = computed(() => Boolean(searchQuery.value) || statusFilter.value !== 'all' || categoryFilter.value !== 'all' || extraFilterCount.value > 0)

// 返利比例：null/缺省 = 继承全站，0 = 不参与，其余为商品级自定义比例。
const resolveAffiliateRate = (product: AdminProduct): number | null => {
  const raw = product?.affiliate_rate_percent
  if (raw === null || raw === undefined || raw === '') return null
  const value = Number(raw)
  return Number.isFinite(value) ? value : null
}

const affiliateBadgeText = (product: AdminProduct) => {
  const rate = resolveAffiliateRate(product)
  if (rate === null) return t('admin.products.affiliate.inherit')
  if (rate === 0) return t('admin.products.affiliate.disabled')
  return t('admin.products.affiliate.custom', { rate })
}

const fetchProducts = async (options: ListFetchOptions = {}) => {
  if (!options.preserveRows) loading.value = true
  selectedIds.value = new Set()
  try {
    const res = await adminAPI.getProducts({
      page: pagination.page,
      page_size: pagination.page_size,
      search: searchQuery.value,
      stock_status: stockStatus.value,
      is_active: statusQueryValue(),
      wholesale: wholesaleStatus.value,
      category_id: categoryFilter.value === 'all' ? undefined : categoryFilter.value,
    })
    products.value = res.data.data || []
    if (res.data.pagination) {
      Object.assign(pagination, res.data.pagination)
    }
  } catch (err) {
    if (!options.preserveRows) products.value = []
  } finally {
    if (!options.preserveRows) loading.value = false
  }
}

const fetchCategories = async () => {
  try {
    const res = await adminAPI.getCategories({ type: 'product' })
    categories.value = res.data.data || []
    categoryMap.value = createAdminCategoryMap(categories.value)
    categoryChildCountMap.value = createAdminCategoryChildCountMap(categories.value)
    orderedCategories.value = flattenAdminCategories(categories.value).map((item) => item.category)
  } catch (err) {
    categories.value = []
    categoryMap.value = new Map()
    categoryChildCountMap.value = new Map()
    orderedCategories.value = []
  }
}

const getProductCategoryLabel = (category?: AdminCategory) => {
  if (!category) return ''
  return buildAdminCategoryPath(category, categoryMap.value, (item) => getLocalizedText(item.name))
}

const categoryOptions = computed(() => flattenAdminCategories(categories.value).map((item) => ({
  ...item,
  selectable: isAdminProductCategorySelectable(item.category, categoryChildCountMap.value),
})))

const fetchSiteCurrency = async () => {
  try {
    const response = await adminAPI.getSettings({ key: 'site_config' })
    const data = response.data?.data as Record<string, unknown> | undefined
    const raw = String(data?.currency || 'CNY').trim().toUpperCase()
    siteCurrency.value = /^[A-Z]{3}$/.test(raw) ? raw : 'CNY'
  } catch {
    siteCurrency.value = 'CNY'
  }
}

const handleSearch = () => {
  pagination.page = 1
  fetchProducts()
}
const debouncedSearch = useDebounceFn(handleSearch, 300)

// 上架状态三态：'all' 不下发参数，'active' → is_active=1，'inactive' → is_active=0
const statusQueryValue = () => {
  if (statusFilter.value === 'active') return '1'
  if (statusFilter.value === 'inactive') return '0'
  return undefined
}

const syncWholesaleStatusFromRoute = (value: unknown) => {
  const raw = Array.isArray(value) ? value[0] : value
  const normalized = String(raw ?? '').trim().toLowerCase()
  if (['1', 'true', 'yes', 'enabled'].includes(normalized)) {
    wholesaleStatus.value = 'enabled'
  } else if (['0', 'false', 'no', 'disabled'].includes(normalized)) {
    wholesaleStatus.value = 'disabled'
  } else {
    wholesaleStatus.value = 'all'
  }
}

const wholesaleQueryValue = () => {
  if (wholesaleStatus.value === 'enabled') return '1'
  if (wholesaleStatus.value === 'disabled') return '0'
  return undefined
}

const handleWholesaleStatusChange = () => {
  pagination.page = 1
  const current = Array.isArray(route.query.wholesale) ? route.query.wholesale[0] : route.query.wholesale
  const nextWholesale = wholesaleQueryValue()
  if ((current || undefined) !== nextWholesale) {
    router.replace({ query: { ...route.query, wholesale: nextWholesale } })
    return
  }
  fetchProducts()
}

const resetFilters = () => {
  searchQuery.value = ''
  stockStatus.value = 'all'
  statusFilter.value = 'all'
  wholesaleStatus.value = 'all'
  categoryFilter.value = 'all'
  pagination.page = 1
  if (route.query.wholesale !== undefined) {
    router.replace({ query: { ...route.query, wholesale: undefined, stock: undefined } })
  } else {
    fetchProducts({ preserveRows: true })
  }
  nextTick(() => {
    const input = document.getElementById('admin-products-search') as HTMLInputElement | null
    input?.focus()
  })
}

const changePage = (page: number) => {
  pagination.page = page
  fetchProducts()
}

const pageSizeOptions = [10, 20, 50, 100]

const changePageSize = (size: number) => {
  if (size === pagination.page_size) return
  pagination.page_size = size
  pagination.page = 1
  fetchProducts()
}

const openCreateModal = () => {
  editingProductId.value = null
  showModal.value = true
}

const openEditById = (rawId: unknown) => {
  const id = Number(rawId)
  if (!Number.isFinite(id) || id <= 0) return
  editingProductId.value = id
  showModal.value = true
}

const handleModalSuccess = () => {
  fetchProducts()
}

const handleDelete = async (product: AdminProduct) => {
  const confirmed = await confirmAction({ description: t('admin.products.confirmDelete', { name: getLocalizedText(product.title) }), confirmText: t('admin.common.delete'), variant: 'destructive' })
  if (!confirmed) return
  try {
    await adminAPI.deleteProduct(product.id)
    fetchProducts()
  } catch (err: any) {
    if (isNotifiedError(err)) return
    notifyError(t('admin.products.errors.deleteFailed', { message: err?.message || '' }))
  }
}

const toggleStatus = async (product: AdminProduct) => {
  const newStatus = !product.is_active
  try {
    product.is_active = newStatus
    await adminAPI.patchProduct(product.id, { is_active: newStatus })
    // 上架状态筛选生效时，该行已不满足筛选条件，需要重新拉取以免列表与筛选结果不符
    if (statusFilter.value !== 'all') fetchProducts({ preserveRows: true })
  } catch (err: any) {
    product.is_active = !newStatus
    if (isNotifiedError(err)) return
    notifyError(t('admin.products.errors.updateFailed', { message: err?.message || '' }))
  }
}

const startEditSort = (product: AdminProduct) => {
  editingSortId.value = product.id
  editingSortValue.value = String(product.sort_order || 0)
  nextTick(() => {
    const input = document.getElementById(`sort-input-${product.id}`) as HTMLInputElement | null
    input?.focus()
    input?.select()
  })
}

const saveSort = async (product: AdminProduct) => {
  const newValue = Math.max(Math.floor(Number(editingSortValue.value) || 0), 0)
  editingSortId.value = null
  if (newValue === (product.sort_order || 0)) return
  const oldValue = product.sort_order || 0
  try {
    product.sort_order = newValue
    await adminAPI.patchProduct(product.id, { sort_order: newValue })
  } catch (err: any) {
    product.sort_order = oldValue
    if (isNotifiedError(err)) return
    notifyError(t('admin.products.errors.updateFailed', { message: err?.message || '' }))
  }
}

const cancelEditSort = () => {
  editingSortId.value = null
}

const startEditCategory = (product: AdminProduct) => {
  editingCategoryId.value = product.id
}

const saveCategory = async (product: AdminProduct, newCategoryId: unknown) => {
  editingCategoryId.value = null
  const numId = Number(newCategoryId)
  if (!numId || numId === product.category_id) return
  const oldCategoryId = product.category_id
  const oldCategory = product.category
  try {
    product.category_id = numId
    product.category = orderedCategories.value.find((c) => c.id === numId)
    await adminAPI.patchProduct(product.id, { category_id: numId })
  } catch (err: any) {
    product.category_id = oldCategoryId
    product.category = oldCategory
    if (isNotifiedError(err)) return
    notifyError(t('admin.products.errors.updateFailed', { message: err?.message || '' }))
  }
}

// 仪表盘「库存不足」入口：?stock=low
const syncStockStatusFromRoute = (value: unknown) => {
  if (['low', 'normal', 'unlimited'].includes(String(value))) stockStatus.value = String(value)
}

onMounted(() => {
  syncStockStatusFromRoute(route.query.stock)
  syncWholesaleStatusFromRoute(route.query.wholesale)
  showMoreFilters.value = extraFilterCount.value > 0
  fetchProducts()
  fetchCategories()
  fetchSiteCurrency()
  if (route.query.action === 'create') {
    openCreateModal()
    router.replace({ query: { ...route.query, action: undefined } })
  }
  if (route.query.product_id) {
    openEditById(route.query.product_id)
  }
})

watch(
  () => route.query.product_id,
  (value) => {
    if (value) {
      openEditById(value)
    }
  }
)

watch(
  () => route.query.wholesale,
  (value) => {
    syncWholesaleStatusFromRoute(value)
    pagination.page = 1
    fetchProducts()
  }
)
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between gap-3">
      <h1 class="text-xl font-semibold">{{ t('admin.products.title') }}</h1>
      <Button @click="openCreateModal"><Plus />{{ t('admin.products.create') }}</Button>
    </div>

    <div class="rounded-xl border border-border bg-card">
      <div class="flex overflow-x-auto border-b border-border px-2" role="tablist" :aria-label="t('admin.products.filters.statusPlaceholder')">
        <button
          v-for="tab in statusTabs"
          :key="tab.value"
          type="button"
          role="tab"
          :aria-selected="statusFilter === tab.value"
          class="-mb-px shrink-0 border-b-2 px-3 py-3 text-sm transition-colors"
          :class="statusFilter === tab.value ? 'border-primary font-medium text-primary' : 'border-transparent text-muted-foreground hover:text-foreground'"
          @click="selectStatusTab(tab.value)"
        >
          {{ tab.label }}
        </button>
      </div>

      <div class="space-y-3 border-b border-border p-3">
        <div class="flex flex-wrap gap-2">
          <div class="relative min-w-0 flex-1 basis-full sm:max-w-md sm:basis-60">
            <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              id="admin-products-search"
              v-model="searchQuery"
              class="pl-9"
              :placeholder="t('admin.products.searchPlaceholder')"
              :aria-label="t('admin.products.searchPlaceholder')"
              @update:modelValue="debouncedSearch"
              @keydown.enter="handleSearch"
            />
          </div>
          <Select v-model="categoryFilter" @update:modelValue="handleSearch">
            <SelectTrigger class="min-w-0 flex-1 sm:w-48 sm:flex-none" :aria-label="t('admin.products.filters.categoryPlaceholder')">
              <SelectValue :placeholder="t('admin.products.filters.categoryPlaceholder')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('admin.products.filters.categoryAll') }}</SelectItem>
              <SelectItem
                v-for="item in categoryOptions"
                :key="item.category.id"
                :value="String(item.category.id)"
                :disabled="!item.selectable"
                :class="item.depth > 0 ? 'pl-5' : ''"
              >
                {{ getProductCategoryLabel(item.category) }}
              </SelectItem>
            </SelectContent>
          </Select>
          <Button variant="outline" :aria-expanded="showMoreFilters" @click="showMoreFilters = !showMoreFilters">
            <ListFilter />
            {{ t('admin.common.moreFilters') }}
            <span v-if="extraFilterCount" class="rounded-full bg-primary px-1.5 text-[11px] leading-5 text-primary-foreground">{{ extraFilterCount }}</span>
          </Button>
          <Button v-if="hasAnyFilter" variant="ghost" @click="resetFilters">{{ t('admin.common.reset') }}</Button>
        </div>
        <div v-if="showMoreFilters" class="grid gap-3 sm:flex">
          <Select v-model="stockStatus" @update:modelValue="handleSearch">
            <SelectTrigger class="sm:w-48" :aria-label="t('admin.products.filters.stockStatusPlaceholder')"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('admin.products.filters.stockStatusAll') }}</SelectItem>
              <SelectItem value="low">{{ t('admin.products.stockStatus.low') }}</SelectItem>
              <SelectItem value="normal">{{ t('admin.products.stockStatus.normal') }}</SelectItem>
              <SelectItem value="unlimited">{{ t('admin.products.stockStatus.unlimited') }}</SelectItem>
            </SelectContent>
          </Select>
          <Select v-model="wholesaleStatus" @update:modelValue="handleWholesaleStatusChange">
            <SelectTrigger class="sm:w-48" :aria-label="t('admin.products.filters.wholesalePlaceholder')"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('admin.products.filters.wholesaleAll') }}</SelectItem>
              <SelectItem value="enabled">{{ t('admin.products.filters.wholesaleEnabled') }}</SelectItem>
              <SelectItem value="disabled">{{ t('admin.products.filters.wholesaleDisabled') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      <!-- 批量操作 -->
      <div v-if="selectedIds.size > 0" class="flex flex-wrap items-center gap-3 border-b border-border bg-secondary/70 px-4 py-3">
        <span class="text-sm font-medium">{{ t('admin.products.batch.selected', { count: selectedIds.size }) }}</span>
        <div class="flex flex-wrap items-center gap-2">
          <Button size="sm" variant="outline" :disabled="batchOperating" @click="handleBatchStatus(true)">{{ t('admin.products.batch.activate') }}</Button>
          <Button size="sm" variant="outline" :disabled="batchOperating" @click="handleBatchStatus(false)">{{ t('admin.products.batch.deactivate') }}</Button>
          <div class="flex items-center gap-1">
            <Select v-model="batchCategoryId">
              <SelectTrigger class="h-8 w-[160px] bg-card text-xs"><SelectValue :placeholder="t('admin.products.batch.categoryPlaceholder')" /></SelectTrigger>
              <SelectContent>
                <SelectItem
                  v-for="item in categoryOptions"
                  :key="item.category.id"
                  :value="String(item.category.id)"
                  :disabled="!item.selectable"
                  :class="item.depth > 0 ? 'pl-5' : ''"
                >
                  {{ getProductCategoryLabel(item.category) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <Button size="sm" variant="outline" :disabled="batchOperating || !batchCategoryId" @click="handleBatchCategory">{{ t('admin.products.batch.moveCategory') }}</Button>
          </div>
          <div class="flex items-center gap-1">
            <Select v-model="batchStockDisplayMode">
              <SelectTrigger class="h-8 w-[140px] bg-card text-xs"><SelectValue :placeholder="t('admin.products.batch.stockDisplayPlaceholder')" /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="mode in stockDisplayModes" :key="mode" :value="mode">{{ t(`admin.products.form.stockDisplayModes.${mode}`) }}</SelectItem>
              </SelectContent>
            </Select>
            <Button size="sm" variant="outline" :disabled="batchOperating || !batchStockDisplayMode" @click="handleBatchStockDisplay">{{ t('admin.products.batch.applyStockDisplay') }}</Button>
          </div>
          <div class="flex items-center gap-1">
            <Select v-model="batchPurchaseType">
              <SelectTrigger class="h-8 w-[140px] bg-card text-xs"><SelectValue :placeholder="t('admin.products.batch.purchaseTypePlaceholder')" /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="type in purchaseTypes" :key="type" :value="type">{{ t(`admin.products.purchaseType.${type}`) }}</SelectItem>
              </SelectContent>
            </Select>
            <Button size="sm" variant="outline" :disabled="batchOperating || !batchPurchaseType" @click="handleBatchPurchaseType">{{ t('admin.products.batch.applyPurchaseType') }}</Button>
          </div>
          <Button size="sm" variant="destructive" :disabled="batchOperating" @click="handleBatchDelete">{{ t('admin.products.batch.delete') }}</Button>
        </div>
        <button class="ml-auto text-xs text-muted-foreground hover:text-foreground" @click="selectedIds = new Set()">{{ t('admin.products.batch.clearSelection') }}</button>
      </div>

      <TableSkeleton v-if="loading" :columns="6" :rows="6" />
      <div v-else-if="products.length === 0" class="px-4 py-14 text-center text-sm text-muted-foreground">{{ t('admin.products.empty') }}</div>
      <template v-else>
        <!-- 电脑：表格 -->
        <div class="hidden xl:block">
          <Table class="table-fixed">
            <TableHeader class="text-xs text-muted-foreground">
              <TableRow class="hover:bg-transparent">
                <TableHead class="w-11 pl-4 pr-0">
                  <Checkbox :model-value="allSelected ? true : (selectedIds.size > 0 ? 'indeterminate' : false)" :aria-label="t('admin.products.batch.selectAll')" @update:model-value="toggleSelectAll" />
                </TableHead>
                <TableHead class="px-3">{{ t('admin.products.table.name') }}</TableHead>
                <TableHead class="w-32 px-3 text-right">{{ t('admin.products.table.price') }}</TableHead>
                <TableHead class="w-32 px-3">{{ t('admin.products.table.stock') }}</TableHead>
                <TableHead class="w-44 px-3">{{ t('admin.products.table.category') }}</TableHead>
                <TableHead class="w-20 px-3">{{ t('admin.products.table.sort') }}</TableHead>
                <TableHead class="w-16 px-3">{{ t('admin.products.status.active') }}</TableHead>
                <TableHead class="w-32 px-4 text-right">{{ t('admin.products.table.action') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="product in products" :key="product.id" class="cursor-pointer hover:bg-secondary/40" @click="openEditById(product.id)">
                <TableCell class="py-2.5 pl-4 pr-0" @click.stop>
                  <Checkbox :model-value="selectedIds.has(product.id)" :aria-label="getLocalizedText(product.title)" @update:model-value="() => toggleSelect(product.id)" />
                </TableCell>
                <TableCell class="px-3 py-2.5">
                  <div class="flex items-center gap-3">
                    <div class="flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-md bg-secondary text-muted-foreground">
                        <img v-if="getFirstImageUrl(product.images)" :src="getFirstImageUrl(product.images)" alt="" loading="lazy" class="h-full w-full object-cover" />
                        <ImageOff v-else class="h-4 w-4" />
                      </div>
                    <div class="min-w-0">
                      <div class="break-words font-medium">{{ getLocalizedText(product.title) }}</div>
                      <div class="text-xs text-muted-foreground">{{ productMeta(product) }}</div>
                    </div>
                  </div>
                </TableCell>
                <TableCell class="px-3 py-2.5 text-right tabular-nums">
                  <div class="font-medium">{{ formatPrice(product.price_amount, siteCurrency) }}</div>
                  <div v-if="formatWholesaleSummary(product)" class="truncate text-xs text-muted-foreground" :title="formatWholesaleSummary(product)">{{ formatWholesaleSummary(product) }}</div>
                </TableCell>
                <TableCell class="px-3 py-2.5">
                  <div class="tabular-nums" :class="stockInfo(product).soldOut ? 'font-medium text-destructive' : ''">{{ stockInfo(product).text }}</div>
                  <div class="text-xs tabular-nums text-muted-foreground">{{ stockInfo(product).note }}</div>
                </TableCell>
                <TableCell class="px-3 py-2.5" @click.stop>
                  <Select v-if="editingCategoryId === product.id" :modelValue="String(product.category_id || '')" @update:modelValue="(val) => saveCategory(product, val)">
                    <SelectTrigger class="h-8 w-full text-sm"><SelectValue :placeholder="t('admin.products.uncategorized')" /></SelectTrigger>
                    <SelectContent>
                      <SelectItem
                        v-for="item in categoryOptions"
                        :key="item.category.id"
                        :value="String(item.category.id)"
                        :disabled="!item.selectable"
                        :class="item.depth > 0 ? 'pl-5' : ''"
                      >
                        {{ getProductCategoryLabel(item.category) }}
                      </SelectItem>
                    </SelectContent>
                  </Select>
                  <button v-else type="button" class="max-w-full truncate rounded border-b border-dashed border-input text-left text-sm hover:border-primary hover:text-primary" :title="t('admin.common.clickToEdit')" @click="startEditCategory(product)">
                    {{ product.category ? getProductCategoryLabel(product.category) : t('admin.products.uncategorized') }}
                  </button>
                </TableCell>
                <TableCell class="px-3 py-2.5" @click.stop>
                  <Input
                    v-if="editingSortId === product.id"
                    :id="`sort-input-${product.id}`"
                    v-model="editingSortValue"
                    type="number"
                    min="0"
                    class="h-8 w-16 px-2 text-sm"
                    @keydown.enter="saveSort(product)"
                    @keydown.escape="cancelEditSort"
                    @blur="saveSort(product)"
                  />
                  <button v-else type="button" class="rounded border-b border-dashed border-input text-sm tabular-nums hover:border-primary hover:text-primary" :title="t('admin.common.clickToEdit')" @click="startEditSort(product)">
                    {{ product.sort_order || 0 }}
                  </button>
                </TableCell>
                <TableCell class="px-3 py-2.5" @click.stop>
                  <Switch
                    class="align-middle"
                    :model-value="product.is_active"
                    :aria-label="product.is_active ? t('admin.products.status.clickToDeactivate') : t('admin.products.status.clickToActivate')"
                    :title="product.is_active ? t('admin.products.status.clickToDeactivate') : t('admin.products.status.clickToActivate')"
                    @update:model-value="toggleStatus(product)"
                  />
                </TableCell>
                <TableCell class="px-4 py-2.5" @click.stop>
                  <div class="flex items-center justify-end gap-1">
                    <Button size="sm" variant="outline" @click="openEditById(product.id)">{{ t('admin.products.actions.edit') }}</Button>
                    <Button size="icon-sm" variant="ghost" class="text-muted-foreground hover:text-destructive" :aria-label="t('admin.products.actions.delete')" :title="t('admin.products.actions.delete')" @click="handleDelete(product)"><Trash2 /></Button>
                  </div>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>

        <!-- 手机和平板：卡片 -->
        <ul class="divide-y divide-border xl:hidden">
          <li v-for="product in products" :key="product.id" class="flex gap-3 p-4" @click="openEditById(product.id)">
            <span class="pt-0.5" @click.stop>
              <Checkbox :model-value="selectedIds.has(product.id)" :aria-label="getLocalizedText(product.title)" @update:model-value="() => toggleSelect(product.id)" />
            </span>
            <div class="min-w-0 flex-1 space-y-1.5">
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0 break-words font-medium">{{ getLocalizedText(product.title) }}</div>
                <span @click.stop>
                  <Switch
                    :model-value="product.is_active"
                    :aria-label="product.is_active ? t('admin.products.status.clickToDeactivate') : t('admin.products.status.clickToActivate')"
                    @update:model-value="toggleStatus(product)"
                  />
                </span>
              </div>
              <div class="text-xs text-muted-foreground">{{ product.category ? getProductCategoryLabel(product.category) : t('admin.products.uncategorized') }} · {{ productMeta(product) }}</div>
              <div class="flex items-center justify-between gap-3">
                <div class="text-sm tabular-nums">
                  <span class="font-semibold">{{ formatPrice(product.price_amount, siteCurrency) }}</span>
                  <span class="ml-3 text-xs" :class="stockInfo(product).soldOut ? 'text-destructive' : 'text-muted-foreground'">{{ t('admin.products.table.stock') }} {{ stockInfo(product).text }}</span>
                </div>
                <div class="flex items-center gap-1" @click.stop>
                  <Button size="icon" variant="ghost" class="text-muted-foreground" :aria-label="t('admin.products.actions.delete')" @click="handleDelete(product)"><Trash2 /></Button>
                  <Button variant="outline" @click="openEditById(product.id)">{{ t('admin.products.actions.edit') }}</Button>
                </div>
              </div>
            </div>
          </li>
        </ul>
      </template>

      <ListPagination
        :page="pagination.page"
        :total-page="pagination.total_page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        :page-size-options="pageSizeOptions"
        @change-page="changePage"
        @change-page-size="changePageSize"
      />
    </div>

    <ProductEditModal
      v-model="showModal"
      :product-id="editingProductId"
      :categories="orderedCategories"
      :site-currency="siteCurrency"
      :supported-locales="['zh-CN', 'zh-TW', 'en-US']"
      @success="handleModalSuccess"
    />
  </div>
</template>
