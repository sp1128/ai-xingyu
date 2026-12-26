import type { Component } from 'vue'
import {
  BadgePercent,
  Bot,
  Gift,
  CreditCard,
  LayoutDashboard,
  Newspaper,
  Package,
  Plug,
  Settings,
  Share2,
  ShieldCheck,
  ShoppingBag,
  Store,
  Users,
  Wallet,
} from 'lucide-vue-next'

export interface NavItem {
  labelKey: string
  to: string
  permission?: string
  icon?: Component
}

export interface NavGroup {
  id: string
  labelKey: string
  icon: Component
  items: NavItem[]
  /** 单店经营一般用不到的功能，收在「更多功能」里 */
  advanced?: boolean
}

// 每天都要用的页面固定在最上面，不收进分组。
export const primaryNavItems: NavItem[] = [
  { labelKey: 'admin.navItems.dashboard', to: '/', icon: LayoutDashboard },
  { labelKey: 'admin.navItems.orderList', to: '/orders', icon: ShoppingBag, permission: 'GET:/admin/orders' },
  { labelKey: 'admin.navItems.productList', to: '/products', icon: Package, permission: 'GET:/admin/products' },
  { labelKey: 'admin.navItems.userList', to: '/users', icon: Users, permission: 'GET:/admin/users' },
  { labelKey: 'admin.navItems.coupons', to: '/coupons', icon: BadgePercent, permission: 'GET:/admin/coupons' },
  { labelKey: 'admin.navItems.siteSettings', to: '/settings', icon: Settings, permission: 'GET:/admin/settings' },
]

