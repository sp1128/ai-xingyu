<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ChevronRight, RefreshCw } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { formatMoney, getLocalizedText } from '@/utils/format'
import { formatSkuDisplayLabel } from '@/utils/sku'
import type { AdminDashboardInventoryAlert } from '@/api/types'
import DashboardAd from '@/components/admin/DashboardAd.vue'
import TrendColumns from '@/components/admin/TrendColumns.vue'
import { usePendingOrdersStore } from '@/stores/pendingOrders'
import { useAdminAuthStore } from '@/stores/auth'

interface DashboardAlertItem {
  type: string
  level: string
  value: number
}

interface DashboardFunnel {
  orders_created: number
  payments_created: number
  payments_success: number
  orders_paid: number
  orders_completed: number
  payment_conversion_rate: string
  completion_rate: string
}

interface DashboardOverview {
  range: string
  from: string
  to: string
  timezone: string
  currency?: string
  kpi: {
    orders_total: number
    paid_orders: number
    completed_orders: number
    pending_payment_orders: number
    processing_orders: number
    gmv_paid: string
    total_cost: string
    payment_fee: string
    total_profit: string
    profit_margin: string
    payments_total: number
    payments_success: number
    payments_failed: number
    payment_success_rate: string
    new_users: number
    active_products: number
    out_of_stock_products: number
    low_stock_products: number
    out_of_stock_skus: number
    low_stock_skus: number
    auto_available_secrets: number
    manual_available_units: number
    total_user_balance: string
  }
  funnel: DashboardFunnel
  alerts: DashboardAlertItem[]
}

interface DashboardTrendPoint {
  date: string
  orders_total: number
  orders_paid: number
  payments_success: number
  payments_failed: number
  gmv_paid: string
  profit: string
}

interface DashboardTrends {
  range: string
  from: string
  to: string
  timezone: string
  points: DashboardTrendPoint[]
}

interface DashboardProductRanking {
  product_id: number
  sku_id?: number
  sku_code?: string
  sku_spec_values?: Record<string, unknown>
  title: string
  paid_orders: number
  quantity: number
  paid_amount: string
  total_cost: string
  profit: string
}

interface DashboardChannelRanking {
  channel_id: number
  channel_name: string
  provider_type: string
  channel_type: string
  success_count: number
  failed_count: number
  success_amount: string
  success_rate: string
}

interface DashboardRankings {
  range: string
  from: string
  to: string
  timezone: string
  top_products: DashboardProductRanking[]
  top_channels: DashboardChannelRanking[]
}

const { t, locale, availableLocales } = useI18n()

const rankingSkuLabel = (item: DashboardProductRanking) =>
  formatSkuDisplayLabel({ sku_code: item.sku_code, spec_values: item.sku_spec_values }, locale.value)

const loadingOverview = ref(false)
const loadingTrends = ref(false)
const loadingRankings = ref(false)
const loadingInventoryAlerts = ref(false)
const dashboardError = ref('')
const overview = ref<DashboardOverview | null>(null)
const trends = ref<DashboardTrends | null>(null)
const rankings = ref<DashboardRankings | null>(null)
const inventoryAlerts = ref<AdminDashboardInventoryAlert[]>([])
const inventoryAlertsDisplayLimit = ref(10)

const filters = reactive({
  range: '7d',
  from: '',
  to: '',
})

const rangeOptions = computed(() => [
  { value: 'today', label: t('admin.dashboard.range.today') },
  { value: '7d', label: t('admin.dashboard.range.last7Days') },
  { value: '30d', label: t('admin.dashboard.range.last30Days') },
  { value: 'custom', label: t('admin.dashboard.range.custom') },
])

const isCustomRange = computed(() => filters.range === 'custom')

const trendPoints = computed(() => trends.value?.points || [])
const trendLabels = computed(() => trendPoints.value.map((point) => shortDate(point.date)))

