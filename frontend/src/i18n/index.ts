import { createI18n } from 'vue-i18n'
import type { LocationQuery } from 'vue-router'
import { mergeLocaleMessages } from './locales/merge'
import {
  localeScopesForRouteName,
  type LocaleLoadScope,
  type LocaleRouteName,
} from './routeScopes'

export {
  LOCALE_LOAD_SCOPES,
  localeScopesForRouteName,
  ROUTE_LOCALE_SCOPES,
} from './routeScopes'
export type { LocaleLoadScope, LocaleRouteName } from './routeScopes'

type LocaleCode = 'en' | 'zh'

type LocaleMessages = Record<string, unknown>

type LocaleLoader = () => Promise<{ default: LocaleMessages }>

const DEFAULT_LOCALE: LocaleCode = 'zh'
const LEGACY_LOCALE_STORAGE_KEY = 'sub2api_locale'
const CHINESE_PUBLIC_LOCALE_PATHS = new Set([
  '/',
  '/home',
  '/catalog',
  '/docs',
  '/status',
  '/login',
  '/register',
  '/about',
  '/contact',
  '/setup',
  '/key-usage',
])

function adminMessages(...fragments: LocaleMessages[]): LocaleMessages {
  return {
    admin: fragments.reduce<LocaleMessages>(
      (messages, fragment) => mergeLocaleMessages(messages, fragment),
      {},
    ),
  }
}

