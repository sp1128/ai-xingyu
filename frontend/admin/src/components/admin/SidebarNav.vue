<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChevronDown, Ellipsis, Search } from 'lucide-vue-next'
import { useAdminAuthStore } from '@/stores/auth'
import { usePendingOrdersStore } from '@/stores/pendingOrders'
import { findActiveNavPath, navGroups, primaryNavItems, type NavItem } from '@/layouts/navigation'

const props = defineProps<{ collapsed?: boolean }>()
const emit = defineEmits<{ expand: [] }>()

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const authStore = useAdminAuthStore()
const pendingOrders = usePendingOrdersStore()

const searchInput = ref<HTMLInputElement | null>(null)
const navRoot = ref<HTMLElement | null>(null)
const keyword = ref('')
const openGroupId = ref('')
const showAdvanced = ref(false)

const isAllowed = (item: NavItem) => authStore.hasPermission(item.permission)
const primaryItems = computed(() => primaryNavItems.filter(isAllowed))
const groups = computed(() =>
  navGroups
    .map((group) => ({ ...group, items: group.items.filter(isAllowed) }))
    .filter((group) => group.items.length > 0),
)

const activePath = computed(() =>
  findActiveNavPath(route.path, [...primaryItems.value, ...groups.value.flatMap((group) => group.items)]),
)
const activeGroupId = computed(
  () => groups.value.find((group) => group.items.some((item) => item.to === activePath.value))?.id || '',
)

// 一次只展开一个分组，切换页面时自动跟到当前页面所在的分组。
const visibleGroups = computed(() => groups.value.filter((group) => !group.advanced || showAdvanced.value))
const hasAdvanced = computed(() => groups.value.some((group) => group.advanced))
watch(activeGroupId, (id) => {
  openGroupId.value = id
  if (groups.value.some((group) => group.id === id && group.advanced)) showAdvanced.value = true
}, { immediate: true })

const toggleGroup = (id: string) => {
  if (props.collapsed) {
    openGroupId.value = id
    emit('expand')
    return
  }
  openGroupId.value = openGroupId.value === id ? '' : id
}

const searchResults = computed(() => {
  const text = keyword.value.trim().toLowerCase()
  if (!text) return []
  const primary = primaryItems.value.map((item) => ({ ...item, group: '' }))
  const grouped = groups.value.flatMap((group) =>
    group.items.map((item) => ({ ...item, group: t(group.labelKey) })),
  )
  return [...primary, ...grouped].filter(
    (item) => t(item.labelKey).toLowerCase().includes(text) || item.group.toLowerCase().includes(text),
  )
})

const openFirstResult = () => {
  const first = searchResults.value[0]
  if (!first) return
  keyword.value = ''
  searchInput.value?.blur()
  router.push(first.to)
}

watch(() => route.path, () => { keyword.value = '' })

const badgeOf = (item: NavItem) => {
  if (item.to !== '/orders' || pendingOrders.count <= 0) return ''
  return pendingOrders.count > 99 ? '99+' : String(pendingOrders.count)
}

const itemClass = (to: string) =>
  activePath.value === to
    ? 'bg-primary/10 font-medium text-primary'
    : 'text-foreground/80 hover:bg-secondary hover:text-foreground'

const focusSearch = async () => {
  await nextTick()
  searchInput.value?.focus()
}

// 分组靠近底部时，展开后的子项可能在可视区外，滚动到能看见的位置。
watch(openGroupId, async (id) => {
  if (!id || props.collapsed) return
  await nextTick()
  navRoot.value?.querySelector(`[data-nav-group="${id}"]`)?.scrollIntoView?.({ block: 'nearest' })
})

