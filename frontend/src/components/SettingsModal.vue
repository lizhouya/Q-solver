<template>
  <div v-if="ui.showSettings" class="modal" id="settings-modal" style="display: flex">
    <div class="modal-content">
      <div class="modal-warning-banner">
        <Icon name="alert-triangle" :size="13" class="banner-icon" />
        <span>当前窗口已获得焦点，关闭设置后将自动恢复低打扰模式</span>
      </div>

      <div class="modal-header">
        <div class="tabs">
          <button type="button" class="tab" :class="{ active: ui.activeTab === 'general' }" @click="ui.activeTab = 'general'">常规</button>
          <button type="button" class="tab" :class="{ active: ui.activeTab === 'api' }" @click="ui.activeTab = 'api'">模型与 API</button>
          <button type="button" class="tab" :class="{ active: ui.activeTab === 'scene' }" @click="ui.activeTab = 'scene'">场景</button>
          <button type="button" class="tab" :class="{ active: ui.activeTab === 'screenshot' }" @click="ui.activeTab = 'screenshot'">截图</button>
          <button type="button" class="tab" :class="{ active: ui.activeTab === 'output' }" @click="ui.activeTab = 'output'">显示</button>
          <button type="button" class="tab" :class="{ active: ui.activeTab === 'questionbank' }" @click="ui.activeTab = 'questionbank'">题库</button>
          <button type="button" class="tab" :class="{ active: ui.activeTab === 'rag' }" @click="ui.activeTab = 'rag'">知识库</button>
          <button type="button" class="tab" :class="{ active: ui.activeTab === 'resume' }" @click="ui.activeTab = 'resume'">简历</button>
        </div>
        <button class="close-btn" @click="settingsStore.closeSettings">
          <Icon name="x" :size="16" />
        </button>
      </div>

      <div class="modal-body">
        <div v-show="ui.activeTab === 'general'" class="tab-pane">
          <div class="form-group">
            <label>快捷键配置 {{ settingsStore.isMacOS ? '(macOS 使用固定快捷键)' : '(点击录制)' }}</label>
            <div class="shortcut-list">
              <div class="shortcut-item" v-for="key in settingsStore.shortcutActions" :key="key.action">
                <span>{{ key.label }}</span>
                <button
                  class="btn-record"
                  :class="{ recording: settingsStore.recordingAction === key.action, disabled: settingsStore.isMacOS }"
                  @click="!settingsStore.isMacOS && settingsStore.recordKey(key.action)"
                >
                  {{ settingsStore.shortcutDisplayName(key) }}
                </button>
              </div>
            </div>
          </div>

          <div class="form-group">
            <label for="opacity-slider">窗口透明度 <span>{{ Math.round(settingsStore.tempSettings.transparency * 100) }}%</span></label>
            <input
              id="opacity-slider"
              v-model.number="settingsStore.tempSettings.transparency"
              type="range"
              min="0.0"
              max="1.0"
              step="0.05"
            />
          </div>
        </div>

        <div v-show="ui.activeTab === 'screenshot'" class="tab-pane">
          <ScreenshotSettings v-model="screenshotConfig" />
        </div>

        <div v-show="ui.activeTab === 'output'" class="tab-pane">
          <div class="form-group">
            <label>输出模式（谁看解题结果）</label>
            <div class="output-mode-grid">
              <label class="mode-option" :class="{ active: settingsStore.tempSettings.outputMode === 'desktop' }">
                <input type="radio" value="desktop" v-model="settingsStore.tempSettings.outputMode" />
                <span class="mode-title">💻 desktop</span>
                <span class="mode-desc">仅电脑端显示</span>
              </label>
              <label class="mode-option" :class="{ active: settingsStore.tempSettings.outputMode === 'mobile' }">
                <input type="radio" value="mobile" v-model="settingsStore.tempSettings.outputMode" />
                <span class="mode-title">📱 mobile</span>
                <span class="mode-desc">仅手机显示，电脑端隐藏答案</span>
              </label>
              <label class="mode-option" :class="{ active: settingsStore.tempSettings.outputMode === 'dual' }">
                <input type="radio" value="dual" v-model="settingsStore.tempSettings.outputMode" />
                <span class="mode-title">🖥️📱 dual</span>
                <span class="mode-desc">电脑和手机同时显示</span>
              </label>
            </div>
            <p class="hint-text">mobile 模式下，解题答案只推送到同一局域网内的手机浏览器，电脑不会渲染。</p>
            <p class="hint-text output-mode-state">当前生效：<b>{{ settingsStore.settings.outputMode }}</b></p>
            <p v-if="mobileModeDirty" class="hint-text warning-hint">本次选择 <b>{{ settingsStore.tempSettings.outputMode }}</b> 尚未保存；保存后才改变答案与滚动路由。</p>
          </div>

          <div class="form-group">
            <label>同步端连接</label>
            <div v-if="mobile.loading" class="empty-hint">连接信息加载中…</div>
            <div v-else-if="mobile.readError" class="mobile-unavailable">
              <p class="hint-text warning-hint">⚠️ 无法读取 Mobile 服务状态。这不代表端口冲突，可重新读取。</p>
              <button class="btn-secondary mobile-retry" :disabled="mobile.busy" @click="mobile.refresh">重新读取</button>
            </div>
            <div v-else-if="!mobile.info.available" class="mobile-unavailable">
              <p class="hint-text">⚠️ {{ mobileStatusMessage }}</p>
              <button v-if="mobile.info.retryable" class="btn-secondary mobile-retry" :disabled="mobile.busy" @click="mobile.retry">{{ mobile.mutating ? '重试中…' : '重试 Mobile 服务' }}</button>
            </div>
            <div v-else class="mobile-info">
              <div class="mobile-url-row">
                <input readonly :value="mobile.info.url" class="mobile-url" @click="$event.target.select()" />
                <button class="btn-copy" :disabled="mobile.busy" @click="copyMobileUrl">复制</button>
              </div>
              <ol class="mobile-steps">
                <li>在能访问本机地址的设备浏览器中打开上方链接</li>
                <li>等待解题后实时查看答案与分析</li>
                <li>网络 IP 变化时，Token 固定也可能导致完整 URL 变化</li>
              </ol>
              <p class="hint-text">此 HTTP 链接包含访问凭据；可达网络中的链接持有者可以查看同步内容。当前端口 <b>{{ mobile.info.port }}</b>。</p>
            </div>

            <div v-if="!mobile.loading && !mobile.readError" class="mobile-management">
              <div class="mobile-management-row">
                <div>
                  <strong>{{ mobile.info.stableLinkEnabled ? '固定链接已开启' : '固定链接已关闭' }}</strong>
                  <p>{{ mobile.info.stableLinkEnabled ? '完整重启后复用 Token；网络 IP 仍可能变化。' : '每次完整启动生成新临时 Token；同进程重试保持不变。' }}</p>
                </div>
                <button class="btn-secondary" :disabled="mobile.busy || !mobile.info.canResetLink" @click="mobile.requestStableMode(!mobile.info.stableLinkEnabled)">
                  {{ mobile.info.stableLinkEnabled ? '关闭固定链接' : '启用固定链接' }}
                </button>
              </div>
              <div class="mobile-action-row">
                <button class="btn-secondary" :disabled="mobile.busy || !mobile.info.canClear" @click="mobile.requestClear">清空同步端显示</button>
                <button class="btn-secondary danger-action" :disabled="mobile.busy || !mobile.info.canResetLink" @click="mobile.requestReset">重置同步链接</button>
              </div>
              <p class="hint-text">清屏不删除桌面答案、题库、截图、导出文件或模型上下文；重置链接会让旧链接和旧连接失效。</p>
            </div>
          </div>
        </div>

        <div v-show="ui.activeTab === 'questionbank'" class="tab-pane questionbank-tab">
          <div class="form-group">
            <label>默认题库目录</label>
            <div class="questionbank-path-row">
              <code class="questionbank-path">{{ questionBank.tempPreferences.archiveDir || '尚未选择' }}</code>
              <button
                class="btn-secondary"
                :disabled="questionBank.preferenceWorking || savingAll"
                @click="questionBank.selectOutput"
              >选择目录</button>
            </div>
            <p class="hint-text">每次打开导出窗口时默认使用这里；可在窗口中临时修改，且不会写回长期偏好。请选择已存在、可写且位于源码仓库外的目录。</p>
          </div>

          <div class="form-group questionbank-organize-card">
            <label class="questionbank-switch">
              <input
                v-model="questionBank.tempPreferences.autoOrganize"
                type="checkbox"
                :disabled="questionBank.preferenceWorking || savingAll"
              />
              <span>
                <strong>默认启用模型整理</strong>
                <small>仅作为导出窗口的默认值；每次都可以单独开关。</small>
              </span>
            </label>
            <div class="questionbank-data-notice" :class="{ enabled: questionBank.tempPreferences.autoOrganize }">
              <Icon name="alert-triangle" :size="15" />
              <p>
                只有在导出窗口中保持开启并确认提交后，才会把该分段的截图和原答案发送给已配置的模型服务商，可能产生额外调用费用；打开或取消窗口不会上传内容，也不会携带简历或其他历史会话。
                当前模型：<strong>{{ settingsStore.tempSettings.model || '未配置' }}</strong>
              </p>
            </div>
          </div>

          <p v-if="questionBank.error" class="questionbank-error" role="alert">{{ questionBank.error }}</p>
          <p v-else-if="questionBank.preferencesDirty" class="hint-text" role="status">题库偏好尚未保存；点击下方“保存”后与其他设置一起提交。</p>
        </div>

        <div v-show="ui.activeTab === 'rag'" class="tab-pane">
          <RagSettingsPanel />
        </div>

        <div v-if="ui.activeTab === 'resume'" class="tab-pane">
          <ResumeImport
            :resumePath="settingsStore.tempSettings.resumePath"
            :rawContent="settingsStore.resumeRawContent"
            :isParsing="settingsStore.isResumeParsing"
            @update:rawContent="val => settingsStore.resumeRawContent = val"
            @select-resume="settingsStore.selectResume"
            @clear-resume="settingsStore.clearResume"
            @parse-resume="settingsStore.parseResume"
          />
        </div>

        <div
          v-show="ui.activeTab === 'api'"
          class="tab-pane api-tab-pane"
          :class="{ 'model-dropdown-open': modelDropdownOpen }"
        >
          <div class="api-subtabs" role="tablist" aria-label="模型与 API 子界面">
            <button
              type="button"
              role="tab"
              class="api-subtab"
              :class="{ active: apiSubTab === 'create' }"
              :aria-selected="apiSubTab === 'create'"
              @click="switchApiSubTab('create')"
            >
              <span class="api-subtab-title">创建 API</span>
              <span class="api-subtab-desc">地址 · 密钥 · 导入模型 · 保存</span>
            </button>
            <button
              type="button"
              role="tab"
              class="api-subtab"
              :class="{ active: apiSubTab === 'orchestrate' }"
              :aria-selected="apiSubTab === 'orchestrate'"
              @click="switchApiSubTab('orchestrate')"
            >
              <span class="api-subtab-title">模式编排</span>
              <span class="api-subtab-desc">主辅双路 + 备用 · {{ draftRoutingLabel }}</span>
            </button>
          </div>

          <div v-show="apiSubTab === 'create'" class="api-subview">
            <!-- 视图 1：已保存 API 列表（默认入口） -->
            <ConnectionProfileManager
              v-show="apiView === 'list'"
              :profiles="settingsStore.connectionProfiles"
              :selected-id="settingsStore.selectedConnectionProfileID"
              :active-id="settingsStore.activeConnectionProfileID"
              :primary-id="settingsStore.primaryConnectionProfileID"
              :secondary-id="settingsStore.tempSettings.secondaryConnectionProfileId"
              :fallback-id="settingsStore.tempSettings.fallbackConnectionProfileId"
              :loading="settingsStore.connectionProfileLoading"
              :loaded="settingsStore.connectionProfileLoaded"
              :pending-delete-id="settingsStore.pendingDeleteProfileID"
              @edit="editExistingApi"
              @new="startAddVendor"
              @request-delete="settingsStore.requestDeleteConnectionProfile"
              @cancel-delete="settingsStore.cancelDeleteConnectionProfile"
              @confirm-delete="settingsStore.confirmDeleteConnectionProfile"
              @go-orchestrate="switchApiSubTab('orchestrate')"
            />

            <!-- 视图 2：搜索/分类选择供应商（CC-Switch 风格） -->
            <ApiVendorPicker
              v-if="apiView === 'pick-vendor'"
              @back="backFromVendorPicker"
              @select="selectVendorForForm"
            />

            <!-- 视图 3：单供应商配置表单（填 Key + 获取/添加模型 + 底部取消/添加） -->
            <div v-show="apiView === 'form'" class="supplier-form-flow">
              <div class="supplier-form-topbar">
                <button type="button" class="back-btn" @click="cancelSupplierForm">‹ 返回</button>
                <h3>{{ apiFormMode === 'edit' ? '编辑供应商' : '添加供应商' }}</h3>
              </div>

              <ProviderSelect
                :provider-id="settingsStore.connectionProfileProviderID"
                :profile-name="settingsStore.connectionProfileName"
                :automatic-name-preview="settingsStore.automaticConnectionProfileName"
                v-model:apiKey="settingsStore.tempSettings.apiKey"
                v-model:baseURL="settingsStore.tempSettings.baseURL"
                v-model:apiProtocol="settingsStore.tempSettings.apiProtocol"
                v-model:endpointPath="settingsStore.tempSettings.endpointPath"
                v-model:responseFormat="settingsStore.tempSettings.responseFormat"
                v-model:extraHeadersText="settingsStore.extraHeadersText"
                v-model:requestTemplate="settingsStore.tempSettings.requestTemplate"
                v-model:responseJSONPointer="settingsStore.tempSettings.responseJSONPointer"
                v-model:authHeader="settingsStore.tempSettings.authHeader"
                v-model:authPrefix="settingsStore.tempSettings.authPrefix"
                :default-custom-template="settingsStore.defaultCustomTemplate()"
                @change-vendor="openVendorSwitcher"
                @update:profileName="settingsStore.connectionProfileName = $event"
                @select-preset="settingsStore.applyConnectionPreset"
              />

              <p v-if="settingsStore.legacyMigrationNotice" class="hint-text warning-hint">{{ settingsStore.legacyMigrationNotice }}</p>

              <section class="connection-workspace">
                <div class="form-group model-select-group">
                  <div class="model-header">
                    <label>模型配置（{{ settingsStore.connectionProfileModels.length }}）</label>
                    <div class="model-config-btns">
                      <button
                        type="button"
                        class="btn-inline-action"
                        :disabled="settingsStore.connectionProfileLoading || !settingsStore.connectionProfileLoaded || !settingsStore.canRefreshModelCatalog || ui.isLoadingModels || !settingsStore.tempSettings.baseURL"
                        @click="settingsStore.refreshModels"
                      >{{ ui.isLoadingModels ? '获取中…' : '↓ 获取模型列表' }}</button>
                      <button
                        type="button"
                        class="btn-inline-action"
                        @click="openManualModelBox"
                      >+ 手动添加</button>
                    </div>
                  </div>
                  <span class="catalog-state">{{ ui.modelCatalog.message || '点「获取模型列表」自动拉取，或点「+ 手动添加」填写模型 ID' }}</span>

                  <div v-if="currentVendorRecommendedModels.length > 0" class="recommended-models-row">
                    <span class="rec-label">快捷推荐：</span>
                    <button
                      v-for="m in currentVendorRecommendedModels"
                      :key="m"
                      type="button"
                      class="rec-chip"
                      :class="{ added: settingsStore.connectionProfileModels.includes(m) }"
                      @click="settingsStore.toggleConnectionProfileModel(m)"
                    >{{ settingsStore.connectionProfileModels.includes(m) ? '✓ ' : '+ ' }}{{ m }}</button>
                  </div>

                  <div v-if="ui.availableModels.length > 0" class="import-catalog-picker">
                    <div class="import-picker-toolbar">
                      <input
                        v-model="catalogFilter"
                        type="text"
                        class="import-filter-input"
                        placeholder="筛选接口返回的模型…"
                      />
                      <button type="button" class="mini-link" @click="selectAllFilteredModels">全选筛选结果</button>
                    </div>
                    <div class="import-picker-list">
                      <label
                        v-for="item in filteredCatalogModels"
                        :key="item"
                        class="import-model-option"
                        :class="{ checked: settingsStore.connectionProfileModels.includes(item) }"
                      >
                        <input
                          type="checkbox"
                          :checked="settingsStore.connectionProfileModels.includes(item)"
                          @change="settingsStore.toggleConnectionProfileModel(item)"
                        />
                        <span class="mono">{{ item }}</span>
                      </label>
                    </div>
                  </div>

                  <div v-show="showManualModelInput || settingsStore.connectionProfileModels.length === 0" class="manual-model-row">
                    <ModelSelect
                      v-model="settingsStore.tempSettings.model"
                      :models="ui.availableModels"
                      :loading="ui.isLoadingModels"
                      :active="ui.showSettings && ui.activeTab === 'api'"
                      @open-change="modelDropdownOpen = $event"
                    />
                    <button
                      type="button"
                      class="btn-secondary add-model-btn"
                      :disabled="!settingsStore.tempSettings.model || !settingsStore.tempSettings.model.trim()"
                      @click="addCurrentManualModel"
                    >+ 加入</button>
                  </div>

                  <div class="saved-models-box">
                    <div class="saved-models-head">
                      <span class="saved-models-label">已加入该 API 的模型（{{ settingsStore.connectionProfileModels.length }}）</span>
                      <button
                        v-if="settingsStore.connectionProfileModels.length > 0"
                        type="button"
                        class="mini-link"
                        @click="settingsStore.setConnectionProfileModels([])"
                      >清空</button>
                    </div>
                    <div v-if="settingsStore.connectionProfileModels.length > 0" class="model-table-list">
                      <div
                        v-for="modelName in settingsStore.connectionProfileModels"
                        :key="modelName"
                        class="model-table-row"
                        :class="{ active: settingsStore.tempSettings.model === modelName }"
                      >
                        <span class="model-row-id mono" @click="settingsStore.tempSettings.model = modelName">{{ modelName }}</span>
                        <div class="model-row-ops">
                          <span v-if="settingsStore.tempSettings.model === modelName" class="default-tag">默认 / 测试</span>
                          <button
                            v-else
                            type="button"
                            class="mini-link"
                            @click="settingsStore.tempSettings.model = modelName"
                          >设为测试</button>
                          <button
                            type="button"
                            class="chip-remove"
                            aria-label="移除模型"
                            @click="settingsStore.removeConnectionProfileModel(modelName)"
                          >×</button>
                        </div>
                      </div>
                    </div>
                    <p v-else class="saved-models-empty">尚未添加模型；点击上方「↓ 获取模型列表」勾选，或在输入框填好模型名点「+ 加入」。</p>
                  </div>
                </div>

                <p v-if="settingsStore.connectionValidationError" class="hint-text warning-hint" role="alert">{{ settingsStore.connectionValidationError }}</p>
                <p class="probe-cost-notice">获取模型列表只读取目录；测试连接会调用一次模型，可能产生少量费用。</p>

                <div class="connection-actions">
                  <button
                    class="btn-primary connection-save-action"
                    :disabled="settingsStore.connectionSaveLoading || settingsStore.connectionProfileLoading || !settingsStore.connectionProfileLoaded || !settingsStore.settingsLoaded || !settingsStore.tempSettings.baseURL || (!settingsStore.tempSettings.model && settingsStore.connectionProfileModels.length === 0)"
                    @click="submitSupplierForm"
                  >{{ settingsStore.connectionSaveLoading ? '保存中…' : (apiFormMode === 'edit' ? '保存修改（入库）' : '添加供应商（保存 API 设置）') }}</button>
                  <button
                    class="btn-secondary"
                    :disabled="settingsStore.connectionProfileLoading || !settingsStore.connectionProfileLoaded || ui.textProbeLoading || !settingsStore.tempSettings.baseURL || !settingsStore.tempSettings.model"
                    @click="settingsStore.testTextConnection"
                  >{{ ui.textProbeLoading ? '测试中…' : '测试 API 连接' }}</button>
                  <button
                    type="button"
                    class="btn-secondary"
                    @click="cancelSupplierForm"
                  >取消</button>
                </div>
                <p v-if="!settingsStore.canRefreshModelCatalog" class="hint-text">自定义模板模式请手动填写模型</p>
                <p :class="probeOutcomeClass(ui.probeStatus.text)">{{ probeStatusText(ui.probeStatus.text, '文字') }}</p>

                <details class="probe-advanced">
                  <summary>高级验证</summary>
                  <div class="probe-card">
                    <div class="probe-card-header">
                      <div>
                        <strong>图片实测</strong>
                        <p>发送一张本地生成的合成测试图，用于确认多模态链路。</p>
                      </div>
                      <button
                        class="btn-secondary"
                        :disabled="settingsStore.connectionProfileLoading || !settingsStore.connectionProfileLoaded || ui.visionProbeLoading || !settingsStore.tempSettings.model"
                        @click="settingsStore.testVisionConnection"
                      >{{ ui.visionProbeLoading ? '测试中…' : '开始图片实测' }}</button>
                    </div>
                    <p :class="probeOutcomeClass(ui.probeStatus.vision)">{{ probeStatusText(ui.probeStatus.vision, '图片') }}</p>
                  </div>
                </details>
              </section>
            </div>
          </div>

          <div v-show="apiSubTab === 'orchestrate'" class="api-subview">
            <ModelRoutingPanel
              :profiles="settingsStore.connectionProfiles"
              :primary-id="settingsStore.primaryConnectionProfileID"
              :primary-model="settingsStore.tempSettings.primaryModel"
              :secondary-id="settingsStore.tempSettings.secondaryConnectionProfileId"
              :secondary-model="settingsStore.tempSettings.secondaryModel"
              :fallback-id="settingsStore.tempSettings.fallbackConnectionProfileId"
              :fallback-model="settingsStore.tempSettings.fallbackModel"
              :strategy="settingsStore.tempSettings.routingStrategy"
              :hedge-delay-ms="settingsStore.tempSettings.hedgeDelayMs"
              :first-token-timeout-ms="settingsStore.tempSettings.firstTokenTimeoutMs"
              :mode-options="settingsStore.routingModeOptions"
              :cycle-shortcut="settingsStore.cycleRoutingShortcut"
              :loading="settingsStore.connectionProfileLoading"
              :saving="settingsStore.orchestrationSaveLoading"
              @select-primary-profile="settingsStore.selectPrimaryProfileForOrchestration"
              @select-secondary-profile="settingsStore.selectSecondaryProfileForOrchestration"
              @select-fallback-profile="settingsStore.selectFallbackProfileForOrchestration"
              @update:primary-model="settingsStore.tempSettings.primaryModel = $event"
              @update:secondary-model="settingsStore.tempSettings.secondaryModel = $event"
              @update:fallback-model="settingsStore.tempSettings.fallbackModel = $event"
              @update:strategy="settingsStore.tempSettings.routingStrategy = $event"
              @update:hedge-delay-ms="settingsStore.tempSettings.hedgeDelayMs = $event"
              @update:first-token-timeout-ms="settingsStore.tempSettings.firstTokenTimeoutMs = $event"
              @create-new-api="openCreateNewApi"
              @cycle-mode="settingsStore.cycleRoutingMode"
              @open-shortcuts="ui.activeTab = 'general'"
              @save-orchestration="settingsStore.saveOrchestrationSettings"
            />
          </div>
        </div>
        <div v-show="ui.activeTab === 'scene'" class="tab-pane scene-tab-pane">
            <div class="form-group domain-group">
              <DomainSelector v-model="settingsStore.tempSettings.domainId" :categories="settingsStore.domainCategories" />
            </div>
        </div>
      </div>

      <div v-if="settingsStore.settingsLoadError" class="form-group" role="alert">
        <p class="hint-text warning-hint">{{ settingsStore.settingsLoadError }}</p>
        <button class="btn-secondary" :disabled="settingsStore.settingsLoading" @click="settingsStore.loadSettings">重新读取配置</button>
      </div>
      <template v-if="showGlobalModalFooter">
        <div class="modal-footer">
          <button class="btn-primary" :disabled="savingAll || !settingsStore.settingsLoaded || settingsStore.settingsLoading || settingsStore.connectionProfileLoading || !settingsStore.connectionProfileLoaded" @click="saveAllSettings">{{ savingAll ? '保存中…' : '保存全部设置' }}</button>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useUIStore } from '../stores/ui'
