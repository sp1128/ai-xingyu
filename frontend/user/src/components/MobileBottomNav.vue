<template>
  <!-- 当购物车有商品且第三槽位用于客服时，浮现轻量待结算胶囊（不抢占底栏固定槽位） -->
  <router-link
    v-if="showFloatingCart"
    to="/cart"
    class="lg:hidden fixed bottom-[4.25rem] right-4 z-40 inline-flex h-9 items-center gap-1.5 rounded-full bg-primary px-3.5 text-xs font-semibold text-primary-foreground shadow-lg transition-transform active:scale-95"
  >
    <ShoppingCart class="h-3.5 w-3.5" aria-hidden="true" />
    <span>{{ t('storefront.nav.floatingCart', { count: cartStore.totalItems }) }}</span>
  </router-link>

  <nav class="lg:hidden fixed bottom-0 left-0 right-0 z-40 border-t bg-card/95 backdrop-blur-md theme-safe-bottom">
    <div class="flex h-14 items-stretch">
      <template v-for="item in navItems" :key="item.key">
        <button
          v-if="item.action === 'support'"
          type="button"
          class="flex min-h-[44px] flex-1 flex-col items-center justify-center gap-0.5 text-xs transition-colors focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary"
          :class="supportSheetOpen ? 'font-semibold text-primary' : 'text-muted-foreground'"
          @click="openSupport"
        >
          <component :is="item.icon" class="h-5 w-5" aria-hidden="true" />
          <span>{{ item.label }}</span>
        </button>

        <router-link
          v-else
          :to="item.path"
          class="flex min-h-[44px] flex-1 flex-col items-center justify-center gap-0.5 text-xs transition-colors focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary"
          :class="item.active ? 'font-semibold text-primary' : 'text-muted-foreground'"
          :aria-current="item.active ? 'page' : undefined"
        >
          <span class="relative">
            <component :is="item.icon" class="h-5 w-5" aria-hidden="true" />
            <span
              v-if="item.count"
              class="absolute -right-2.5 -top-1.5 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-primary px-1 text-[10px] font-bold text-primary-foreground"
            >
              {{ item.count > 99 ? '99+' : item.count }}
            </span>
          </span>
          <span>{{ item.label }}</span>
        </router-link>
      </template>
    </div>
  </nav>

  <!-- 移动端联系客服底部抽屉 -->
  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="supportSheetOpen"
        class="fixed inset-0 z-[65] bg-black/45 lg:hidden"
        @click="supportSheetOpen = false"
      />
    </Transition>
    <Transition
      enter-active-class="transition duration-250 ease-out"
      enter-from-class="translate-y-full"
      enter-to-class="translate-y-0"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="translate-y-0"
      leave-to-class="translate-y-full"
    >
      <div
        v-if="supportSheetOpen"
        role="dialog"
        aria-modal="true"
        class="fixed inset-x-0 bottom-0 z-[70] rounded-t-2xl border-t bg-card p-5 text-card-foreground shadow-2xl theme-safe-bottom lg:hidden"
      >
        <div class="mb-3 flex items-start justify-between gap-3">
          <div>
            <h2 class="text-base font-bold text-foreground">{{ t('storefront.nav.supportTitle') }}</h2>
            <p class="mt-0.5 text-xs leading-relaxed text-muted-foreground">{{ t('storefront.nav.supportSubtitle') }}</p>
          </div>
          <button
            type="button"
            class="grid h-8 w-8 shrink-0 place-items-center rounded-lg bg-secondary text-muted-foreground hover:text-foreground"
            :aria-label="t('navbar.closeMenu')"
            @click="supportSheetOpen = false"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

        <div class="space-y-2">
          <button
            v-if="liveChatAvailable"
            type="button"
            class="flex w-full items-center justify-between rounded-xl bg-primary px-4 py-3 text-sm font-semibold text-primary-foreground"
            @click="openLiveChat"
          >
            <span>{{ t('storefront.nav.support') }}</span>
            <MessageCircle class="h-4 w-4" aria-hidden="true" />
          </button>
          <a
            v-if="contactConfig?.telegram"
            :href="contactConfig.telegram"
            target="_blank"
            rel="noopener noreferrer"
            class="flex items-center justify-between rounded-xl bg-secondary px-4 py-3 text-sm font-semibold text-foreground"
            @click="supportSheetOpen = false"
          >
            <span>Telegram</span>
            <ExternalLink class="h-4 w-4 text-muted-foreground" aria-hidden="true" />
          </a>
          <a
            v-if="contactConfig?.whatsapp"
            :href="contactConfig.whatsapp"
            target="_blank"
            rel="noopener noreferrer"
            class="flex items-center justify-between rounded-xl bg-secondary px-4 py-3 text-sm font-semibold text-foreground"
            @click="supportSheetOpen = false"
          >
            <span>WhatsApp</span>
            <ExternalLink class="h-4 w-4 text-muted-foreground" aria-hidden="true" />
          </a>
          <a
            v-if="contactConfig?.support_url"
            :href="contactConfig.support_url"
            :target="contactConfig.support_url.startsWith('https://') ? '_blank' : undefined"
            rel="noopener noreferrer"
            class="flex items-center justify-between rounded-xl bg-secondary px-4 py-3 text-sm font-semibold text-foreground"
            @click="supportSheetOpen = false"
          >
            <span>{{ t('footer.supportUrl') }}</span>
            <ExternalLink class="h-4 w-4 text-muted-foreground" aria-hidden="true" />
          </a>
          <a
            v-if="contactConfig?.email"
            :href="`mailto:${contactConfig.email}`"
            class="flex items-center justify-between rounded-xl bg-secondary px-4 py-3 text-sm font-semibold text-foreground"
            @click="supportSheetOpen = false"
          >
            <span class="truncate">{{ contactConfig.email }}</span>
            <Mail class="h-4 w-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          </a>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ClipboardList, ExternalLink, Headphones, LayoutGrid, Mail, MessageCircle, ShoppingCart, User, X } from 'lucide-vue-next'