const localeLoaders: Record<LocaleCode, Record<LocaleLoadScope, LocaleLoader>> = {
  en: {
    core: async () => {
      const [core, legacy] = await Promise.all([
        import('./locales/en/core'),
        import('./locales/en/legacy/core'),
      ])
      return { default: mergeLocaleMessages(legacy.default, core.default) }
    },
    'public-pages': async () => {
      const { jisudengPagesEn } = await import('./locales/jisudeng-pages.en')
      return { default: jisudengPagesEn }
    },
    'workspace-shell': async () => {
      const [shell, matureProviders, mcp, securityRecords] = await Promise.all([
        import('./locales/en/workspaceShell'),
        import('./locales/en/matureProviders'),
        import('./locales/en/mcp'),
        import('./locales/en/securityRecords'),
      ])
      return { default: mergeLocaleMessages(shell.default, { matureProviders: matureProviders.default, mcp: mcp.default, securityRecords: securityRecords.default }) }
    },
    'support-tickets': () => import('./locales/en/supportTickets'),
    'admin-shell': () => import('./locales/en/adminShell'),
    'user-dashboard': async () => {
      const [dashboard, pelican, policy, keyRisk, legacy, autoCredit] = await Promise.all([
        import('./locales/en/dashboard'),
        import('./locales/en/pelicanShowcase'),
        import('./locales/en/apiKeyModelPolicy'),
        import('./locales/en/ipAudit'),
        import('./locales/en/legacy/user-dashboard'),
        import('./locales/en/autoCredit'),
      ])
      return { default: mergeLocaleMessages(mergeLocaleMessages(mergeLocaleMessages(legacy.default, dashboard.default), pelican.default), { apiKeyModelPolicy: policy.default, ipAudit: keyRisk.default, autoCredit: autoCredit.default }) }
    },
    'user-usage': async () => {
      const [usage, traffic, usageApi] = await Promise.all([import('./locales/en/userUsage'), import('./locales/en/traffic'), import('./locales/en/usageApi')])
      return { default: mergeLocaleMessages(mergeLocaleMessages(usage.default, { traffic: traffic.default }), { usageApi: usageApi.default }) }
    },
    'user-wallet': () => import('./locales/en/wallet'),
    'user-batch': () => import('./locales/en/batchImage'),
    'user-misc': async () => {
      const [module, legacy] = await Promise.all([
        import('./locales/en/misc'),
        import('./locales/en/legacy/user-misc'),
      ])
      return {
        default: mergeLocaleMessages(mergeLocaleMessages(legacy.default, module.default), {
          marketplace: { title: 'AI Model Marketplace', status: { unavailable: 'The marketplace is not available yet' } },
          nextChatLaunch: {
            title: 'Opening AI Creation Space',
            loading: 'Creating a secure session for your account...',
            failed: 'AI Creation Space is unavailable right now. Please try again later.',
          },
        }),
      }
    },
    'channel-monitor': async () => {
      const [v2, v3] = await Promise.all([
        import('./locales/en/channelMonitorV2'),
        import('./locales/en/channelMonitorV3'),
      ])
      return { default: mergeLocaleMessages(v2.default, v3.default) }
    },
    'admin-overview': async () => {
      const module = await import('./locales/en/admin/overview')
      return { default: adminMessages(module.default) }
    },
    'admin-accounts': async () => {
      const [accounts, resources, pelicanShowcase, pelicanTests, openaiAuth, accountPerformance, upstreamEntities, profitOps, legacy, modelTrace, accountTestTiming, autoConfig, siwc, qualityOps] = await Promise.all([
        import('./locales/en/admin/accounts'),
        import('./locales/en/admin/resources'),
        import('./locales/en/pelicanShowcase'),
        import('./locales/en/pelicanTests'),
        import('./locales/en/openaiAuth'),
        import('./locales/en/accountPerformance'),
        import('./locales/en/upstreamEntities'),
        import('./locales/en/profitOps'),
        import('./locales/en/legacy/admin-accounts'),
        import('./locales/en/modelTrace'),
        import('./locales/en/accountTestTiming'),
        import('./locales/en/autoConfig'),
        import('./locales/en/siwc'),
        import('./locales/en/qualityOps'),
      ])
      const admin = mergeLocaleMessages(legacy.default, adminMessages(accounts.default, resources.default))
      const withShowcase = mergeLocaleMessages(admin, pelicanShowcase.default)
      return { default: mergeLocaleMessages(withShowcase, { pelicanTests: pelicanTests.default, openaiAuth: openaiAuth.default, accountPerformance: accountPerformance.default, upstreamEntities: upstreamEntities.default, profitOps: profitOps.default, modelTrace: modelTrace.default, accountTestTiming: accountTestTiming.default, autoConfig: autoConfig.default, siwc: siwc.default, qualityOps: qualityOps.default }) }
    },
    'admin-channels': async () => {
      const [module, legacy, upstreamEntities, profitOps, matureProviders] = await Promise.all([
        import('./locales/en/admin/channels'),
        import('./locales/en/legacy/admin-channels'),
        import('./locales/en/upstreamEntities'),
        import('./locales/en/profitOps'),
        import('./locales/en/matureProviders'),
      ])
      return { default: mergeLocaleMessages(mergeLocaleMessages(legacy.default, adminMessages(module.default)), { upstreamEntities: upstreamEntities.default, profitOps: profitOps.default, matureProviders: matureProviders.default, channelConfig: { memberDetails: '{count} members', costMode: 'Cost mode', estimate: 'Estimate', wallet: 'Provider wallet', costHelp: 'Estimate uses the current accounting projection; wallet uses a verified provider spend snapshot when available.' } }) }
    },
    'admin-ops': async () => {
      const [module, legacy, requestTiming, connections, latencyObservability, traffic, aiOps, aiOpsFoundation, errorInsights] = await Promise.all([
        import('./locales/en/admin/ops'),
        import('./locales/en/legacy/admin-ops'),
        import('./locales/en/requestTiming'),
        import('./locales/en/connections'),
        import('./locales/en/latencyObservability'),
        import('./locales/en/traffic'),
        import('./locales/en/aiOps'),
        import('./locales/en/aiOpsFoundation'),
        import('./locales/en/errorInsights'),
      ])
      return { default: mergeLocaleMessages(mergeLocaleMessages(legacy.default, adminMessages(module.default)), { requestTiming: requestTiming.default, connections: connections.default, latencyObservability: latencyObservability.default, traffic: traffic.default, aiOps: aiOps.default, aiOpsFoundation: aiOpsFoundation.default, errorInsights: errorInsights.default }) }
    },
    'admin-play': async () => {
      const [module, legacy] = await Promise.all([
        import('./locales/en/admin/playOps'),
        import('./locales/en/legacy/admin-play'),
      ])
      return { default: mergeLocaleMessages(legacy.default, adminMessages(module.default)) }
    },
    'admin-resources': async () => {
      const [overview, resources, scheduling, moderationUsers, pelican, policy, keyRisk, legacy, autoCredit] = await Promise.all([
        import('./locales/en/admin/overview'),
        import('./locales/en/admin/resources'),
        import('./locales/en/admin/scheduling'),
        import('./locales/en/admin/moderationUsers'),
        import('./locales/en/pelicanTests'),
        import('./locales/en/apiKeyModelPolicy'),
        import('./locales/en/ipAudit'),
        import('./locales/en/legacy/admin-resources'),
        import('./locales/en/autoCredit'),
      ])
      return { default: mergeLocaleMessages(mergeLocaleMessages(legacy.default, adminMessages(overview.default, resources.default, scheduling.default, moderationUsers.default)), { pelicanTests: pelican.default, apiKeyModelPolicy: policy.default, ipAudit: keyRisk.default, autoCredit: autoCredit.default }) }
    },
    'admin-settings': async () => {
      const [module, legacy, accountPerformance, adminAccessKeys, errorInsights] = await Promise.all([
        import('./locales/en/admin/settings'),
        import('./locales/en/legacy/admin-settings'),
        import('./locales/en/accountPerformance'),
        import('./locales/en/adminAccessKeys'),
        import('./locales/en/errorInsights'),
      ])
      return { default: mergeLocaleMessages(mergeLocaleMessages(legacy.default, adminMessages(module.default)), { accountPerformance: accountPerformance.default, adminAccessKeys: adminAccessKeys.default, errorInsights: errorInsights.default }) }
    },
    'admin-plugins': async () => {
      const module = await import('./locales/en/admin/plugins')
      return { default: adminMessages(module.default) }
    },
    'admin-audit': async () => {
      const module = await import('./locales/en/admin/audit')
      return { default: adminMessages(module.default) }
    },
    'admin-prompt-audit': async () => {
      const module = await import('./locales/en/admin/promptAudit')
      return { default: adminMessages(module.default) }
    },
    'admin-pelican-tests': () => import('./locales/en/pelicanTests'),
    'admin-token-guard-v2': async () => {
      const tokenGuardV2 = await import('./locales/en/tokenGuardV2')
      return { default: { tokenGuardV2: tokenGuardV2.default } }
    },
    'admin-account-ops': async () => {
      const module = await import('./locales/en/accountOps')
      return { default: { accountOps: module.default } }
    },
  },
  zh: {
    core: async () => {
      const [core, legacy] = await Promise.all([
        import('./locales/zh/core'),
        import('./locales/zh/legacy/core'),
      ])
      return { default: mergeLocaleMessages(legacy.default, core.default) }
    },
    'public-pages': async () => {
      const { jisudengPagesZh } = await import('./locales/jisudeng-pages.zh')
      return { default: jisudengPagesZh }
    },
    'workspace-shell': async () => {
      const [shell, matureProviders, mcp, securityRecords] = await Promise.all([
        import('./locales/zh/workspaceShell'),
        import('./locales/zh/matureProviders'),
        import('./locales/zh/mcp'),
        import('./locales/zh/securityRecords'),
      ])
      return { default: mergeLocaleMessages(shell.default, { matureProviders: matureProviders.default, mcp: mcp.default, securityRecords: securityRecords.default }) }
    },
    'support-tickets': () => import('./locales/zh/supportTickets'),
    'admin-shell': () => import('./locales/zh/adminShell'),
    'user-dashboard': async () => {
      const [dashboard, pelican, policy, keyRisk, legacy, autoCredit] = await Promise.all([
        import('./locales/zh/dashboard'),
        import('./locales/zh/pelicanShowcase'),
        import('./locales/zh/apiKeyModelPolicy'),
        import('./locales/zh/ipAudit'),
        import('./locales/zh/legacy/user-dashboard'),
        import('./locales/zh/autoCredit'),
      ])
      return { default: mergeLocaleMessages(mergeLocaleMessages(mergeLocaleMessages(legacy.default, dashboard.default), pelican.default), { apiKeyModelPolicy: policy.default, ipAudit: keyRisk.default, autoCredit: autoCredit.default }) }
    },
    'user-usage': async () => {
      const [usage, traffic, usageApi] = await Promise.all([import('./locales/zh/userUsage'), import('./locales/zh/traffic'), import('./locales/zh/usageApi')])
      return { default: mergeLocaleMessages(mergeLocaleMessages(usage.default, { traffic: traffic.default }), { usageApi: usageApi.default }) }
    },
    'user-wallet': () => import('./locales/zh/wallet'),
    'user-batch': () => import('./locales/zh/batchImage'),
    'user-misc': async () => {
      const [module, legacy] = await Promise.all([
        import('./locales/zh/misc'),
        import('./locales/zh/legacy/user-misc'),
      ])
      return {
        default: mergeLocaleMessages(mergeLocaleMessages(legacy.default, module.default), {
          marketplace: { title: 'AI 模型商城', status: { unavailable: '商城功能暂未开放' } },
          nextChatLaunch: {
            title: '正在进入 AI创作空间',
            loading: '正在为当前账号创建安全会话...',
            failed: 'AI创作空间暂时无法打开，请稍后重试。',
          },
        }),
      }
    },
    'channel-monitor': async () => {
      const [v2, v3] = await Promise.all([
        import('./locales/zh/channelMonitorV2'),
        import('./locales/zh/channelMonitorV3'),
      ])
      return { default: mergeLocaleMessages(v2.default, v3.default) }
    },
    'admin-overview': async () => {
      const module = await import('./locales/zh/admin/overview')
      return { default: adminMessages(module.default) }
    },
    'admin-accounts': async () => {
      const [accounts, resources, pelicanShowcase, pelicanTests, openaiAuth, accountPerformance, upstreamEntities, profitOps, legacy, modelTrace, accountTestTiming, autoConfig, siwc, qualityOps] = await Promise.all([
        import('./locales/zh/admin/accounts'),
        import('./locales/zh/admin/resources'),
        import('./locales/zh/pelicanShowcase'),
        import('./locales/zh/pelicanTests'),
        import('./locales/zh/openaiAuth'),
        import('./locales/zh/accountPerformance'),
        import('./locales/zh/upstreamEntities'),
        import('./locales/zh/profitOps'),
        import('./locales/zh/legacy/admin-accounts'),
        import('./locales/zh/modelTrace'),
        import('./locales/zh/accountTestTiming'),
        import('./locales/zh/autoConfig'),
        import('./locales/zh/siwc'),
        import('./locales/zh/qualityOps'),
      ])
      const admin = mergeLocaleMessages(legacy.default, adminMessages(accounts.default, resources.default))
      const withShowcase = mergeLocaleMessages(admin, pelicanShowcase.default)
      return { default: mergeLocaleMessages(withShowcase, { pelicanTests: pelicanTests.default, openaiAuth: openaiAuth.default, accountPerformance: accountPerformance.default, upstreamEntities: upstreamEntities.default, profitOps: profitOps.default, modelTrace: modelTrace.default, accountTestTiming: accountTestTiming.default, autoConfig: autoConfig.default, siwc: siwc.default, qualityOps: qualityOps.default }) }
    },
    'admin-channels': async () => {
      const [module, legacy, upstreamEntities, profitOps, matureProviders] = await Promise.all([
        import('./locales/zh/admin/channels'),
        import('./locales/zh/legacy/admin-channels'),
        import('./locales/zh/upstreamEntities'),
        import('./locales/zh/profitOps'),
        import('./locales/zh/matureProviders'),
      ])
      return { default: mergeLocaleMessages(mergeLocaleMessages(legacy.default, adminMessages(module.default)), { upstreamEntities: upstreamEntities.default, profitOps: profitOps.default, matureProviders: matureProviders.default, channelConfig: { memberDetails: '{count} 个成员', costMode: '成本模式', estimate: '估算', wallet: '服务商钱包', costHelp: '估算使用当前账务投影；钱包模式在有可验证的服务商消费快照时使用该快照。' } }) }
    },
    'admin-ops': async () => {
      const [module, legacy, requestTiming, connections, latencyObservability, traffic, aiOps, aiOpsFoundation, errorInsights] = await Promise.all([
        import('./locales/zh/admin/ops'),
        import('./locales/zh/legacy/admin-ops'),
        import('./locales/zh/requestTiming'),
        import('./locales/zh/connections'),
        import('./locales/zh/latencyObservability'),
        import('./locales/zh/traffic'),
        import('./locales/zh/aiOps'),
        import('./locales/zh/aiOpsFoundation'),
        import('./locales/zh/errorInsights'),
      ])
      return { default: mergeLocaleMessages(mergeLocaleMessages(legacy.default, adminMessages(module.default)), { requestTiming: requestTiming.default, connections: connections.default, latencyObservability: latencyObservability.default, traffic: traffic.default, aiOps: aiOps.default, aiOpsFoundation: aiOpsFoundation.default, errorInsights: errorInsights.default }) }
    },
    'admin-play': async () => {
      const [module, legacy] = await Promise.all([
        import('./locales/zh/admin/playOps'),
        import('./locales/zh/legacy/admin-play'),
      ])
      return { default: mergeLocaleMessages(legacy.default, adminMessages(module.default)) }
    },
    'admin-resources': async () => {
      const [overview, resources, scheduling, moderationUsers, pelican, policy, keyRisk, legacy, autoCredit] = await Promise.all([
        import('./locales/zh/admin/overview'),
        import('./locales/zh/admin/resources'),
        import('./locales/zh/admin/scheduling'),
        import('./locales/zh/admin/moderationUsers'),
        import('./locales/zh/pelicanTests'),
        import('./locales/zh/apiKeyModelPolicy'),
        import('./locales/zh/ipAudit'),
        import('./locales/zh/legacy/admin-resources'),
        import('./locales/zh/autoCredit'),
      ])
      return { default: mergeLocaleMessages(mergeLocaleMessages(legacy.default, adminMessages(overview.default, resources.default, scheduling.default, moderationUsers.default)), { pelicanTests: pelican.default, apiKeyModelPolicy: policy.default, ipAudit: keyRisk.default, autoCredit: autoCredit.default }) }
    },
    'admin-settings': async () => {
      const [module, legacy, accountPerformance, adminAccessKeys, errorInsights] = await Promise.all([
        import('./locales/zh/admin/settings'),
        import('./locales/zh/legacy/admin-settings'),
        import('./locales/zh/accountPerformance'),
        import('./locales/zh/adminAccessKeys'),
        import('./locales/zh/errorInsights'),
      ])
      return { default: mergeLocaleMessages(mergeLocaleMessages(legacy.default, adminMessages(module.default)), { accountPerformance: accountPerformance.default, adminAccessKeys: adminAccessKeys.default, errorInsights: errorInsights.default }) }
    },
    'admin-plugins': async () => {
      const module = await import('./locales/zh/admin/plugins')
      return { default: adminMessages(module.default) }
    },
    'admin-audit': async () => {
      const module = await import('./locales/zh/admin/audit')
      return { default: adminMessages(module.default) }
    },
    'admin-prompt-audit': async () => {
      const module = await import('./locales/zh/admin/promptAudit')
      return { default: adminMessages(module.default) }
    },
    'admin-pelican-tests': () => import('./locales/zh/pelicanTests'),
    'admin-token-guard-v2': async () => {
      const tokenGuardV2 = await import('./locales/zh/tokenGuardV2')
      return { default: { tokenGuardV2: tokenGuardV2.default } }
    },
    'admin-account-ops': async () => {
      const module = await import('./locales/zh/accountOps')
      return { default: { accountOps: module.default } }
    },
  },
}