import { useSettingsStore } from '../stores/settings'
import { useQuestionBankStore } from '../stores/questionbank'
import { useRAGStore } from '../stores/rag'
import { useMobileStore } from '../stores/mobile'
import ResumeImport from './ResumeImport.vue'
import RagSettingsPanel from './RagSettingsPanel.vue'
import ProviderSelect from './ProviderSelect.vue'
import ApiVendorPicker from './ApiVendorPicker.vue'
import ConnectionProfileManager from './ConnectionProfileManager.vue'
import ModelRoutingPanel from './ModelRoutingPanel.vue'
import ModelSelect from './ModelSelect.vue'
import DomainSelector from './DomainSelector.vue'
import ScreenshotSettings from './ScreenshotSettings.vue'
import Icon from './Icon.vue'
import { findApiProvider } from '../utils/api-providers'

const ui = useUIStore()
const settingsStore = useSettingsStore()
const questionBank = useQuestionBankStore()
const rag = useRAGStore()
const mobile = useMobileStore()
const savingAll = ref(false)
const modelDropdownOpen = ref(false)
const apiSubTab = ref('create')
const apiView = ref('list') // 'list' | 'pick-vendor' | 'form'
const apiFormMode = ref('add') // 'add' | 'edit'
const showManualModelInput = ref(false)
const catalogFilter = ref('')

