import { computed } from 'vue'
import type { CNProviderBalanceEntry } from '@/api/admin/cnProviders'
import type { Account } from '@/types'
import { cnBalanceCellVisible, commandCodeUsageVisible, defaultCNBaseUrl } from './credentialsBuilder'

function credentialString(value: unknown): string {
  return typeof value === 'string' ? value.trim() : ''
}

function isOfficialDeepSeekRoute(account: Account): boolean {
  const credentials = account.credentials
  const officialBase = defaultCNBaseUrl('deepseek', 'payg')
  const adaptive = credentialString(credentials?.api_protocol) === 'adaptive'
  const endpoints = credentials?.api_base_urls as Record<string, unknown> | undefined
  const chatBase = adaptive ? credentialString(endpoints?.chat_completions) : ''
  const base = chatBase || credentialString(credentials?.base_url) || officialBase

  // Match the locked upstream gate. For Anthropic, still require an official
  // configured host before the backend sends this key to the official balance API.
  if (!/^https:\/\//i.test(base)) return false
  try {
    const target = new URL(base)
    return target.hostname === new URL(officialBase).hostname && !target.username && !target.password
  } catch {
    return false
  }
}

export function useCNProviderBalance(getAccount: () => Account) {
  const deepSeekEligible = computed(() => {
    const account = getAccount()
    return account.type === 'apikey' && credentialString(account.credentials?.account_mode) !== 'coding'
  })

  const probeAllowed = computed(() => {
    const account = getAccount()
    if (account.platform === 'deepseek') return deepSeekEligible.value && isOfficialDeepSeekRoute(account)
    if (account.platform === 'command_code') return commandCodeUsageVisible(account)
    const mode = account.credentials?.account_mode
    return cnBalanceCellVisible(account.platform, typeof mode === 'string' ? mode : '', account)
  })

  const snapshotEntries = computed<CNProviderBalanceEntry[]>(() => {
    const { platform, extra } = getAccount()
    const balances = extra?.[`${platform}_balances`]
    if (Array.isArray(balances)) {
      const entries = balances.flatMap((item): CNProviderBalanceEntry[] => {
        if (!item || typeof item !== 'object') return []
        const { currency, balance } = item as Record<string, unknown>
        if (typeof currency !== 'string' || typeof balance !== 'number' || !Number.isFinite(balance)) return []
        return [{ currency, balance }]
      })
      if (entries.length) return entries
    }
    const balance = extra?.[`${platform}_balance`]
    if (typeof balance !== 'number' || !Number.isFinite(balance)) return []
    const currency = extra?.[`${platform}_balance_currency`]
    return [{ currency: typeof currency === 'string' ? currency : '', balance }]
  })

  const visible = computed(() => probeAllowed.value || (
    getAccount().platform === 'deepseek' && deepSeekEligible.value && snapshotEntries.value.length > 0
  ))

  return { visible, probeAllowed, snapshotEntries }
}
