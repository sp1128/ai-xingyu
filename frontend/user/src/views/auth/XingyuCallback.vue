<template>
  <div class="flex min-h-[70vh] items-center justify-center px-6 pb-12 pt-24">
    <div v-if="loading" class="text-center text-sm text-muted-foreground">
      {{ t('auth.xingyuCallback.processing') }}
    </div>

    <!-- 同邮箱已有账号：由邮箱主人确认一次，之后直接登录 -->
    <form v-else-if="link" class="w-full max-w-sm space-y-4 rounded-2xl border bg-card p-6" @submit.prevent="confirmLink">
      <div class="space-y-1.5">
        <h1 class="text-lg font-bold">{{ t('auth.xingyuCallback.linkTitle') }}</h1>
        <p class="break-words text-sm leading-relaxed text-muted-foreground">
          {{ t('auth.xingyuCallback.linkDesc', { email: link.email }) }}
        </p>
      </div>
      <div class="flex gap-2">
        <Input
          v-model="code"
          class="h-11 min-w-0 flex-1"
          inputmode="numeric"
          autocomplete="one-time-code"
          :placeholder="t('auth.xingyuCallback.codePlaceholder')"
          :aria-label="t('auth.xingyuCallback.codePlaceholder')"
        />
        <Button type="button" variant="secondary" class="h-11 shrink-0" :disabled="sending || countdown > 0" @click="sendCode">
          {{ countdown > 0 ? t('auth.xingyuCallback.resendIn', { seconds: countdown }) : t('auth.xingyuCallback.sendCode') }}
        </Button>
      </div>
      <p v-if="errMsg" class="text-sm text-red-500" role="alert">{{ errMsg }}</p>
      <Button type="submit" class="h-11 w-full font-semibold" :disabled="confirming || !code.trim()">
        {{ t('auth.xingyuCallback.confirm') }}
      </Button>
      <RouterLink
        :to="skipPath"
        class="block text-center text-sm text-muted-foreground underline transition-colors hover:text-foreground"
      >
        {{ t('auth.xingyuCallback.skip') }}
      </RouterLink>
    </form>

    <div v-else class="space-y-3 text-center">
      <p class="text-sm text-red-500">{{ errMsg }}</p>
      <RouterLink
        to="/auth/login"
        class="text-sm text-muted-foreground underline transition-colors hover:text-foreground"
      >
        {{ t('auth.xingyuCallback.back') }}
      </RouterLink>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { userAuthAPI } from '../../api/auth'
import { useUserAuthStore } from '../../stores/userAuth'
import { safeReturnPath } from '../../utils/xingyuBridge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const userAuthStore = useUserAuthStore()
const loading = ref(true)
const errMsg = ref('')
const link = ref<{ ticket: string; email: string } | null>(null)
const code = ref('')
const sending = ref(false)
const confirming = ref(false)
const countdown = ref(0)
let timer: ReturnType<typeof setInterval> | undefined

const returnPath = safeReturnPath(route.query.redirect, '/me/orders')
// 暂不关联时仍是访客，需要登录的个人页改回首页
const skipPath = returnPath.startsWith('/me') ? '/' : returnPath

const finish = async (requiresTotp: boolean) => {
  if (requiresTotp) {
    await router.replace({ path: '/auth/login', query: { xingyu2fa: '1', redirect: returnPath } })
    return
  }
  await router.replace(returnPath)
}

const sendCode = async () => {
  if (!link.value || sending.value) return
  sending.value = true
  errMsg.value = ''
  try {
    await userAuthAPI.xingyuLinkCode({ link_ticket: link.value.ticket })
    countdown.value = 60
    clearInterval(timer)
    timer = setInterval(() => {
      countdown.value -= 1
      if (countdown.value <= 0) clearInterval(timer)
    }, 1000)
  } catch (error: any) {
    errMsg.value = error?.message || t('auth.xingyuCallback.failed')
  } finally {
    sending.value = false
  }
}

const confirmLink = async () => {
  if (!link.value || confirming.value) return
  confirming.value = true
  errMsg.value = ''
  try {
    const result = await userAuthStore.xingyuLinkConfirm(link.value.ticket, code.value.trim())
    await finish(result.requiresTotp)
  } catch (error: any) {
    errMsg.value = error?.message || t('auth.xingyuCallback.failed')
  } finally {
    confirming.value = false
  }
}

onUnmounted(() => clearInterval(timer))

onMounted(async () => {
  const ticket = typeof route.query.ticket === 'string' ? route.query.ticket.trim() : ''
  // 票据只用一次，立即从地址栏抹掉，避免留在历史记录里
  window.history.replaceState(null, '', route.path)
  if (!ticket) {
    errMsg.value = t('auth.xingyuCallback.failed')
    loading.value = false
    return
  }
  try {
    const result = await userAuthStore.xingyuLogin(ticket)
    if (result.link) {
      link.value = result.link
      loading.value = false
      return
    }
    await finish(result.requiresTotp)
  } catch (error: any) {
    errMsg.value = error?.message || t('auth.xingyuCallback.failed')
    loading.value = false
  }
})
</script>