function isLocaleCode(value: string): value is LocaleCode {
  return value === 'en' || value === 'zh'
}

function normalizeStoredLocale(saved: string | null): LocaleCode | null {
  if (!saved) return null
  if (saved === 'zh-MY' || saved === 'zh-CN' || saved === 'zh') return 'zh'
  if (saved === 'en' || saved === 'en-US') return 'en'
  return null
}

function documentLanguage(locale: LocaleCode): string {
  return locale === 'en' ? 'en' : 'zh-CN'
}

function normalizeRoutePath(path: string): string {
  const clean = path.trim().split('?')[0]?.split('#')[0] ?? '/'
  if (clean === '/') return '/'
  return clean.replace(/\/+$/, '') || '/'
}

export function localeFromPath(path: string): LocaleCode | null {
  const normalized = normalizeRoutePath(path)
  if (normalized === '/en' || normalized.startsWith('/en/')) {
    return 'en'
  }
  if (normalized === '/catalog' || normalized.startsWith('/catalog/')) {
    return 'zh'
  }
  if (CHINESE_PUBLIC_LOCALE_PATHS.has(normalized)) {
    return 'zh'
  }
  return null
}

export function localeFromQuery(query: LocationQuery | null | undefined = {}): LocaleCode | null {
  const raw = query?.lang ?? query?.locale
  const value = Array.isArray(raw) ? raw[0] : raw
  return typeof value === 'string' ? normalizeStoredLocale(value.trim()) : null
}

