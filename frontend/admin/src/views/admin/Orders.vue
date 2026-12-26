<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ListFilter, RefreshCw, Search, X } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import type { AdminOrder, AdminOrderItem } from '@/api/types'
import CopyButton from '@/components/CopyButton.vue'
import ManualSubmission from '@/components/admin/ManualSubmission.vue'
import OrderMoreMenu from '@/components/admin/OrderMoreMenu.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { useOrderActions } from '@/composables/useOrderActions'
import { usePendingOrdersStore } from '@/stores/pendingOrders'
import { canCompleteOrder, deliverableOrders, ORDER_TODO_STATUS } from '@/utils/orderActions'
import { orderStatusClass, orderStatusLabel } from '@/utils/status'
import { formatDate, formatMoney, formatShortDate, getLocalizedText, toRFC3339 } from '@/utils/format'
import { formatSkuDisplayLabel } from '@/utils/sku'
import OrderDetailDialog from './components/OrderDetailDialog.vue'
import OrderFulfillmentModal from './components/OrderFulfillmentModal.vue'
import { adminUrl } from '@/utils/adminBase'

const route = useRoute()
const router = useRouter()
const { t, locale } = useI18n()
const pendingOrders = usePendingOrdersStore()

const loading = ref(true)
const { refreshing, refreshList } = useListRefresh()
const orders = ref<AdminOrder[]>([])
const pagination = ref({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const statusTabs = computed(() => [
  { value: 'all', label: t('admin.orders.tabs.all'), status: '' },
  { value: 'todo', label: t('admin.orders.tabs.todo'), status: ORDER_TODO_STATUS, count: pendingOrders.count },
  { value: 'unpaid', label: t('order.status.pending_payment'), status: 'pending_payment' },
  { value: 'delivered', label: t('order.status.delivered'), status: 'delivered' },
  { value: 'completed', label: t('order.status.completed'), status: 'completed' },
  { value: 'refund', label: t('admin.orders.tabs.refund'), status: 'partially_refunded,refunded' },
  { value: 'canceled', label: t('order.status.canceled'), status: 'canceled' },
])

const toQueryText = (value: unknown) => {
  if (Array.isArray(value)) return String(value[0] || '').trim()
  if (value === undefined || value === null) return ''
  return String(value).trim()
}

const resolveTab = (value: unknown) => {
  const text = toQueryText(value)
  return statusTabs.value.some((tab) => tab.value === text) ? text : 'all'
}

const activeTab = ref(resolveTab(route.query.tab))
const filters = reactive({
  keyword: toQueryText(route.query.order_no),
  userId: toQueryText(route.query.user_id),
  createdFrom: '',
  createdTo: '',
  sort: 'default',
})
const showMoreFilters = ref(false)
const extraFilterCount = computed(
  () => [filters.userId, filters.createdFrom, filters.createdTo].filter(Boolean).length + (filters.sort === 'default' ? 0 : 1),
)

const showDetail = ref(false)
const showFulfillmentModal = ref(false)
const selectedOrder = ref<AdminOrder | null>(null)
const fulfillmentParentId = ref<number | null>(null)
const maxRefundDays = ref(30)
const userDetailLink = (userId: number) => adminUrl(`/users/${userId}`)

const itemSkuLabel = (item: AdminOrderItem) => formatSkuDisplayLabel(item.sku_snapshot, locale.value)

const normalizeMaxRefundDays = (raw: unknown) => {
  const parsed = Number(raw)
  if (!Number.isFinite(parsed)) return 30
  const normalized = Math.trunc(parsed)
  if (normalized < 0) return 30
  if (normalized > 3650) return 3650
  return normalized
}

const parseSortValue = (value: string) => {
  const lastUnderscore = value.lastIndexOf('_')
  if (lastUnderscore <= 0) return {}
  return { sort_by: value.slice(0, lastUnderscore), sort_order: value.slice(lastUnderscore + 1) }
}

// 连续输入或快速切换标签时，只采用最后一次请求的结果
let fetchSeq = 0

const fetchOrders = async (page = 1, options: ListFetchOptions = {}) => {
  const seq = ++fetchSeq
  if (!options.preserveRows) loading.value = true
  try {
    const response = await adminAPI.getOrders({
      page,
      page_size: pagination.value.page_size,
      status: statusTabs.value.find((tab) => tab.value === activeTab.value)?.status || undefined,
      keyword: filters.keyword.trim() || undefined,
      user_id: filters.userId || undefined,
      created_from: toRFC3339(filters.createdFrom),
      created_to: toRFC3339(filters.createdTo),
      ...parseSortValue(filters.sort),
    })
    if (seq !== fetchSeq) return
    orders.value = response.data.data || []
    pagination.value = response.data.pagination || pagination.value
  } catch {
    if (seq === fetchSeq && !options.preserveRows) {
      orders.value = []
      pagination.value = { page: 1, page_size: pagination.value.page_size, total: 0, total_page: 0 }
    }
  } finally {
    if (seq === fetchSeq) loading.value = false
  }
}

const fetchRefundConfig = async () => {
  try {
    const res = await adminAPI.getSettings({ key: 'order_config' })
    maxRefundDays.value = normalizeMaxRefundDays(res.data?.data?.max_refund_days)
  } catch {
    maxRefundDays.value = 30
  }
}

const handleSearch = () => {
  fetchOrders(1)
}
const debouncedSearch = useDebounceFn(handleSearch, 300)

const selectTab = (value: string) => {
  if (value === activeTab.value) return
  router.replace({ query: { ...route.query, tab: value === 'all' ? undefined : value } })
}

const clearKeyword = () => {
  filters.keyword = ''
  handleSearch()
}

const resetExtraFilters = () => {
  filters.createdFrom = ''
  filters.createdTo = ''
  filters.sort = 'default'
  if (route.query.user_id !== undefined) {
    // 路由监听会同步 userId 并重新拉取
    router.replace({ query: { ...route.query, user_id: undefined } })
    return
  }
  filters.userId = ''
  handleSearch()
}

// 操作订单后保留当前行刷新，当前页被清空时回到上一页
const reloadRows = async () => {
  await fetchOrders(pagination.value.page, { preserveRows: true })
  if (orders.value.length === 0 && pagination.value.page > 1) {
    await fetchOrders(pagination.value.page - 1, { preserveRows: true })
  }
}

const refresh = () => {
  void pendingOrders.refresh(true)
  refreshList(() => fetchOrders(pagination.value.page, { preserveRows: true }))
}

const handleDetailChanged = () => {
  void pendingOrders.refresh(true)
  void reloadRows()
}

const { acting, startProcessing, complete, cancel, markRefunded } = useOrderActions(reloadRows)

const changePage = (page: number) => {
  if (page < 1 || page > pagination.value.total_page) return
  fetchOrders(page)
}

const pageSizeOptions = [10, 20, 50, 100]

const changePageSize = (size: number) => {
  if (size === pagination.value.page_size) return
  pagination.value.page_size = size
  fetchOrders(1)
}

const openDetail = (order: AdminOrder) => {
  showFulfillmentModal.value = false
  selectedOrder.value = order
  showDetail.value = true
}

const openDetailById = (orderId: number) => {
  if (!orderId || orderId <= 0) return
  openDetail({ id: orderId } as AdminOrder)
}

const openFulfillment = (order: AdminOrder, parentId?: number) => {
  showDetail.value = false
  fulfillmentParentId.value = parentId || null
  selectedOrder.value = order
  showFulfillmentModal.value = true
}

// 只有一件待交付时直接打开交付窗口；多件时先进详情，逐件交付
const handleDeliver = (order: AdminOrder) => {
  const targets = deliverableOrders(order)
  if (targets.length === 1 && targets[0]) {
    openFulfillment(targets[0])
    return
  }
  openDetail(order)
}

const handleDetailClose = (value: boolean) => {
  showDetail.value = value
  if (!value) {
    selectedOrder.value = null
  }
}

const handleFulfillmentClose = (value: boolean) => {
  showFulfillmentModal.value = value
  if (!value) {
    selectedOrder.value = null
    fulfillmentParentId.value = null
  }
}

const handleFulfillmentSuccess = (parentId?: number | null) => {
  if (parentId) {
    handleFulfillmentClose(false)
    // Re-open detail dialog for the parent order
    openDetailById(parentId)
  }
  handleDetailChanged()
}

// 从菜单直接进来时，有待交付的订单就先看待交付；带了筛选条件的链接照原样打开
const openTodoFirst = async () => {
  const { tab, order_no, user_id, order_id } = route.query
  if (tab || order_no || user_id || order_id) return false
  await pendingOrders.refresh()
  if (pendingOrders.count <= 0 || route.name !== 'orders' || route.query.tab) return false
  await router.replace({ query: { ...route.query, tab: 'todo' } })
  return true
}

onMounted(async () => {
  if (filters.userId) showMoreFilters.value = true
  fetchRefundConfig()
  openDetailById(Number(route.query.order_id))
  if (!(await openTodoFirst())) fetchOrders()
})

watch(() => route.query.order_id, (value) => openDetailById(Number(value)))

watch(
  () => [toQueryText(route.query.tab), toQueryText(route.query.user_id), toQueryText(route.query.order_no)],
  ([tab, userId, orderNo], [, , previousOrderNo]) => {
    activeTab.value = resolveTab(tab)
    filters.userId = userId || ''
    if (orderNo !== previousOrderNo) filters.keyword = orderNo || ''
    fetchOrders(1)
  },
)
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between gap-3">
      <h1 class="text-xl font-semibold">{{ t('admin.orders.title') }}</h1>
      <Button size="sm" variant="outline" class="bg-card" :disabled="refreshing" @click="refresh">
        <RefreshCw :class="refreshing ? 'animate-spin' : ''" />
        {{ t('admin.common.refresh') }}
      </Button>
    </div>

    <div class="rounded-xl border border-border bg-card">
      <div class="flex overflow-x-auto border-b border-border px-2" role="tablist" :aria-label="t('admin.orders.table.status')">
        <button
          v-for="tab in statusTabs"
          :key="tab.value"
          type="button"
          role="tab"
          :aria-selected="activeTab === tab.value"
          class="-mb-px flex shrink-0 items-center gap-1.5 border-b-2 px-3 py-3 text-sm transition-colors"
          :class="activeTab === tab.value ? 'border-primary font-medium text-primary' : 'border-transparent text-muted-foreground hover:text-foreground'"
          @click="selectTab(tab.value)"
        >
          {{ tab.label }}
          <span
            v-if="tab.count"
            class="min-w-5 rounded-full bg-amber-400 px-1.5 text-center text-[11px] font-semibold leading-5 tabular-nums text-[#3b2600]"
          >{{ tab.count }}</span>
        </button>
      </div>

      <div class="space-y-3 border-b border-border p-3">
        <div class="flex gap-2">
          <div class="relative min-w-0 flex-1 md:max-w-md">
            <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              v-model="filters.keyword"
              class="px-9"
              :placeholder="t('admin.orders.searchPlaceholder')"
              :aria-label="t('admin.orders.searchPlaceholder')"
              @update:modelValue="debouncedSearch"
              @keydown.enter="handleSearch"
            />
            <button
              v-if="filters.keyword"
              type="button"
              class="absolute right-2 top-1/2 -translate-y-1/2 rounded p-1 text-muted-foreground hover:text-foreground"
              :aria-label="t('admin.common.clear')"
              @click="clearKeyword"
            >
              <X class="h-4 w-4" />
            </button>
          </div>
          <Button variant="outline" :aria-expanded="showMoreFilters" @click="showMoreFilters = !showMoreFilters">
            <ListFilter />
            <span class="hidden sm:inline">{{ t('admin.common.moreFilters') }}</span>
            <span v-if="extraFilterCount" class="rounded-full bg-primary px-1.5 text-[11px] leading-5 text-primary-foreground">{{ extraFilterCount }}</span>
          </Button>
        </div>

        <div v-if="showMoreFilters" class="grid gap-3 sm:grid-cols-2 lg:grid-cols-[1fr_1fr_1fr_8rem_auto] lg:items-end">
          <div class="space-y-1.5">
            <Label for="orders-from" class="text-xs text-muted-foreground">{{ t('admin.orders.filterCreatedFrom') }}</Label>
            <Input id="orders-from" v-model="filters.createdFrom" type="datetime-local" @update:modelValue="handleSearch" />
          </div>
          <div class="space-y-1.5">
            <Label for="orders-to" class="text-xs text-muted-foreground">{{ t('admin.orders.filterCreatedTo') }}</Label>
            <Input id="orders-to" v-model="filters.createdTo" type="datetime-local" @update:modelValue="handleSearch" />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">{{ t('admin.common.sort') }}</Label>
            <Select v-model="filters.sort" @update:modelValue="handleSearch">
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="default">{{ t('admin.orders.sortDefault') }}</SelectItem>
                <SelectItem value="created_at_asc">{{ t('admin.orders.sortCreatedAsc') }}</SelectItem>
                <SelectItem value="updated_at_desc">{{ t('admin.orders.sortUpdatedDesc') }}</SelectItem>
                <SelectItem value="updated_at_asc">{{ t('admin.orders.sortUpdatedAsc') }}</SelectItem>
                <SelectItem value="total_amount_desc">{{ t('admin.orders.sortAmountDesc') }}</SelectItem>
                <SelectItem value="total_amount_asc">{{ t('admin.orders.sortAmountAsc') }}</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="space-y-1.5">
            <Label for="orders-user" class="text-xs text-muted-foreground">{{ t('admin.orders.filterUserId') }}</Label>
            <Input id="orders-user" v-model="filters.userId" inputmode="numeric" @update:modelValue="debouncedSearch" />
          </div>
          <Button variant="ghost" :disabled="!extraFilterCount" @click="resetExtraFilters">{{ t('admin.common.reset') }}</Button>
        </div>
      </div>

      <TableSkeleton v-if="loading" :columns="5" :rows="6" />
      <div v-else-if="orders.length === 0" class="px-4 py-14 text-center text-sm text-muted-foreground">
        {{ activeTab === 'todo' && !filters.keyword && !extraFilterCount ? t('admin.orders.emptyTodo') : t('admin.orders.empty') }}
      </div>
      <template v-else>
        <!-- 电脑：表格 -->
        <div class="hidden xl:block">
          <Table class="table-fixed">
            <TableHeader class="text-xs text-muted-foreground">
              <TableRow class="hover:bg-transparent">
                <TableHead class="w-[25%] px-4">{{ t('admin.orders.table.items') }}</TableHead>
                <TableHead class="px-4">{{ t('admin.orders.customerInfo') }}</TableHead>
                <TableHead class="w-28 px-3 text-right">{{ t('admin.orders.table.amount') }}</TableHead>
                <TableHead class="w-24 px-3">{{ t('admin.orders.table.status') }}</TableHead>
                <TableHead class="w-28 px-3">{{ t('admin.orders.placedAt') }}</TableHead>
                <TableHead class="w-36 px-4 text-right">{{ t('admin.orders.table.action') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="order in orders" :key="order.id" class="cursor-pointer align-top hover:bg-secondary/40" @click="openDetail(order)">
                <TableCell class="px-4 py-3 align-top">
                  <div v-for="item in order.items || []" :key="item.id" class="font-medium leading-6">
                    {{ getLocalizedText(item.title) || '-' }}
                    <span v-if="itemSkuLabel(item)" class="font-normal text-muted-foreground">{{ itemSkuLabel(item) }}</span>
                    <span class="font-normal" :class="item.quantity > 1 ? 'text-foreground' : 'text-muted-foreground'"> ×{{ item.quantity }}</span>
                  </div>
                  <div class="flex items-center gap-0.5 text-xs text-muted-foreground">
                    <span class="truncate font-mono" :title="order.order_no">{{ order.order_no }}</span>
                    <CopyButton :value="order.order_no" />
                  </div>
                </TableCell>
                <TableCell class="px-4 py-3 align-top">
                  <ManualSubmission v-for="item in order.items || []" :key="item.id" :item="item" />
                  <div class="truncate text-xs leading-6 text-muted-foreground">
                    <a v-if="order.user_id" :href="userDetailLink(order.user_id)" target="_blank" rel="noopener" class="underline-offset-4 hover:text-primary hover:underline" @click.stop>
                      {{ order.user_display_name || order.user_email || `#${order.user_id}` }}
                    </a>
                    <template v-else>{{ t('admin.orders.guestLabel') }} {{ order.guest_email || '-' }}</template>
                  </div>
                </TableCell>
                <TableCell class="px-3 py-3 text-right align-top font-medium leading-6 tabular-nums">{{ formatMoney(order.total_amount, order.currency) }}</TableCell>
                <TableCell class="px-3 py-3 align-top">
                  <span class="inline-flex whitespace-nowrap rounded-full border px-2 py-0.5 text-xs" :class="orderStatusClass(order.status)">{{ orderStatusLabel(t, order.status) }}</span>
                </TableCell>
                <TableCell class="whitespace-nowrap px-3 py-3 align-top text-sm leading-6 tabular-nums text-muted-foreground" :title="formatDate(order.created_at)">{{ formatShortDate(order.created_at) }}</TableCell>
                <TableCell class="px-4 py-3 align-top" @click.stop>
                  <div class="flex items-center justify-end gap-1">
                    <Button v-if="deliverableOrders(order).length" size="sm" @click="handleDeliver(order)">{{ t('admin.orders.deliver') }}</Button>
                    <Button v-else-if="canCompleteOrder(order)" size="sm" variant="outline" :disabled="acting" @click="complete(order)">{{ t('admin.orders.markCompleted') }}</Button>
                    <Button v-else size="sm" variant="ghost" @click="openDetail(order)">{{ t('admin.orders.viewShort') }}</Button>
                    <OrderMoreMenu
                      :order="order"
                      :disabled="acting"
                      @start="startProcessing(order)"
                      @cancel="cancel(order)"
                      @refunded="markRefunded(order, 'refunded')"
                      @partially-refunded="markRefunded(order, 'partially_refunded')"
                    />
                  </div>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>

        <!-- 手机和平板：卡片 -->
        <ul class="divide-y divide-border xl:hidden">
          <li v-for="order in orders" :key="order.id" class="space-y-2 p-4" @click="openDetail(order)">
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0 font-medium">
                <div v-for="item in order.items || []" :key="item.id" class="break-words">
                  {{ getLocalizedText(item.title) || '-' }}
                  <span v-if="itemSkuLabel(item)" class="font-normal text-muted-foreground">{{ itemSkuLabel(item) }}</span>
                  <span class="font-normal text-muted-foreground"> ×{{ item.quantity }}</span>
                </div>
              </div>
              <span class="inline-flex shrink-0 rounded-full border px-2 py-0.5 text-xs" :class="orderStatusClass(order.status)">{{ orderStatusLabel(t, order.status) }}</span>
            </div>
            <ManualSubmission v-for="item in order.items || []" :key="item.id" :item="item" />
            <div class="break-all text-xs text-muted-foreground">
              {{ order.user_id ? (order.user_display_name || order.user_email || `#${order.user_id}`) : `${t('admin.orders.guestLabel')} ${order.guest_email || '-'}` }}
            </div>
            <div class="flex items-center justify-between gap-3">
              <div class="text-sm">
                <span class="font-semibold tabular-nums">{{ formatMoney(order.total_amount, order.currency) }}</span>
                <span class="ml-2 text-xs tabular-nums text-muted-foreground">{{ formatShortDate(order.created_at) }}</span>
              </div>
              <div class="flex items-center gap-1" @click.stop>
                <OrderMoreMenu
                  :order="order"
                  :disabled="acting"
                  @start="startProcessing(order)"
                  @cancel="cancel(order)"
                  @refunded="markRefunded(order, 'refunded')"
                  @partially-refunded="markRefunded(order, 'partially_refunded')"
                />
                <Button v-if="deliverableOrders(order).length" @click="handleDeliver(order)">{{ t('admin.orders.deliver') }}</Button>
                <Button v-else-if="canCompleteOrder(order)" variant="outline" :disabled="acting" @click="complete(order)">{{ t('admin.orders.markCompleted') }}</Button>
                <Button v-else variant="outline" @click="openDetail(order)">{{ t('admin.orders.viewShort') }}</Button>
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

    <OrderDetailDialog
      :model-value="showDetail"
      :order="selectedOrder"
      site-currency=""
      :max-refund-days="maxRefundDays"
      @update:model-value="handleDetailClose"
      @refresh="handleDetailChanged"
      @open-fulfillment="openFulfillment"
    />

    <OrderFulfillmentModal
      :model-value="showFulfillmentModal"
      :order="selectedOrder"
      site-currency=""
      :parent-id="fulfillmentParentId"
      @update:model-value="handleFulfillmentClose"
      @success="handleFulfillmentSuccess"
    />
  </div>
</template>