const orderTrendSeries = computed(() => [
  { label: t('admin.dashboard.trends.ordersPaid'), color: 'bg-chart-1', values: trendPoints.value.map((point) => point.orders_paid) },
  {
    label: t('admin.dashboard.trends.ordersUnpaid'),
    color: 'bg-chart-3',
    // 付款可能发生在下单次日，当天已支付数会大于创建数
    values: trendPoints.value.map((point) => Math.max(0, point.orders_total - point.orders_paid)),
  },
])
const orderTrendDetails = computed(() => [
  { label: t('admin.dashboard.kpi.gmvPaid'), values: trendPoints.value.map((point) => formatMoney(point.gmv_paid, overview.value?.currency)) },
  { label: t('admin.dashboard.trends.profit'), values: trendPoints.value.map((point) => formatMoney(point.profit, overview.value?.currency)) },
])
const paymentTrendSeries = computed(() => [
  { label: t('admin.dashboard.trends.paymentsSuccess'), color: 'bg-chart-1', values: trendPoints.value.map((point) => point.payments_success) },
  { label: t('admin.dashboard.trends.paymentsFailed'), color: 'bg-chart-2', values: trendPoints.value.map((point) => point.payments_failed) },
])

const funnelSteps = computed(() => {
  const funnel = overview.value?.funnel
  if (!funnel) return []
  return [
    { key: 'ordersCreated', label: t('admin.dashboard.funnel.ordersCreated'), value: funnel.orders_created },
    { key: 'paymentsCreated', label: t('admin.dashboard.funnel.paymentsCreated'), value: funnel.payments_created },
    { key: 'paymentsSuccess', label: t('admin.dashboard.funnel.paymentsSuccess'), value: funnel.payments_success },
    { key: 'ordersPaid', label: t('admin.dashboard.funnel.ordersPaid'), value: funnel.orders_paid },
    { key: 'ordersCompleted', label: t('admin.dashboard.funnel.ordersCompleted'), value: funnel.orders_completed },
  ]
})

const maxFunnelValue = computed(() => {
  let maxValue = 1
  funnelSteps.value.forEach((item) => {
    maxValue = Math.max(maxValue, item.value)
  })
  return maxValue
})

const funnelWidth = (value: number) => `${Math.round((value / maxFunnelValue.value) * 100)}%`

const shortDate = (value?: string) => {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleDateString(undefined, { month: '2-digit', day: '2-digit' })
}

const makeRangeDate = (raw: string, endOfDay: boolean) => {
  if (!raw) return undefined
  const suffix = endOfDay ? 'T23:59:59' : 'T00:00:00'
  const date = new Date(`${raw}${suffix}`)
  if (Number.isNaN(date.getTime())) return undefined
  return date.toISOString()
}

const buildQuery = (forceRefresh = false) => {
  const params: Record<string, any> = {
    range: filters.range,
    tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
  }

  if (isCustomRange.value) {
    const from = makeRangeDate(filters.from, false)
    const to = makeRangeDate(filters.to, true)
    if (!from || !to) {
      return null
    }
    params.from = from
    params.to = to
  }

  if (forceRefresh) {
    params.force_refresh = true
  }

  return params
}

const loadOverview = async (forceRefresh = false) => {
  loadingOverview.value = true
  try {
    const params = buildQuery(forceRefresh)
    if (!params) {
      dashboardError.value = t('admin.dashboard.errors.customRangeRequired')
      overview.value = null
      return
    }
    const response = await adminAPI.getDashboardOverview(params)
    overview.value = response.data.data as unknown as DashboardOverview
  } finally {
    loadingOverview.value = false
  }
}

const loadTrends = async (forceRefresh = false) => {
  loadingTrends.value = true
  try {
    const params = buildQuery(forceRefresh)
    if (!params) {
      trends.value = null
      return
    }
    const response = await adminAPI.getDashboardTrends(params)
    trends.value = response.data.data as unknown as DashboardTrends
  } finally {
    loadingTrends.value = false
  }
}

const loadRankings = async (forceRefresh = false) => {
  loadingRankings.value = true
  try {
    const params = buildQuery(forceRefresh)
    if (!params) {
      rankings.value = null
      return
    }
    const response = await adminAPI.getDashboardRankings(params)
    rankings.value = response.data.data as unknown as DashboardRankings
  } finally {
    loadingRankings.value = false
  }
}

const loadInventoryAlerts = async () => {
  loadingInventoryAlerts.value = true
  try {
    const response = await adminAPI.getDashboardInventoryAlerts()
    inventoryAlerts.value = (response.data.data as unknown as AdminDashboardInventoryAlert[]) || []
  } catch {
    inventoryAlerts.value = []
  } finally {
    loadingInventoryAlerts.value = false
  }
}

const loadDashboard = async (forceRefresh = false) => {
  dashboardError.value = ''
  try {
    await Promise.all([loadOverview(forceRefresh), loadTrends(forceRefresh), loadRankings(forceRefresh), loadInventoryAlerts()])
  } catch (error: any) {
    dashboardError.value = error?.message || t('admin.dashboard.errors.fetchFailed')
  }
}