/**
 * Workspace English is URL-scoped. Preserve that explicit choice across an
 * internal navigation, while a no-query navigation continues to mean Chinese.
 */
export function inheritedEnglishLocaleQuery(
  fromQuery: LocationQuery,
  toQuery: LocationQuery,
  destinationPath: string,
): LocationQuery | null {
  if (
    localeFromQuery(fromQuery) === 'en'
    && localeFromQuery(toQuery) === null
    && !destinationPath.startsWith('/en')
  ) {
    return { ...toQuery, lang: 'en' }
  }
  return null
}

/**
 * Resolve the language for a route without consulting a persisted browser preference.
 * English is opt-in through the explicit /en route layer or a lang query parameter;
 * every other route is Chinese so an old English preference cannot leak into the app.
 */
export function localeForRoute(path: string, query: LocationQuery = {}): LocaleCode {
  const fromPath = localeFromPath(path)
  if (fromPath === 'en') return 'en'
  return localeFromQuery(query) ?? 'zh'
}

function getDefaultLocale(): LocaleCode {
  if (typeof window === 'undefined') return DEFAULT_LOCALE
  // Use the same precedence as router navigation. In particular, a cold
  // `/catalog?lang=en` visit must not render Chinese before the first guard.
  return localeForRoute(
    window.location.pathname,
    Object.fromEntries(new URLSearchParams(window.location.search).entries()),
  )
}

