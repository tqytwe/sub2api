import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import CNProviderBalanceCell from '../CNProviderBalanceCell.vue'
import type { CNProviderBalanceResult } from '@/api/admin/cnProviders'
import enAccounts from '@/i18n/locales/en/admin/accounts'
import zhAccounts from '@/i18n/locales/zh/admin/accounts'
import type { Account } from '@/types'

const { queryBalance } = vi.hoisted(() => ({
  queryBalance: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    cnProviders: { queryBalance }
  }
}))

const account = {
  id: 7,
  platform: 'kimi',
  type: 'apikey',
  credentials: { account_mode: 'payg' },
  extra: {
    kimi_balance: 12.5,
    kimi_balance_currency: 'CNY'
  }
} as Account

function mountBalance(account: Account, locale: 'en' | 'zh' = 'en') {
  const i18n = createI18n({
    legacy: false, locale, missingWarn: false, fallbackWarn: false,
    messages: { en: { admin: enAccounts }, zh: { admin: zhAccounts } }
  })
  return mount(CNProviderBalanceCell, { props: { account }, global: { plugins: [i18n] } })
}

describe('CNProviderBalanceCell', () => {
  beforeEach(() => {
    queryBalance.mockReset()
  })

  it('renders the persisted balance as static text with an explicit query action', async () => {
    queryBalance.mockResolvedValue({ success: false, error: 'HTTP 401' })
    const wrapper = mountBalance(account)
    await flushPromises()

    // Snapshot value renders without any probe.
    expect(queryBalance).not.toHaveBeenCalled()
    expect(wrapper.get('[data-test="cn-provider-balance-value"]').text()).toContain('CNY 12.50')

    const probeButton = wrapper.get('[data-test="cn-provider-balance-probe"]')
    expect(probeButton.text()).toBe('Query')

    await probeButton.trigger('click')
    await flushPromises()
    expect(queryBalance).toHaveBeenCalledWith(account.id)
  })

  it('shows the low-balance badge from the snapshot marker', () => {
    const lowAccount = {
      ...account,
      extra: { kimi_balance: 0.4, kimi_balance_low: true }
    } as Account

    const wrapper = mountBalance(lowAccount)

    expect(wrapper.text()).toContain('Insufficient balance')
  })

  it('keeps the snapshot balance visible when a query fails', async () => {
    queryBalance.mockResolvedValue({ success: false, error: 'HTTP 401' })
    const wrapper = mountBalance(account)

    await wrapper.get('[data-test="cn-provider-balance-probe"]').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('CNY 12.50')
    expect(wrapper.text()).toContain('HTTP 401')
  })

  it.each([['en', 'Saved balance'], ['zh', '余额快照']] as const)(
    'labels a saved custom balance in %s without a query action', (locale, label) => {
      const wrapper = mountBalance({
        ...account, platform: 'deepseek', credentials: { base_url: 'https://relay.example.invalid' },
        extra: { deepseek_balance: 0 }
      }, locale)
      expect(wrapper.get('[data-test="cn-provider-balance-value"]').text()).toBe('¥ 0.00')
      expect(wrapper.text()).toContain(label)
      expect(wrapper.find('[data-test="cn-provider-balance-probe"]').exists()).toBe(false)
      expect(queryBalance).not.toHaveBeenCalled()
      wrapper.unmount()
    }
  )

  it('ignores an in-flight result after same-row credentials change and allows a fresh query', async () => {
    let resolveOld!: (value: CNProviderBalanceResult) => void
    const deepseek = { ...account, platform: 'deepseek', extra: { deepseek_balance: 12.5 } } as Account
    const result: CNProviderBalanceResult = {
      provider: 'deepseek', success: true, balance: 7, available: true, fetched_at: 1795867200, persisted: true
    }
    queryBalance
      .mockImplementationOnce(() => new Promise(done => { resolveOld = done }))
      .mockResolvedValueOnce(result)
    const wrapper = mountBalance(deepseek)
    const button = wrapper.get('[data-test="cn-provider-balance-probe"]')

    await button.trigger('click')
    expect(button.attributes('disabled')).toBeDefined()
    await button.trigger('click')
    expect(queryBalance).toHaveBeenCalledTimes(1)

    await wrapper.setProps({ account: { ...deepseek, credentials: { ...deepseek.credentials, api_key: 'fictional-replacement' } } })
    expect(button.attributes('disabled')).toBeUndefined()
    await button.trigger('click')
    await flushPromises()
    resolveOld({ ...result, balance: 99 })
    await flushPromises()

    expect(queryBalance).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[data-test="cn-provider-balance-value"]').text()).toBe('¥ 7.00')
    wrapper.unmount()
  })
})