const showGlobalModalFooter = computed(() => !(
  ui.activeTab === 'api' && apiSubTab.value === 'create' && apiView.value !== 'list'
))

const currentVendorRecommendedModels = computed(() => {
  const vendor = findApiProvider(settingsStore.connectionProfileProviderID)
  return Array.isArray(vendor?.recommendedModels) ? vendor.recommendedModels : []
})

const filteredCatalogModels = computed(() => {
  const q = catalogFilter.value.trim().toLowerCase()
  const list = Array.isArray(ui.availableModels) ? ui.availableModels : []
  if (!q) return list
  return list.filter(item => String(item).toLowerCase().includes(q))
})

function selectAllFilteredModels() {
  const merged = [...settingsStore.connectionProfileModels, ...filteredCatalogModels.value]
  settingsStore.setConnectionProfileModels(merged)
}

const draftRoutingLabel = computed(() => {
  const found = settingsStore.routingModeOptions.find(item => item.id === settingsStore.tempSettings.routingStrategy)
  return found ? found.label : '仅主模型'
})

function switchApiSubTab(tab) {
  apiSubTab.value = tab
  if (tab !== 'create') {
    modelDropdownOpen.value = false
  } else if (apiView.value !== 'list' && apiView.value !== 'pick-vendor' && apiView.value !== 'form') {
    apiView.value = 'list'
  }
}