import { useAppStore } from '../stores/app'
import { useCartStore } from '../stores/cart'
import { useUserAuthStore } from '../stores/userAuth'

const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()

const supportSheetOpen = ref(false)

// 站点脚本里接入的 Chatwoot 在线客服。小屏上它的悬浮气泡会挡住商品和付款按钮，
// 所以收起气泡，从这里打开（见 style.css）
const chatwoot = () => (window as Window & { $chatwoot?: { toggle?: (state: 'open') => void } }).$chatwoot
const liveChatAvailable = ref(false)
const openSupport = () => {
  liveChatAvailable.value = typeof chatwoot()?.toggle === 'function'
  supportSheetOpen.value = true
}
const openLiveChat = () => {
  supportSheetOpen.value = false
  chatwoot()?.toggle?.('open')
}

const contactConfig = computed(() => appStore.config?.contact)
const hasContact = computed(() => {
  const c = contactConfig.value
  return Boolean(c?.telegram || c?.whatsapp || c?.email || c?.support_url)
})

watch(hasContact, (value) => document.body.classList.toggle('support-in-nav', value), { immediate: true })
onUnmounted(() => document.body.classList.remove('support-in-nav'))

const showFloatingCart = computed(() => {
  if (!hasContact.value || cartStore.totalItems <= 0) return false
  const path = route.path
  if (path.startsWith('/cart') || path.startsWith('/checkout') || path.startsWith('/pay')) return false
  if (route.name === 'product-detail') return false
  return true
})

const navItems = computed(() => {
  const loggedIn = userAuthStore.isAuthenticated
  const path = route.path
  const onOrders = ['/me/orders', '/orders', '/guest/orders'].some((prefix) => path.startsWith(prefix))
  const thirdItem = hasContact.value
    ? { key: 'support', action: 'support' as const, path: '', icon: Headphones, label: t('storefront.nav.supportTab'), active: false, count: 0 }
    : { key: 'cart', action: 'link' as const, path: '/cart', icon: ShoppingCart, label: t('bottomNav.cart'), active: path.startsWith('/cart'), count: cartStore.totalItems }

  return [
    { key: 'shop', action: 'link' as const, path: '/', icon: LayoutGrid, label: t('storefront.nav.shopTab'), active: path === '/' || /^\/(products|categories)(\/|$)/.test(path), count: 0 },
    { key: 'orders', action: 'link' as const, path: loggedIn ? '/me/orders' : '/guest/orders', icon: ClipboardList, label: t('storefront.nav.orderTab'), active: onOrders, count: 0 },
    thirdItem,
    { key: 'me', action: 'link' as const, path: loggedIn ? '/me' : '/auth/login', icon: User, label: t('bottomNav.me'), active: !onOrders && /^\/(me|auth)(\/|$)/.test(path), count: 0 },
  ]
})
</script>