// 其余页面按职责分组，默认只展开当前页面所在的分组。
export const navGroups: NavGroup[] = [
  {
    id: 'products',
    labelKey: 'admin.navGroups.productManagement',
    icon: Package,
    items: [
      { labelKey: 'admin.navItems.productCategories', to: '/categories', permission: 'GET:/admin/categories' },
      { labelKey: 'admin.navItems.wholesalePrices', to: '/wholesale-prices', permission: 'GET:/admin/products' },
      { labelKey: 'admin.navItems.cardSecrets', to: '/card-secrets', permission: 'GET:/admin/card-secrets' },
      { labelKey: 'admin.navItems.cardSecretImports', to: '/card-secret-imports', permission: 'GET:/admin/card-secrets' },
      { labelKey: 'admin.navItems.cardSecretExports', to: '/card-secret-exports', permission: 'GET:/admin/card-secrets' },
    ],
  },
  {
    id: 'orders',
    labelKey: 'admin.navGroups.paymentManagement',
    icon: CreditCard,
    items: [
      { labelKey: 'admin.navItems.payments', to: '/payments', permission: 'GET:/admin/payments' },
      { labelKey: 'admin.navItems.orderRefunds', to: '/order-refunds', permission: 'GET:/admin/order-refunds' },
      { labelKey: 'admin.navItems.paymentChannels', to: '/payment-channels', permission: 'GET:/admin/payment-channels' },
      { labelKey: 'admin.navItems.orderRiskControl', to: '/order-risk-control', permission: 'GET:/admin/settings' },
      { labelKey: 'admin.navItems.callbackRoutes', to: '/callback-routes', permission: 'GET:/admin/settings' },
    ],
  },
  {
    id: 'users',
    labelKey: 'admin.navGroups.userManagement',
    icon: Wallet,
    items: [
      { labelKey: 'admin.navItems.walletManagement', to: '/wallet-recharges', permission: 'GET:/admin/wallet/recharges' },
      { labelKey: 'admin.navItems.walletConfig', to: '/wallet-config', permission: 'GET:/admin/settings' },
      { labelKey: 'admin.navItems.memberLevels', to: '/member-levels', permission: 'GET:/admin/member-levels' },
      { labelKey: 'admin.navItems.userPrices', to: '/user-prices', permission: 'GET:/admin/member-user-prices' },
      { labelKey: 'admin.navItems.userLoginLogs', to: '/user-login-logs', permission: 'GET:/admin/user-login-logs' },
    ],
  },
  {
    id: 'content',
    labelKey: 'admin.navGroups.contentManagement',
    icon: Newspaper,
    items: [
      { labelKey: 'admin.navItems.announcementList', to: '/posts/notice', permission: 'GET:/admin/posts' },
      { labelKey: 'admin.navItems.articleList', to: '/posts/blog', permission: 'GET:/admin/posts' },
      { labelKey: 'admin.navItems.postCategories', to: '/posts/categories', permission: 'GET:/admin/post-categories' },
      { labelKey: 'admin.navItems.banners', to: '/banners', permission: 'GET:/admin/banners' },
      { labelKey: 'admin.navItems.media', to: '/media', permission: 'GET:/admin/media' },
    ],
  },
  {
    id: 'marketing',
    labelKey: 'admin.navGroups.marketingManagement',
    icon: Gift,
    items: [
      { labelKey: 'admin.navItems.promotions', to: '/promotions', permission: 'GET:/admin/promotions' },
      { labelKey: 'admin.navItems.giftCards', to: '/gift-cards', permission: 'GET:/admin/gift-cards' },
      { labelKey: 'admin.navItems.inviteCodes', to: '/invite-codes', permission: 'GET:/admin/invite-codes' },
    ],
  },
  {
    id: 'affiliate',
    advanced: true,
    labelKey: 'admin.navGroups.affiliateManagement',
    icon: Share2,
    items: [
      { labelKey: 'admin.navItems.affiliatesSettings', to: '/affiliates/settings', permission: 'GET:/admin/settings/affiliate' },
      { labelKey: 'admin.navItems.affiliatesUsers', to: '/affiliates/users', permission: 'GET:/admin/affiliates/users' },
      { labelKey: 'admin.navItems.affiliatesCommissions', to: '/affiliates/commissions', permission: 'GET:/admin/affiliates/commissions' },
      { labelKey: 'admin.navItems.affiliatesWithdraws', to: '/affiliates/withdraws', permission: 'GET:/admin/affiliates/withdraws' },
    ],
  },
  {
    id: 'reseller',
    advanced: true,
    labelKey: 'admin.navGroups.resellerManagement',
    icon: Store,
    items: [
      { labelKey: 'admin.navItems.resellerOperations', to: '/resellers/operations', permission: 'GET:/admin/resellers/operations/overview' },
      { labelKey: 'admin.navItems.resellerProfiles', to: '/resellers/profiles', permission: 'GET:/admin/resellers/profiles' },
      { labelKey: 'admin.navItems.resellerDomains', to: '/resellers/domains', permission: 'GET:/admin/resellers/domains' },
      { labelKey: 'admin.navItems.resellerSiteConfigs', to: '/resellers/site-configs', permission: 'GET:/admin/resellers/site-configs' },
      { labelKey: 'admin.navItems.resellerProductSettings', to: '/resellers/product-settings', permission: 'GET:/admin/resellers/product-settings' },
      { labelKey: 'admin.navItems.resellerLedgerEntries', to: '/resellers/ledger-entries', permission: 'GET:/admin/resellers/ledger-entries' },
      { labelKey: 'admin.navItems.resellerBalanceAccounts', to: '/resellers/balance-accounts', permission: 'GET:/admin/resellers/balance-accounts' },
      { labelKey: 'admin.navItems.resellerWithdraws', to: '/resellers/withdraws', permission: 'GET:/admin/resellers/withdraws' },
    ],
  },
  {
    id: 'integration',
    advanced: true,
    labelKey: 'admin.navGroups.integrationManagement',
    icon: Plug,
    items: [
      { labelKey: 'admin.navItems.siteConnections', to: '/site-connections', permission: 'GET:/admin/site-connections' },
      { labelKey: 'admin.navItems.productMappings', to: '/product-mappings', permission: 'GET:/admin/product-mappings' },
      { labelKey: 'admin.navItems.procurementOrders', to: '/procurement-orders', permission: 'GET:/admin/procurement-orders' },
      { labelKey: 'admin.navItems.reconciliation', to: '/reconciliation', permission: 'GET:/admin/reconciliation/jobs' },
      { labelKey: 'admin.navItems.apiCredentials', to: '/api-credentials', permission: 'GET:/admin/api-credentials' },
    ],
  },
  {
    id: 'telegramBot',
    advanced: true,
    labelKey: 'admin.navGroups.telegramBot',
    icon: Bot,
    items: [
      { labelKey: 'admin.navItems.telegramBotOverview', to: '/telegram-bot', permission: 'GET:/admin/settings/telegram-bot' },
      { labelKey: 'admin.navItems.telegramBotSettings', to: '/telegram-bot/settings', permission: 'GET:/admin/settings/telegram-bot' },
      { labelKey: 'admin.navItems.telegramBotHelpCenter', to: '/telegram-bot/help-center', permission: 'GET:/admin/settings/telegram-bot' },
      { labelKey: 'admin.navItems.telegramBotMenuSettings', to: '/telegram-bot/menu', permission: 'GET:/admin/settings/telegram-bot' },
      { labelKey: 'admin.navItems.telegramBotStatus', to: '/telegram-bot/status', permission: 'GET:/admin/settings/telegram-bot' },
      { labelKey: 'admin.navItems.telegramBotChannelClients', to: '/telegram-bot/channel-clients', permission: 'GET:/admin/channel-clients' },
      { labelKey: 'admin.navItems.telegramBotBroadcasts', to: '/telegram-bot/broadcasts', permission: 'GET:/admin/telegram-bot/broadcasts' },
    ],
  },
  {
    id: 'system',
    labelKey: 'admin.navGroups.systemSettings',
    icon: ShieldCheck,
    items: [
      { labelKey: 'admin.navItems.notificationCenter', to: '/settings/notifications', permission: 'GET:/admin/settings/notification-center' },
      { labelKey: 'admin.navItems.authz', to: '/authz', permission: 'GET:/admin/authz/roles' },
      { labelKey: 'admin.navItems.authzAudit', to: '/authz-audit-logs', permission: 'GET:/admin/authz/audit-logs' },
      { labelKey: 'admin.navItems.security', to: '/security' },
    ],
  },
]

// 导航项之间存在前缀关系（如 /settings 与 /settings/notifications），取最长匹配的一项高亮。
export const findActiveNavPath = (path: string, items: NavItem[]): string => {
  let active = ''
  for (const { to } of items) {
    const matched = to === '/' ? path === '/' : path === to || path.startsWith(`${to}/`)
    if (matched && to.length > active.length) active = to
  }
  return active
}