const handleRangeChange = (value: unknown) => {
  const nextValue = String(value || '').trim() || '7d'
  filters.range = nextValue
  if (nextValue !== 'custom') {
    filters.from = ''
    filters.to = ''
    loadDashboard()
    return
  }

  const today = new Date()
  const start = new Date(today)
  start.setDate(start.getDate() - 6)
  filters.from = start.toISOString().slice(0, 10)
  filters.to = today.toISOString().slice(0, 10)
  loadDashboard()
}

const handleCustomRangeChange = () => {
  if (!isCustomRange.value) return
  loadDashboard()
}

const refreshDashboard = () => {
  void pendingOrders.refresh(true)
  void loadUnpaidCount()
  loadDashboard(true)
}

const refreshing = computed(() => loadingOverview.value || loadingTrends.value || loadingRankings.value)

// 待办：店主打开后台最先要处理的事，点击直达对应列表
const pendingOrders = usePendingOrdersStore()
const authStore = useAdminAuthStore()
const unpaidCount = ref(0)

const loadUnpaidCount = async () => {
  if (!authStore.hasPermission('GET:/admin/orders')) return
  try {
    const response = await adminAPI.getOrders({ status: 'pending_payment', page: 1, page_size: 1 })
    unpaidCount.value = Number(response.data.pagination?.total || 0)
  } catch {
    // 读取失败时保留上一次的数字
  }
}

const todos = computed(() => [
  { label: t('admin.dashboard.todo.deliver'), value: pendingOrders.count, to: '/orders?tab=todo', permission: 'GET:/admin/orders', urgent: true },
  { label: t('admin.dashboard.todo.unpaid'), value: unpaidCount.value, to: '/orders?tab=unpaid', permission: 'GET:/admin/orders' },
  { label: t('admin.dashboard.todo.stock'), value: inventoryAlerts.value.length, to: '/products?stock=low', permission: 'GET:/admin/products', urgent: true },
  { label: t('admin.dashboard.todo.paymentsFailed'), value: overview.value?.kpi.payments_failed ?? 0, to: '/payments?status=failed', permission: 'GET:/admin/payments' },
].filter((item) => authStore.hasPermission(item.permission)))

const money = (value?: string) => formatMoney(value, overview.value?.currency)

const kpis = computed(() => {
  const kpi = overview.value?.kpi
  return [
    { label: t('admin.dashboard.kpi.gmvPaid'), value: money(kpi?.gmv_paid), note: `${t('admin.dashboard.kpi.paymentSuccessRate')} ${kpi?.payment_success_rate ?? '0.00'}%` },
    { label: t('admin.dashboard.kpi.totalProfit'), value: money(kpi?.total_profit), note: `${t('admin.dashboard.kpi.profitMargin')} ${kpi?.profit_margin ?? '0.00'}%` },
    { label: t('admin.dashboard.kpi.ordersTotal'), value: String(kpi?.orders_total ?? 0), note: `${t('admin.dashboard.kpi.paidOrders')} ${kpi?.paid_orders ?? 0}` },
    { label: t('admin.dashboard.kpi.newUsers'), value: String(kpi?.new_users ?? 0), note: `${t('admin.dashboard.kpi.totalUserBalance')} ${money(kpi?.total_user_balance)}` },
  ]
})

const otherStats = computed(() => {
  const kpi = overview.value?.kpi
  return [
    { label: t('admin.dashboard.kpi.totalCost'), value: money(kpi?.total_cost) },
    { label: t('admin.dashboard.kpi.paymentFee'), value: money(kpi?.payment_fee) },
    { label: t('admin.dashboard.kpi.processingOrders'), value: kpi?.processing_orders ?? 0 },
    { label: t('admin.dashboard.kpi.paymentsSuccess'), value: kpi?.payments_success ?? 0 },
    { label: t('admin.dashboard.kpi.activeProducts'), value: kpi?.active_products ?? 0 },
    { label: t('admin.dashboard.kpi.autoAvailableSecrets'), value: kpi?.auto_available_secrets ?? 0 },
    { label: t('admin.dashboard.kpi.manualAvailableUnits'), value: kpi?.manual_available_units ?? 0 },
    { label: `${t('admin.dashboard.kpi.outOfStockProducts')} / ${t('admin.dashboard.kpi.lowStockProducts')}`, value: `${kpi?.out_of_stock_products ?? 0} / ${kpi?.low_stock_products ?? 0}` },
    { label: `${t('admin.dashboard.kpi.outOfStockSKUs')} / ${t('admin.dashboard.kpi.lowStockSKUs')}`, value: `${kpi?.out_of_stock_skus ?? 0} / ${kpi?.low_stock_skus ?? 0}` },
  ]
})

