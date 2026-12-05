import { afterEach, describe, expect, it, vi } from 'vitest'

import type { PublicSettings } from '@/types'

const appStore = vi.hoisted(() => ({
  cachedPublicSettings: null as PublicSettings | null | undefined,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

import { FeatureFlags, isFeatureFlagEnabled } from '../featureFlags'

describe('marketplace feature flag', () => {
  afterEach(() => {
    appStore.cachedPublicSettings = null
  })

  it('registers marketplace as opt-in and defaults hidden', () => {
    expect(FeatureFlags.marketplace).toMatchObject({
      key: 'marketplace_enabled',
      mode: 'opt-in',
      label: 'AI Model Marketplace',
    })

    appStore.cachedPublicSettings = null
    expect(isFeatureFlagEnabled(FeatureFlags.marketplace)).toBe(false)

    appStore.cachedPublicSettings = undefined
    expect(isFeatureFlagEnabled(FeatureFlags.marketplace)).toBe(false)

    appStore.cachedPublicSettings = {} as PublicSettings
    expect(isFeatureFlagEnabled(FeatureFlags.marketplace)).toBe(false)

    appStore.cachedPublicSettings = {
      marketplace_enabled: false,
    } as PublicSettings
    expect(isFeatureFlagEnabled(FeatureFlags.marketplace)).toBe(false)

    appStore.cachedPublicSettings = {
      marketplace_enabled: true,
    } as PublicSettings
    expect(isFeatureFlagEnabled(FeatureFlags.marketplace)).toBe(true)
  })
})

describe('FeatureFlags.mcp', () => {
  afterEach(() => {
    appStore.cachedPublicSettings = null
  })

  it('stays hidden unless the deployment explicitly enables MCP', () => {
    expect(FeatureFlags.mcp).toMatchObject({ key: 'mcp_enabled', mode: 'opt-in' })
    for (const settings of [null, {}, { mcp_enabled: false }]) {
      appStore.cachedPublicSettings = settings as PublicSettings | null
      expect(isFeatureFlagEnabled(FeatureFlags.mcp)).toBe(false)
    }
    appStore.cachedPublicSettings = { mcp_enabled: true } as PublicSettings
    expect(isFeatureFlagEnabled(FeatureFlags.mcp)).toBe(true)
  })
})
