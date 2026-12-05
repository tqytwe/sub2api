<template>
  <div v-if="visible" class="space-y-1">
    <!-- Balance value row: static display (snapshot or probe result) -->
    <div class="flex flex-wrap items-center gap-1.5">
      <span
        data-test="cn-provider-balance-value"
        :class="['text-[10px] font-medium leading-4', platformTextClass(account.platform)]"
        :title="probeAllowed ? t('admin.accounts.cnProviders.balanceProbeTooltip') : snapshotTooltip"
      >
        {{ balanceLabel }}
      </span>

      <!-- Low balance badge (reactive 402/429 marker or probe-detected) -->
      <span
        v-if="balanceLow"
        class="inline-flex items-center rounded bg-red-100 px-1 py-0.5 text-[10px] font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300"
      >
        {{ t('admin.accounts.cnProviders.balanceLow') }}
      </span>
    </div>

    <!-- Explicit refresh action (aligned with the OpenAI "Query" / Grok "Probe"
         buttons): the old chip doubled as the data display and a hidden click
         target, which users could not discover. The verb label makes the
         affordance explicit. -->
    <div v-if="probeAllowed" class="flex flex-wrap items-center gap-1.5">
      <button
        type="button"
        data-test="cn-provider-balance-probe"
        class="inline-flex items-center gap-0.5 whitespace-nowrap rounded px-1.5 py-0.5 text-[10px] font-medium leading-4 text-blue-600 transition-colors hover:bg-blue-50 disabled:cursor-not-allowed disabled:opacity-50 dark:text-blue-400 dark:hover:bg-blue-900/30"
        :disabled="loading"
        :title="t('admin.accounts.cnProviders.balanceProbeTooltip')"
        @click="handleProbe"
      >
        <!-- design-governance-allow: inline-svg - the refresh mark is a shared small status glyph without a matching Icon path. --> <!-- design-governance-allow: continuous-motion - probe feedback is user-triggered and disabled for reduced-motion users. -->
        <svg class="h-2.5 w-2.5" :class="{ 'animate-spin motion-reduce:animate-none': loading }" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
          />
        </svg>
        {{ t('admin.accounts.cnProviders.probe') }}
      </button>
    </div>
    <div v-else class="text-[10px] text-gray-500 dark:text-gray-400" :title="snapshotTooltip">
      {{ snapshotLabel }}
    </div>

    <div v-if="error" class="truncate text-[10px] text-red-600 dark:text-red-400" :title="error">
      {{ truncatedError }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onScopeDispose, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { CNProviderBalanceEntry, CNProviderBalanceResult } from '@/api/admin/cnProviders'
import type { Account } from '@/types'
import { platformTextClass } from '@/utils/platformColors'
import { useCNProviderBalance } from './useCNProviderBalance'

const props = defineProps<{
  account: Account
}>()

const { t, locale } = useI18n()
const { visible, probeAllowed, snapshotEntries } = useCNProviderBalance(() => props.account)

// Keep the upstream copy available while the Fork's locale files are synced separately.
const snapshotLabel = computed(() => t('admin.accounts.cnProviders.balanceSnapshot',
  locale.value === 'zh' ? '余额快照' : 'Saved balance'))
const snapshotTooltip = computed(() => t('admin.accounts.cnProviders.balanceSnapshotTooltip', locale.value === 'zh'
  ? '已保存的余额快照，可能过期或来自之前的端点；未确认支持余额接口的自定义端点不提供查询。'
  : 'Saved balance snapshot; may be outdated or belong to a previous endpoint. Query is unavailable for unverified custom endpoints.'))

const loading = ref(false)
const error = ref<string | null>(null)
const data = ref<CNProviderBalanceResult | null>(null)
const isDeepSeek = computed(() => props.account.platform === 'deepseek')
const accountIdentity = computed(() => {
  const { id, platform, type, proxy_id, credentials, credentials_status } = props.account
  return JSON.stringify([id, platform, type, proxy_id, credentials, credentials_status])
})
let probeGeneration = 0

const extraKey = (suffix: string) => `${props.account.platform}_${suffix}`
const snapshotLow = computed(() => props.account.extra?.[extraKey('balance_low')] === true)
const reactiveLowVersion = ref(0)
const queriedLowVersion = ref(0)

// Reactive insufficient-balance writes can arrive without a new balance timestamp.
watch(snapshotLow, low => {
  if (isDeepSeek.value && low) reactiveLowVersion.value++
}, { flush: 'sync' })

const snapshotTime = computed(() => {
  const raw = props.account.extra?.deepseek_balance_updated_at
  return isDeepSeek.value && typeof raw === 'string' ? Date.parse(raw) : Number.NaN
})
const snapshotSupersedes = (result: CNProviderBalanceResult): boolean => {
  const updated = snapshotTime.value
  return Number.isFinite(updated) && (!Number.isFinite(result.fetched_at) || updated >= result.fetched_at * 1000)
}

const balanceLow = computed(() => {
  if (data.value) {
    const laterLowMarker = isDeepSeek.value && snapshotLow.value && reactiveLowVersion.value > queriedLowVersion.value
    return !data.value.available || laterLowMarker
  }
  return snapshotLow.value || (isDeepSeek.value && props.account.extra?.deepseek_balance_available === false)
})

// 优先用探测结果，其次落库快照。多币种返回全部明细，否则主币种单条。
const currentEntries = computed<CNProviderBalanceEntry[]>(() => {
  if (data.value) {
    if (data.value.balances && data.value.balances.length > 0) return data.value.balances
    return [{ currency: data.value.currency || '', balance: data.value.balance }]
  }
  return snapshotEntries.value
})

const formatEntry = (entry: CNProviderBalanceEntry): string => {
  const fixed = entry.balance >= 100 ? entry.balance.toFixed(0) : entry.balance.toFixed(2)
  return `${entry.currency || '¥'} ${fixed}`
}

const balanceLabel = computed(() => {
  if (currentEntries.value.length === 0) {
    // 修复:此前误引 admin.accounts.grokBalance(实际嵌套在 usageWindow 下),
    // 未命中时渲染原始 key。CN 供应商使用自己的占位键。
    return t('admin.accounts.cnProviders.balance')
  }
  return currentEntries.value.map(formatEntry).join(' · ')
})

const extractErrorMessage = (e: unknown): string => {
  const err = e as {
    message?: string
    reason?: string
    response?: { data?: { message?: string; error?: string } }
  }
  return (
    err?.message ||
    err?.reason ||
    err?.response?.data?.message ||
    err?.response?.data?.error ||
    t('common.error')
  )
}

const truncatedError = computed(() => {
  if (!error.value) return ''
  return error.value.length > 80 ? `${error.value.slice(0, 80)}...` : error.value
})

const handleProbe = async () => {
  if (!probeAllowed.value || loading.value) return
  const generation = ++probeGeneration
  const lowVersion = reactiveLowVersion.value
  const isCurrent = () => generation === probeGeneration
  loading.value = true
  error.value = null
  try {
    const result = await adminAPI.cnProviders.queryBalance(props.account.id)
    if (!isCurrent()) return
    // 失败时保留快照展示（仅显示错误行），成功才覆盖。
    if (result.success) {
      if (!snapshotSupersedes(result)) {
        queriedLowVersion.value = lowVersion
        data.value = result
      }
    } else {
      error.value = result.error || t('common.error')
    }
  } catch (e) {
    if (isCurrent()) error.value = extractErrorMessage(e)
  } finally {
    if (isCurrent()) loading.value = false
  }
}

watch(snapshotTime, () => {
  if (data.value && snapshotSupersedes(data.value)) {
    data.value = null
    error.value = null
  }
}, { flush: 'sync' })

watch(accountIdentity, () => {
  probeGeneration++
  data.value = null
  error.value = null
  loading.value = false
}, { flush: 'sync' })

onScopeDispose(() => { probeGeneration++ })
</script>