const inventoryAlertLabel = (item: AdminDashboardInventoryAlert) => {
  return item.alert_type === 'out_of_stock_products'
    ? t('admin.dashboard.inventoryAlerts.outOfStock')
    : t('admin.dashboard.inventoryAlerts.lowStock')
}

const inventoryAlertBadgeClass = (item: AdminDashboardInventoryAlert) => {
  return item.alert_type === 'out_of_stock_products'
    ? 'bg-rose-500/10 text-rose-700 dark:text-rose-300'
    : 'bg-amber-500/10 text-amber-700 dark:text-amber-300'
}

const skuSpecLabel = (item: AdminDashboardInventoryAlert) => {
  const specs = item.sku_spec_values
  if (!specs) return ''
  if (availableLocales.some((language) => language in specs)) {
    return specs[locale.value]?.trim() ?? ''
  }
  return Object.values(specs).join(' / ')
}

const displayedInventoryAlerts = computed(() => {
  return inventoryAlerts.value.slice(0, inventoryAlertsDisplayLimit.value)
})

const hasMoreInventoryAlerts = computed(() => {
  return inventoryAlerts.value.length > inventoryAlertsDisplayLimit.value
})

const loadMoreInventoryAlerts = () => {
  inventoryAlertsDisplayLimit.value += 10
}

const channelLabel = (item: DashboardChannelRanking) => {
  if (item.channel_name) return item.channel_name
  return `${item.provider_type || '-'} / ${item.channel_type || '-'}`
}

