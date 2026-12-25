<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, RouterLink, RouterView } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  Check,
  CircleUserRound,
  ExternalLink,
  Lock,
  LogOut,
  Menu,
  Moon,
  PanelLeftClose,
  PanelLeftOpen,
  RefreshCw,
  Sun,
} from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Sheet, SheetContent, SheetTitle } from '@/components/ui/sheet'
import BrandMark from '@/components/admin/BrandMark.vue'
import SidebarNav from '@/components/admin/SidebarNav.vue'
import SystemUpdateDialog from '@/components/SystemUpdateDialog.vue'
import { useAdminAuthStore } from '@/stores/auth'
import { usePendingOrdersStore } from '@/stores/pendingOrders'
import { adminAPI } from '@/api/admin'
import { applySiteIcon } from '@/utils/favicon'
import { adminUrl } from '@/utils/adminBase'
import { findActiveNavPath, navGroups, primaryNavItems } from './navigation'

const SIDEBAR_COLLAPSED_STORAGE_KEY = 'admin_sidebar_collapsed'
const SIDEBAR_AUTO_COLLAPSE_WIDTH = 1024 // lg breakpoint

const { t, locale } = useI18n()
const route = useRoute()
const authStore = useAdminAuthStore()
const pendingOrders = usePendingOrdersStore()
const isDark = ref(false)
const appVersion = ref('')
const siteUrl = ref('')

// 版本检测与一键升级的完整交互都在 SystemUpdateDialog 内，这里只负责开关
const updateCheckOpen = ref(false)

const accountMenuOpen = ref(false)
const mobileNavOpen = ref(false)
const sidebarCollapsed = ref(false)
const sidebarUserToggled = ref(false) // tracks if user manually toggled
const sidebarNav = ref<InstanceType<typeof SidebarNav> | null>(null)

const localeOptions = computed(() => [
  { value: 'zh-CN', label: t('admin.common.lang.zhCN') },
  { value: 'zh-TW', label: t('admin.common.lang.zhTW') },
  { value: 'en-US', label: t('admin.common.lang.enUS') },
])

// 常用页面自己有标题，只有分组里的页面才需要提示所在位置
const breadcrumb = computed(() => {
  const items = [...primaryNavItems, ...navGroups.flatMap((group) => group.items)]
  const active = findActiveNavPath(route.path, items)
  const item = items.find((entry) => entry.to === active)
  const group = navGroups.find((entry) => entry.items.some((child) => child.to === active))
  if (!group) return []
  return [group.labelKey, item?.labelKey].filter((key): key is string => Boolean(key)).map((key) => t(key))
})

watch(() => route.path, () => {
  mobileNavOpen.value = false
  accountMenuOpen.value = false
  void pendingOrders.refresh()
})

const applyTheme = (theme: 'light' | 'dark') => {
  isDark.value = theme === 'dark'
  document.documentElement.classList.toggle('dark', theme === 'dark')
  localStorage.setItem('admin_theme', theme)
}

const toggleTheme = () => {
  applyTheme(isDark.value ? 'light' : 'dark')
}

const applyLocale = (value: string) => {
  locale.value = value
  localStorage.setItem('admin_locale', value)
}

const setSidebarCollapsed = (value: boolean) => {
  sidebarCollapsed.value = value
  sidebarUserToggled.value = true
  localStorage.setItem(SIDEBAR_COLLAPSED_STORAGE_KEY, String(value))
}

const handleResize = () => {
  if (sidebarUserToggled.value) return
  sidebarCollapsed.value = window.innerWidth < SIDEBAR_AUTO_COLLAPSE_WIDTH
}

// Ctrl / ⌘ + K 直接搜索页面。富文本编辑器用同一组合键插入链接，编辑时不拦截。
const handleShortcut = (event: KeyboardEvent) => {
  if (!(event.metaKey || event.ctrlKey) || event.key.toLowerCase() !== 'k') return
  if ((event.target as HTMLElement | null)?.isContentEditable) return
  if (document.querySelector('[role="dialog"]')) return
  event.preventDefault()
  if (window.innerWidth < 768) {
    mobileNavOpen.value = true
    return
  }
  if (sidebarCollapsed.value) setSidebarCollapsed(false)
  void sidebarNav.value?.focusSearch()
}