function startAddVendor() {
  apiFormMode.value = 'add'
  apiView.value = 'pick-vendor'
  modelDropdownOpen.value = false
  catalogFilter.value = ''
}

function openCreateNewApi() {
  apiSubTab.value = 'create'
  startAddVendor()
}

function backFromVendorPicker() {
  if (apiFormMode.value === 'edit' && settingsStore.selectedConnectionProfileID) {
    apiView.value = 'form'
    return
  }
  apiView.value = 'list'
}

function selectVendorForForm(vendor) {
  if (apiFormMode.value === 'add') {
    settingsStore.beginNewConnectionProfile()
  }
  settingsStore.applyConnectionPreset(vendor)
  showManualModelInput.value = false
  catalogFilter.value = ''
  apiView.value = 'form'
}

function openVendorSwitcher() {
  apiView.value = 'pick-vendor'
  modelDropdownOpen.value = false
}

async function editExistingApi(id) {
  const ok = await settingsStore.selectConnectionProfile(id)
  if (!ok) return
  apiFormMode.value = 'edit'
  showManualModelInput.value = false
  catalogFilter.value = ''
  apiView.value = 'form'
}

function cancelSupplierForm() {
  modelDropdownOpen.value = false
  apiView.value = 'list'
}

function openManualModelBox() {
  showManualModelInput.value = true
}

