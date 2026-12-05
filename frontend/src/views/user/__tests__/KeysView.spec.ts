import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import { formatDateLocalInput, getBrowserTimeZone } from '@/utils/format'

import type { ApiKey } from '@/types'
import KeysView from '../KeysView.vue'

const {
  listKeys,
  getConcurrency,
  createKey,
  updateKey,
  getPublicSettings,
  getDashboardApiKeysUsage,
  getAvailableGroups,
  getUserGroupRates,
  getCheckoutInfo,
  showError,
  showSuccess,
  showInfo,
  copyToClipboard,
  isCurrentStep,
  nextStep,
  routerPush,
  authUser,
  authRole,
} = vi.hoisted(() => ({
  listKeys: vi.fn(),
  getConcurrency: vi.fn(),
  createKey: vi.fn(),
  updateKey: vi.fn(),
  getPublicSettings: vi.fn(),
  getDashboardApiKeysUsage: vi.fn(),
  getAvailableGroups: vi.fn(),
  getUserGroupRates: vi.fn(),
  getCheckoutInfo: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
  showInfo: vi.fn(),
  copyToClipboard: vi.fn(),
  isCurrentStep: vi.fn(),
  nextStep: vi.fn(),
  routerPush: vi.fn(),
  authUser: { value: { balance: 0 } as { balance: number } | null },
  authRole: { isAdmin: false },
}))

const messages: Record<string, string> = {
  'common.actions': 'Actions',
  'common.name': 'Name',
  'common.refresh': 'Refresh',
  'common.status': 'Status',
  'keys.apiKey': 'API Key',
  'keys.apiOnboarding.balanceHint': 'Current balance {balance}; recommended minimum is {required}.',
  'keys.apiOnboarding.buyPlan': 'Buy Plan',
  'keys.apiOnboarding.createKey': 'Create Key',
  'keys.apiOnboarding.defaultBuyPlanDescription': 'Plans unlock subscription groups.',
  'keys.apiOnboarding.defaultBuyPlanTitle': 'Subscribe to a plan',
  'keys.apiOnboarding.defaultCreateDescription': 'Choose an available group and create a key.',
  'keys.apiOnboarding.defaultCreateTitle': 'Create a stable key',
  'keys.apiOnboarding.defaultDocsDescription': 'Review API base URL and model calls.',
  'keys.apiOnboarding.defaultDocsTitle': 'Read setup docs',
  'keys.apiOnboarding.defaultRechargeDescription': 'Top up first when balance is low.',
  'keys.apiOnboarding.defaultRechargeTitle': 'Top up balance first',
  'keys.apiOnboarding.openDocs': 'Open Docs',
  'keys.apiOnboarding.recharge': 'Top Up',
  'keys.apiOnboarding.recommendedGroup': 'Recommended group',
  'keys.apiOnboarding.subtitle': 'Choose a group, top up, or subscribe before creating your first API key.',
  'keys.apiOnboarding.title': 'Recommended setup',
  'keys.allGroups': 'All Groups',
  'keys.allStatus': 'All Status',
  'keys.columnSettings': 'Column Settings',
  'keys.createKey': 'Create API Key',
  'keys.created': 'Created',
  'keys.expiresAt': 'Expires',
  'keys.group': 'Group',
  'keys.id': 'ID',
  'keys.currentConcurrency': 'Current Concurrency',
  'keys.concurrencyAndWaiting': 'Concurrency / Waiting',
  'keys.concurrencyCount': 'Concurrency',
  'keys.waitingCount': 'Waiting',
  'keys.queueFull': 'Full',
  'keys.queueOff': 'Queuing globally disabled',
  'keys.queuePolicy': 'This key allows {max} waiting requests for up to {seconds} seconds.',
  'keys.queuePolicyOff': 'Queuing globally disabled; new requests are rejected at the key limit.',
  'keys.queueNotApplicable': 'No key-level queue.',
  'keys.queuePolicyLoading': 'Loading shared queue settings…',
  'keys.queuePolicyUnavailable': 'Shared queue settings unavailable.',
  'keys.concurrencyLoading': 'Loading',
  'keys.concurrencyUnavailable': 'Statistics unavailable',
  'keys.concurrencyStale': 'Not updated',
  'keys.noAdditionalConcurrencyLimit': 'No additional limit',
  'keys.concurrencyLimitInvalid': 'Enter a nonnegative whole number for the concurrency limit.',
  'keys.lastUsedAt': 'Last Used',
  'keys.lastUsedIP': 'Last Used IP',
  'keys.rateLimitColumn': 'Rate Limit',
  'keys.searchPlaceholder': 'Search name or key...',
  'keys.status.active': 'Active',
  'keys.status.expired': 'Expired',
  'keys.status.inactive': 'Inactive',
  'keys.status.quota_exhausted': 'Quota exhausted',
  'keys.usage': 'Usage',
  'keys.failedToLoadUsage': 'Usage unavailable',
  'keys.invalidUsageDateRange': 'Invalid date range',
}

vi.mock('@/api', () => ({
  keysAPI: {
    list: listKeys,
    getConcurrency,
    create: createKey,
    update: updateKey,
    delete: vi.fn(),
    toggleStatus: vi.fn(),
  },
  authAPI: {
    getPublicSettings,
  },
  usageAPI: {
    getDashboardApiKeysUsage,
  },
  userGroupsAPI: {
    getAvailable: getAvailableGroups,
    getUserGroupRates,
  },
  paymentAPI: {
    getCheckoutInfo,
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError,
    showSuccess,
    showInfo,
  }),
}))

