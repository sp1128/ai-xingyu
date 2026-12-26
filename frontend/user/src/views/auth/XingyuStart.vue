<template>
  <div class="flex min-h-[50vh] items-center justify-center px-6 py-12 text-center">
    <div v-if="!errMsg" class="text-sm text-muted-foreground">{{ t('xingyuStore.jumping') }}</div>
    <div v-else class="space-y-3">
      <p class="text-sm text-red-500">{{ errMsg }}</p>
      <RouterLink to="/" class="text-sm text-muted-foreground underline transition-colors hover:text-foreground">
        {{ t('xingyuStore.backHome') }}
      </RouterLink>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../../stores/app'
import { useUserAuthStore } from '../../stores/userAuth'
import { fetchXingyuTicketURL } from '../../composables/useXingyuStore'
import { syncOwnLoginHint } from '../../utils/xingyuAutoLogin'

// 机场跳来取票的页面：已登录就签票跳回机场登录；silent 时失败也直接退回机场，不打扰用户
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const userAuthStore = useUserAuthStore()
const errMsg = ref('')

onMounted(async () => {
  const silent = route.query.silent === '1'
  const config = appStore.config?.xingyu_auth
  const storeURL = String(config?.login_url || '').trim()
  if (!userAuthStore.isAuthenticated && !silent) {
    await router.replace({ path: '/auth/login', query: { redirect: '/auth/xingyu/start' } })
    return
  }
  try {
    if (!userAuthStore.isAuthenticated) throw new Error('')
    window.location.replace(await fetchXingyuTicketURL())
  } catch (error: any) {
    if (silent && storeURL) {
      syncOwnLoginHint(config, false)
      window.location.replace(storeURL)
      return
    }
    errMsg.value = error?.message || t('xingyuStore.failed')
  }
})
</script>
