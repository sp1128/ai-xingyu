<template>
  <nav class="fixed left-0 right-0 top-0 z-50 h-16 border-b bg-card/90 backdrop-blur-md">
    <div class="container mx-auto flex h-full items-center gap-4 px-4 lg:gap-8">
      <!-- Logo -->
      <router-link to="/" class="theme-wordmark min-w-0 gap-2.5" :title="brandSiteName">
        <img
          v-if="brandLogo"
          :src="brandLogo"
          :alt="brandSiteName"
          class="h-8 max-w-[180px] shrink-0 object-contain"
        />
        <BrandMark v-else class="h-7 w-7 shrink-0" />
        <span class="theme-wordmark-text">{{ brandSiteName }}</span>
      </router-link>

      <!-- Desktop Menu -->
      <div class="scrollbar-hide hidden h-full min-w-0 flex-1 items-center gap-6 overflow-x-auto lg:flex">
        <template v-for="item in menuItems" :key="item.key">
          <router-link v-if="item.type === 'route'" :to="item.path" :class="navLink" :active-class="navLinkActive">
            {{ item.label }}
          </router-link>
          <a v-else :href="item.path" :target="item.target" rel="noopener noreferrer" :class="navLink">{{ item.label }}</a>
        </template>
      </div>

      <!-- Right Side Actions -->
      <div class="ml-auto flex shrink-0 items-center gap-1.5">
        <!-- 查单 / 进度（核心高频回访动作，提升为带状态点的主胶囊） -->
        <router-link
          :to="orderLookupPath"
          class="hidden h-9 items-center gap-1.5 rounded-lg border bg-secondary/70 px-3 text-[13.5px] font-medium text-foreground transition-colors hover:border-hairline-strong hover:bg-secondary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary lg:inline-flex"
        >
          <ClipboardList class="h-3.5 w-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
          <span>{{ t('storefront.nav.orderLookup') }}</span>
          <span v-if="hasOrderHintDot" class="h-1.5 w-1.5 rounded-full bg-success" aria-hidden="true"></span>
        </router-link>

        <!-- 在线客服快捷浮层（有配置联系方式时展示，免滚页脚） -->
        <Popover v-if="hasContact" v-model:open="supportOpen">
          <PopoverTrigger as-child>
            <Button variant="ghost" class="hidden h-9 gap-1.5 rounded-lg px-2.5 text-[13.5px] font-medium text-muted-foreground hover:text-foreground lg:inline-flex">
              <Headphones class="h-3.5 w-3.5" aria-hidden="true" />
              <span>{{ t('storefront.nav.support') }}</span>
            </Button>
          </PopoverTrigger>
          <PopoverContent align="end" class="w-64 p-3">
            <div class="mb-2.5">
              <div class="text-sm font-semibold text-foreground">{{ t('storefront.nav.supportTitle') }}</div>
              <p class="mt-0.5 text-xs leading-relaxed text-muted-foreground">{{ t('storefront.nav.supportSubtitle') }}</p>
            </div>
            <div class="space-y-1.5">
              <a
                v-if="contactConfig?.telegram"
                :href="contactConfig.telegram"
                target="_blank"
                rel="noopener noreferrer"
                class="flex items-center justify-between rounded-lg bg-secondary/70 px-3 py-2 text-xs font-medium text-foreground transition-colors hover:bg-secondary"
                @click="supportOpen = false"
              >
                <span>Telegram</span>
                <ExternalLink class="h-3.5 w-3.5 text-muted-foreground" aria-hidden="true" />
              </a>
              <a
                v-if="contactConfig?.whatsapp"
                :href="contactConfig.whatsapp"
                target="_blank"
                rel="noopener noreferrer"
                class="flex items-center justify-between rounded-lg bg-secondary/70 px-3 py-2 text-xs font-medium text-foreground transition-colors hover:bg-secondary"
                @click="supportOpen = false"
              >
                <span>WhatsApp</span>
                <ExternalLink class="h-3.5 w-3.5 text-muted-foreground" aria-hidden="true" />
              </a>
              <a
                v-if="contactConfig?.support_url"
                :href="contactConfig.support_url"
                :target="contactConfig.support_url.startsWith('https://') ? '_blank' : undefined"
                rel="noopener noreferrer"
                class="flex items-center justify-between rounded-lg bg-secondary/70 px-3 py-2 text-xs font-medium text-foreground transition-colors hover:bg-secondary"
                @click="supportOpen = false"
              >
                <span>{{ t('footer.supportUrl') }}</span>
                <ExternalLink class="h-3.5 w-3.5 text-muted-foreground" aria-hidden="true" />
              </a>
              <a
                v-if="contactConfig?.email"
                :href="`mailto:${contactConfig.email}`"
                class="flex items-center justify-between rounded-lg bg-secondary/70 px-3 py-2 text-xs font-medium text-foreground transition-colors hover:bg-secondary"
                @click="supportOpen = false"
              >
                <span class="truncate">{{ contactConfig.email }}</span>
                <Mail class="h-3.5 w-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
              </a>
            </div>
          </PopoverContent>
        </Popover>

        <!-- Cart (次级入口：弱化视觉权重，仅多件加购时亮起角标) -->
        <Button as-child variant="ghost" size="icon" class="relative hidden h-9 w-9 rounded-lg text-muted-foreground hover:text-foreground lg:inline-flex [&_svg]:size-4">
          <router-link to="/cart" :aria-label="t('navbar.cart')" :title="t('navbar.cart')">
            <ShoppingCart aria-hidden="true" />
            <span v-if="cartCount > 0"
              class="absolute -right-0.5 -top-0.5 inline-flex h-[17px] min-w-[17px] items-center justify-center rounded-full bg-primary px-1 text-[10px] font-bold leading-none text-primary-foreground"
              :class="{ 'theme-bounce-in': cartBounce }">
              {{ cartCount > 99 ? '99+' : cartCount }}
            </span>
          </router-link>
        </Button>

        <template v-if="!userAuthStore.isAuthenticated">
          <Button as-child variant="ghost" :class="actionLink">
            <router-link to="/auth/login">{{ t('navbar.login') }}</router-link>
          </Button>
        </template>
        <template v-else>
          <Button v-if="showXingyuStore" variant="ghost" :class="actionLink" @click="goXingyuStore">{{ t('navbar.xingyuStore') }}</Button>
          <Button as-child variant="ghost" :class="actionLink">
            <router-link to="/me">{{ t('navbar.personalCenter') }}</router-link>
          </Button>
          <Button variant="ghost" :class="actionLink" @click="userAuthStore.logout()">{{ t('navbar.logout') }}</Button>
        </template>

        <!-- Language Switcher (Desktop) -->
        <Popover v-model:open="langOpen">
          <PopoverTrigger as-child>
            <Button variant="ghost" size="icon" class="hidden h-9 w-9 rounded-lg text-muted-foreground hover:text-foreground lg:inline-flex [&_svg]:size-4" :aria-label="t('navbar.selectLanguage')" :title="t('navbar.selectLanguage')">
              <Languages aria-hidden="true" />
            </Button>
          </PopoverTrigger>
          <PopoverContent align="end" class="w-40 p-1.5">
            <button v-for="lang in languages" :key="lang.code" type="button" @click="changeLanguage(lang.code)"
              class="flex w-full items-center justify-between rounded-md px-3 py-2 text-left text-sm transition-colors hover:bg-accent"
              :class="{ 'font-semibold text-primary': appStore.locale === lang.code }">
              {{ lang.name }}
              <Check v-if="appStore.locale === lang.code" class="h-4 w-4" aria-hidden="true" />
            </button>
          </PopoverContent>
        </Popover>

        <!-- Theme Switcher -->
        <Button variant="ghost" size="icon" class="h-9 w-9 rounded-lg text-muted-foreground hover:text-foreground [&_svg]:size-4" :aria-label="t('navbar.toggleTheme')" :title="t('navbar.toggleTheme')" @click="toggleTheme">
          <Sun v-if="theme === 'dark'" aria-hidden="true" />
          <Moon v-else aria-hidden="true" />
        </Button>

        <!-- Mobile Menu Button (more menu, not main nav) -->
        <Button variant="ghost" size="icon" class="-mr-1.5 h-9 w-9 rounded-lg text-muted-foreground hover:text-foreground lg:hidden [&_svg]:size-5" :aria-label="t('navbar.openMenu')" @click="toggleMobileMenu">
          <Menu aria-hidden="true" />
        </Button>
      </div>
    </div>
  </nav>

  <!-- Teleport drawer outside nav to avoid backdrop-filter containing block bug -->
  <Teleport to="body">
    <!-- Mobile Drawer Overlay -->
    <Transition
      enter-active-class="transition duration-300 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0">
      <div v-if="showMobileMenu" class="lg:hidden fixed inset-0 z-[60] bg-black/50" @click="showMobileMenu = false" style="overscroll-behavior: none;"></div>
    </Transition>

    <!-- Mobile Drawer (only items NOT in bottom nav) -->
    <Transition
      enter-active-class="transition duration-300 ease-out"
      enter-from-class="translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="translate-x-0"
      leave-to-class="translate-x-full">
      <div v-if="showMobileMenu"
        class="lg:hidden fixed right-0 top-0 bottom-0 z-[70] w-72 max-w-[80vw] bg-card border-l overflow-y-auto"
        style="overscroll-behavior: none;">
        <div class="p-5 space-y-1">
          <!-- Header -->
          <div class="flex items-center justify-between mb-4">
            <span class="text-xs font-semibold text-muted-foreground">{{ t('navbar.more') }}</span>
            <Button variant="secondary" size="icon" class="[&_svg]:size-5" :aria-label="t('navbar.closeMenu')" @click="showMobileMenu = false">
              <X />
            </Button>
          </div>

          <!-- 购物车次级入口（底栏让位给联系客服时，抽屉中始终保底可达） -->
          <Button as-child variant="ghost"
            class="w-full justify-start gap-3 h-auto py-3 rounded-xl text-sm text-muted-foreground [&_svg]:size-5">
            <router-link to="/cart" @click="showMobileMenu = false" active-class="!bg-secondary !text-foreground">
              <ShoppingCart class="shrink-0 opacity-60" />
              <span>{{ t('navbar.cart') }}</span>
              <span v-if="cartCount > 0" class="ml-auto rounded-full bg-primary px-2 py-0.5 text-xs font-bold text-primary-foreground">{{ cartCount }}</span>
            </router-link>
          </Button>

          <!-- Navigation items not in bottom nav -->
          <template v-for="item in mobileDrawerItems" :key="item.key">
            <Button v-if="item.type === 'route'" as-child variant="ghost"
              class="w-full justify-start gap-3 h-auto py-3 rounded-xl text-sm text-muted-foreground [&_svg]:size-5">
              <router-link :to="item.path" @click="showMobileMenu = false" active-class="!bg-secondary !text-foreground">
                <component :is="item.icon" class="shrink-0 opacity-60" />
                {{ item.label }}
              </router-link>
            </Button>
            <Button v-else as-child variant="ghost"
              class="w-full justify-start gap-3 h-auto py-3 rounded-xl text-sm text-muted-foreground [&_svg]:size-5">
              <a :href="item.path" :target="item.target" rel="noopener noreferrer" @click="showMobileMenu = false">
                <component :is="item.icon" class="shrink-0 opacity-60" />
                {{ item.label }}
              </a>
            </Button>
          </template>

          <Button v-if="userAuthStore.isAuthenticated && showXingyuStore" variant="ghost"
            class="w-full justify-start gap-3 h-auto py-3 rounded-xl text-sm text-muted-foreground [&_svg]:size-5"
            @click="goXingyuStore">
            <ExternalLink class="shrink-0 opacity-60" />
            {{ t('navbar.xingyuStore') }}
          </Button>

          <!-- Logout (login/me already in bottom nav) -->
          <Button v-if="userAuthStore.isAuthenticated" variant="ghost"
            class="w-full justify-start gap-3 h-auto py-3 rounded-xl text-sm text-destructive hover:text-destructive hover:bg-destructive/10 [&_svg]:size-5"
            @click="userAuthStore.logout(); showMobileMenu = false">
            <LogOut class="shrink-0 opacity-60" />
            {{ t('navbar.logout') }}
          </Button>

          <!-- Language Switcher -->
          <div class="mt-4 pt-4 border-t">
            <span class="text-xs text-muted-foreground font-semibold px-4">{{ t('navbar.selectLanguage') }}</span>
            <div class="mt-2 space-y-1">
              <button v-for="lang in languages" :key="lang.code" @click="changeLanguage(lang.code)"
                class="w-full text-left px-4 py-2.5 rounded-xl text-sm transition-colors min-h-[44px] flex items-center justify-between"
                :class="appStore.locale === lang.code
                  ? 'text-foreground font-semibold'
                  : 'text-muted-foreground hover:text-foreground'">
                {{ lang.name }}
                <span v-if="appStore.locale === lang.code"
                  class="w-1.5 h-1.5 rounded-full bg-foreground"></span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { useCartStore } from '../stores/cart'