const handleVisibilityChange = () => {
  if (document.visibilityState === 'visible') void pendingOrders.refresh()
}

const openUpdateCheck = () => {
  accountMenuOpen.value = false
  updateCheckOpen.value = true
}

const handleLogout = () => {
  authStore.logout()
  // 必须走 adminUrl()：后台可被挂到运行时任意 web.admin_path 前缀下，
  // 硬编码 '/login' 会跳出后台落到用户前台 SPA 的兜底路由上。
  window.location.href = adminUrl('/login')
}

onMounted(() => {
  const savedTheme = localStorage.getItem('admin_theme')
  if (savedTheme === 'light' || savedTheme === 'dark') {
    applyTheme(savedTheme)
  } else {
    const prefersDark = window.matchMedia?.('(prefers-color-scheme: dark)').matches
    applyTheme(prefersDark ? 'dark' : 'light')
  }

  const savedLocale = localStorage.getItem('admin_locale')
  if (savedLocale) {
    applyLocale(savedLocale)
  }

  const savedCollapsed = localStorage.getItem(SIDEBAR_COLLAPSED_STORAGE_KEY)
  if (savedCollapsed !== null) {
    sidebarCollapsed.value = savedCollapsed === 'true'
    sidebarUserToggled.value = true
  } else {
    handleResize()
  }
  window.addEventListener('resize', handleResize)
  window.addEventListener('keydown', handleShortcut)
  document.addEventListener('visibilitychange', handleVisibilityChange)
  void pendingOrders.refresh()

  // Fetch app version and site URL
  adminAPI.getPublicConfig().then((res) => {
    const payload = res.data?.data
    applySiteIcon(payload?.brand?.site_icon)
    const ver = payload?.app_version
    if (typeof ver === 'string') {
      appVersion.value = ver
    }
    const url = payload?.brand?.site_url
    if (typeof url === 'string' && url) {
      siteUrl.value = url
    }
  }).catch(() => {})
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  window.removeEventListener('keydown', handleShortcut)
  document.removeEventListener('visibilitychange', handleVisibilityChange)
})
</script>