onMounted(() => {
  void pendingOrders.refresh(true)
  void loadUnpaidCount()
  loadDashboard()
})
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h1 class="text-xl font-semibold">{{ t('admin.dashboard.title') }}</h1>
      <div class="flex flex-wrap items-center gap-2">
        <div class="w-32">
          <Select v-model="filters.range" @update:modelValue="handleRangeChange">
            <SelectTrigger class="h-9 bg-card">
              <SelectValue :placeholder="t('admin.dashboard.filters.range')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="item in rangeOptions" :key="item.value" :value="item.value">
                {{ item.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
        <Input
          v-if="isCustomRange"
          v-model="filters.from"
          type="date"
          class="h-9 w-36 bg-card"
          :placeholder="t('admin.dashboard.filters.from')"
          @update:modelValue="handleCustomRangeChange"
        />
        <Input
          v-if="isCustomRange"
          v-model="filters.to"
          type="date"
          class="h-9 w-36 bg-card"
          :placeholder="t('admin.dashboard.filters.to')"
          @update:modelValue="handleCustomRangeChange"
        />
        <Button size="icon" variant="outline" class="bg-card" :disabled="refreshing" :aria-label="t('admin.common.refresh')" :title="t('admin.common.refresh')" @click="refreshDashboard">
          <RefreshCw :class="refreshing ? 'animate-spin' : ''" />
        </Button>
      </div>
    </div>

    <div v-if="dashboardError" class="rounded-lg border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm text-destructive">
      {{ dashboardError }}
    </div>

    <DashboardAd slot-code="dashboard_top_banner" layout="banner" />

    <!-- 待办 -->
    <nav v-if="todos.length" class="grid grid-cols-2 gap-3 lg:grid-cols-4" :aria-label="t('admin.dashboard.todo.title')">
      <router-link
        v-for="item in todos"
        :key="item.to"
        :to="item.to"
        class="group flex items-center justify-between gap-2 rounded-xl border px-4 py-3 transition-colors hover:border-primary"
        :class="item.urgent && item.value > 0 ? 'border-amber-200 bg-amber-50' : 'border-border bg-card'"
      >
        <span>
          <span class="block text-sm text-muted-foreground">{{ item.label }}</span>
          <span class="block text-2xl font-semibold" :class="item.value > 0 ? 'text-foreground' : 'text-muted-foreground'">{{ item.value }}</span>
        </span>
        <ChevronRight class="h-4 w-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
      </router-link>
    </nav>

    <!-- 核心指标 -->
    <section class="rounded-xl border border-border bg-card" :class="loadingOverview ? 'opacity-60' : ''">
      <dl class="grid grid-cols-2 lg:grid-cols-4">
        <div
          v-for="(item, index) in kpis"
          :key="item.label"
          class="min-w-0 border-border p-4 sm:p-5"
          :class="[index % 2 === 1 ? 'border-l' : '', index > 1 ? 'border-t lg:border-t-0' : '', index === 2 ? 'lg:border-l' : '']"
        >
          <dt class="text-sm text-muted-foreground">{{ item.label }}</dt>
          <dd class="mt-1 break-words text-xl font-semibold sm:text-2xl">{{ item.value }}</dd>
          <dd class="mt-1 text-xs text-muted-foreground">{{ item.note }}</dd>
        </div>
      </dl>
    </section>

    <DashboardAd slot-code="dashboard_kpi_card" layout="card" />

    <div class="grid gap-4 xl:grid-cols-2 [&>*]:min-w-0">
      <section class="rounded-xl border border-border bg-card p-4 sm:p-5" :class="loadingTrends && trendPoints.length ? 'opacity-60' : ''">
        <TrendColumns v-if="trendPoints.length" :title="t('admin.dashboard.trends.orderTitle')" :labels="trendLabels" :series="orderTrendSeries" :details="orderTrendDetails" />
        <p v-else class="text-sm text-muted-foreground">{{ loadingTrends ? t('admin.common.loading') : t('admin.dashboard.emptyTrend') }}</p>
      </section>
      <section class="rounded-xl border border-border bg-card p-4 sm:p-5" :class="loadingTrends && trendPoints.length ? 'opacity-60' : ''">
        <TrendColumns v-if="trendPoints.length" :title="t('admin.dashboard.trends.paymentTitle')" :labels="trendLabels" :series="paymentTrendSeries" />
        <p v-else class="text-sm text-muted-foreground">{{ loadingTrends ? t('admin.common.loading') : t('admin.dashboard.emptyTrend') }}</p>
      </section>
    </div>

    <div class="grid items-start gap-4 xl:grid-cols-2 [&>*]:min-w-0">
      <section class="rounded-xl border border-border bg-card p-4 sm:p-5">
        <h2 class="font-semibold">{{ t('admin.dashboard.rankings.topProductsTitle') }}</h2>
        <p v-if="!rankings || rankings.top_products.length === 0" class="mt-3 text-sm text-muted-foreground">{{ loadingRankings ? t('admin.common.loading') : t('admin.dashboard.rankings.empty') }}</p>
        <ol v-else class="mt-1 divide-y divide-border text-sm">
          <li v-for="item in rankings.top_products" :key="`${item.product_id}-${item.sku_id || 0}`" class="flex items-start justify-between gap-4 py-3">
            <div class="min-w-0">
              <router-link :to="{ path: '/products', query: { product_id: item.product_id } }" class="break-words font-medium underline-offset-4 hover:text-primary hover:underline">{{ item.title }}</router-link>
              <div class="text-xs text-muted-foreground">
                <template v-if="rankingSkuLabel(item)">{{ rankingSkuLabel(item) }} · </template>{{ t('admin.dashboard.rankings.paidOrders') }} {{ item.paid_orders }} · {{ t('admin.dashboard.rankings.quantity') }} {{ item.quantity }}
              </div>
            </div>
            <div class="shrink-0 text-right tabular-nums">
              <div class="font-medium">{{ money(item.paid_amount) }}</div>
              <div class="text-xs text-muted-foreground">{{ t('admin.dashboard.rankings.profit') }} {{ money(item.profit) }}</div>
            </div>
          </li>
        </ol>
      </section>

      <div class="space-y-4">
        <section class="rounded-xl border border-border bg-card p-4 sm:p-5">
          <h2 class="font-semibold">{{ t('admin.dashboard.rankings.topChannelsTitle') }}</h2>
          <p v-if="!rankings || rankings.top_channels.length === 0" class="mt-3 text-sm text-muted-foreground">{{ loadingRankings ? t('admin.common.loading') : t('admin.dashboard.rankings.empty') }}</p>
          <ol v-else class="mt-1 divide-y divide-border text-sm">
            <li v-for="item in rankings.top_channels" :key="`${item.channel_id}-${item.channel_type}`" class="flex items-start justify-between gap-4 py-3">
              <div class="min-w-0">
                <div class="break-words font-medium">{{ channelLabel(item) }}</div>
                <div class="text-xs text-muted-foreground">{{ t('admin.dashboard.rankings.successCount') }} {{ item.success_count }} · {{ t('admin.dashboard.rankings.failedCount') }} {{ item.failed_count }}</div>
              </div>
              <div class="shrink-0 text-right tabular-nums">
                <div class="font-medium">{{ money(item.success_amount) }}</div>
                <div class="text-xs text-muted-foreground">{{ t('admin.dashboard.rankings.successRate') }} {{ item.success_rate }}%</div>
              </div>
            </li>
          </ol>
        </section>

        <section v-if="inventoryAlerts.length" class="rounded-xl border border-border bg-card p-4 sm:p-5">
          <h2 class="font-semibold">{{ t('admin.dashboard.todo.stock') }}</h2>
          <ul class="mt-1 divide-y divide-border text-sm">
            <li v-for="(item, idx) in displayedInventoryAlerts" :key="`inv-${item.product_id}-${item.sku_id || 0}-${idx}`" class="flex items-center justify-between gap-3 py-2.5">
              <div class="min-w-0">
                <router-link :to="{ path: '/products', query: { product_id: item.product_id } }" class="break-words underline-offset-4 hover:text-primary hover:underline">{{ getLocalizedText(item.product_title) }}</router-link>
                <div v-if="skuSpecLabel(item)" class="text-xs text-muted-foreground">
                  {{ skuSpecLabel(item) }}<template v-if="item.sku_code"> ({{ item.sku_code }})</template>
                </div>
              </div>
              <div class="flex shrink-0 items-center gap-2">
                <span class="tabular-nums text-muted-foreground">{{ item.available_stock }}</span>
                <span class="rounded-full px-2 py-0.5 text-xs" :class="inventoryAlertBadgeClass(item)">{{ inventoryAlertLabel(item) }}</span>
              </div>
            </li>
          </ul>
          <Button v-if="hasMoreInventoryAlerts" variant="outline" size="sm" class="mt-2 w-full" @click="loadMoreInventoryAlerts">
            {{ t('admin.dashboard.inventoryAlerts.loadMore', { count: inventoryAlerts.length - inventoryAlertsDisplayLimit }) }}
          </Button>
        </section>
      </div>
    </div>

    <DashboardAd slot-code="dashboard_sponsored" layout="compact" />

    <div class="grid gap-4 lg:grid-cols-2 [&>*]:min-w-0">
      <section class="rounded-xl border border-border bg-card p-4 sm:p-5">
        <h2 class="font-semibold">{{ t('admin.dashboard.funnel.title') }}</h2>
        <p v-if="!overview" class="mt-3 text-sm text-muted-foreground">{{ t('admin.common.loading') }}</p>
        <div v-else class="mt-3 space-y-3 text-sm">
          <div v-for="item in funnelSteps" :key="item.key" class="space-y-1">
            <div class="flex justify-between">
              <span class="text-muted-foreground">{{ item.label }}</span>
              <span class="tabular-nums">{{ item.value }}</span>
            </div>
            <div class="h-1.5 rounded-full bg-chart-1/15">
              <div class="h-1.5 rounded-full bg-chart-1" :style="{ width: funnelWidth(item.value) }"></div>
            </div>
          </div>
          <dl class="space-y-2 border-t border-border pt-3">
            <div class="flex justify-between"><dt class="text-muted-foreground">{{ t('admin.dashboard.funnel.paymentConversionRate') }}</dt><dd class="font-medium tabular-nums">{{ overview.funnel.payment_conversion_rate }}%</dd></div>
            <div class="flex justify-between"><dt class="text-muted-foreground">{{ t('admin.dashboard.funnel.completionRate') }}</dt><dd class="font-medium tabular-nums">{{ overview.funnel.completion_rate }}%</dd></div>
          </dl>
        </div>
      </section>

      <section class="rounded-xl border border-border bg-card p-4 sm:p-5">
        <h2 class="font-semibold">{{ t('admin.dashboard.otherStats') }}</h2>
        <dl class="mt-3 space-y-2.5 text-sm">
          <div v-for="item in otherStats" :key="item.label" class="flex justify-between gap-3">
            <dt class="text-muted-foreground">{{ item.label }}</dt>
            <dd class="shrink-0 tabular-nums">{{ item.value }}</dd>
          </div>
        </dl>
      </section>
    </div>
  </div>
</template>
