import assert from 'node:assert/strict'
import fs from 'node:fs'
import vm from 'node:vm'
import { createRequire } from 'node:module'

const require = createRequire(import.meta.url)
const { reactive, ref, computed, watch, nextTick } = require('vue')
const { defineStore, createPinia, setActivePinia } = require('pinia')

const storeSource = fs.readFileSync(new URL('./src/stores/settings.js', import.meta.url), 'utf8')
  .replace(/^import .*$/gm, '')
  .replace('export const useSettingsStore', 'const useSettingsStore')

const profiles = [
  { id: '11111111111111111111111111111111', name: 'OpenRouter', providerId: 'openrouter', addressLabel: 'openrouter.ai', apiProtocol: 'openai_chat', model: 'gpt-5.4', models: ['gpt-5.4', 'claude-3.7'], active: true, apiKeySet: true, templateSet: false },
  { id: '22222222222222222222222222222222', name: 'DeepSeek', providerId: 'deepseek', addressLabel: 'api.deepseek.com', apiProtocol: 'openai_chat', model: 'deepseek-chat', models: ['deepseek-chat', 'deepseek-reasoner'], active: false, apiKeySet: true, templateSet: false },
  { id: '33333333333333333333333333333333', name: 'Gemini', providerId: 'gemini', addressLabel: 'generativelanguage.googleapis.com', apiProtocol: 'openai_chat', model: 'gemini-2.5-flash', models: ['gemini-2.5-flash'], active: false, apiKeySet: true, templateSet: false },
]

function setup() {
  setActivePinia(createPinia())
  const calls = []
  const ui = reactive({
    availableModels: [], isLoadingModels: false, showSettings: false,
    textProbeLoading: false, visionProbeLoading: false,
    probeStatus: { text: null, vision: null },
    modelCatalog: { status: 'idle', message: '', errorCode: '', lastSyncedAt: 0 },
    showToast() {},
  })
  const api = {
    getSettings: async () => ({
      activeConnectionProfileId: profiles[0].id,
      routingStrategy: 'hedged',
      secondaryConnectionProfileId: profiles[1].id,
      fallbackConnectionProfileId: profiles[2].id,
      hedgeDelayMs: 2500,
      firstTokenTimeoutMs: 12000,
      shortcuts: {
        cycle_routing_mode: { vkCode: '77+160+162', keyName: 'Ctrl+Shift+M' },
      },
      theme: 'light',
    }),
    listConnectionProfiles: async () => ({ profiles: structuredClone(profiles), error: null }),
    getConnectionProfile: async (id) => {
      const target = profiles.find(item => item.id === id) || profiles[0]
      return {
        success: true,
        profile: {
          id: target.id,
          name: target.name,
          connection: {
            connectionMode: 'direct',
            apiKey: 'secret-fixture',
            baseURL: `https://${target.addressLabel}/v1`,
            apiProtocol: target.apiProtocol,
            endpointPath: '/chat/completions',
            extraHeaders: {},
            responseFormat: 'text',
            requestTemplate: '',
            responseJSONPointer: '',
            authHeader: '',
            authPrefix: '',
            model: target.model,
          },
        },
      }
    },
    deleteConnectionProfile: async (id) => ({ success: true, deletedId: id }),
    getDomainCategories: async () => [],
    syncSettings: async (value) => { calls.push(['full-save', JSON.parse(value)]); return '' },
    saveOrchestrationSettings: async (draft) => {
      calls.push(['save-orchestration', structuredClone(draft)])
      return {
        success: true,
        connection: { baseURL: 'https://openrouter.ai/api/v1' },
        routing: {
          strategy: draft.routingStrategy,
          primaryConnectionProfileId: draft.primaryConnectionProfileId,
          primaryModel: draft.primaryModel,
        },
      }
    },
    cycleRoutingMode: async () => { calls.push(['cycle-routing']); return undefined },
    restoreFocus: async () => {},
    removeFocus: async () => {},
  }
  const currentTheme = ref('light')
  const context = vm.createContext({
    defineStore, reactive, ref, computed, watch, URL, api, useUIStore: () => ui, currentTheme,
    setTheme: value => { currentTheme.value = value },
    navigator: { platform: 'Win32', userAgent: '' },
    window: { addEventListener() {} },
    document: { documentElement: { style: { setProperty() {} }, getAttribute: () => 'light' } },
    getComputedStyle: () => ({ getPropertyValue: () => '' }),
    requestAnimationFrame: fn => fn(),
    structuredClone,
    console: { error() {} },
  })
  vm.runInContext(storeSource + '\nglobalThis.store = useSettingsStore()', context)
  return { store: context.store, calls }
}

// 1. Store 加载、保存编排字段、事件同步与删除联动清理
const h = setup()
await h.store.loadSettings()
await h.store.openSettings()
assert.equal(h.store.settings.routingStrategy, 'hedged')
assert.equal(h.store.tempSettings.secondaryConnectionProfileId, profiles[1].id)
assert.equal(h.store.tempSettings.fallbackConnectionProfileId, profiles[2].id)
assert.equal(h.store.tempSettings.hedgeDelayMs, 2500)
assert.equal(h.store.tempSettings.firstTokenTimeoutMs, 12000)
assert.equal(h.store.routingStrategyLabel, '智能对冲')
assert.equal(h.store.cycleRoutingShortcut, 'Ctrl+Shift+M')
assert.ok(h.store.shortcutActions.some(item => item.action === 'cycle_routing_mode' && item.default === 'Ctrl+Shift+M'))