vi.mock('@/stores/onboarding', () => ({
  useOnboardingStore: () => ({
    isCurrentStep,
    nextStep,
  }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    get isAdmin() { return authRole.isAdmin },
    get user() {
      return authUser.value
    },
  }),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({
    push: routerPush,
  }),
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copyToClipboard,
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params: Record<string, unknown> = {}) =>
        (messages[key] ?? key).replace(/\{(\w+)\}/g, (_, name) => String(params[name] ?? name)),
    }),
  }
})

const createApiKey = (): ApiKey => ({
  id: 1,
  user_id: 1,
  key: 'sk-test-key',
  name: 'test-key',
  group_id: null,
  status: 'active',
  ip_whitelist: [],
  ip_blacklist: [],
  last_used_at: null,
  last_used_ip: null,
  quota: 0,
  quota_used: 0,
  expires_at: null,
  created_at: '2026-06-27T00:00:00Z',
  updated_at: '2026-06-27T00:00:00Z',
  current_concurrency: 3,
  concurrency_limit: 0,
  rate_limit_5h: 0,
  rate_limit_1d: 0,
  rate_limit_7d: 0,
  usage_5h: 0,
  usage_1d: 0,
  usage_7d: 0,
  window_5h_start: null,
  window_1d_start: null,
  window_7d_start: null,
  reset_5h_at: null,
  reset_1d_at: null,
  reset_7d_at: null,
})

const snapshot = () => ({ queue_policy: { max_waiting: 7, timeout_seconds: 12 }, items: [{ id: 1, current_concurrency: 3, current_waiting: 2 }] })
const setKeys = (key: ApiKey) => {
  listKeys.mockResolvedValue({ items: [key], total: 1, page: 1, page_size: 20, pages: 1 })
}

const AppLayoutStub = {
  template: '<div><slot /></div>',
}

const TablePageLayoutStub = {
  template: `
    <div>
      <slot name="filters" />
      <slot name="actions" />
      <slot name="table" />
      <slot name="pagination" />
    </div>
  `,
}

const DataTableStub = {
  name: 'DataTable',
  props: ['columns', 'data', 'selectedKeys'],
  emits: ['sort', 'update:selectedKeys'],
  template: `
    <div>
      <div data-test="columns">{{ columns.map((col) => col.key).join(',') }}</div>
      <div data-test="columns-meta">{{ JSON.stringify(columns.map((col) => ({ key: col.key, sortable: !!col.sortable }))) }}</div>
      <button data-test="sort-current-concurrency" @click="$emit('sort', 'current_concurrency', 'asc')">
        Sort Current Concurrency
      </button>
      <div v-for="row in data" :key="row.id">
        <div
          v-if="columns.some((col) => col.key === 'id')"
          data-test="key-id"
        >
          <slot name="cell-id" :value="row.id" :row="row" />
        </div>
        <slot name="cell-name" :value="row.name" :row="row" />
        <slot name="cell-group" :row="row" />
        <div data-test="key-usage"><slot name="cell-usage" :row="row" /></div>
        <slot name="cell-actions" :row="row" />
        <div data-test="current-concurrency">
          <slot name="cell-current_concurrency" :value="row.current_concurrency" :row="row" />
        </div>
        <div
          v-if="columns.some((col) => col.key === 'last_used_ip')"
          data-test="last-used-ip"
        >
          <slot name="cell-last_used_ip" :value="row.last_used_ip" :row="row" />
        </div>
      </div>
      <slot v-if="data.length === 0" name="empty" />
    </div>
  `,
}

const SelectStub = {
  name: 'Select',
  props: ['modelValue', 'options'],
  emits: ['update:modelValue'],
  template: '<select :value="modelValue" @change="$emit(\'update:modelValue\', $event.target.value)"></select>',
}