export const i18n = createI18n({
  legacy: false,
  locale: getDefaultLocale(),
  // Each route explicitly loads its zh/en union. Falling back across languages
  // masks missing fragments and produces mixed-language pages.
  fallbackLocale: false,
  fallbackWarn: false,
  missingWarn: false,
  messages: {},
  warnHtmlMessage: false,
})

const loadedLocaleScopes = new Map<LocaleCode, Set<LocaleLoadScope>>()
const pendingLocaleScopes = new Map<string, Promise<void>>()
let localeTransitionID = 0

function loadedScopesFor(locale: LocaleCode): Set<LocaleLoadScope> {
  const existing = loadedLocaleScopes.get(locale)
  if (existing) return existing
  const next = new Set<LocaleLoadScope>()
  loadedLocaleScopes.set(locale, next)
  return next
}

export function localeScopesForPath(path: string): LocaleLoadScope[] {
  const normalized = normalizeRoutePath(path)
  const routeName = routeNameForPath(normalized)
  return routeName ? localeScopesForRouteName(routeName) : ['core']
}

/**
 * Bootstrap has a path but not a resolved router record. The guard below uses
 * route names at runtime; this only keeps the initial render on the same
 * declared fragment union until the router becomes ready.
 */
function routeNameForPath(path: string): LocaleRouteName | null {
  if (path === '/' || path === '/home') return 'Home'
  if (path === '/en') return 'EnglishHome'
  if (path === '/en/catalog' || path.startsWith('/en/catalog/')) return 'EnglishModels'
  if (path === '/en/docs') return 'EnglishDocs'
  if (path === '/en/status') return 'EnglishStatus'
  if (path === '/en/about') return 'EnglishAbout'
  if (path === '/en/contact') return 'EnglishContact'
  if (path === '/catalog' || path.startsWith('/catalog/')) return 'Models'
  if (path === '/model-plaza' || path === '/pricing' || path.startsWith('/pricing/')) return 'Pricing'
  if (path === '/docs') return 'Docs'
  if (path === '/status') return 'Status'
  if (path.startsWith('/docs/batch-image')) return 'BatchImageGuide'
  if (path.startsWith('/download/android')) return 'AndroidDownload'
  if (path === '/login') return 'Login'
  if (path === '/register') return 'Register'
  if (path === '/email-verify') return 'EmailVerify'
  if (path === '/setup') return 'Setup'
  if (path === '/key-usage') return 'KeyUsage'
  if (path.startsWith('/legal/')) return 'LegalDocument'
  if (path === '/about') return 'About'
  if (path === '/contact' || path === '/contact/qq') return 'Contact'
  if (path === '/blindbox') return 'Blindbox'
  if (path === '/arena') return 'Arena'
  if (path === '/quiz-quest') return 'QuizQuest'
  if (path === '/agent-team') return 'AgentTeam'
  if (path === '/dashboard') return 'Dashboard'
  if (path === '/keys') return 'Keys'
  if (path === '/keys/speed-test') return 'KeySpeedTest'
  if (path === '/batch-image') return 'BatchImageGuide'
  if (path === '/usage') return 'Usage'
  if (path === '/wallet') return 'Wallet'
  if (path === '/redeem') return 'Redeem'
  if (path === '/ai' || path === '/image-studio' || path === '/ai-creation-space') return 'AICreationSpace'
  if (path === '/play') return 'PlayHub'
  if (path === '/check-in') return 'CheckIn'
  if (path === '/affiliate') return 'Affiliate'
  if (path === '/available-channels') return 'UserAvailableChannels'
  if (path === '/settings/mcp') return 'MCP'
  if (path === '/security-records') return 'SecurityRecords'
  if (path === '/oauth/mcp/authorize') return 'MCPOAuthAuthorize'
  if (path === '/profile') return 'Profile'
  if (path === '/subscriptions') return 'Subscriptions'
  if (path === '/purchase') return 'PurchaseSubscription'
  if (path === '/orders') return 'OrderList'
  if (path === '/payment/qrcode') return 'PaymentQRCode'
  if (path === '/payment/result') return 'PaymentResult'
  if (path === '/payment/stripe') return 'StripePayment'
  if (path === '/payment/airwallex') return 'AirwallexPayment'
  if (path === '/payment/stripe-popup') return 'StripePopup'
  if (path.startsWith('/custom/')) return 'CustomPage'
  if (path === '/admin/dashboard' || path === '/admin') return 'AdminDashboard'
  if (path === '/admin/ops') return 'AdminOps'
  if (path === '/admin/token-guard-v2') return 'AdminTokenGuardV2'
  if (path === '/admin/play-ops') return 'AdminPlayOps'
  if (path.startsWith('/admin/funds')) return 'AdminFunds'
  if (path === '/admin/withdrawals') return 'AdminWithdrawals'
  if (path === '/admin/audit-logs') return 'AdminAuditLogs'
  if (path === '/admin/users') return 'AdminUsers'
  if (path === '/admin/groups') return 'AdminGroups'
  if (path === '/admin/channels/operations') return 'AdminChannelOperations'
  if (path === '/admin/priority-scheduling') return 'AdminPriorityScheduling'
  if (path === '/admin/account-quality') return 'AdminAccountQuality'
  if (path.startsWith('/admin/channels/monitor')) return 'AdminChannelMonitor'
  if (path.startsWith('/admin/channels')) return 'AdminChannels'
  if (path === '/admin/model-plaza') return 'AdminModelPlaza'
  if (path === '/monitor') return 'ChannelStatus'
  if (path === '/admin/subscriptions') return 'AdminSubscriptions'
  if (path === '/admin/accounts') return 'AdminAccounts'
  if (path === '/admin/plugins') return 'AdminPlugins'
  if (path === '/admin/announcements') return 'AdminAnnouncements'
  if (path === '/admin/proxies') return 'AdminProxies'
  if (path === '/admin/proxies/risk') return 'AdminIPRisk'
  if (path === '/admin/proxies/actions') return 'AdminIPRiskActions'
  if (path === '/admin/redeem') return 'AdminRedeem'
  if (path === '/admin/promo-codes') return 'AdminPromoCodes'
  if (path === '/admin/settings') return 'AdminSettings'
  if (path === '/admin/risk-control') return 'AdminRiskControl'
  if (path === '/admin/prompt-audit') return 'AdminPromptAudit'
  if (path === '/admin/usage') return 'AdminUsage'
  if (path === '/admin/affiliates/invites') return 'AdminAffiliateInvites'
  if (path === '/admin/affiliates/rebates') return 'AdminAffiliateRebates'
  if (path === '/admin/affiliates/transfers') return 'AdminAffiliateTransfers'
  if (path === '/admin/orders/dashboard') return 'AdminPaymentDashboard'
  if (path === '/admin/orders/plans') return 'AdminPaymentPlans'
  if (path === '/admin/orders/play-billing') return 'AdminPlayBillingConfig'
  if (path === '/admin/orders') return 'AdminOrders'
  return null
}