defineExpose({ focusSearch })
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col">
    <div v-if="!collapsed" class="px-3 pb-3">
      <div class="relative">
        <Search class="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <input
          ref="searchInput"
          v-model="keyword"
          type="search"
          class="h-9 w-full rounded-md border border-transparent bg-secondary pl-8 pr-2 text-sm placeholder:text-muted-foreground focus-visible:border-ring focus-visible:bg-background focus-visible:outline-none"
          :placeholder="t('admin.navSearch.placeholder')"
          :aria-label="t('admin.navSearch.placeholder')"
          @keydown.enter="openFirstResult"
          @keydown.esc="keyword = ''"
        />
      </div>
    </div>

    <nav ref="navRoot" class="flex-1 overflow-y-auto pb-4" :class="collapsed ? 'px-2' : 'px-3'" :aria-label="t('admin.layout.navigation')">
      <template v-if="keyword.trim() && !collapsed">
        <RouterLink
          v-for="item in searchResults"
          :key="item.to"
          :to="item.to"
          class="flex items-center justify-between gap-2 rounded-md px-3 py-2 text-sm transition-colors"
          :class="itemClass(item.to)"
        >
          <span class="truncate">{{ t(item.labelKey) }}</span>
          <span class="shrink-0 text-xs text-muted-foreground">{{ item.group }}</span>
        </RouterLink>
        <p v-if="searchResults.length === 0" class="px-3 py-4 text-sm text-muted-foreground">
          {{ t('admin.navSearch.empty') }}
        </p>
      </template>

      <template v-else>
        <div class="space-y-0.5">
          <RouterLink
            v-for="item in primaryItems"
            :key="item.to"
            :to="item.to"
            class="relative flex items-center gap-3 rounded-md py-2 text-sm transition-colors"
            :class="[itemClass(item.to), collapsed ? 'justify-center px-2' : 'px-3']"
            :title="collapsed ? t(item.labelKey) : undefined"
          >
            <component :is="item.icon" class="h-[18px] w-[18px] shrink-0" />
            <span :class="collapsed ? 'sr-only' : 'flex-1 truncate'">{{ t(item.labelKey) }}</span>
            <span
              v-if="badgeOf(item)"
              class="rounded-full bg-amber-400 text-center text-[11px] font-semibold tabular-nums text-[#3b2600]"
              :class="collapsed ? 'absolute right-0.5 top-0.5 min-w-4 px-1 leading-4' : 'min-w-5 px-1.5 leading-5'"
              :title="t('admin.orders.todoCount', { count: pendingOrders.count })"
            >
              {{ badgeOf(item) }}
            </span>
          </RouterLink>
        </div>

        <div class="my-3 border-t border-border" />

        <div class="space-y-0.5">
          <div v-for="group in visibleGroups" :key="group.id" :data-nav-group="group.id">
            <button
              type="button"
              class="flex w-full items-center gap-3 rounded-md py-2 text-sm transition-colors hover:bg-secondary hover:text-foreground"
              :class="[
                collapsed ? 'justify-center px-2' : 'px-3',
                activeGroupId === group.id ? (collapsed ? 'bg-primary/10 text-primary' : 'font-medium text-foreground') : 'text-foreground/80',
              ]"
              :title="collapsed ? t(group.labelKey) : undefined"
              :aria-expanded="!collapsed && openGroupId === group.id"
              @click="toggleGroup(group.id)"
            >
              <component :is="group.icon" class="h-[18px] w-[18px] shrink-0" />
              <span :class="collapsed ? 'sr-only' : 'flex-1 truncate text-left'">{{ t(group.labelKey) }}</span>
              <ChevronDown
                v-if="!collapsed"
                class="h-4 w-4 shrink-0 text-muted-foreground transition-transform"
                :class="openGroupId === group.id ? '' : '-rotate-90'"
              />
            </button>
            <div v-if="!collapsed && openGroupId === group.id" class="mb-1 ml-[21px] space-y-0.5 border-l border-border pl-[13px] pt-0.5">
              <RouterLink
                v-for="item in group.items"
                :key="item.to"
                :to="item.to"
                class="block truncate rounded-md px-3 py-1.5 text-sm transition-colors"
                :class="itemClass(item.to)"
              >
                {{ t(item.labelKey) }}
              </RouterLink>
            </div>
          </div>
          <button
            v-if="hasAdvanced"
            type="button"
            class="flex w-full items-center gap-3 rounded-md py-2 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
            :class="collapsed ? 'justify-center px-2' : 'px-3'"
            :title="collapsed ? t('admin.layout.moreFeatures') : undefined"
            :aria-expanded="showAdvanced"
            @click="showAdvanced = !showAdvanced"
          >
            <Ellipsis class="h-[18px] w-[18px] shrink-0" />
            <span :class="collapsed ? 'sr-only' : 'flex-1 truncate text-left'">{{ t(showAdvanced ? 'admin.layout.lessFeatures' : 'admin.layout.moreFeatures') }}</span>
          </button>
        </div>
      </template>
    </nav>
  </div>
</template>