function addCurrentManualModel() {
  if (settingsStore.addConnectionProfileModel(settingsStore.tempSettings.model)) {
    ui.showToast(`已加入模型 ${settingsStore.tempSettings.model}`, 'success')
  }
}

async function submitSupplierForm() {
  const saved = await settingsStore.saveConnectionSettings({ activate: false })
  if (saved) {
    modelDropdownOpen.value = false
    apiView.value = 'list'
  }
}

watch(() => ui.showSettings, (visible) => {
  if (!visible) {
    modelDropdownOpen.value = false
    return
  }
  apiView.value = 'list'
  showManualModelInput.value = false
  catalogFilter.value = ''
  questionBank.beginPreferenceEdit()
  rag.beginEdit()
  rag.refresh()
  mobile.refresh()
})

watch(() => ui.activeTab, (tab) => {
  if (tab !== 'api') modelDropdownOpen.value = false
  if (ui.showSettings && tab === 'output') mobile.refresh()
  if (ui.showSettings && tab === 'rag') rag.refresh()
})

function probeStatusText(result, label) {
  if (!result) return `${label}：未测试`
  if (result.outcome === 'passed') return `${label}：通过`
  if (result.outcome === 'inconclusive') return `${label}：不确定 — ${result.message || '无法确认结果'}`
  return `${label}：失败 — ${result.message || '请检查连接配置'}`
}

function probeOutcomeClass(result) {
  return ['probe-result', result?.outcome || 'untested']
}

async function saveAllSettings() {
  if (savingAll.value) return
  savingAll.value = true
  try {
    let preferencesSaved = true
    if (questionBank.preferencesDirty) {
      try { preferencesSaved = await questionBank.savePreferences() } catch (_) { preferencesSaved = false }
    }
    let ragSaved = true
    if (typeof rag !== 'undefined' && rag?.configDirty) {
      try { ragSaved = await rag.saveConfig({ silent: true }) } catch (_) { ragSaved = false }
    }
    const settingsSaved = await settingsStore.saveSettings({ close: false })
    if (!preferencesSaved || !ragSaved) {
      const failedParts = []
      if (!preferencesSaved) failedParts.push('题库偏好')
      if (!ragSaved) failedParts.push('知识库配置')
      ui.showToast(settingsSaved ? `常规设置已保存，但${failedParts.join('、')}保存失败，请检查对应标签页` : `常规设置与${failedParts.join('、')}均未保存，请分别检查`, 'warning')
    } else if (settingsSaved) {
      settingsStore.closeSettings()
    }
  } finally {
    savingAll.value = false
  }
}

// Mobile Output 连接信息：服务状态与尚未保存的 outputMode 草稿彼此独立。
const mobileModeDirty = computed(() => (
  settingsStore.tempSettings.outputMode !== settingsStore.settings.outputMode
))

const mobileStatusMessage = computed(() => {
  switch (mobile.info.status) {
    case 'mobile_state_unavailable':
      return 'Mobile 专用状态不可用；为避免覆盖固定链接，服务未启动。'
    case 'port_unavailable':
      return 'Mobile 服务端口当前不可用；答案与滚动会安全回退到电脑端。'
    case 'initialization_failed':
      return 'Mobile 服务初始化失败；桌面功能不受影响。'
    case 'stopped':
      return 'Mobile 服务已停止，请重启应用后再试。'
    case 'not_started':
      return 'Mobile 服务尚未启动；可尝试重新启动服务。'
    default:
      return 'Mobile 服务当前不可用；答案与滚动会安全回退到电脑端。'
  }
})

async function copyMobileUrl() {
  if (!mobile.info.url) return
  try {
    if (!navigator.clipboard?.writeText) throw new Error('clipboard unavailable')
    await navigator.clipboard.writeText(mobile.info.url)
    ui.showToast('连接地址已复制', 'success')
  } catch (_) {
    document.querySelector('.mobile-url')?.select()
    ui.showToast('复制失败，请手动复制已选中的连接地址', 'error')
  }
}

const screenshotConfig = computed({
  get: () => ({
    compressionQuality: settingsStore.tempSettings.compressionQuality,
    sharpening: settingsStore.tempSettings.sharpening,
    grayscale: settingsStore.tempSettings.grayscale,
    noCompression: settingsStore.tempSettings.noCompression,
    screenshotMode: settingsStore.tempSettings.screenshotMode,
  }),
  set: (val) => {
    settingsStore.tempSettings.compressionQuality = val.compressionQuality
    settingsStore.tempSettings.sharpening = val.sharpening
    settingsStore.tempSettings.grayscale = val.grayscale
    settingsStore.tempSettings.noCompression = val.noCompression
    settingsStore.tempSettings.screenshotMode = val.screenshotMode
  }
})
</script>

