import * as AppBindings from '../../wailsjs/go/app/App'
import { withModelBridgeTimeout } from './modelBridgeTimeout'
import {
  CancelRunningTask,
  GetQuestionBankStatus,
  SelectQuestionBankOutput,
  ListQuestionBankSessions,
  OpenQuestionBankSession,
  SaveQuestionBankSession,
  CancelQuestionBankOrganizing,
  CheckScreenCapturePermission,
  ClearResume,
  GetDomainCategories,
  GetInitStatus,
  GetMobileOutputInfo,
  GetScreenshotPreview,
  GetSettings,
  MoveWindow,
  OpenScreenCaptureSettings,
  ParseResume,
  RemoveFocus,
  RequestScreenCapturePermission,
  RestoreFocus,
  SaveImageToFile,
  ScrollContent,
  SelectResume,
  SetWindowAlwaysOnTop,
  StartRecordingKey,
  StopRecordingKey,
  ToggleClickThrough,
  ToggleVisibility,
  TriggerSolve,
  TriggerScreenshot,
  TriggerSend,
  RemoveScreenshot,
  ClearScreenshots,
  UpdateSettings,
} from '../../wailsjs/go/app/App'

import { Quit } from '../../wailsjs/runtime/runtime'

// 新接口与生成代码可能分批更新：优先使用 binding，缺失时回退到 Wails bridge。
function callApp(method, ...args) {
  const binding = AppBindings[method]
  if (typeof binding === 'function') return binding(...args)

  const bridgeMethod = globalThis.window?.go?.app?.App?.[method]
  if (typeof bridgeMethod === 'function') return bridgeMethod(...args)
  return Promise.reject(new Error(`Wails API ${method} 尚未生成`))
}