const SearchInputStub = {
  name: 'SearchInput',
  props: ['modelValue'],
  emits: ['update:modelValue', 'search'],
  template: '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

const PaginationStub = {
  name: 'Pagination',
  props: ['page', 'total', 'pageSize'],
  emits: ['update:page', 'update:pageSize'],
  template: `
    <div>
      <button data-test="page-size-50" @click="$emit('update:pageSize', 50)">50</button>
      <button data-test="page-2" @click="$emit('update:page', 2)">Page 2</button>
    </div>
  `,
}

const IconStub = {
  props: ['name'],
  template: '<span data-test="icon" :data-name="name"></span>',
}

const mountView = async () => {
  const wrapper = mount(KeysView, {
    global: {
      stubs: {
        AppLayout: AppLayoutStub,
        TablePageLayout: TablePageLayoutStub,
        DataTable: DataTableStub,
        Pagination: PaginationStub,
        BaseDialog: {
          props: ['show'],
          template: '<div v-if="show"><slot /><slot name="footer" /></div>',
        },
        ConfirmDialog: true,
        EmptyState: true,
        Select: SelectStub,
        SearchInput: SearchInputStub,
        Icon: IconStub,
        UseKeyModal: true,
        BulkEditKeysModal: true,
        EndpointPopover: true,
        GroupBadge: true,
        GroupOptionItem: true,
        ApiKeyModelPolicyDialog: true,
        DateRangePicker: {
          name: 'DateRangePicker',
          props: ['startDate', 'endDate', 'showLast24Hours', 'selectedPreset'],
          emits: ['change'],
          template: '<button data-test="date-range">{{ startDate }} ~ {{ endDate }}</button>',
        },
        Teleport: true,
      },
    },
  })
  await flushPromises()
  await nextTick()
  return wrapper
}

const visibleColumnKeys = (wrapper: VueWrapper) =>
  wrapper.get('[data-test="columns"]').text().split(',').filter(Boolean)

const visibleColumnMeta = (wrapper: VueWrapper): Array<{ key: string; sortable: boolean }> =>
  JSON.parse(wrapper.get('[data-test="columns-meta"]').text())

const getButtonByText = (wrapper: VueWrapper, text: string) => {
  const button = wrapper.findAll('button').find((item) => item.text().includes(text))
  if (!button) {
    throw new Error(`Button not found: ${text}`)
  }
  return button
}

describe('user KeysView column settings', () => {
  beforeEach(() => {
    localStorage.clear()

    createKey.mockReset().mockResolvedValue(createApiKey())
    updateKey.mockReset().mockResolvedValue(createApiKey())
    listKeys.mockReset()
    getConcurrency.mockReset()
    getConcurrency.mockResolvedValue(snapshot())
    getPublicSettings.mockReset()
    getDashboardApiKeysUsage.mockReset()
    getAvailableGroups.mockReset()
    getUserGroupRates.mockReset()
    getCheckoutInfo.mockReset()
    showError.mockReset()
    showSuccess.mockReset()
    showInfo.mockReset()
    copyToClipboard.mockReset()
    isCurrentStep.mockReset()
    nextStep.mockReset()
    routerPush.mockReset()
    authUser.value = { balance: 0 }
    authRole.isAdmin = false

    listKeys.mockResolvedValue({
      items: [createApiKey()],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    getPublicSettings.mockResolvedValue({})
    getDashboardApiKeysUsage.mockResolvedValue({ stats: {} })
    getAvailableGroups.mockResolvedValue([])
    getUserGroupRates.mockResolvedValue({})
    getCheckoutInfo.mockResolvedValue({ data: { plans: [] } })
    isCurrentStep.mockReturnValue(false)
  })

  const availableGroups = (count = 3) => Array.from({ length: count }, (_, index) => ({
    id: index + 1, name: `Group ${index + 1}`, platform: 'openai', rate_multiplier: 1,
    subscription_type: 'standard', status: 'active',
  }))

  it('hands off only the selected key and does not depend on the CCS import setting', async () => {
    const group = { id: 9, platform: 'openai' } as Group
    const first = { ...createApiKey(), group_id: group.id, group }
    const second = { ...first, id: 2, name: '第二把密钥', key: 'sk-test-second+a&b' }
    listKeys.mockResolvedValue({ items: [first, second], total: 2, page: 1, page_size: 20, pages: 1 })
    getPublicSettings.mockResolvedValue({
      api_base_url: 'https://gateway.example/relay/v1/',
      site_name: '示例站',
      hide_ccs_import_button: true
    })
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    const wrapper = await mountView()
    const buttons = wrapper.findAll('[data-testid="magpie-import-button"]')
    expect(buttons).toHaveLength(2)
    expect(wrapper.text()).not.toContain('keys.importToCcSwitch')
    expect(open).not.toHaveBeenCalled()
    await buttons[1].trigger('click')

    expect(open).toHaveBeenCalledTimes(1)
    const [href, target] = open.mock.calls[0]
    const url = new URL(String(href))
    expect(target).toBe('_self')
    expect(url.protocol).toBe('magpie:')
    expect(url.host).toBe('import')
    expect(url.searchParams.get('name')).toBe('示例站')
    expect(url.searchParams.get('catalog')).toBe('openai')
    expect(url.searchParams.getAll('key')).toEqual(['sk-test-second+a&b'])
    expect(url.searchParams.get('responses')).toBe('https://gateway.example/relay/v1')
    expect(showInfo).toHaveBeenCalledWith('keys.magpieImport.openHelp', 6500)
    expect(showError).not.toHaveBeenCalled()
  })

  it('keeps the import action disabled until public settings are loaded', async () => {
    let resolveSettings: (settings: { api_base_url: string }) => void = () => undefined
    getPublicSettings.mockReturnValue(new Promise(resolve => { resolveSettings = resolve }))
    const group = { id: 9, platform: 'openai' } as Group
    setKeys({ ...createApiKey(), group_id: group.id, group })
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    const wrapper = await mountView()
    const button = wrapper.get('[data-testid="magpie-import-button"]')
    expect(button.attributes('disabled')).toBeDefined()
    await button.trigger('click')
    expect(open).not.toHaveBeenCalled()

    resolveSettings({ api_base_url: 'https://gateway.example' })
    await flushPromises()
    expect(button.attributes('disabled')).toBeUndefined()
    await button.trigger('click')
    expect(new URL(String(open.mock.calls[0][0])).searchParams.get('chat')).toBe('https://gateway.example/v1')
  })

  it('does not guess import endpoints for a key without an assigned group', async () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    const wrapper = await mountView()
    await wrapper.get('[data-testid="magpie-import-button"]').trigger('click')
    expect(open).not.toHaveBeenCalled()
    expect(showError).toHaveBeenCalledWith('keys.magpieImport.unsupportedGroup')
  })

  it('queries 30 calendar days and keeps the selected range across paging', async () => {
    const wrapper = await mountView()
    const end = new Date()
    const start = new Date(end)
    start.setDate(start.getDate() - 29)
    expect(getDashboardApiKeysUsage).toHaveBeenLastCalledWith([1], expect.objectContaining({
      start_date: formatDateLocalInput(start), end_date: formatDateLocalInput(end),
      timezone: getBrowserTimeZone(), signal: expect.any(AbortSignal),
    }))
    const picker = wrapper.findComponent({ name: 'DateRangePicker' })
    expect(picker.exists()).toBe(true)
    expect(picker.props('showLast24Hours')).toBe(false)
    await picker.vm.$emit('change', { startDate: '2026-11-01', endDate: '2026-11-08', preset: null })
    await flushPromises()
    await wrapper.get('[data-test="page-2"]').trigger('click')
    await flushPromises()
    expect(getDashboardApiKeysUsage).toHaveBeenLastCalledWith([1], expect.objectContaining({
      start_date: '2026-11-01', end_date: '2026-11-08', timezone: getBrowserTimeZone(),
    }))
    wrapper.unmount()
  })

  it('rejects an invalid range without replacing the selected dates', async () => {
    const wrapper = await mountView()
    const picker = wrapper.findComponent({ name: 'DateRangePicker' })
    const previous = picker.props('startDate')
    getDashboardApiKeysUsage.mockClear()
    await picker.vm.$emit('change', { startDate: '2026-11-09', endDate: '2026-11-08', preset: null })
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('Invalid date range')
    expect(picker.props('startDate')).toBe(previous)
    expect(getDashboardApiKeysUsage).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('shows unknown during loading and failure, and ignores a stale success', async () => {
    let resolveOld!: (value: unknown) => void
    getDashboardApiKeysUsage.mockImplementationOnce(() => new Promise(resolve => { resolveOld = resolve }))
    const wrapper = await mountView()
    expect(wrapper.get('[data-test="key-usage"]').text()).not.toContain('$0.0000')
    const firstSignal = getDashboardApiKeysUsage.mock.calls[0][1].signal as AbortSignal
    getDashboardApiKeysUsage.mockRejectedValueOnce(new Error('unavailable'))
    const picker = wrapper.findComponent({ name: 'DateRangePicker' })
    await picker.vm.$emit('change', { startDate: '2026-11-01', endDate: '2026-11-08', preset: null })
    await flushPromises()
    expect(firstSignal.aborted).toBe(true)
    expect(showError).toHaveBeenCalledWith('Usage unavailable')
    resolveOld({ stats: { 1: { api_key_id: 1, today_actual_cost: 99, total_actual_cost: 99 } } })
    await flushPromises()
    expect(wrapper.get('[data-test="key-usage"]').text()).not.toContain('$99.0000')
    expect(wrapper.get('[data-test="key-usage"]').text()).not.toContain('$0.0000')
    getDashboardApiKeysUsage.mockResolvedValueOnce({ stats: { 1: { api_key_id: 1, today_actual_cost: 0, total_actual_cost: 1.25 } } })
    await wrapper.get('button[title="Refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-test="key-usage"]').text()).toContain('$1.2500')
    expect(wrapper.get('[data-test="key-usage"]').text()).toContain('$0.0000')
    wrapper.unmount()
    expect((getDashboardApiKeysUsage.mock.calls.at(-1)![1].signal as AbortSignal).aborted).toBe(true)
  })

  it('exposes model policy editing to administrators only', async () => {
    const ordinaryView = await mountView()
    await getButtonByText(ordinaryView, 'common.edit').trigger('click')
    expect(ordinaryView.find('[data-test="edit-key-model-policy"]').exists()).toBe(false)
    expect(ordinaryView.findComponent({ name: 'ApiKeyModelPolicyDialog' }).exists()).toBe(false)
    ordinaryView.unmount()
    authRole.isAdmin = true
    const adminView = await mountView()
    await getButtonByText(adminView, 'common.edit').trigger('click')
    await adminView.get('[data-test="edit-key-model-policy"]').trigger('click')
    const dialog = adminView.getComponent({ name: 'ApiKeyModelPolicyDialog' })
    expect(dialog.props('show')).toBe(true)
    expect(dialog.props('apiKey').id).toBe(1)
  })

  it('keeps unsaved key details when policy saves separately and omits all policy fields from the user endpoint', async () => {
    authRole.isAdmin = true
    listKeys.mockResolvedValueOnce({ items: [{ ...createApiKey(), group_id: 42 }], total: 1 })
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'common.edit').trigger('click')
    await wrapper.get('[data-tour="key-form-name"]').setValue('Unsaved name')
    wrapper.getComponent({ name: 'ApiKeyModelPolicyDialog' }).vm.$emit('updated', {
      ...createApiKey(), group_id: 42, model_mapping: { public: 'target' }, reasoning_effort: 'high', allow_long_context: false, context_token_limit: 16000,
    })
    await nextTick()
    expect((wrapper.get('[data-tour="key-form-name"]').element as HTMLInputElement).value).toBe('Unsaved name')
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(updateKey).toHaveBeenCalledWith(1, expect.objectContaining({ name: 'Unsaved name' }))
    for (const field of ['model_mapping', 'reasoning_effort', 'allow_long_context', 'context_token_limit']) {
      expect(updateKey.mock.calls[0][1]).not.toHaveProperty(field)
    }
  })

  it('creates a key with the default group first and the checked additional groups', async () => {
    getAvailableGroups.mockResolvedValue(availableGroups())
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'Create API Key').trigger('click')
    await wrapper.get('[data-tour="key-form-name"]').setValue('multi')
    wrapper.getComponent('[data-tour="key-form-group"]').vm.$emit('update:modelValue', 1)
    await nextTick()
    await wrapper.get('[data-testid="key-additional-groups"] input[value="2"]').setValue(true)
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(createKey).toHaveBeenCalledOnce()
    expect(createKey.mock.calls[0]?.[1]).toBe(1)
    expect(createKey.mock.calls[0]?.[8]).toEqual([1, 2])
  })

  it('preserves bindings when changing the default group and avoids double counting the new default', async () => {
    getAvailableGroups.mockResolvedValue(availableGroups(21))
    listKeys.mockResolvedValue({ items: [{ ...createApiKey(), group_id: 1, group_ids: Array.from({ length: 20 }, (_, i) => i + 1) }], total: 1 })
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'keys.multiGroupCount').trigger('click')
    wrapper.getComponent('[data-tour="key-form-group"]').vm.$emit('update:modelValue', 2)
    await nextTick()
    // The former default stays bound and can be removed to make room for another group.
    const formerDefault = wrapper.get('[data-testid="key-additional-groups"] input[value="1"]')
    expect((formerDefault.element as HTMLInputElement).checked).toBe(true)
    await formerDefault.setValue(false)
    const lastGroup = wrapper.get('[data-testid="key-additional-groups"] input[value="21"]')
    expect((lastGroup.element as HTMLInputElement).disabled).toBe(false)
    await lastGroup.setValue(true)
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(updateKey).toHaveBeenCalledOnce()
    expect(updateKey.mock.calls[0]?.[1].group_ids).toEqual([2, ...Array.from({ length: 18 }, (_, i) => i + 3), 21])
  })

  it('replaces the default at the twenty-group limit when choosing an unbound group', async () => {
    getAvailableGroups.mockResolvedValue(availableGroups(21))
    listKeys.mockResolvedValue({ items: [{ ...createApiKey(), group_id: 1, group_ids: Array.from({ length: 20 }, (_, i) => i + 1) }], total: 1 })
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'keys.multiGroupCount').trigger('click')
    wrapper.getComponent('[data-tour="key-form-group"]').vm.$emit('update:modelValue', 21)
    await nextTick()
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(updateKey.mock.calls[0]?.[1].group_ids).toEqual([21, ...Array.from({ length: 19 }, (_, i) => i + 2)])
  })

  it('disables a twenty-first group while allowing existing selections to be removed', async () => {
    getAvailableGroups.mockResolvedValue(availableGroups(21))
    listKeys.mockResolvedValue({ items: [{ ...createApiKey(), group_id: 1, group_ids: Array.from({ length: 20 }, (_, i) => i + 1) }], total: 1 })
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'keys.multiGroupCount').trigger('click')
    expect((wrapper.get('[data-testid="key-additional-groups"] input[value="21"]').element as HTMLInputElement).disabled).toBe(true)
    expect((wrapper.get('[data-testid="key-additional-groups"] input[value="20"]').element as HTMLInputElement).disabled).toBe(false)
  })

  it('uses the default API key columns with low-frequency columns hidden', async () => {
    const wrapper = await mountView()

    expect(visibleColumnKeys(wrapper)).toEqual([
      'name',
      'key',
      'group',
      'current_concurrency',
      'usage',
      'expires_at',
      'status',
      'created_at',
      'actions',
    ])
    expect(visibleColumnKeys(wrapper)).not.toContain('rate_limit')
    expect(visibleColumnKeys(wrapper)).not.toContain('last_used_at')
    expect(visibleColumnKeys(wrapper)).not.toContain('last_used_ip')
    expect(visibleColumnKeys(wrapper)).not.toContain('id')
  })

  it('opens bulk editing for selected visible keys and clears selection on sort', async () => {
    const wrapper = await mountView()
    const table = wrapper.findComponent({ name: 'DataTable' })
    table.vm.$emit('update:selectedKeys', [1, 99])
    await nextTick()
    await wrapper.get('[data-test="bulk-edit-keys"]').trigger('click')
    const modal = wrapper.findComponent({ name: 'BulkEditKeysModal' })
    expect(modal.props('show')).toBe(true)
    expect(modal.props('selectedKeys').map((key: ApiKey) => key.id)).toEqual([1])
    table.vm.$emit('sort', 'created_at', 'asc')
    await flushPromises()
    expect(table.props('selectedKeys')).toEqual([])
    wrapper.unmount()
  })

  it('shows a hidden column when toggled and persists the preference', async () => {
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await getButtonByText(wrapper, 'Rate Limit').trigger('click')
    await nextTick()

    expect(visibleColumnKeys(wrapper)).toContain('rate_limit')
    expect(localStorage.getItem('api-key-hidden-columns')).toBe(
      JSON.stringify(['id', 'last_used_at', 'last_used_ip'])
    )
    expect(localStorage.getItem('api-key-column-settings-version')).toBe('3')
  })

  it('shows the API key ID column when toggled', async () => {
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await getButtonByText(wrapper, 'ID').trigger('click')
    await nextTick()

    expect(visibleColumnKeys(wrapper)).toContain('id')
    expect(wrapper.get('[data-test="key-id"]').text()).toBe('#1')
    expect(visibleColumnMeta(wrapper).find((column) => column.key === 'id')?.sortable).toBe(true)
  })

  it('shows the last used IP column when toggled', async () => {
    listKeys.mockResolvedValueOnce({
      items: [{ ...createApiKey(), last_used_ip: '203.0.113.10' }],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await getButtonByText(wrapper, 'Last Used IP').trigger('click')
    await nextTick()

    expect(visibleColumnKeys(wrapper)).toContain('last_used_ip')
    expect(wrapper.get('[data-test="last-used-ip"]').text()).toBe('203.0.113.10')
  })

  it('restores column preferences from localStorage on mount', async () => {
    localStorage.setItem('api-key-hidden-columns', JSON.stringify(['group', 'created_at']))
    localStorage.setItem('api-key-column-settings-version', '1')

    const wrapper = await mountView()

    expect(visibleColumnKeys(wrapper)).toEqual([
      'name',
      'key',
      'current_concurrency',
      'usage',
      'rate_limit',
      'expires_at',
      'status',
      'last_used_at',
      'actions',
    ])
    expect(localStorage.getItem('api-key-hidden-columns')).toBe(
      JSON.stringify(['group', 'created_at', 'last_used_ip', 'id'])
    )
    expect(localStorage.getItem('api-key-column-settings-version')).toBe('3')
  })

  it('does not include always-visible columns in the toggleable menu', async () => {
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await nextTick()

    const columnMenuText = wrapper.text()
    expect(columnMenuText).toContain('API Key')
    expect(columnMenuText).toContain('ID')
    expect(columnMenuText).toContain('Concurrency / Waiting')
    expect(columnMenuText).toContain('Rate Limit')
    expect(columnMenuText).toContain('Last Used IP')
    expect(columnMenuText).not.toContain('Name')
    expect(columnMenuText).not.toContain('Actions')
  })

  it.each([0, 3])('keeps the concurrency badge at %s for an unlimited key', async (current) => {
    getConcurrency.mockResolvedValue({ ...snapshot(), items: [
      { id: 1, current_concurrency: current, current_waiting: 0 },
    ] })
    const wrapper = await mountView()
    const cell = wrapper.get('[data-test="current-concurrency"]')
    const badge = cell.get('[title="Concurrency"]')
    expect(badge.get('[data-test="icon"]').attributes('data-name')).toBe('user')
    expect(badge.classes()).toContain(current === 0 ? 'bg-gray-100' : 'bg-emerald-50')
    expect(cell.text()).toContain(String(current))
    expect(cell.text()).not.toMatch(/\/|No additional limit|Waiting/)
  })

  it('shows current / max for a key with an additional concurrency limit', async () => {
    listKeys.mockResolvedValueOnce({ items: [{ ...createApiKey(), concurrency_limit: 8 }], total: 1 })
    getConcurrency.mockResolvedValue(snapshot())
    const wrapper = await mountView()
    const cell = wrapper.get('[data-test="current-concurrency"]')
    expect(cell.text()).toContain('Concurrency 3 / 8')
    expect(cell.text()).toContain('Waiting 2 / 7')
  })

  it.each([[0, 'gray'], [2, 'emerald'], [4, 'amber'], [5, 'amber']])(
    'distinguishes concurrency %s against limit 4', async (current, color) => {
      setKeys({ ...createApiKey(), concurrency_limit: 4 })
      getConcurrency.mockResolvedValue({ ...snapshot(), items: [
        { id: 1, current_concurrency: current as number, current_waiting: 0 },
      ] })
      const wrapper = await mountView()
      const badge = wrapper.get('[data-test="current-concurrency"] [title="Concurrency"]')
      expect(badge.text()).toContain(`Concurrency ${current} / 4`)
      expect(badge.classes().join(' ')).toContain(`text-${color}-`)
    }
  )

  it('keeps the badge and switches its denominator after saving a changed limit', async () => {
    setKeys({ ...createApiKey(), group_id: 42, concurrency_limit: 0 })
    getConcurrency.mockResolvedValue(snapshot())
    const wrapper = await mountView()
    for (const limit of [4, 0]) {
      await getButtonByText(wrapper, 'common.edit').trigger('click')
      if (limit === 4) expect(wrapper.get('#key-queue-policy').text()).toBe('No key-level queue.')
      await wrapper.get('#key-concurrency-limit').setValue(limit)
      setKeys({ ...createApiKey(), group_id: 42, concurrency_limit: limit })
      await wrapper.get('#key-form').trigger('submit')
      await flushPromises()
      const cell = wrapper.get('[data-test="current-concurrency"]')
      expect(cell.get('[title="Concurrency"] [data-test="icon"]').attributes('data-name')).toBe('user')
      const text = cell.text()
      if (limit === 0) expect(text).toContain('3')
      else expect(text).toContain('Concurrency 3 / 4')
    }
  })

  it.each([8, 0, ''])('creates a key with concurrency input %s and resets the form', async (input) => {
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'Create API Key').trigger('click')
    expect((wrapper.get('#key-concurrency-limit').element as HTMLInputElement).value).toBe('0')
    await wrapper.get('[data-tour="key-form-name"]').setValue('new-key')
    await wrapper.getComponent('[data-tour="key-form-group"]').vm.$emit('update:modelValue', 42)
    await wrapper.get('#key-concurrency-limit').setValue(input)
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(createKey).toHaveBeenCalledWith('new-key', 42, undefined, [], [], 0, undefined,
      { rate_limit_5h: 0, rate_limit_1d: 0, rate_limit_7d: 0 }, [42], Number(input))
    await getButtonByText(wrapper, 'Create API Key').trigger('click')
    expect((wrapper.get('#key-concurrency-limit').element as HTMLInputElement).value).toBe('0')
  })

  it.each([12, 0, ''])('loads the saved limit and updates concurrency input %s', async (input) => {
    listKeys.mockResolvedValueOnce({ items: [{ ...createApiKey(), group_id: 42, concurrency_limit: 8 }], total: 1 })
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'common.edit').trigger('click')
    expect((wrapper.get('#key-concurrency-limit').element as HTMLInputElement).value).toBe('8')
    await wrapper.get('#key-concurrency-limit').setValue(input)
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(updateKey).toHaveBeenCalledWith(1, expect.objectContaining({ concurrency_limit: Number(input) }))
  })

  it.each([
    ['create', -1], ['create', 1.5], ['edit', -1], ['edit', 1.5],
  ])('rejects invalid concurrency in %s mode: %s', async (mode, input) => {
    listKeys.mockResolvedValueOnce({ items: [{ ...createApiKey(), group_id: 42 }], total: 1 })
    const wrapper = await mountView()
    await getButtonByText(wrapper, mode === 'edit' ? 'common.edit' : 'Create API Key').trigger('click')
    await wrapper.getComponent('[data-tour="key-form-group"]').vm.$emit('update:modelValue', 42)
    await wrapper.get('#key-concurrency-limit').setValue(input)
    expect(wrapper.get('#key-concurrency-limit').attributes('aria-invalid')).toBe('true')
    expect(wrapper.get('#key-concurrency-error').text()).toBe(messages['keys.concurrencyLimitInvalid'])
    await wrapper.get('#key-form').trigger('submit')
    expect(showError).toHaveBeenCalledWith(messages['keys.concurrencyLimitInvalid'])
    expect(createKey).not.toHaveBeenCalled()
    expect(updateKey).not.toHaveBeenCalled()
  })

  it('keeps the edit form and entered limit when the server rejects an update', async () => {
    listKeys.mockResolvedValueOnce({ items: [{ ...createApiKey(), group_id: 42, concurrency_limit: 8 }], total: 1 })
    updateKey.mockRejectedValueOnce({ response: { data: { detail: 'Concurrency limit rejected' } } })
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'common.edit').trigger('click')
    await wrapper.get('#key-concurrency-limit').setValue(12)
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('Concurrency limit rejected')
    expect(showSuccess).not.toHaveBeenCalled()
    expect((wrapper.get('#key-concurrency-limit').element as HTMLInputElement).value).toBe('12')
  })

  it('marks current concurrency as sortable', async () => {
    const wrapper = await mountView()

    const currentConcurrencyColumn = visibleColumnMeta(wrapper).find(
      (column) => column.key === 'current_concurrency'
    )
    expect(currentConcurrencyColumn?.sortable).toBe(true)
  })

  it.each([
    { key: 'current_concurrency', order: 'asc' },
    { key: 'group', order: 'asc' },
    { key: 'group', order: 'desc' },
  ] as const)('keeps filters and resets pagination when sorting $key $order', async ({ key, order }) => {
    getAvailableGroups.mockResolvedValue([{ id: 42, name: 'OpenAI' }])
    const wrapper = await mountView()

    await wrapper.get('[data-test="page-size-50"]').trigger('click')
    await flushPromises()

    await wrapper.findComponent({ name: 'SearchInput' }).vm.$emit('update:modelValue', 'target')
    await wrapper.findComponent({ name: 'SearchInput' }).vm.$emit('search')
    await flushPromises()

    const selects = wrapper.findAllComponents({ name: 'Select' })
    await selects[0].vm.$emit('update:modelValue', 42)
    await flushPromises()
    await selects[1].vm.$emit('update:modelValue', 'active')
    await flushPromises()

    await wrapper.get('[data-test="page-2"]').trigger('click')
    await flushPromises()
    // FORK: user KeysView has no bulk selection, so only pagination reset is asserted.
    const table = wrapper.findComponent({ name: 'DataTable' })
    expect(visibleColumnMeta(wrapper).find((column) => column.key === key)?.sortable).toBe(true)
    listKeys.mockClear()

    table.vm.$emit('sort', key, order)
    await flushPromises()

    expect(listKeys).toHaveBeenLastCalledWith(
      1,
      50,
      {
        search: 'target',
        status: 'active',
        group_id: 42,
        sort_by: key,
        sort_order: order,
      },
      expect.objectContaining({ signal: expect.any(AbortSignal) })
    )
  })

  it('renders API onboarding from public settings in the empty state', async () => {
    listKeys.mockResolvedValueOnce({
      items: [],
      total: 0,
      page: 1,
      page_size: 20,
      pages: 0,
    })
    getAvailableGroups.mockResolvedValueOnce([
      {
        id: 42,
        name: 'Claude Stable',
        description: null,
        platform: 'anthropic',
        rate_multiplier: 1,
        is_exclusive: false,
        status: 'active',
        subscription_type: 'token',
        daily_limit_usd: null,
        weekly_limit_usd: null,
        monthly_limit_usd: null,
        allow_image_generation: false,
        allow_batch_image_generation: false,
        image_rate_independent: false,
        image_rate_multiplier: 1,
        batch_image_discount_multiplier: 1,
        batch_image_hold_multiplier: 1,
        image_price_1k: null,
        image_price_2k: null,
        image_price_4k: null,
        video_rate_independent: false,
        video_rate_multiplier: 1,
        video_price_480p: null,
        video_price_720p: null,
        video_price_1080p: null,
        web_search_price_per_call: null,
        peak_rate_enabled: false,
        peak_start: '',
        peak_end: '',
        peak_rate_multiplier: 1,
        claude_code_only: false,
        fallback_group_id: null,
        fallback_group_id_on_invalid_request: null,
        require_oauth_only: false,
        require_privacy_set: false,
        created_at: '2026-07-23T00:00:00Z',
        updated_at: '2026-07-23T00:00:00Z',
      },
    ])
    getPublicSettings.mockResolvedValueOnce({
      doc_url: '/docs',
      api_onboarding: {
        enabled: true,
        title: 'Start with the right key',
        subtitle: 'Pick the recommended group before creating your first key.',
        items: [
          {
            id: 'starter',
            title: 'Claude Stable Key',
            description: 'Recommended for new users.',
            badge: 'Starter',
            enabled: true,
            sort_order: 1,
            group_id: 42,
            plan_id: null,
            min_balance: 0,
            cta: 'create_key',
            audience: 'new_users',
          },
        ],
      },
    })

    const wrapper = await mountView()

    expect(wrapper.get('[data-test="api-onboarding-panel"]').text()).toContain('Claude Stable Key')
    await getButtonByText(wrapper, 'Create Key').trigger('click')
    await nextTick()

    const vm = wrapper.vm as unknown as {
      showCreateModal: boolean
      formData: { group_id: number | null }
    }
    expect(vm.showCreateModal).toBe(true)
    expect(vm.formData.group_id).toBe(42)
  })

  it('routes onboarding recharge and plan CTAs to the purchase page', async () => {
    listKeys.mockResolvedValueOnce({
      items: [],
      total: 0,
      page: 1,
      page_size: 20,
      pages: 0,
    })
    getCheckoutInfo.mockResolvedValueOnce({
      data: {
        plans: [
          {
            id: 7,
            group_id: 88,
            name: 'Pro Monthly',
            description: '',
            price: 19,
            validity_days: 30,
            validity_unit: 'days',
            features: [],
            for_sale: true,
            sort_order: 1,
          },
        ],
      },
    })
    getPublicSettings.mockResolvedValueOnce({
      doc_url: '/docs',
      api_onboarding: {
        enabled: true,
        title: 'Recommended setup',
        subtitle: '',
        items: [
          {
            id: 'recharge',
            title: 'Add balance',
            description: '',
            badge: '',
            enabled: true,
            sort_order: 1,
            group_id: null,
            plan_id: null,
            min_balance: 0,
            cta: 'recharge',
            audience: 'new_users',
          },
          {
            id: 'plan',
            title: 'Buy Pro',
            description: '',
            badge: '',
            enabled: true,
            sort_order: 2,
            group_id: null,
            plan_id: 7,
            min_balance: 0,
            cta: 'buy_plan',
            audience: 'new_users',
          },
        ],
      },
    })

    const wrapper = await mountView()

    await getButtonByText(wrapper, 'Top Up').trigger('click')
    expect(routerPush).toHaveBeenCalledWith({ path: '/purchase' })

    await getButtonByText(wrapper, 'Buy Plan').trigger('click')
    expect(routerPush).toHaveBeenCalledWith({
      path: '/purchase',
      query: {
        tab: 'subscription',
        group: '88',
      },
    })
  })

  it('opens canonical first-party docs in the native route without retaining configured query values', async () => {
    getPublicSettings.mockResolvedValueOnce({
      doc_url: 'https://www.jisudeng.com/docs?token=must-not-survive',
      api_onboarding: {
        enabled: true,
        title: 'Recommended setup',
        subtitle: '',
        items: [{
          id: 'docs',
          title: 'Read docs',
          description: '',
          badge: '',
          enabled: true,
          sort_order: 1,
          group_id: null,
          plan_id: null,
          min_balance: 0,
          cta: 'open_docs',
          audience: 'new_users',
        }],
      },
    })

    const wrapper = await mountView()
    const vm = wrapper.vm as unknown as { openDocs: () => void }

    vm.openDocs()

    expect(routerPush).toHaveBeenCalledWith('/docs')
  })

  it('keeps a third-party docs destination as an external tab', async () => {
    getPublicSettings.mockResolvedValueOnce({
      doc_url: 'https://docs.example.com/guide',
    })
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const wrapper = await mountView()
    const vm = wrapper.vm as unknown as { openDocs: () => void }

    vm.openDocs()

    expect(open).toHaveBeenCalledWith('https://docs.example.com/guide', '_blank', 'noopener,noreferrer')
    expect(routerPush).not.toHaveBeenCalled()
  })
})
