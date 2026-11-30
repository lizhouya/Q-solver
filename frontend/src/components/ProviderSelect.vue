<template>
  <div class="provider-page">
    <section class="form-card">
      <!-- 顶部已选供应商横幅（对标 CC-Switch） -->
      <div class="selected-vendor-banner">
        <div class="selected-vendor-left">
          <span class="vendor-avatar" :style="{ background: currentVendor.color }">{{ currentVendor.shortCode }}</span>
          <div class="selected-vendor-copy">
            <strong>{{ currentVendor.label }}</strong>
            <span>{{ currentVendor.domain }}</span>
          </div>
        </div>
        <button type="button" class="btn-change-vendor" @click="emit('change-vendor')">更换</button>
      </div>

      <div class="two-col-row">
        <div class="form-item">
          <label class="field-label" for="connection-profile-name"><span>名称 *</span></label>
          <input
            id="connection-profile-name"
            class="control"
            type="text"
            maxlength="64"
            autocomplete="off"
            :value="profileName"
            :placeholder="automaticNamePreview"
            @input="emit('update:profileName', $event.target.value)"
          />
        </div>

        <div class="form-item">
          <label class="field-label" for="connection-protocol"><span>接口格式</span><span class="field-meta">Protocol</span></label>
          <select id="connection-protocol" class="control" :value="apiProtocol" @change="changeProtocol($event.target.value)">
            <option value="openai_chat">OpenAI 兼容 Chat Completions（流式）</option>
            <option value="anthropic_messages">Anthropic Claude Messages（原生流式）</option>
            <option value="openai_responses">OpenAI Responses API（原生流式）</option>
            <option value="custom_json">自定义请求模板（非流式 JSON）</option>
          </select>
        </div>
      </div>

      <div class="form-item">
        <label class="field-label" for="connection-key"><span>API Key</span><span class="field-meta">本地无鉴权可留空</span></label>
        <input
          id="connection-key"
          class="control"
          type="password"
          autocomplete="off"
          :value="apiKey"
          @input="emit('update:apiKey', $event.target.value)"
          placeholder="只需要填这里，粘贴你的 API Key"
        />
      </div>

      <div class="form-item">
        <label class="field-label" for="connection-url"><span>Base URL（请求地址）</span></label>
        <input
          id="connection-url"
          class="control mono"
          type="text"
          :value="baseURL"
          @input="emit('update:baseURL', $event.target.value)"
          :placeholder="urlPlaceholder"
        />
        <p class="field-hint">{{ protocolHint }}</p>
      </div>

      <details class="advanced-card">
        <summary>高级设置（Endpoint / 响应格式 / 请求模板 / 额外 Headers）</summary>
        <div v-if="apiProtocol !== 'custom_json'" class="advanced-content">
          <div class="form-item">
            <label class="field-label"><span>Endpoint Path</span><span class="field-meta">Inference</span></label>
            <input class="control mono" type="text" :value="endpointPath" @input="emit('update:endpointPath', $event.target.value)" :placeholder="defaultEndpoint" />
            <p class="field-hint">只接受以 / 开头的相对路径；模型目录读取标准 /models 接口。</p>
          </div>

          <div v-if="apiProtocol === 'openai_chat'" class="form-item">
            <label class="field-label"><span>Response Format</span><span class="field-meta">Chat only</span></label>
            <select class="control" :value="responseFormat" @change="emit('update:responseFormat', $event.target.value)">
              <option value="text">text</option>
              <option value="json_object">json_object</option>
            </select>
            <p class="field-hint">json_object 会要求兼容端返回 JSON；其他协议固定使用 text。</p>
          </div>
        </div>

        <div v-if="apiProtocol === 'custom_json'" class="form-item advanced-content">
          <label class="field-label" for="requestTemplate">请求模板 JSON</label>
          <textarea id="requestTemplate" class="control mono" :value="requestTemplate" @input="emit('update:requestTemplate', $event.target.value)" spellcheck="false" rows="7"></textarea>
          <label class="field-label" for="responseJSONPointer">响应 JSON Pointer</label>
          <input id="responseJSONPointer" class="control mono" :value="responseJSONPointer" @input="emit('update:responseJSONPointer', $event.target.value)" />
          <label class="field-label" for="authHeader">鉴权 Header</label>
          <input id="authHeader" class="control mono" :value="authHeader" @input="emit('update:authHeader', $event.target.value)" />
          <label class="field-label" for="authPrefix">鉴权前缀（保留末尾空格；x-api-key 通常留空）</label>
          <input id="authPrefix" class="control mono" :value="authPrefix" @input="emit('update:authPrefix', $event.target.value)" />
          <p class="field-hint" v-pre>占位符必须独立作为 JSON 值：{{model}}、{{openai_messages}}、{{responses_input}}、{{anthropic_messages}}、{{anthropic_system}}、{{system_prompt}}、{{user_text}}、{{images_data_urls}}、{{images_base64}}。密钥仅进入鉴权 Header。</p>
        </div>

        <div class="form-item advanced-content">
          <label class="field-label"><span>额外 Headers JSON</span><span class="field-meta">Encrypted at rest</span></label>
          <textarea class="control headers-editor mono" :value="extraHeadersText" @input="emit('update:extraHeadersText', $event.target.value)" spellcheck="false" placeholder='{"X-Route":"route-a"}'></textarea>
          <p class="field-hint">值必须是字符串。禁止 Host、Content-Length 等传输控制 Header；敏感值不会回显在保存结果中。</p>
        </div>
      </details>
    </section>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { findApiProvider, inferApiProviderID, API_PROVIDERS } from '../utils/api-providers'

