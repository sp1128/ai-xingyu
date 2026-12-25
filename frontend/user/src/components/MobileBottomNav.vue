<template>
  <nav class="lg:hidden fixed bottom-0 left-0 right-0 z-40 bg-card border-t theme-safe-bottom">
    <div class="flex h-14 items-stretch">
      <router-link
        v-for="item in navItems"
        :key="item.path"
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
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ClipboardList, Home, ShoppingCart, User } from 'lucide-vue-next'
import { useCartStore } from '../stores/cart'
import { useUserAuthStore } from '../stores/userAuth'

const route = useRoute()
const { t } = useI18n()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()

// 首页就是商品列表，浏览商品时都算在首页下；空出来的位置给订单，游客不用进菜单也能查单
const navItems = computed(() => {
  const loggedIn = userAuthStore.isAuthenticated
  const path = route.path
  const onOrders = ['/me/orders', '/orders', '/guest/orders'].some((prefix) => path.startsWith(prefix))
  return [
    { path: '/', icon: Home, label: t('bottomNav.home'), active: path === '/' || /^\/(products|categories)(\/|$)/.test(path), count: 0 },
    { path: '/cart', icon: ShoppingCart, label: t('bottomNav.cart'), active: path.startsWith('/cart'), count: cartStore.totalItems },
    { path: loggedIn ? '/me/orders' : '/guest/orders', icon: ClipboardList, label: t('bottomNav.orders'), active: onOrders, count: 0 },
    { path: loggedIn ? '/me' : '/auth/login', icon: User, label: t('bottomNav.me'), active: !onOrders && /^\/(me|auth)(\/|$)/.test(path), count: 0 },
  ]
})
</script>