export const api = {
  getQuestionBankPreferences: () => callApp('GetQuestionBankPreferences'),
  updateQuestionBankPreferences: (preferences) => callApp('UpdateQuestionBankPreferences', preferences),
  getQuestionBankStatus: () => GetQuestionBankStatus(),
  selectQuestionBankOutput: () => SelectQuestionBankOutput(),
  splitQuestionBankSegment: () => callApp('SplitQuestionBankSegment'),
  discardQuestionBankSegment: (confirmed) => callApp('DiscardQuestionBankSegment', confirmed),
  startNextExam: (confirmed) => callApp('StartNextExam', confirmed),
  startNextExamWithMeta: (confirmed, meta) => callApp('StartNextExamWithMeta', confirmed, meta),
  exportCurrentQuestionBankSegment: () => callApp('ExportCurrentQuestionBankSegment'),
  exportQuestionBankSession: (id) => callApp('ExportQuestionBankSession', id),
  getQuestionBankExportDraft: (id) => callApp('GetQuestionBankExportDraft', id),
  selectQuestionBankExportDirectory: (current) => callApp('SelectQuestionBankExportDirectory', current),
  prepareQuestionBankSegment: (id) => callApp('PrepareQuestionBankSegment', id),
  retryFailedQuestionBankRecords: (sessionID) => callApp('RetryFailedQuestionBankRecords', sessionID),
  runQuestionBankOrganize: (request) => callApp('RunQuestionBankOrganize', request),
  exportQuestionBankSegment: (request) => callApp('ExportQuestionBankSegment', request),
  listRecentQuestionBankSessions: () => callApp('ListRecentQuestionBankSessions'),
  getQuestionBankSessionDetail: (id) => callApp('GetQuestionBankSessionDetail', id),
  getQuestionBankRecordImage: (sessionId, recordId, index) => callApp('GetQuestionBankRecordImage', sessionId, recordId, index),
  continueQuestionBankSession: (id) => callApp('ContinueQuestionBankSession', id),
  renameQuestionBankSession: (id, name) => callApp('RenameQuestionBankSession', id, name),
  updateQuestionBankSessionInfo: (id, meta) => callApp('UpdateQuestionBankSessionInfo', id, meta),
  deleteQuestionBankSession: (id, confirmed) => callApp('DeleteQuestionBankSession', id, confirmed),
  deleteQuestionBankRecord: (sessionId, recordId, confirmed) => callApp('DeleteQuestionBankRecord', sessionId, recordId, confirmed),
  openQuestionBankExportDirectory: (dir) => callApp('OpenQuestionBankExportDirectory', dir),
  listQuestionBankSessions: () => ListQuestionBankSessions(),
  openQuestionBankSession: (id) => OpenQuestionBankSession(id),
  saveQuestionBankSession: () => SaveQuestionBankSession(),
  cancelQuestionBankOrganizing: () => CancelQuestionBankOrganizing(),
  getSettings: () => GetSettings(),
  syncSettings: (json) => UpdateSettings(json),
  updateSettings: (json) => UpdateSettings(json),

  listModelsForDraft: (connection) => withModelBridgeTimeout(callApp('ListModelsForDraft', connection), 'catalog'),
  probeModelConnection: (request) => withModelBridgeTimeout(callApp('ProbeModelConnection', request), 'probe'),
  listConnectionProfiles: () => callApp('ListConnectionProfiles'),
  getConnectionProfile: (id) => callApp('GetConnectionProfile', id),
  saveConnectionSettings: (connection) => callApp('SaveConnectionSettings', connection),
  deleteConnectionProfile: (id) => callApp('DeleteConnectionProfile', id),
  saveOrchestrationSettings: (orchestration) => callApp('SaveOrchestrationSettings', orchestration),
  cycleRoutingMode: () => callApp('CycleRoutingMode'),
  setRoutingMode: (strategy) => callApp('SetRoutingMode', strategy),
  // 旧 binding 保留给旧前端或回滚版本；新设置页只调用结构化接口。
  getModels: (apiKey, baseURL) => callApp('GetModelsForConnection', apiKey, baseURL),
  testConnection: (apiKey, baseURL, model) => callApp('TestConnectionForConnection', apiKey, baseURL, model),

  triggerSolve: () => TriggerSolve(),
  triggerScreenshot: () => TriggerScreenshot(),
  triggerSend: () => TriggerSend(),
  checkForUpdate: () => callApp('CheckForUpdate'),
  openUpdateURL: (url) => callApp('OpenUpdateURL', url),
  triggerQuickSend: () => callApp('TriggerQuickSend'),
  retrySolve: (sessionId, recordId) => callApp('RetrySolve', sessionId, recordId),
  cancelSolve: () => callApp('CancelSolve'),
  confirmSolveWithoutResume: () => callApp('ConfirmSolveWithoutResume'),
  removeScreenshot: (index) => RemoveScreenshot(index),
  clearScreenshots: () => ClearScreenshots(),
  cancelTask: () => CancelRunningTask(),

  startRecordingKey: (action) => StartRecordingKey(action),
  stopRecordingKey: () => StopRecordingKey(),

  selectResume: () => SelectResume(),
  clearResume: () => ClearResume(),
  parseResume: () => ParseResume(),

  restoreFocus: () => RestoreFocus(),
  removeFocus: () => RemoveFocus(),
  moveWindow: (x, y) => MoveWindow(x, y),
  scrollContent: (dir) => ScrollContent(dir),
  setAlwaysOnTop: (v) => SetWindowAlwaysOnTop(v),
  toggleVisibility: () => ToggleVisibility(),
  toggleClickThrough: () => ToggleClickThrough(),
  quit: () => Quit(),

  getInitStatus: () => GetInitStatus(),
  getDomainCategories: () => GetDomainCategories(),
  getMobileOutputInfo: () => GetMobileOutputInfo(),
  retryMobileOutput: () => callApp('RetryMobileOutput'),
  clearMobileDisplay: (confirmed) => callApp('ClearMobileDisplay', confirmed),
  resetMobileOutputLink: (confirmed) => callApp('ResetMobileOutputLink', confirmed),
  setMobileStableLink: (enabled, confirmed) => callApp('SetMobileStableLink', enabled, confirmed),

  getScreenshotPreview: (q, s, g, n, m) => GetScreenshotPreview(q, s, g, n, m),
  checkScreenCapturePermission: () => CheckScreenCapturePermission(),
  requestScreenCapturePermission: () => RequestScreenCapturePermission(),
  openScreenCaptureSettings: () => OpenScreenCaptureSettings(),

  saveImageToFile: (b64) => SaveImageToFile(b64),
}