const props = defineProps({
  providerId: { type: String, default: 'openai_compatible' },
  profileName: { type: String, default: '' },
  automaticNamePreview: { type: String, default: '未命名 API' },
  apiKey: { type: String, default: '' },
  baseURL: { type: String, default: '' },
  apiProtocol: { type: String, default: 'openai_chat' },
  endpointPath: { type: String, default: '/chat/completions' },
  responseFormat: { type: String, default: 'text' },
  extraHeadersText: { type: String, default: '{}' },
  requestTemplate: { type: String, default: '' },
  responseJSONPointer: { type: String, default: '' },
  authHeader: { type: String, default: '' },
  authPrefix: { type: String, default: '' },
  defaultCustomTemplate: { type: String, required: true },
})

const emit = defineEmits([
  'change-vendor',
  'select-preset',
  'update:profileName',
  'update:apiKey', 'update:baseURL', 'update:apiProtocol', 'update:endpointPath',
  'update:responseFormat', 'update:extraHeadersText',
  'update:requestTemplate', 'update:responseJSONPointer', 'update:authHeader', 'update:authPrefix',
])

const currentVendor = computed(() => {
  const id = inferApiProviderID({
    providerId: props.providerId,
    baseURL: props.baseURL,
    apiProtocol: props.apiProtocol,
  })
  return findApiProvider(id) || API_PROVIDERS[0]
})

const defaultEndpoint = computed(() => {
  if (props.apiProtocol === 'openai_responses') return '/responses'
  if (props.apiProtocol === 'anthropic_messages') return '/v1/messages'
  return '/chat/completions'
})

const urlPlaceholder = computed(() => {
  if (props.apiProtocol === 'anthropic_messages') return 'https://api.anthropic.com'
  if (props.apiProtocol === 'custom_json') return 'https://api.example.com/v1/generate'
  return 'https://api.example.com/v1'
})

const protocolHint = computed(() => {
  if (props.apiProtocol === 'anthropic_messages') return '原生 Claude Messages 流式协议，支持直连官方或兼容中转。'
  if (props.apiProtocol === 'openai_responses') return '原生 OpenAI Responses 流式协议，适合支持 /responses 的接口。'
  if (props.apiProtocol === 'custom_json') return '模板模式填写完整推理 URL，等待完整 JSON 响应后按 JSON Pointer 提取正文。'
  return '已按所选厂商预填默认地址，如使用中转站可直接修改。'
})

function changeProtocol(value) {
  emit('update:apiProtocol', value)
  if (value === 'custom_json') {
    if (!props.requestTemplate) emit('update:requestTemplate', props.defaultCustomTemplate)
    if (!props.responseJSONPointer) emit('update:responseJSONPointer', '/choices/0/message/content')
    if (!props.authHeader) {
      emit('update:authHeader', 'Authorization')
      emit('update:authPrefix', 'Bearer ')
    }
    return
  }
  if (value === 'anthropic_messages') emit('update:endpointPath', '/v1/messages')
  else if (value === 'openai_responses') emit('update:endpointPath', '/responses')
  else emit('update:endpointPath', '/chat/completions')
}
</script>

<style scoped>
.provider-page {
  min-width: 0;
}

.form-card {
  min-width: 0;
  display: grid;
  gap: var(--sp-3);
  padding: var(--sp-4);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-lg);
  background: var(--surface-card);
}

.selected-vendor-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-3);
  padding: 10px 12px;
  border-radius: var(--radius-md);
  background: var(--surface-elevated);
  border: 1px solid var(--border-subtle);
}

.selected-vendor-left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.vendor-avatar {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  color: #fff;
  font-size: 11px;
  font-weight: 800;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.selected-vendor-copy {
  display: grid;
  gap: 2px;
  min-width: 0;
}

.selected-vendor-copy strong {
  font-size: var(--text-sm);
  color: var(--text-primary);
}

.selected-vendor-copy span {
  font-size: 11px;
  color: var(--text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.btn-change-vendor {
  flex-shrink: 0;
  min-height: 28px;
  padding: 0 10px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-card);
  color: var(--text-primary);
  font-size: var(--text-xs);
  font-weight: 600;
  cursor: pointer;
}

.btn-change-vendor:hover {
  border-color: var(--accent);
  color: var(--accent);
}

.form-item {
  display: grid;
  gap: 6px;
  min-width: 0;
}

.two-col-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--sp-3);
}

@media (max-width: 520px) {
  .two-col-row {
    grid-template-columns: 1fr;
  }
}

.field-label {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: var(--text-xs);
  font-weight: 700;
  color: var(--text-primary);
  margin: 0;
}

.field-meta {
  font-size: 11px;
  font-weight: 500;
  color: var(--text-muted);
}

.control {
  min-width: 0;
  width: 100%;
  min-height: 36px;
  padding: 6px 10px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  color: var(--text-primary);
  font-size: var(--text-sm);
  box-sizing: border-box;
}

.control.mono {
  font-family: var(--font-mono);
  font-size: 12px;
}

.headers-editor {
  min-height: 76px;
  resize: vertical;
}

.field-hint {
  margin: 0;
  font-size: 11px;
  color: var(--text-muted);
  line-height: 1.5;
}

.advanced-card {
  min-width: 0;
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--surface-elevated);
}

.advanced-card summary {
  padding: 9px 12px;
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--text-secondary);
  cursor: pointer;
}

.advanced-content {
  padding: 0 12px 12px;
  display: grid;
  gap: var(--sp-3);
}
</style>
