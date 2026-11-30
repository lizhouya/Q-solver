export const API_PROVIDER_CATEGORIES = [
  { id: 'all', label: '全部' },
  { id: 'model', label: '模型厂商' },
  { id: 'aggregator', label: '第三方平台' },
  { id: 'local', label: '本地服务' },
  { id: 'custom', label: '自定义' },
]

export const API_PROVIDERS = [
  {
    id: 'openai_compatible',
    label: '自定义配置',
    category: 'custom',
    domain: '手动填写请求地址和 API Key',
    badge: '中转',
    shortCode: 'API',
    color: '#64748b',
    baseURL: '',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: [],
  },
  {
    id: 'custom_json',
    label: '自定义请求模板',
    category: 'custom',
    domain: '非标准 JSON 接口与路径映射',
    badge: '模板',
    shortCode: 'JSON',
    color: '#475569',
    baseURL: '',
    apiProtocol: 'custom_json',
    endpointPath: '',
    responseFormat: 'text',
    recommendedModels: [],
  },
  {
    id: 'deepseek',
    label: 'DeepSeek',
    category: 'model',
    domain: 'api.deepseek.com',
    badge: '官方',
    shortCode: 'DS',
    color: '#2563eb',
    baseURL: 'https://api.deepseek.com/v1',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: ['deepseek-chat', 'deepseek-reasoner'],
  },
  {
    id: 'openai',
    label: 'OpenAI',
    category: 'model',
    domain: 'api.openai.com',
    badge: '官方',
    shortCode: 'OA',
    color: '#10a37f',
    baseURL: 'https://api.openai.com/v1',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: ['gpt-4.1', 'gpt-4o', 'o4-mini'],
  },
  {
    id: 'anthropic',
    label: 'Claude (Anthropic)',
    category: 'model',
    domain: 'api.anthropic.com',
    badge: '原生',
    shortCode: 'CL',
    color: '#d97706',
    baseURL: 'https://api.anthropic.com',
    apiProtocol: 'anthropic_messages',
    endpointPath: '/v1/messages',
    responseFormat: 'text',
    recommendedModels: ['claude-sonnet-4-20250514', 'claude-3-7-sonnet-latest'],
  },
  {
    id: 'gemini',
    label: 'Google Gemini',
    category: 'model',
    domain: 'generativelanguage.googleapis.com',
    badge: '兼容',
    shortCode: 'GM',
    color: '#4f46e5',
    baseURL: 'https://generativelanguage.googleapis.com/v1beta/openai',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: ['gemini-2.5-pro', 'gemini-2.5-flash'],
  },
  {
    id: 'moonshot',
    label: 'Kimi (Moonshot)',
    category: 'model',
    domain: 'api.moonshot.cn',
    badge: '国内',
    shortCode: 'KM',
    color: '#7c3aed',
    baseURL: 'https://api.moonshot.cn/v1',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: ['kimi-k2-0711-preview', 'moonshot-v1-auto'],
  },
  {
    id: 'zhipu',
    label: '智谱 GLM',
    category: 'model',
    domain: 'open.bigmodel.cn',
    badge: '国内',
    shortCode: 'GLM',
    color: '#2563eb',
    baseURL: 'https://open.bigmodel.cn/api/paas/v4',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: ['glm-4.5', 'glm-4v-plus'],
  },
  {
    id: 'dashscope',
    label: '阿里百炼 / 千问',
    category: 'model',
    domain: 'dashscope.aliyuncs.com',
    badge: '国内',
    shortCode: 'QW',
    color: '#6366f1',
    baseURL: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: ['qwen-vl-max', 'qwen-plus'],
  },
  {
    id: 'volcengine',
    label: '火山方舟',
    category: 'model',
    domain: 'ark.cn-beijing.volces.com',
    badge: '国内',
    shortCode: 'ARK',
    color: '#0284c7',
    baseURL: 'https://ark.cn-beijing.volces.com/api/v3',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: [],
  },
  {
    id: 'minimax',
    label: 'MiniMax',
    category: 'model',
    domain: 'api.minimax.chat',
    badge: '国内',
    shortCode: 'MM',
    color: '#e11d48',
    baseURL: 'https://api.minimax.chat/v1',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: ['MiniMax-M1'],
  },
  {
    id: 'stepfun',
    label: '阶跃星辰 StepFun',
    category: 'model',
    domain: 'api.stepfun.com',
    badge: '国内',
    shortCode: 'SF',
    color: '#0ea5e9',
    baseURL: 'https://api.stepfun.com/v1',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: ['step-1o-turbo-vision'],
  },
  {
    id: 'qianfan',
    label: '百度千帆',
    category: 'model',
    domain: 'qianfan.baidubce.com',
    badge: '国内',
    shortCode: 'QF',
    color: '#1d4ed8',
    baseURL: 'https://qianfan.baidubce.com/v2',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: [],
  },
  {
    id: 'hunyuan',
    label: '腾讯云混元',
    category: 'model',
    domain: 'api.hunyuan.cloud.tencent.com',
    badge: '国内',
    shortCode: 'HY',
    color: '#0369a1',
    baseURL: 'https://api.hunyuan.cloud.tencent.com/v1',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: ['hunyuan-turbos-latest'],
  },
  {
    id: 'openrouter',
    label: 'OpenRouter',
    category: 'aggregator',
    domain: 'openrouter.ai',
    badge: '聚合',
    shortCode: 'OR',
    color: '#0f766e',
    baseURL: 'https://openrouter.ai/api/v1',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: ['openai/gpt-4.1', 'anthropic/claude-3.7-sonnet', 'google/gemini-2.5-pro'],
  },
  {
    id: 'siliconflow',
    label: '硅基流动 SiliconFlow',
    category: 'aggregator',
    domain: 'api.siliconflow.cn',
    badge: '聚合',
    shortCode: 'SL',
    color: '#7e22ce',
    baseURL: 'https://api.siliconflow.cn/v1',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: ['Qwen/Qwen2.5-VL-72B-Instruct', 'deepseek-ai/DeepSeek-V3'],
  },
  {
    id: 'ollama',
    label: 'Ollama 本地',
    category: 'local',
    domain: '127.0.0.1:11434',
    badge: '本地',
    shortCode: 'OL',
    color: '#334155',
    baseURL: 'http://127.0.0.1:11434/v1',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: [],
  },
  {
    id: 'ccr',
    label: 'CCR 本地网关',
    category: 'local',
    domain: '127.0.0.1:3456',
    badge: '本地',
    shortCode: 'CCR',
    color: '#4338ca',
    baseURL: 'http://127.0.0.1:3456/v1',
    apiProtocol: 'openai_chat',
    endpointPath: '/chat/completions',
    responseFormat: 'text',
    recommendedModels: [],
  },
]