export async function loadLocaleMessages(locale: LocaleCode, scope: LocaleLoadScope = 'core'): Promise<void> {
  const loadedScopes = loadedScopesFor(locale)
  if (loadedScopes.has(scope)) return

  const pendingKey = `${locale}:${scope}`
  const existing = pendingLocaleScopes.get(pendingKey)
  if (existing) return existing

  const pending = localeLoaders[locale][scope]().then((module) => {
    i18n.global.mergeLocaleMessage(locale, module.default)
    loadedScopes.add(scope)
  }).finally(() => {
    pendingLocaleScopes.delete(pendingKey)
  })
  pendingLocaleScopes.set(pendingKey, pending)
  return pending
}

export async function ensureLocaleMessagesForPath(
  path: string,
  locale: LocaleCode = getLocale(),
  routeScopes?: readonly LocaleLoadScope[],
): Promise<void> {
  const scopes = routeScopes?.length
    ? Array.from(new Set<LocaleLoadScope>(['core', ...routeScopes]))
    : localeScopesForPath(path)
  await Promise.all(scopes.map((scope) => loadLocaleMessages(locale, scope)))
}

export async function ensureLocaleMessagesForRoute(
  routeName: unknown,
  locale: LocaleCode = getLocale(),
  routeScopes?: readonly LocaleLoadScope[],
): Promise<void> {
  const scopes = Array.from(new Set<LocaleLoadScope>([
    ...localeScopesForRouteName(routeName),
    ...(routeScopes ?? []),
  ]))
  await Promise.all(scopes.map((scope) => loadLocaleMessages(locale, scope)))
}

