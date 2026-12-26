import {
  OWN_LOGIN_HINT, PEER_LOGIN_HINT, autoLoginReturnPath, buildPeerBridgeURL, hasLoginHint, resolveHintDomain,
} from './xingyuBridge'

const TRIED_KEY = 'xingyu_auto_login_tried'
const OPT_OUT_KEY = 'xingyu_auto_login_off'

interface XingyuAuthConfig {
  enabled?: boolean
  peer_enabled?: boolean
  login_url?: string
}

/** 主动退出后不再自动登录，直到用户下次自己登录 */
export const setXingyuAutoLoginOff = (off: boolean) => {
  try {
    if (off) localStorage.setItem(OPT_OUT_KEY, '1')
    else localStorage.removeItem(OPT_OUT_KEY)
  } catch { /* 存储不可用时忽略 */ }
}

/** 把本站登录状态同步成标记 cookie，供机场判断要不要自动登录 */
export const syncOwnLoginHint = (config: XingyuAuthConfig | null | undefined, loggedIn: boolean) => {
  if (!config?.enabled) return
  const domain = resolveHintDomain(String(config.login_url || ''), window.location.hostname)
  if (!domain) return
  const on = loggedIn && Boolean(config.peer_enabled)
  document.cookie = `${OWN_LOGIN_HINT}=${on ? '1' : ''}; domain=${domain}; path=/; max-age=${on ? 2592000 : 0}; SameSite=Lax`
    + (window.location.protocol === 'https:' ? '; Secure' : '')
}

/** 机场已登录而本站未登录时，跳过去取票自动登录。返回 true 表示页面即将离开 */
export const tryXingyuAutoLogin = (
  config: XingyuAuthConfig | null | undefined,
  to: { path: string; fullPath: string; query: Record<string, unknown> },
): boolean => {
  const loginURL = String(config?.login_url || '')
  if (!config?.enabled || !resolveHintDomain(loginURL, window.location.hostname)) return false
  if (window.top !== window.self || !hasLoginHint(document.cookie, PEER_LOGIN_HINT)) return false
  const returnPath = autoLoginReturnPath(to.path, to.fullPath, to.query.redirect)
  if (!returnPath) return false
  try {
    if (localStorage.getItem(OPT_OUT_KEY) || sessionStorage.getItem(TRIED_KEY)) return false
    // 先记下再跳：每个标签页只试一次，不会来回循环
    sessionStorage.setItem(TRIED_KEY, '1')
  } catch {
    return false
  }
  window.location.replace(buildPeerBridgeURL(loginURL, returnPath, true))
  return true
}
