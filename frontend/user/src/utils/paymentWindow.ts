/**
 * 付款标签页必须在点击的同一时刻打开，等接口返回后再 window.open 会被 iPhone 等浏览器拦截。
 * 先同步打开空白页占位，拿到付款链接后再填入；失败或不需要跳转时关掉。
 */
let reserved: Window | null = null
let openedOrderNo = ''

export const closePaymentWindow = () => {
  if (reserved && !reserved.closed) reserved.close()
  reserved = null
}

export const reservePaymentWindow = (loadingText: string) => {
  closePaymentWindow()
  reserved = window.open('', '_blank')
  try {
    if (reserved) {
      const doc = reserved.document
      doc.title = loadingText
      const text = doc.createElement('p')
      text.textContent = loadingText
      text.style.cssText = 'font:16px/1.6 system-ui,sans-serif;text-align:center;margin-top:35vh;color:#555'
      doc.body.append(text)
    }
  } catch {
    /* 占位文字写不进去不影响付款 */
  }
}

/** 把付款链接填入预留的标签页。没有可用标签页（被拦截或已被关掉）时返回 false */
export const navigatePaymentWindow = (url: string): boolean => {
  const target = reserved
  reserved = null
  if (!target || target.closed) return false
  // 切断 opener，第三方收银台不能反向控制原页面
  target.opener = null
  target.location.replace(url)
  return true
}

/** 记住下单时已经打开过付款页的订单，付款页据此提示，不重复打开 */
export const markPaymentOpened = (orderNo: string) => {
  openedOrderNo = orderNo
}
export const wasPaymentOpened = (orderNo: string) => openedOrderNo !== '' && openedOrderNo === orderNo