import { useUserAuthStore } from '../stores/userAuth'
import { useTheme } from '../utils/theme'
import { getImageUrl } from '../utils/image'
import { loadGuestOrderAuth } from '../utils/guestOrderAuth'
import { useNavConfig } from '../composables/useNavConfig'
import { userAuthAPI } from '../api/auth'
import {
  Check, ClipboardList, ExternalLink, Headphones, Languages, LogOut, Mail, Menu, Moon, ShoppingCart, Sun, X,
} from 'lucide-vue-next'
import BrandMark from './BrandMark.vue'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { theme, toggleTheme } = useTheme()
const { primaryNavItems, secondaryNavItems } = useNavConfig()

const showMobileMenu = ref(false)
const langOpen = ref(false)
const supportOpen = ref(false)
const cartBounce = ref(false)

const menuItems = primaryNavItems
const mobileDrawerItems = secondaryNavItems

const navLink = 'relative flex h-full shrink-0 items-center whitespace-nowrap text-[14px] font-medium text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary'
const navLinkActive = '!text-foreground font-semibold after:absolute after:inset-x-0 after:bottom-0 after:h-[2px] after:bg-primary'
const actionLink = 'hidden h-9 rounded-lg px-2.5 text-[13.5px] font-medium text-muted-foreground hover:text-foreground lg:inline-flex'