<style scoped>
.output-mode-state { margin-top: var(--sp-2); }
.mobile-retry { margin-top: var(--sp-2); }
.modal {
  position: fixed;
  inset: 0;
  z-index: 3000;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.55);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  pointer-events: auto;
}

.modal-content {
  container-type: inline-size;
  width: 720px;
  max-width: calc(100vw - 32px);
  height: 580px;
  max-height: 85vh;
  background: var(--surface-popover);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-xl);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  animation: modalIn 0.25s var(--ease-out);
}

@keyframes modalIn {
  from { opacity: 0; transform: scale(0.96) translateY(8px); }
  to { opacity: 1; transform: scale(1) translateY(0); }
}

.modal-warning-banner {
  background: var(--warning-bg);
  border: 1px solid var(--warning-border);
  border-radius: var(--radius-full);
  padding: 6px 16px;
  color: var(--color-warning);
  font-size: var(--text-xs);
  font-weight: var(--weight-medium);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--sp-1-5);
  margin: 12px auto 4px auto;
  width: fit-content;
}

.banner-icon { flex-shrink: 0; }

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
  padding: var(--sp-3) var(--sp-5);
  border-bottom: 1px solid var(--border-subtle);
}

.tabs {
  display: flex;
  flex: 1;
  flex-wrap: wrap;
  gap: var(--sp-1);
  min-width: 0;
  overflow: visible;
}

.tab {
  flex: 0 0 auto;
  border: 0;
  background: transparent;
  font-family: inherit;
  padding: var(--sp-2) var(--sp-4);
  border-radius: var(--radius-sm);
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--text-muted);
  cursor: pointer;
  transition: all var(--duration-fast) ease;
}

.tab:hover {
  color: var(--text-primary);
  background: var(--surface-card);
}

.tab.active {
  color: var(--accent);
  background: var(--accent-muted);
}

.close-btn {
  flex-shrink: 0;
  color: var(--text-muted);
  cursor: pointer;
  width: 30px;
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--radius-sm);
  border: none;
  background: transparent;
  transition: all var(--duration-fast) ease;
}

.close-btn:hover {
  background: var(--surface-card-hover);
  color: var(--text-primary);
}

.modal-body {
  min-width: 0;
  flex: 1;
  overflow: hidden;
  padding: 0;
  min-height: 0;
  position: relative;
}

.tab-pane {
  min-width: 0;
  height: 100%;
  overflow-y: auto;
  padding: var(--sp-5);
  box-sizing: border-box;
}

.api-tab-pane {
  overflow-x: hidden;
  overflow-y: auto;
  display: block;
}
.api-tab-pane.model-dropdown-open { overflow-y: hidden; }
.api-subtabs {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--sp-2);
  margin-bottom: var(--sp-4);
  padding: 4px;
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-lg);
  background: var(--surface-card);
}
.api-subtab {
  display: grid;
  gap: 2px;
  text-align: left;
  padding: 8px 12px;
  border: 1px solid transparent;
  border-radius: var(--radius-md);
  background: transparent;
  cursor: pointer;
  transition: all var(--duration-fast) ease;
}
.api-subtab:hover {
  background: var(--surface-elevated);
}
.api-subtab.active {
  background: var(--accent-muted);
  border-color: var(--accent);
}
.api-subtab-title {
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--text-primary);
}
.api-subtab.active .api-subtab-title {
  color: var(--accent);
}
.api-subtab-desc {
  font-size: 11px;
  color: var(--text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.api-subview {
  min-width: 0;
}
.supplier-form-flow {
  display: grid;
  gap: var(--sp-3);
  min-width: 0;
}
.supplier-form-topbar {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
}
.supplier-form-topbar h3 {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--text-primary);
}
.back-btn {
  min-height: 30px;
  padding: 0 10px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-elevated);
  color: var(--text-primary);
  font-size: var(--text-xs);
  font-weight: 600;
  cursor: pointer;
}
.back-btn:hover {
  border-color: var(--accent);
  color: var(--accent);
}
.model-config-btns {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.btn-inline-action {
  min-height: 28px;
  padding: 0 10px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-card);
  color: var(--text-primary);
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
}
.btn-inline-action:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}
.btn-inline-action:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.recommended-models-row {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  margin-top: 8px;
}
.rec-label {
  font-size: 11px;
  color: var(--text-muted);
}
.rec-chip {
  padding: 2px 8px;
  border-radius: var(--radius-full);
  border: 1px solid var(--border-subtle);
  background: var(--surface-card);
  color: var(--text-secondary);
  font-family: var(--font-mono);
  font-size: 11px;
  cursor: pointer;
}
.rec-chip:hover,
.rec-chip.added {
  border-color: var(--accent);
  background: var(--accent-muted);
  color: var(--accent);
}
.model-table-list {
  display: grid;
  gap: 6px;
}
.model-table-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-subtle);
  background: var(--surface-elevated);
}
.model-table-row.active {
  border-color: var(--accent);
  background: var(--accent-muted);
}
.model-row-id {
  font-size: 12px;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: pointer;
}
.model-row-ops {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}
.default-tag {
  font-size: 10px;
  font-weight: 700;
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--accent);
  color: var(--text-inverse);
}
.saved-models-box {
  display: grid;
  gap: 8px;
  padding: 10px 12px;
  margin-bottom: 10px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-subtle);
  background: var(--surface-card);
}
.saved-models-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.saved-models-label {
  font-size: var(--text-xs);
  font-weight: 700;
  color: var(--text-secondary);
}
.mini-link {
  border: none;
  background: transparent;
  color: var(--accent);
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
  padding: 2px 6px;
}
.mini-link:hover { text-decoration: underline; }
.saved-model-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.saved-model-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 8px;
  border-radius: var(--radius-full);
  border: 1px solid var(--border-default);
  background: var(--surface-elevated);
  color: var(--text-primary);
  font-family: var(--font-mono);
  font-size: 11px;
  cursor: pointer;
}
.saved-model-chip.active {
  border-color: var(--accent);
  background: var(--accent-muted);
  color: var(--accent);
  font-weight: 600;
}
.chip-remove {
  border: none;
  background: transparent;
  color: inherit;
  cursor: pointer;
  padding: 0 2px;
  font-size: 13px;
  line-height: 1;
}
.saved-models-empty {
  margin: 0;
  font-size: 11px;
  color: var(--text-muted);
}
.manual-model-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 8px;
  align-items: start;
}
.add-model-btn {
  min-height: 38px;
  padding: 0 12px;
  white-space: nowrap;
}
.import-catalog-picker {
  margin-top: 10px;
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--surface-card);
  overflow: hidden;
}
.import-picker-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-bottom: 1px solid var(--border-subtle);
}
.import-filter-input {
  flex: 1;
  min-width: 0;
  min-height: 30px;
  padding: 4px 8px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  color: var(--text-primary);
  font-size: var(--text-xs);
}
.import-picker-list {
  max-height: 168px;
  overflow-y: auto;
  padding: 6px;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(195px, 1fr));
  gap: 4px;
}
.import-model-option {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 8px;
  border-radius: var(--radius-sm);
  font-size: 11px;
  color: var(--text-secondary);
  cursor: pointer;
  min-width: 0;
}
.import-model-option:hover {
  background: var(--surface-elevated);
}
.import-model-option.checked {
  background: var(--accent-muted);
  color: var(--accent);
  font-weight: 600;
}
.import-model-option span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.connection-workspace {
  min-width: 0;
  display: grid;
  gap: var(--sp-4);
  margin-top: var(--sp-4);
  padding: var(--sp-4);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-lg);
  background: var(--surface-elevated);
  box-shadow: var(--shadow-sm);
}
.connection-actions { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--sp-2); }
.connection-actions .connection-save-action { grid-column: 1 / -1; }
.connection-actions button { min-width: 0; min-height: 40px; white-space: normal; overflow-wrap: anywhere; }
.connection-actions .btn-primary,
.connection-actions .btn-secondary { min-height: 40px; padding-inline: var(--sp-3); }
.catalog-state { max-width: 60%; color: var(--text-tertiary); font-size: var(--text-xs); text-align: right; }
.probe-advanced { border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: var(--surface-card); }
.probe-advanced summary { padding: var(--sp-3); color: var(--text-secondary); font-size: var(--text-sm); font-weight: 600; cursor: pointer; }
.probe-advanced .probe-card { margin: 0 var(--sp-3) var(--sp-3); }
.probe-card-header p { margin: 4px 0 0; color: var(--text-muted); font-size: var(--text-xs); font-weight: 400; }
@media (max-width: 420px) { .connection-actions { grid-template-columns: 1fr; } }
@container (max-width: 420px) { .connection-actions { grid-template-columns: 1fr; } }
.connection-workspace > *, :deep(.model-select-container) { min-width: 0; max-width: 100%; }
.scene-tab-pane :deep(.category-tabs) { flex-wrap: wrap; overflow: visible; }
.scene-tab-pane :deep(.cat-btn) { flex: 0 1 auto; }
.scene-tab-pane :deep(.item-title),
.scene-tab-pane :deep(.item-desc) { white-space: normal; overflow: visible; overflow-wrap: anywhere; }
.model-header { flex-wrap: wrap; gap: var(--sp-2); }
.catalog-state { overflow-wrap: anywhere; }

