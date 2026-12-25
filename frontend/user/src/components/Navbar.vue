<template>
  <nav class="fixed left-0 right-0 top-0 z-50 h-16 border-b bg-card">
    <div class="container mx-auto flex h-full items-center gap-4 px-4 lg:gap-8">
      <!-- Logo -->
      <router-link to="/" class="theme-wordmark min-w-0 gap-2.5" :title="brandSiteName">
        <img
          v-if="brandLogo"
          :src="brandLogo"
          :alt="brandSiteName"
          class="h-8 max-w-[180px] shrink-0 object-contain"
        />
        <BrandMark v-else class="h-8 w-8 shrink-0" />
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
      <div class="ml-auto flex shrink-0 items-center gap-1">
        <template v-if="!userAuthStore.isAuthenticated">
          <Button as-child variant="ghost" :class="actionLink">
            <router-link to="/guest/orders">{{ t('navbar.guestOrders') }}</router-link>
          </Button>
          <Button as-child variant="ghost" :class="actionLink">
            <router-link to="/auth/login">{{ t('navbar.login') }}</router-link>
          </Button>
        </template>
        <template v-else>
          <Button as-child variant="ghost" :class="actionLink">
            <router-link to="/me">{{ t('navbar.personalCenter') }}</router-link>
          </Button>
          <Button variant="ghost" :class="actionLink" @click="userAuthStore.logout()">{{ t('navbar.logout') }}</Button>
        </template>

        <!-- Cart (desktop only, mobile has bottom nav) -->
        <Button as-child variant="ghost" size="icon-lg" class="relative hidden rounded-lg lg:inline-flex [&_svg]:size-5">
          <router-link to="/cart" :aria-label="t('navbar.cart')" :title="t('navbar.cart')">
            <ShoppingCart aria-hidden="true" />
            <span v-if="cartCount > 0"
              class="absolute right-0 top-0 inline-flex h-[18px] min-w-[18px] items-center justify-center rounded-full bg-primary px-1 text-[11px] font-bold leading-none text-primary-foreground"
              :class="{ 'theme-bounce-in': cartBounce }">
              {{ cartCount > 99 ? '99+' : cartCount }}
            </span>
          </router-link>
        </Button>

        <!-- Language Switcher (Desktop) -->
        <Popover v-model:open="langOpen">
          <PopoverTrigger as-child>
            <Button variant="ghost" size="icon-lg" class="hidden rounded-lg lg:inline-flex [&_svg]:size-5" :aria-label="t('navbar.selectLanguage')" :title="t('navbar.selectLanguage')">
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
        <Button variant="ghost" size="icon-lg" class="rounded-lg [&_svg]:size-5" :aria-label="t('navbar.toggleTheme')" :title="t('navbar.toggleTheme')" @click="toggleTheme">
          <Sun v-if="theme === 'dark'" aria-hidden="true" />
          <Moon v-else aria-hidden="true" />
        </Button>

        <!-- Mobile Menu Button (more menu, not main nav) -->
        <Button variant="ghost" size="icon-lg" class="-mr-2 rounded-lg lg:hidden [&_svg]:size-5" :aria-label="t('navbar.openMenu')" @click="toggleMobileMenu">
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
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { useCartStore } from '../stores/cart'
import { useUserAuthStore } from '../stores/userAuth'
import { useTheme } from '../utils/theme'
import { getImageUrl } from '../utils/image'
import { useNavConfig } from '../composables/useNavConfig'
import {
  Check, Languages, LogOut, Menu, Moon, ShoppingCart, Sun, X,
} from 'lucide-vue-next'
import BrandMark from './BrandMark.vue'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

const { t } = useI18n()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { theme, toggleTheme } = useTheme()
const { primaryNavItems, secondaryNavItems } = useNavConfig()

const showMobileMenu = ref(false)
const langOpen = ref(false)
const cartBounce = ref(false)

const menuItems = primaryNavItems

// 首页、购物车、订单、我的已在底部导航，抽屉里只放其余入口
const mobileDrawerItems = secondaryNavItems

const navLink = 'relative flex h-full shrink-0 items-center whitespace-nowrap text-[15px] text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary'
const navLinkActive = '!text-foreground font-semibold after:absolute after:inset-x-0 after:bottom-0 after:h-[3px] after:rounded-t after:bg-primary'
const actionLink = 'hidden h-10 rounded-lg px-3 text-[15px] font-normal text-muted-foreground lg:inline-flex'

const languages = [
  { code: 'zh-CN', name: '简体中文' },
  { code: 'zh-TW', name: '繁體中文' },
  { code: 'en-US', name: 'English' },
]

const cartCount = computed(() => cartStore.totalItems)

const brandSiteName = computed(() => {
  const text = String(appStore.config?.brand?.site_name || '').trim()
  return text !== '' ? text : 'Dujiao-Next'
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
