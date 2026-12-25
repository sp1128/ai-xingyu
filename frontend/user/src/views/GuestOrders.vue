<template>
  <div class="min-h-screen bg-background pb-16 pt-22 text-foreground">
    <div class="container mx-auto max-w-4xl px-4">
      <div class="mb-6">
        <h1 class="text-[26px] font-bold tracking-tight sm:text-[28px]">
          {{ t('guestOrders.title') }}
        </h1>
        <p class="mt-1 text-sm text-muted-foreground">{{ t('guestOrders.subtitle') }}</p>
      </div>

      <div class="theme-float mb-6 rounded-2xl bg-card p-5 md:p-6">
        <!-- 本机已保存凭证快捷状态栏：免手动重输即可一键刷新 -->
        <div
          v-if="hasSavedAuth && !showManualForm"
          class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"
        >
          <div class="flex items-start gap-2.5">
            <ShieldCheck class="mt-0.5 h-4 w-4 shrink-0 text-success" aria-hidden="true" />
            <div>
              <div class="text-sm font-semibold text-foreground">{{ t('storefront.guestLookup.savedCardTitle') }}</div>
              <div class="mt-0.5 font-mono text-xs text-muted-foreground">{{ savedAuth.email || '-' }}</div>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <Button size="sm" class="h-9 rounded-lg px-4 font-semibold" :disabled="loading" @click="handleSearch">
              <RotateCw class="h-3.5 w-3.5" :class="loading && 'animate-spin'" aria-hidden="true" />
              {{ loading ? t('guestOrders.searching') : t('storefront.guestLookup.quickRefresh') }}
            </Button>
            <Button variant="secondary" size="sm" class="h-9 rounded-lg px-3 text-xs font-semibold" @click="showManualForm = true">
              {{ t('storefront.guestLookup.switchCredential') }}
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              class="h-9 rounded-lg px-2.5 text-xs text-muted-foreground hover:text-foreground"
              @click="clearSaved"
            >
              {{ t('guestOrders.clearSaved') }}
            </Button>
          </div>
        </div>

        <!-- 无本机缓存或用户点击「查询其他邮箱订单」时展开查单表单 -->
        <div v-else>
          <div v-if="hasSavedAuth" class="mb-3 flex items-center justify-between text-xs text-muted-foreground">
            <span>{{ t('guestOrders.savedHint', { email: savedAuth.email || '-' }) }}</span>
            <button type="button" class="underline hover:text-foreground" @click="clearSaved">
              {{ t('guestOrders.clearSaved') }}
            </button>
          </div>

          <div class="grid grid-cols-1 gap-3 md:grid-cols-4">
            <Input v-model="email" type="email" class="h-10 rounded-lg" :placeholder="t('guestOrders.emailPlaceholder')" />
            <Input v-model="orderPassword" type="password" class="h-10 rounded-lg" :placeholder="t('guestOrders.passwordPlaceholder')" />
            <Input v-model="orderNo" type="text" class="h-10 rounded-lg" :placeholder="t('guestOrders.orderNoPlaceholder')" />
            <Button :disabled="loading" class="h-10 rounded-lg bg-primary px-5 font-semibold text-primary-foreground hover:bg-primary-hover" @click="submitLookup">
              <Search class="h-4 w-4" />
              {{ loading ? t('guestOrders.searching') : t('guestOrders.search') }}
            </Button>
          </div>
          <p class="mt-2.5 text-xs text-muted-foreground">{{ t('guestOrders.tip') }}</p>
        </div>

        <Alert v-if="error" variant="destructive" class="mt-4">
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>

      <EmptyState
        v-if="orders.length === 0 && !loading"
        icon="order"
        :description="emptyMessage"
      />

      <div v-else class="space-y-3">
        <div
          v-for="order in orders"
          :key="order.order_no"
          class="theme-float flex flex-col gap-4 rounded-2xl bg-card p-5 transition-colors hover:border-hairline-strong md:flex-row md:items-center md:justify-between"
        >
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <Badge :variant="statusVariant(order.status)" size="sm">
                {{ statusLabel(order.status) }}
              </Badge>
              <span class="font-mono text-xs font-semibold text-muted-foreground">#{{ order.order_no }}</span>
            </div>
            <div class="mt-2 text-xl font-extrabold tabular-nums text-foreground">
              {{ formatMoney(order.total_amount, order.currency) }}
            </div>
            <div v-if="hasDiscount(order)" class="mt-1 text-xs text-muted-foreground">
              <span v-if="hasDiscountAmount(order.discount_amount)" class="text-rose-600 dark:text-rose-300">
                {{ t('orderDetail.couponDiscountLabel') }}：{{ formatDiscountMoney(order.discount_amount, order.currency) }}
              </span>
              <span v-if="hasDiscountAmount(order.promotion_discount_amount)" class="ml-2 text-rose-600 dark:text-rose-300">
                {{ t('orderDetail.promotionDiscountLabel') }}：{{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}
              </span>
            </div>
            <div class="mt-1 text-xs text-muted-foreground">{{ formatDate(order.created_at) }}</div>
          </div>

          <div class="flex shrink-0 items-center gap-2.5">
            <RouterLink
              :to="{ name: 'guest-order-detail', params: { order_no: order.order_no } }"
              :class="buttonVariants({ variant: 'secondary', size: 'sm' })"
              class="h-9 rounded-lg px-3.5 font-semibold"
            >
              <span>{{ t('guestOrders.viewDetails') }}</span>
              <ArrowRight class="h-3.5 w-3.5" aria-hidden="true" />
            </RouterLink>
            <Button
              v-if="order.status === 'pending_payment'"
              as-child
              size="sm"
              class="h-9 rounded-lg bg-primary px-4 font-semibold text-primary-foreground hover:bg-primary-hover"
            >
              <router-link :to="`/pay?guest=1&order_no=${order.order_no}`">
                <CreditCard class="h-3.5 w-3.5" />
                {{ t('guestOrders.payNow') }}
              </router-link>
            </Button>
          </div>
        </div>
      </div>

      <PaginationNav
        :current-page="pagination.page"
        :total-pages="pagination.total_page"
        :loading="loading"
        @change-page="changePage"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ArrowRight, CreditCard, RotateCw, Search, ShieldCheck } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button, buttonVariants } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import EmptyState from '../components/EmptyState.vue'
import PaginationNav from '../components/PaginationNav.vue'
import { useGuestOrders } from '../composables/useGuestOrders'

const { t } = useI18n()

const {
  savedAuth, email, orderPassword, orderNo, loading, error, orders, pagination,
  hasSavedAuth, clearSaved, handleSearch, emptyMessage, changePage,
  statusLabel, statusVariant, formatMoney, formatDiscountMoney, hasDiscountAmount, hasDiscount, formatDate,
} = useGuestOrders()

const showManualForm = ref(false)

const submitLookup = async () => {
  await handleSearch()
  if (!error.value && hasSavedAuth.value) {
    showManualForm.value = false
  }
}
</script>
