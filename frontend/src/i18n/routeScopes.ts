/**
 * Locale fragments required before a named route can render.  Keep this list
 * independent from the router so it can be loaded during bootstrap as well as
 * during navigation guards.
 */
export const LOCALE_LOAD_SCOPES = [
  'core',
  'public-pages',
  'workspace-shell',
  'support-tickets',
  'admin-shell',
  'user-dashboard',
  'user-usage',
  'user-wallet',
  'user-batch',
  'user-misc',
  'channel-monitor',
  'admin-overview',
  'admin-accounts',
  'admin-channels',
  'admin-ops',
  'admin-play',
  'admin-resources',
  'admin-settings',
  'admin-plugins',
  'admin-audit',
  'admin-prompt-audit',
  'admin-token-guard-v2',
  'admin-account-ops',
  'admin-pelican-tests',
] as const

export type LocaleLoadScope = typeof LOCALE_LOAD_SCOPES[number]

type RouteLocaleScope = readonly LocaleLoadScope[]

export type LocaleRouteName =
  | 'Setup'
  | 'EnglishHome'
  | 'EnglishModels'
  | 'EnglishModelFamily'
  | 'EnglishStatus'
  | 'EnglishDocs'
  | 'EnglishAbout'
  | 'EnglishContact'
  | 'Pricing'
  | 'AndroidDownload'
  | 'Login'
  | 'Register'
  | 'EmailVerify'
  | 'OAuthCallback'
  | 'LinuxDoOAuthCallback'
  | 'WeChatOAuthCallback'
  | 'WeChatPaymentOAuthCallback'
  | 'DingTalkOAuthCallback'
  | 'dingtalk-email-completion'
  | 'OIDCOAuthCallback'
  | 'ForgotPassword'
  | 'ResetPassword'
  | 'KeyUsage'
  | 'LegalDocument'
  | 'About'
  | 'Contact'
  | 'ContactQQ'
  | 'Docs'
  | 'Blindbox'
  | 'Arena'
  | 'QuizQuest'
  | 'Models'
  | 'ModelFamily'
  | 'Status'
  | 'AgentTeam'
  | 'Home'
  | 'Dashboard'
  | 'Keys'
  | 'KeySpeedTest'
  | 'BatchImageGuide'
  | 'Usage'
  | 'AdminRequestLedger'
  | 'Wallet'
  | 'Redeem'
  | 'AICreationSpace'
  | 'PlayHub'
  | 'CheckIn'
  | 'Affiliate'
  | 'UserAvailableChannels'
  | 'MCP'
  | 'SecurityRecords'
  | 'MCPOAuthAuthorize'
  | 'Profile'
  | 'Subscriptions'
  | 'PurchaseSubscription'
  | 'OrderList'
  | 'PaymentQRCode'
  | 'PaymentResult'
  | 'StripePayment'
  | 'AirwallexPayment'
  | 'StripePopup'
  | 'CustomPage'
  | 'AdminDashboard'
  | 'AdminOps'
  | 'AdminPlayOps'
  | 'AdminFunds'
  | 'AdminFundsTab'
  | 'AdminWithdrawals'
  | 'AdminAuditLogs'
  | 'AdminUsers'
  | 'AdminGroups'
  | 'AdminChannels'
  | 'AdminMatureProviders'
  | 'AdminChannelOperations'
  | 'AdminPriorityScheduling'
  | 'AdminAccountQuality'
  | 'AdminPelicanTests'
  | 'AdminTokenGuardV2'
  | 'AdminAccountOps'
  | 'AdminChannelMonitor'
  | 'AdminModelPlaza'
  | 'ChannelStatus'
  | 'AdminSubscriptions'
  | 'AdminAccounts'
  | 'AdminPlugins'
  | 'AdminAnnouncements'
  | 'AdminProxies'
  | 'AdminIPRisk'
  | 'AdminIPRiskActions'
  | 'AdminRedeem'
  | 'AdminPromoCodes'
  | 'SupportTickets'
  | 'SupportTicketDetail'
  | 'AdminSupportTickets'
  | 'AdminSupportTicketDetail'
  | 'AdminSettings'
  | 'AdminRiskControl'
  | 'AdminPromptAudit'
  | 'AdminUsage'
  | 'AdminAffiliateInvites'
  | 'AdminAffiliateOverview'
  | 'AdminAffiliateRebates'
  | 'AdminAffiliateTransfers'
  | 'AdminPaymentDashboard'
  | 'AdminOrders'
  | 'AdminPaymentPlans'
  | 'AdminPlayBillingConfig'
  | 'NotFound'

const PUBLIC = ['core', 'public-pages'] as const
const WORKSPACE = ['core', 'workspace-shell'] as const
const ADMIN = ['core', 'workspace-shell', 'admin-shell'] as const

/**
 * This is deliberately exhaustive.  A route without an entry cannot rely on
 * a previous page having happened to load its messages.
 */