<template>
  <div class="min-h-screen bg-page text-foreground">
    <div class="flex min-h-screen">
      <!-- Desktop sidebar -->
      <aside
        class="sticky top-0 hidden h-screen shrink-0 flex-col border-r border-border bg-card md:flex"
        :class="sidebarCollapsed ? 'w-16' : 'w-60'"
      >
        <RouterLink
          to="/"
          class="flex h-14 shrink-0 items-center gap-2.5"
          :class="sidebarCollapsed ? 'justify-center' : 'px-5'"
          :title="t('admin.brand')"
        >
          <BrandMark class="h-7 w-7 shrink-0" />
          <span v-if="!sidebarCollapsed" class="truncate font-semibold">{{ t('admin.brand') }}</span>
        </RouterLink>
        <SidebarNav ref="sidebarNav" :collapsed="sidebarCollapsed" class="pt-2" @expand="setSidebarCollapsed(false)" />
        <div v-if="!sidebarCollapsed" class="border-t border-border px-5 py-3 text-[11px] text-muted-foreground">
          <p>© {{ new Date().getFullYear() }} 星屿AI <span v-if="appVersion">{{ appVersion }}</span></p>
        </div>
      </aside>

      <!-- Mobile sidebar (Sheet) -->
      <Sheet v-model:open="mobileNavOpen">
        <SheetContent side="left" class="flex w-72 flex-col gap-0 p-0" @open-auto-focus="(event: Event) => event.preventDefault()">
          <SheetTitle class="sr-only">{{ t('admin.layout.navigation') }}</SheetTitle>
          <div class="flex h-14 shrink-0 items-center gap-2.5 px-5">
            <BrandMark class="h-7 w-7 shrink-0" />
            <span class="font-semibold">{{ t('admin.brand') }}</span>
          </div>
          <SidebarNav class="pt-2" />
        </SheetContent>
      </Sheet>

      <div class="flex min-w-0 flex-1 flex-col">
        <header class="sticky top-0 z-30 flex h-14 shrink-0 items-center justify-between gap-2 border-b border-border bg-card px-3 md:px-6">
          <div class="flex min-w-0 items-center gap-2">
            <Button size="icon" variant="ghost" class="md:hidden" :aria-label="t('admin.layout.navigation')" @click="mobileNavOpen = true">
              <Menu class="!size-5" />
            </Button>
            <Button
              size="icon-sm"
              variant="ghost"
              class="hidden text-muted-foreground md:inline-flex"
              :title="sidebarCollapsed ? t('admin.layout.expandSidebar') : t('admin.layout.collapseSidebar')"
              :aria-label="sidebarCollapsed ? t('admin.layout.expandSidebar') : t('admin.layout.collapseSidebar')"
              @click="setSidebarCollapsed(!sidebarCollapsed)"
            >
              <PanelLeftOpen v-if="sidebarCollapsed" />
              <PanelLeftClose v-else />
            </Button>
            <span v-if="!breadcrumb.length" class="truncate font-semibold md:hidden">{{ t('admin.brand') }}</span>
            <ol v-else class="flex min-w-0 items-center gap-1.5 text-sm">
              <li
                v-for="(label, index) in breadcrumb"
                :key="label"
                class="flex min-w-0 items-center gap-1.5"
                :class="index === breadcrumb.length - 1 ? 'text-foreground' : 'text-muted-foreground'"
              >
                <span v-if="index > 0" class="text-muted-foreground" aria-hidden="true">/</span>
                <span class="truncate">{{ label }}</span>
              </li>
            </ol>
          </div>

          <div class="flex shrink-0 items-center gap-1">
            <Button v-if="siteUrl" as-child size="sm" variant="ghost" class="gap-1.5 text-sm">
              <a :href="siteUrl" target="_blank" rel="noopener noreferrer">
                <ExternalLink />
                <span class="hidden sm:inline">{{ t('admin.layout.homePage') }}</span>
              </a>
            </Button>
            <Popover v-model:open="accountMenuOpen">
              <PopoverTrigger as-child>
                <Button size="sm" variant="ghost" class="h-9 gap-1.5 text-sm" :aria-label="t('admin.layout.account')">
                  <CircleUserRound class="!size-5" />
                  <span class="hidden sm:inline">{{ t('admin.layout.account') }}</span>
                </Button>
              </PopoverTrigger>
              <PopoverContent align="end" class="w-56 p-1.5 text-sm">
                <button type="button" class="menu-item" @click="toggleTheme">
                  <Sun v-if="isDark" class="h-4 w-4" />
                  <Moon v-else class="h-4 w-4" />
                  {{ isDark ? t('admin.layout.lightMode') : t('admin.layout.darkMode') }}
                </button>
                <RouterLink to="/security" class="menu-item">
                  <Lock class="h-4 w-4" />
                  {{ t('admin.navItems.security') }}
                </RouterLink>
                <button type="button" class="menu-item" @click="openUpdateCheck">
                  <RefreshCw class="h-4 w-4" />
                  {{ t('admin.updateCheck.button') }}
                </button>
                <div class="my-1.5 border-t border-border" />
                <button
                  v-for="option in localeOptions"
                  :key="option.value"
                  type="button"
                  class="menu-item"
                  :aria-pressed="locale === option.value"
                  @click="applyLocale(option.value)"
                >
                  <Check class="h-4 w-4" :class="locale === option.value ? 'text-primary' : 'invisible'" />
                  {{ option.label }}
                </button>
                <div class="my-1.5 border-t border-border" />
                <button type="button" class="menu-item" @click="handleLogout">
                  <LogOut class="h-4 w-4" />
                  {{ t('admin.common.logout') }}
                </button>
              </PopoverContent>
            </Popover>
          </div>
        </header>
        <main class="min-w-0 flex-1 overflow-x-clip px-3 py-4 md:px-6 md:py-6">
          <div class="mx-auto min-w-0 max-w-[1600px]">
            <RouterView />
          </div>
        </main>
      </div>
    </div>

    <SystemUpdateDialog v-model:open="updateCheckOpen" />
  </div>
</template>