export async function initI18n(): Promise<void> {
  const path = typeof window === 'undefined' ? '/' : window.location.pathname
  const current = localeForRoute(
    path,
    typeof window === 'undefined'
      ? {}
      : Object.fromEntries(new URLSearchParams(window.location.search).entries()),
  )
  await ensureLocaleMessagesForPath(path, current)
  i18n.global.locale.value = current
  document.documentElement.setAttribute('lang', documentLanguage(getLocale()))
}

export async function applyLocaleFromRouteQuery(query: LocationQuery): Promise<void> {
  const raw = query.lang ?? query.locale
  const value = Array.isArray(raw) ? raw[0] : raw
  if (typeof value !== 'string' || !value.trim()) return
  await setLocale(value.trim())
}

/**
 * Returns false when a newer navigation claimed the locale transition while
 * this route was waiting for its lazy locale chunks. Router guards use that
 * signal to avoid applying stale document-level state afterwards.
 */
export async function applyLocaleFromRoute(path: string, query: LocationQuery): Promise<boolean> {
  const transitionID = ++localeTransitionID
  const resolved = localeForRoute(path, query)
  // Versions before URL-scoped locale selection persisted an English preference.
  // Clear it on Chinese routes so a rollback or an older cached bundle cannot
  // reintroduce English into a no-query workspace route.
  if (resolved === 'zh' && typeof localStorage !== 'undefined') {
    localStorage.removeItem(LEGACY_LOCALE_STORAGE_KEY)
  }
  if (getLocale() === resolved) {
    return transitionID === localeTransitionID
  }
  return setLocaleForTransition(resolved, transitionID, path)
}