h.store.tempSettings.routingStrategy = 'race'
h.store.tempSettings.hedgeDelayMs = 4000
h.store.tempSettings.firstTokenTimeoutMs = 18000
assert.equal(await h.store.saveSettings({ close: false }), true)
const saved = h.calls.find(c => c[0] === 'full-save')[1]
assert.equal(saved.routingStrategy, 'race')
assert.equal(saved.secondaryConnectionProfileId, profiles[1].id)
assert.equal(saved.fallbackConnectionProfileId, profiles[2].id)
assert.equal(saved.hedgeDelayMs, 4000)
assert.equal(saved.firstTokenTimeoutMs, 18000)

// 实时轮换事件同步
h.store.applyRoutingModeEvent({ strategy: 'fallback', label: '主备回退' })
assert.equal(h.store.settings.routingStrategy, 'fallback')
assert.equal(h.store.tempSettings.routingStrategy, 'fallback')
assert.equal(h.store.routingStrategyLabel, '主备回退')

// 点击轮换调用后端 bridge
assert.equal(await h.store.cycleRoutingMode(), true)
assert.ok(h.calls.some(c => c[0] === 'cycle-routing'))

// 同接口选不同模型：主路 OpenRouter/gpt-5.4 + 辅路 OpenRouter/claude-3.7
h.store.selectPrimaryProfileForOrchestration(profiles[0].id)
assert.equal(h.store.tempSettings.primaryModel, 'gpt-5.4')
h.store.selectSecondaryProfileForOrchestration(profiles[0].id)
assert.equal(h.store.tempSettings.secondaryModel, 'claude-3.7', 'same-API secondary must prefer a distinct model')
assert.equal(await h.store.saveOrchestrationSettings(), true)
const orchCall = h.calls.find(c => c[0] === 'save-orchestration')[1]
assert.equal(orchCall.primaryConnectionProfileId, profiles[0].id)
assert.equal(orchCall.primaryModel, 'gpt-5.4')
assert.equal(orchCall.secondaryConnectionProfileId, profiles[0].id)
assert.equal(orchCall.secondaryModel, 'claude-3.7')

// 独立多模型勾选与增删
h.store.addConnectionProfileModel('gpt-5.4-mini')
assert.ok(h.store.connectionProfileModels.includes('gpt-5.4-mini'))
h.store.removeConnectionProfileModel('gpt-5.4-mini')
assert.equal(h.store.connectionProfileModels.includes('gpt-5.4-mini'), false)

// 删除被辅模型引用的连接后自动清空引用与模型名
h.store.selectSecondaryProfileForOrchestration(profiles[1].id)
assert.equal(await h.store.saveOrchestrationSettings(), true)
h.store.requestDeleteConnectionProfile(profiles[1].id)
assert.equal(await h.store.confirmDeleteConnectionProfile(), true)
assert.equal(h.store.settings.secondaryConnectionProfileId, '')
assert.equal(h.store.tempSettings.secondaryConnectionProfileId, '')
assert.equal(h.store.tempSettings.secondaryModel, '')
assert.equal(h.store.settings.fallbackConnectionProfileId, profiles[2].id)

// 新建供应商选择厂商预设时自动填充厂商名，防止沿用旧连接名称误覆盖
h.store.beginNewConnectionProfile()
h.store.applyConnectionPreset({ id: 'deepseek', label: 'DeepSeek', category: 'model', baseURL: 'https://api.deepseek.com/v1', apiProtocol: 'openai_chat', endpointPath: '/chat/completions' })
assert.equal(h.store.selectedConnectionProfileID, '')
assert.equal(h.store.connectionProfileName, 'DeepSeek')
assert.equal(h.store.tempSettings.baseURL, 'https://api.deepseek.com/v1')

// 2. 前端双子界面、CC-Switch 三步流程与模式编排结构契约
const modal = fs.readFileSync(new URL('./src/components/SettingsModal.vue', import.meta.url), 'utf8')
assert.ok(modal.includes('创建 API'), 'SettingsModal must include 创建 API sub-view')
assert.ok(modal.includes('模式编排'), 'SettingsModal must include 模式编排 sub-view')
assert.ok(modal.includes('<ApiVendorPicker'), 'SettingsModal must mount CC-Switch vendor picker')
assert.ok(modal.includes('<ModelRoutingPanel'), 'SettingsModal must mount ModelRoutingPanel')
assert.ok(modal.includes('获取模型列表'), '创建 API form must expose 获取模型列表 button')
assert.ok(modal.includes('+ 手动添加'), '创建 API form must expose + 手动添加 button')
assert.ok(modal.includes('已加入该 API 的模型'), '创建 API sub-view must support multi-model warehouse list')

const picker = fs.readFileSync(new URL('./src/components/ApiVendorPicker.vue', import.meta.url), 'utf8')
for (const text of ['添加供应商', '搜索名称或网址', '自定义']) {
  assert.ok(picker.includes(text), `ApiVendorPicker must include ${text}`)
}

const panel = fs.readFileSync(new URL('./src/components/ModelRoutingPanel.vue', import.meta.url), 'utf8')
for (const text of ['主模型', '辅模型', '备用模型', '四种模式控制', '快捷键轮换四种模式', '立即轮换', '保存模式编排', '同接口多模型并行']) {
  assert.ok(panel.includes(text), `ModelRoutingPanel must include ${text}`)
}

const appVue = fs.readFileSync(new URL('./src/App.vue', import.meta.url), 'utf8')
assert.ok(appVue.includes("on('routing-mode-changed'"), 'App.vue must listen for routing-mode-changed')

const topBar = fs.readFileSync(new URL('./src/components/TopBar.vue', import.meta.url), 'utf8')
assert.ok(topBar.includes('routing-mode-pill'), 'TopBar must show routing mode pill')
assert.ok(topBar.includes('settingsStore.cycleRoutingMode'), 'TopBar pill must allow quick mode cycling')

await nextTick()
console.log('Model routing regression tests passed')