export const ROUTE_LOCALE_SCOPES = {
  Setup: ['core'],
  EnglishHome: ['core'],
  // ModelPlaza conditionally mounts AppLayout for authenticated embedded
  // visits. Keep the shell explicit so a cold embedded visit never renders
  // sidebar keys before their active-language messages arrive.
  EnglishModels: [...PUBLIC, 'workspace-shell', 'user-dashboard'],
  EnglishModelFamily: [...PUBLIC, 'workspace-shell', 'user-dashboard'],
  EnglishStatus: PUBLIC,
  EnglishDocs: PUBLIC,
  EnglishAbout: PUBLIC,
  EnglishContact: PUBLIC,
  Pricing: [...PUBLIC, 'user-dashboard'],
  AndroidDownload: PUBLIC,
  Login: ['core'],
  Register: ['core'],
  EmailVerify: ['core'],
  OAuthCallback: ['core'],
  LinuxDoOAuthCallback: ['core'],
  WeChatOAuthCallback: ['core'],
  WeChatPaymentOAuthCallback: ['core'],
  DingTalkOAuthCallback: ['core'],
  'dingtalk-email-completion': ['core'],
  OIDCOAuthCallback: ['core'],
  ForgotPassword: ['core'],
  ResetPassword: ['core'],
  KeyUsage: ['core'],
  LegalDocument: ['core'],
  About: PUBLIC,
  Contact: PUBLIC,
  ContactQQ: PUBLIC,
  Docs: PUBLIC,
  // Public Play pages mount AuthenticatedPlayShell, which statically includes
  // AppLayout for signed-in visitors.
  Blindbox: [...PUBLIC, 'workspace-shell', 'user-dashboard'],
  Arena: [...PUBLIC, 'workspace-shell', 'user-dashboard'],
  QuizQuest: [...PUBLIC, 'workspace-shell', 'user-dashboard'],
  Models: [...PUBLIC, 'workspace-shell', 'user-dashboard'],
  ModelFamily: [...PUBLIC, 'workspace-shell', 'user-dashboard'],
  Status: PUBLIC,
  AgentTeam: [...PUBLIC, 'workspace-shell', 'user-dashboard'],
  Home: ['core'],
  Dashboard: [...WORKSPACE, 'user-dashboard'],
  Keys: [...WORKSPACE, 'user-dashboard'],
  KeySpeedTest: [...WORKSPACE, 'user-dashboard'],
  BatchImageGuide: [...WORKSPACE, 'user-dashboard', 'user-batch'],
  // UsageTable is shared with admin usage and renders several admin resource
  // labels. Its full dependency must be available before a cold user visit.
  AdminRequestLedger: [...ADMIN, 'user-dashboard', 'admin-ops'],
  Usage: [...WORKSPACE, 'user-dashboard', 'user-usage', 'admin-resources'],
  Wallet: [...WORKSPACE, 'user-dashboard', 'user-wallet', 'user-misc'],
  Redeem: [...WORKSPACE, 'user-dashboard', 'user-misc'],
  // Image Studio and prompt-library copy are public-page fragments even when
  // the route is authenticated, so keep that dependency explicit.
  AICreationSpace: [...WORKSPACE, 'public-pages', 'user-dashboard', 'user-misc'],
  PlayHub: [...WORKSPACE, 'public-pages', 'user-dashboard'],
  CheckIn: [...WORKSPACE, 'public-pages', 'user-dashboard'],
  Affiliate: [...WORKSPACE, 'user-dashboard', 'user-misc'],
  UserAvailableChannels: [...WORKSPACE, 'user-dashboard'],
  MCP: WORKSPACE,
  SecurityRecords: WORKSPACE,
  MCPOAuthAuthorize: WORKSPACE,
  Profile: [...WORKSPACE, 'user-dashboard'],
  Subscriptions: [...WORKSPACE, 'user-dashboard', 'user-misc'],
  PurchaseSubscription: [...WORKSPACE, 'user-misc'],
  OrderList: [...WORKSPACE, 'user-misc'],
  PaymentQRCode: [...WORKSPACE, 'user-misc'],
  PaymentResult: ['core', 'user-misc'],
  StripePayment: [...WORKSPACE, 'user-misc'],
  AirwallexPayment: [...WORKSPACE, 'user-misc'],
  StripePopup: ['core', 'user-misc'],
  CustomPage: [...WORKSPACE, 'user-misc'],
  AdminDashboard: [...ADMIN, 'admin-overview'],
  AdminOps: [...ADMIN, 'admin-ops'],
  AdminPlayOps: [...ADMIN, 'admin-play', 'admin-resources'],
  AdminFunds: [...ADMIN, 'admin-play', 'admin-resources'],
  AdminFundsTab: [...ADMIN, 'admin-play', 'admin-resources'],
  AdminWithdrawals: [...ADMIN, 'admin-play', 'admin-resources'],
  AdminAuditLogs: [...ADMIN, 'admin-resources', 'admin-audit', 'admin-ops'],
  AdminUsers: [...ADMIN, 'admin-resources'],
  // Groups reuse account status labels in their filters and tables.
  AdminGroups: [...ADMIN, 'admin-resources', 'admin-accounts', 'admin-channels'],
  AdminChannels: [...ADMIN, 'admin-channels'],
  AdminMatureProviders: [...ADMIN, 'admin-channels', 'admin-account-ops'],
  AdminChannelOperations: [...ADMIN, 'admin-channels'],
  AdminPriorityScheduling: [...ADMIN, 'admin-resources'],
  AdminAccountQuality: [...ADMIN, 'admin-resources', 'admin-accounts'],
  AdminPelicanTests: [...ADMIN, 'admin-resources', 'user-dashboard', 'admin-pelican-tests'],
  AdminTokenGuardV2: [...ADMIN, 'admin-token-guard-v2', 'admin-accounts'],
  AdminAccountOps: [...ADMIN, 'admin-account-ops', 'admin-accounts', 'admin-channels'],
  // The monitor embeds UsageProgressBar, which reads account usage-window
  // labels. Keep admin accounts explicit for a cold direct visit.
  AdminChannelMonitor: [...ADMIN, 'admin-channels', 'channel-monitor', 'admin-settings', 'admin-accounts', 'user-dashboard'],
  AdminModelPlaza: [...ADMIN, 'user-dashboard', 'admin-channels', 'admin-overview'],
  // ChannelStatus also renders UsageProgressBar and therefore needs the
  // account usage-window labels before a cold visit can paint the rows.
  ChannelStatus: [...WORKSPACE, 'user-dashboard', 'channel-monitor', 'admin-accounts'],
  AdminSubscriptions: [...ADMIN, 'admin-channels', 'admin-resources'],
  AdminAccounts: [...ADMIN, 'admin-accounts', 'admin-settings', 'admin-overview'],
  AdminPlugins: [...ADMIN, 'admin-settings', 'admin-plugins'],
  AdminAnnouncements: [...ADMIN, 'admin-resources'],
  // Proxies reuse account status labels in filter controls and row badges.
  AdminProxies: [...ADMIN, 'admin-resources', 'admin-accounts'],
  AdminIPRisk: [...ADMIN, 'admin-resources', 'admin-accounts'],
  AdminIPRiskActions: [...ADMIN, 'admin-resources', 'admin-accounts'],
  AdminRedeem: [...ADMIN, 'admin-resources'],
  // Coupon operations use the public-pages coupon namespace in addition to
  // the legacy admin resources fragment. Keep this dependency explicit so a
  // cold navigation cannot render raw coupon.admin.* keys.
  AdminPromoCodes: [...ADMIN, 'admin-resources', 'public-pages'],
  SupportTickets: [...WORKSPACE, 'support-tickets'],
  SupportTicketDetail: [...WORKSPACE, 'support-tickets'],
  AdminSupportTickets: [...ADMIN, 'support-tickets'],
  AdminSupportTicketDetail: [...ADMIN, 'support-tickets'],
  AdminSettings: [...ADMIN, 'admin-settings', 'admin-accounts', 'admin-overview'],
  AdminRiskControl: [...ADMIN, 'admin-resources', 'admin-channels', 'admin-accounts'],
  AdminPromptAudit: [...ADMIN, 'admin-channels', 'admin-prompt-audit'],
  // Usage also mounts shared operational error-log controls.
  AdminUsage: [...ADMIN, 'admin-resources', 'user-dashboard', 'admin-ops'],
  AdminAffiliateOverview: [...ADMIN, 'admin-resources', 'admin-overview'],
  AdminAffiliateInvites: [...ADMIN, 'admin-resources', 'admin-overview'],
  AdminAffiliateRebates: [...ADMIN, 'admin-resources', 'admin-overview'],
  AdminAffiliateTransfers: [...ADMIN, 'admin-resources', 'admin-overview'],
  AdminPaymentDashboard: [...ADMIN, 'admin-resources'],
  AdminOrders: [...ADMIN, 'admin-resources', 'user-misc'],
  AdminPaymentPlans: [...ADMIN, 'admin-resources'],
  AdminPlayBillingConfig: [...ADMIN, 'admin-resources'],
  NotFound: ['core', 'public-pages'],
} as const satisfies Record<LocaleRouteName, RouteLocaleScope>

export function localeScopesForRouteName(routeName: unknown): LocaleLoadScope[] {
  if (typeof routeName !== 'string' || !(routeName in ROUTE_LOCALE_SCOPES)) {
    return ['core']
  }

  return [...ROUTE_LOCALE_SCOPES[routeName as LocaleRouteName]]
}