export async function setLocale(locale: string): Promise<void> {
  const normalized = normalizeStoredLocale(locale) ?? (isLocaleCode(locale) ? locale : null)
  if (!normalized) {
    return
  }

  const path = typeof window === 'undefined' ? '/' : window.location.pathname
  await setLocaleForTransition(normalized, ++localeTransitionID, path)
}

async function setLocaleForTransition(
  normalized: LocaleCode,
  transitionID: number,
  path = typeof window === 'undefined' ? '/' : window.location.pathname,
): Promise<boolean> {
  if (transitionID !== localeTransitionID) return false
  await ensureLocaleMessagesForPath(path, normalized)
  if (transitionID !== localeTransitionID) return false

  i18n.global.locale.value = normalized
  document.documentElement.setAttribute('lang', documentLanguage(normalized))

  const [
    { resolveRouteDocumentTitle },
    { default: router },
    { useAppStore },
    { useAuthStore },
    { useAdminSettingsStore },
    { applyPublicRouteSeo },
  ] = await Promise.all([
    import('@/router/title'),
    import('@/router'),
    import('@/stores/app'),
    import('@/stores/auth'),
    import('@/stores/adminSettings'),
    import('@/utils/routeSeo'),
  ])
  if (transitionID !== localeTransitionID) return false
  const route = router.currentRoute.value
  const appStore = useAppStore()
  const authStore = useAuthStore()
  const adminSettingsStore = useAdminSettingsStore()
  const customMenuItems = [
    ...(appStore.cachedPublicSettings?.custom_menu_items ?? []),
    ...(authStore.isAdmin ? adminSettingsStore.customMenuItems : []),
  ]
  if (!applyPublicRouteSeo(route.path)) {
    document.title = resolveRouteDocumentTitle(route, appStore.siteName, customMenuItems)
  }
  return true
}

export function getLocale(): LocaleCode {
  const current = i18n.global.locale.value
  if (current === 'zh-MY') return 'zh'
  return isLocaleCode(current) ? current : DEFAULT_LOCALE
}

export const availableLocales = [
  { code: 'zh', name: '简体中文', flag: '中' },
  { code: 'en', name: 'English', flag: 'EN' },
] as const

export default i18n