export function findApiProvider(id) {
  return API_PROVIDERS.find(item => item.id === id) || null
}

export function inferApiProviderID({ providerId = '', baseURL = '', apiProtocol = '' } = {}) {
  if (providerId && findApiProvider(providerId)) return providerId
  if (apiProtocol === 'custom_json') return 'custom_json'
  if (apiProtocol === 'anthropic_messages') return 'anthropic'
  const lower = String(baseURL || '').toLowerCase()
  if (lower.includes('api.openai.com')) return 'openai'
  if (lower.includes('anthropic.com')) return 'anthropic'
  if (lower.includes('generativelanguage.googleapis.com')) return 'gemini'
  if (lower.includes('deepseek.com')) return 'deepseek'
  if (lower.includes('openrouter.ai')) return 'openrouter'
  if (lower.includes('siliconflow.cn')) return 'siliconflow'
  if (lower.includes('dashscope.aliyuncs.com')) return 'dashscope'
  if (lower.includes('bigmodel.cn')) return 'zhipu'
  if (lower.includes('moonshot.cn')) return 'moonshot'
  if (lower.includes('volces.com')) return 'volcengine'
  if (lower.includes('minimax')) return 'minimax'
  if (lower.includes('stepfun.com')) return 'stepfun'
  if (lower.includes('baidubce.com')) return 'qianfan'
  if (lower.includes('hunyuan')) return 'hunyuan'
  if (lower.includes('11434')) return 'ollama'
  if (lower.includes('3456')) return 'ccr'
  return 'openai_compatible'
}

export function providerMeta(profile) {
  const id = inferApiProviderID({
    providerId: profile?.providerId,
    baseURL: profile?.baseURL || profile?.addressLabel || '',
    apiProtocol: profile?.apiProtocol,
  })
  return findApiProvider(id) || API_PROVIDERS[0]
}

export function providerBadgeLabel(profile) {
  return providerMeta(profile).label
}
