// 星屿AI 与星屿机场（xingyu350.com）的账号互跳约定，纯函数，便于单测。
// 登录标记 cookie 只表示“那边已登录”，不含任何凭证；真正登录仍靠 60 秒一次性票据。

export const PEER_LOGIN_HINT = 'xingyu_main_login'
export const OWN_LOGIN_HINT = 'xingyu_ai_login'

/** 只接受站内路径，避免被拼成开放重定向 */
export const safeReturnPath = (raw: unknown, fallback = '/'): string => {
  const path = typeof raw === 'string' ? raw.trim() : ''
  // eslint-disable-next-line no-control-regex
  if (!path.startsWith('/') || path.startsWith('//') || /[\\\u0000-\u001f]/.test(path)) return fallback
  return path
}

const parsePeerURL = (loginURL: string): URL | null => {
  try {
    const url = new URL(loginURL)
    return url.protocol === 'https:' || url.protocol === 'http:' ? url : null
  } catch {
    return null
  }
}

/** 机场的接入页：已登录则签票跳回，未登录则先登录（silent 时直接退回来） */
export const buildPeerBridgeURL = (loginURL: string, returnPath: string, silent = false): string => {
  const url = parsePeerURL(loginURL)
  if (!url) return ''
  url.searchParams.set('sso', 'ai')
  url.searchParams.set('redirect', safeReturnPath(returnPath))
  if (silent) url.searchParams.set('silent', '1')
  return url.toString()
}

/** 本站是机场域名的子域名时，两边才能共享登录标记 */
export const resolveHintDomain = (loginURL: string, hostname: string): string => {
  const peerHost = parsePeerURL(loginURL)?.hostname || ''
  return peerHost.includes('.') && hostname.endsWith(`.${peerHost}`) ? peerHost : ''
}

export const hasLoginHint = (cookie: string, name: string): boolean =>
  cookie.split(';').some((part) => part.trim() === `${name}=1`)

/** 哪个页面可以触发自动登录，返回登录后要回到的路径；空串表示不触发 */
export const autoLoginReturnPath = (path: string, fullPath: string, redirect: unknown): string => {
  if (path === '/auth/login') return safeReturnPath(redirect, '/me/orders')
  if (path.startsWith('/auth/')) return ''
  return safeReturnPath(fullPath)
}