.modal-footer {
  flex-shrink: 0;
  padding: var(--sp-4) var(--sp-5);
  border-top: 1px solid var(--border-subtle);
  display: flex;
  justify-content: flex-end;
}

.btn-primary {
  padding: var(--sp-2) var(--sp-6);
  border-radius: var(--radius-md);
  background: var(--accent);
  color: var(--text-inverse);
  font-size: var(--text-sm);
  font-weight: 700;
  border: none;
  cursor: pointer;
  transition: all var(--duration-fast) ease;
}

.btn-primary:hover {
  background: var(--accent-hover);
  transform: translateY(-1px);
}

.form-group { margin-bottom: var(--sp-5); }

.form-group label {
  display: block;
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: var(--sp-2);
}

.model-tab {
  display: block;
  height: 100%;
  min-height: 0;
  overflow-x: hidden;
  overflow-y: auto;
}

.model-tab.model-dropdown-open {
  overflow-y: hidden;
}

.model-select-group { flex-shrink: 0; }
.model-refresh { min-height: 30px; padding: 0 var(--sp-3); }
.ccr-model-notice {
  padding: var(--sp-3);
  border: 1px solid var(--accent-muted);
  border-radius: var(--radius-md);
  background: var(--accent-muted);
}
.ccr-model-notice p { margin: var(--sp-2) 0 0; color: var(--text-secondary); font-size: var(--text-xs); line-height: 1.6; }
.ccr-model-notice .catalog-status { color: var(--text-primary); overflow-wrap: anywhere; }
.ccr-model-notice .catalog-failed,
.ccr-model-notice .catalog-ui_timeout { color: var(--color-error); }
.ccr-model-notice .catalog-empty,
.ccr-model-notice .catalog-needs_config { color: var(--color-warning); }
.ccr-model-notice .catalog-synced { color: var(--color-success); }

.probe-panel {
  padding: var(--sp-3);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  background: var(--surface-card);
}
.probe-header,
.probe-card-header { display: flex; align-items: center; justify-content: space-between; gap: var(--sp-3); }
.probe-header label { margin: 0; }
.probe-header span { color: var(--text-tertiary); font-size: var(--text-xs); }
.probe-cost-notice { margin: var(--sp-2) 0 var(--sp-3); color: var(--color-warning); font-size: var(--text-xs); }
.probe-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--sp-2); }
.probe-card { padding: var(--sp-3); border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); background: var(--surface-input); }
.probe-card strong { color: var(--text-primary); font-size: var(--text-sm); }
.probe-card .btn-secondary { min-height: 30px; padding: 0 var(--sp-3); }
.probe-result { margin: var(--sp-2) 0 0; font-size: var(--text-xs); line-height: 1.5; overflow-wrap: anywhere; }
.probe-result.untested { color: var(--text-muted); }
.probe-result.passed { color: var(--color-success); }
.probe-result.failed { color: var(--color-error); }
.probe-result.inconclusive { color: var(--color-warning); }

.domain-group {
  display: block;
  flex: none;
  min-height: auto;
}

:deep(.domain-selector) {
  display: block;
  height: auto;
  min-height: 0;
}

:deep(.domain-list) {
  flex: none;
  max-height: none;
  overflow: visible;
}

.model-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--sp-2);
}

.model-actions {
  display: flex;
  gap: var(--sp-2);
}

.btn-icon {
  width: 30px;
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--surface-card);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-sm);
  color: var(--text-secondary);
  cursor: pointer;
  transition: all var(--duration-fast) ease;
}

.btn-icon:hover {
  background: var(--surface-card-hover);
  color: var(--text-primary);
  border-color: var(--border-hover);
}

.btn-icon:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.action-icon {
  width: 14px;
  height: 14px;
}

.action-icon.spin { animation: spin 0.8s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }

.connection-status {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-3);
  border-radius: var(--radius-sm);
  font-size: var(--text-xs);
  margin-top: var(--sp-2);
}

.connection-status.success {
  background: var(--success-bg);
  border: 1px solid var(--success-border);
  color: var(--color-success);
}

.connection-status.error {
  background: var(--error-bg);
  border: 1px solid var(--error-border);
  color: var(--color-error);
}

.cs-icon {
  font-size: 14px;
  font-weight: 700;
}

.cs-text { font-weight: 600; }

