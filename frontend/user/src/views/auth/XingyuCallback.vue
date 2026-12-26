<template>
  <div class="min-h-[50vh] flex items-center justify-center px-6 py-12 text-center">
    <div v-if="loading" class="text-sm text-muted-foreground">
      {{ t('auth.xingyuCallback.processing') }}
    </div>
    <div v-else-if="errMsg" class="space-y-3">
      <p class="text-sm text-red-500">{{ errMsg }}</p>
      <RouterLink
        to="/auth/login"
        class="text-sm underline text-muted-foreground transition-colors hover:text-foreground"
      >
        {{ t('auth.xingyuCallback.back') }}
      </RouterLink>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useUserAuthStore } from '../../stores/userAuth'
import { safeReturnPath } from '../../utils/xingyuBridge'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const userAuthStore = useUserAuthStore()
const loading = ref(true)
const errMsg = ref('')

onMounted(async () => {
  const ticket = typeof route.query.ticket === 'string' ? route.query.ticket.trim() : ''
  const returnPath = safeReturnPath(route.query.redirect, '/me/orders')
  // 票据只用一次，立即从地址栏抹掉，避免留在历史记录里
  window.history.replaceState(null, '', route.path)
  if (!ticket) {
    errMsg.value = t('auth.xingyuCallback.failed')
    loading.value = false
    return
  }
  try {
    const result = await userAuthStore.xingyuLogin(ticket)
    if (result.requiresTotp) {
      await router.replace({ path: '/auth/login', query: { xingyu2fa: '1', redirect: returnPath } })
      return
    }
    await router.replace(returnPath)
  } catch (error: any) {
    errMsg.value = error?.message || t('auth.xingyuCallback.failed')
    loading.value = false
  }
})
</script>