const languages = [
  { code: 'zh-CN', name: '简体中文' },
  { code: 'zh-TW', name: '繁體中文' },
  { code: 'en-US', name: 'English' },
]

const cartCount = computed(() => cartStore.totalItems)

const orderLookupPath = computed(() => userAuthStore.isAuthenticated ? '/me/orders' : '/guest/orders')

const hasSavedGuestOrder = ref(false)
watch(
  () => route.fullPath,
  () => {
    const saved = loadGuestOrderAuth()
    hasSavedGuestOrder.value = Boolean(saved.email)
  },
  { immediate: true },
)
const hasOrderHintDot = computed(() => userAuthStore.isAuthenticated || hasSavedGuestOrder.value)

const showXingyuStore = computed(() => Boolean((appStore.config as any)?.xingyu_auth?.peer_enabled))
const goXingyuStore = async () => {
  try {
    const res: any = await userAuthAPI.xingyuTicket()
    const url = String(res?.data?.redirect_url || res?.redirect_url || '').trim()
    if (url) window.location.href = url
  } catch { /* 票据签发失败时留在本页 */ }
}

const contactConfig = computed(() => appStore.config?.contact)
const hasContact = computed(() => {
  const c = contactConfig.value
  return Boolean(c?.telegram || c?.whatsapp || c?.email || c?.support_url)
})

const brandSiteName = computed(() => {
  const text = String(appStore.config?.brand?.site_name || '').trim()
  return text !== '' ? text : '星屿AI'
})

const brandLogo = computed(() => {
  const raw = String(appStore.config?.brand?.site_logo || '').trim()
  return raw ? getImageUrl(raw) : ''
})

const toggleMobileMenu = () => {
  showMobileMenu.value = !showMobileMenu.value
}

const changeLanguage = (langCode: string) => {
  appStore.setLocale(langCode)
  langOpen.value = false
}

// Cart badge bounce animation on count change
watch(cartCount, (newVal, oldVal) => {
  if (newVal > oldVal) {
    cartBounce.value = true
    setTimeout(() => { cartBounce.value = false }, 400)
  }
})

</script>

<style scoped>
.scrollbar-hide {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
.scrollbar-hide::-webkit-scrollbar {
  display: none;
}
</style>