.hint-text {
  font-size: var(--text-xs);
  color: var(--text-muted);
  margin-top: var(--sp-2);
}

.warning-hint { color: var(--color-warning); }

.questionbank-tab { display: block; }
.questionbank-path-row {
  display: flex;
  align-items: stretch;
  gap: var(--sp-2);
}
.questionbank-path {
  flex: 1;
  min-width: 0;
  min-height: 36px;
  display: flex;
  align-items: center;
  padding: var(--sp-2) var(--sp-3);
  overflow-wrap: anywhere;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  color: var(--text-secondary);
  font-size: var(--text-xs);
}
.btn-secondary {
  flex-shrink: 0;
  padding: 0 var(--sp-4);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-card);
  color: var(--text-primary);
  cursor: pointer;
}
.btn-secondary:hover:not(:disabled) { background: var(--surface-card-hover); }
.btn-secondary:disabled,
.btn-primary:disabled { opacity: 0.5; cursor: not-allowed; transform: none; }
.settings-text-input {
  width: 100%;
  box-sizing: border-box;
  padding: var(--sp-2) var(--sp-3);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  color: var(--text-primary);
  font-size: var(--text-sm);
}
.settings-text-input:focus,
.btn-secondary:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.questionbank-organize-card {
  padding: var(--sp-4);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  background: var(--surface-card);
}
.form-group .questionbank-switch {
  display: flex;
  align-items: flex-start;
  gap: var(--sp-3);
  margin: 0;
  cursor: pointer;
}
.questionbank-switch input { margin-top: 3px; accent-color: var(--accent); }
.questionbank-switch span { display: flex; flex-direction: column; gap: 4px; }
.questionbank-switch strong { color: var(--text-primary); font-size: var(--text-sm); }
.questionbank-switch small { color: var(--text-muted); font-size: var(--text-xs); font-weight: 400; line-height: 1.5; }
.questionbank-data-notice {
  display: flex;
  align-items: flex-start;
  gap: var(--sp-2);
  margin-top: var(--sp-3);
  padding: var(--sp-3);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  color: var(--text-muted);
  background: var(--surface-input);
}
.questionbank-data-notice.enabled {
  border-color: var(--warning-border);
  color: var(--color-warning);
  background: var(--warning-bg);
}
.questionbank-data-notice p { margin: 0; font-size: var(--text-xs); line-height: 1.65; }
.questionbank-error {
  padding: var(--sp-3);
  border: 1px solid var(--error-border);
  border-radius: var(--radius-sm);
  background: var(--error-bg);
  color: var(--color-error);
  font-size: var(--text-xs);
  overflow-wrap: anywhere;
}

.mobile-management {
  margin-top: var(--sp-3);
  padding: var(--sp-3);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  background: var(--surface-card);
}
.mobile-management-row { display: flex; align-items: center; justify-content: space-between; gap: var(--sp-3); }
.mobile-management-row strong { color: var(--text-primary); font-size: var(--text-sm); }
.mobile-management-row p { margin: 4px 0 0; color: var(--text-muted); font-size: var(--text-xs); line-height: 1.5; }
.mobile-action-row { display: flex; gap: var(--sp-2); margin-top: var(--sp-3); }
.danger-action { color: var(--color-warning); border-color: var(--warning-border); }

/* ---- 001 · 输出模式 + 手机连接 ---- */
.output-mode-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: var(--sp-2);
}
.mode-option {
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  padding: var(--sp-3);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 4px;
  transition: all var(--duration-fast) ease;
  background: var(--surface-card);
}
.mode-option input { display: none; }
.mode-option.active {
  border-color: var(--accent);
  background: var(--accent-muted);
  box-shadow: 0 0 0 1px var(--accent);
}
.mode-title {
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  color: var(--text-primary);
}
.mode-desc {
  font-size: var(--text-xs);
  color: var(--text-muted);
  line-height: 1.4;
}
.mobile-info {
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  padding: var(--sp-3);
  background: var(--surface-card);
}
.mobile-url-row { display: flex; gap: var(--sp-2); }
.mobile-url {
  flex: 1;
  font-family: var(--font-mono);
  font-size: 12px;
  padding: var(--sp-2) var(--sp-3);
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-default);
  background: var(--surface-input);
  color: var(--text-secondary);
  min-width: 0;
}
.btn-copy {
  padding: 0 var(--sp-4);
  border-radius: var(--radius-sm);
  background: var(--accent);
  color: white;
  font-size: var(--text-xs);
  font-weight: 700;
  border: none;
  cursor: pointer;
  white-space: nowrap;
}
.btn-copy:hover { background: var(--accent-hover); }
.mobile-steps {
  margin: var(--sp-3) 0 0;
  padding-left: 1.2em;
  font-size: var(--text-xs);
  color: var(--text-secondary);
  line-height: 1.8;
}
.mobile-unavailable .hint-text {
  margin-top: 0;
  padding: var(--sp-3);
  border: 1px dashed var(--border-default);
  border-radius: var(--radius-md);
}
.empty-hint {
  font-size: var(--text-xs);
  color: var(--text-muted);
  padding: var(--sp-3);
}

.shortcut-list {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: var(--sp-2);
}

.shortcut-item:last-child:nth-child(odd) { grid-column: 1 / -1; }

.shortcut-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--sp-2) var(--sp-3);
  background: var(--surface-card);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-sm);
  font-size: var(--text-sm);
  color: var(--text-primary);
  gap: var(--sp-2);
}

.btn-record {
  padding: var(--sp-1) var(--sp-3);
  font-size: var(--text-xs);
  font-family: var(--font-mono);
  font-weight: 600;
  background: var(--surface-input);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-xs);
  color: var(--text-secondary);
  cursor: pointer;
  min-width: 70px;
  text-align: center;
  transition: all var(--duration-fast) ease;
}

.btn-record:hover:not(.disabled) {
  border-color: var(--accent-border);
  color: var(--accent);
}

.btn-record.recording {
  border-color: var(--accent);
  background: var(--accent-muted);
  color: var(--accent);
  animation: pulseRecord 1s ease-in-out infinite;
}

.btn-record.disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

@keyframes pulseRecord {
  0%, 100% { box-shadow: 0 0 0 0 var(--accent-glow); }
  50% { box-shadow: 0 0 0 4px var(--accent-glow); }
}

input[type="range"] {
  width: 100%;
  height: 4px;
  appearance: none;
  -webkit-appearance: none;
  background: var(--border-default);
  border-radius: var(--radius-full);
  outline: none;
  cursor: pointer;
}

input[type="range"]::-webkit-slider-thumb {
  -webkit-appearance: none;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: var(--accent);
  border: 2px solid var(--surface-elevated);
  box-shadow: var(--shadow-sm);
  cursor: pointer;
}
</style>
