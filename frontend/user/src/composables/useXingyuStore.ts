import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { userAuthAPI } from '../api/auth'
import { useAppStore } from '../stores/app'
import { useUserAuthStore } from '../stores/userAuth'
import { toast } from './useToast'

/** 去星屿机场的入口：已登录带票据直接登录，未登录打开机场首页 */
export function useXingyuStore() {
  const { t } = useI18n()
  const appStore = useAppStore()
  const userAuthStore = useUserAuthStore()
  const jumping = ref(false)

  const config = computed(() => appStore.config?.xingyu_auth || null)
  const storeURL = computed(() => String(config.value?.login_url || '').trim())
  const showXingyuStore = computed(() => Boolean(config.value?.enabled && storeURL.value))

  const goXingyuStore = async () => {
    if (jumping.value) return
    if (!userAuthStore.isAuthenticated || !config.value?.peer_enabled) {
      window.location.href = storeURL.value
      return
    }
    jumping.value = true
    try {
      window.location.href = await fetchXingyuTicketURL()
    } catch (error: any) {
      toast.error(error?.message || t('xingyuStore.failed'))
    } finally {
      jumping.value = false
    }
  }

  return { showXingyuStore, storeURL, goXingyuStore, jumping }
}

/** 签一张票据，返回机场的登录地址；拿不到地址时抛错，不静默失败 */
export async function fetchXingyuTicketURL(): Promise<string> {
  const response = await userAuthAPI.xingyuTicket()
  const url = String(response.data?.data?.redirect_url || '').trim()
  if (!url) throw new Error('')
  return url
}
