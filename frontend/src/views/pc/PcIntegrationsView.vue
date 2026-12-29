<script setup lang="ts">
import { ref } from 'vue'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import { formatDate } from '@/utils/format'

const store = useHubStore()

const PRESETS = [
  {
    label: 'Jellyfin 搜索',
    kind: 'jellyfin',
    name: 'Jellyfin',
    template: 'http://homeassistant.local:8096/web/index.html#!/search.html?query={title_enc}',
  },
  {
    label: 'Emby 搜索',
    kind: 'emby',
    name: 'Emby',
    template: 'http://emby.local:8096/web/index.html#!/search?query={title_enc}',
  },
  {
    label: 'VLC 打开本地文件',
    kind: 'player',
    name: 'VLC',
    template: 'vlc://{path_enc}',
  },
  {
    label: '自定义文件链接',
    kind: 'url',
    name: '文件所在目录',
    template: 'http://nas.local/files?path={path_enc}',
  },
]

const KIND_LABEL: Record<string, string> = {
  jellyfin: 'Jellyfin',
  emby: 'Emby',
  plex: 'Plex',
  player: '本地播放器',
  url: '通用链接',
}

const name = ref('')
const kind = ref('jellyfin')
const template = ref('')
const creating = ref(false)
const formError = ref('')
const tokenDraft = ref(store.token)
const tokenSaved = ref(false)

function applyPreset(p: (typeof PRESETS)[number]) {
  name.value = p.name
  kind.value = p.kind
  template.value = p.template
  formError.value = ''
}

async function create() {
  formError.value = ''
  if (!name.value.trim() || !template.value.trim()) {
    formError.value = '请填写名称和链接模板'
    return
  }
  creating.value = true
  try {
    await store.createIntegration({ name: name.value.trim(), kind: kind.value, url_template: template.value.trim() })
    name.value = ''
    template.value = ''
  } catch (err) {
    formError.value = err instanceof Error ? err.message : '添加失败'
  } finally {
    creating.value = false
  }
}

function remove(id: number, label: string) {
  if (!window.confirm(`确定删除第三方接入「${label}」吗？`)) return
  void store.deleteIntegration(id)
}

function saveToken() {
  store.setToken(tokenDraft.value)
  tokenSaved.value = true
  window.setTimeout(() => (tokenSaved.value = false), 1800)
  void store.refreshAll()
}
</script>

<template>
  <div class="integrations">
    <div class="page-head">
      <div>
        <h1>第三方接入</h1>
        <p class="muted">
          本中心只负责资源索引与管理，不内置播放器。播放、打开文件等能力通过链接模板交给 Jellyfin、Emby、VLC / PotPlayer 协议或任意自定义地址。
        </p>
      </div>
    </div>

    <div class="int-grid">
      <section class="card panel">
        <header class="panel-head">
          <div>
            <h2>新增打开方式</h2>
            <p class="muted">从预设开始，或直接填写自己的 URL 模板。</p>
          </div>
        </header>

        <div class="preset-row">
          <button v-for="p in PRESETS" :key="p.label" type="button" class="chip" @click="applyPreset(p)">
            {{ p.label }}
          </button>
        </div>

        <form class="form" @submit.prevent="create">
          <div class="form-row">
            <label class="field">
              <span class="field-label">显示名称</span>
              <input v-model="name" class="input" maxlength="60" placeholder="例如：Jellyfin" />
            </label>
            <label class="field">
              <span class="field-label">类型</span>
              <select v-model="kind" class="select">
                <option value="jellyfin">Jellyfin</option>
                <option value="emby">Emby</option>
                <option value="plex">Plex</option>
                <option value="player">本地播放器协议</option>
                <option value="url">通用链接</option>
              </select>
            </label>
          </div>
          <label class="field">
            <span class="field-label">链接模板</span>
            <input v-model="template" class="input mono" maxlength="1000" placeholder="http://jellyfin.local/web/index.html#!/search.html?query={title_enc}" />
            <span class="field-hint">
              可用占位符：<code>{id}</code> <code>{path}</code> <code>{rel_path}</code> <code>{name}</code>
              <code>{title}</code> <code>{creator}</code> <code>{series}</code> <code>{ext}</code>，以及对应的 URL 编码形式
              <code>{title_enc}</code>、<code>{path_enc}</code>、<code>{path_path}</code> 等。
            </span>
          </label>
          <p v-if="formError" class="field-error">{{ formError }}</p>
          <div class="form-actions">
            <button type="submit" class="btn btn-primary" :disabled="creating">
              <span v-if="creating" class="spinner"></span>
              <AppIcon v-else name="plus" :size="16" />
              添加入口
            </button>
          </div>
        </form>
      </section>

      <section class="card panel">
        <header class="panel-head">
          <div>
            <h2>已配置的入口</h2>
            <p class="muted">资源卡片与详情页会自动生成对应按钮。</p>
          </div>
          <span class="badge">{{ store.integrations.length }} 个</span>
        </header>

        <div v-if="!store.integrations.length" class="empty-state" style="padding: 30px 12px">
          <strong>还没有第三方入口</strong>
          <span>添加一个 Jellyfin 搜索链接，资源详情会立刻出现打开按钮。</span>
        </div>
        <div v-else class="int-list">
          <div v-for="it in store.integrations" :key="it.id" class="int-item">
            <span class="int-icon"><AppIcon name="link" :size="18" /></span>
            <div class="int-main">
              <div class="int-title">
                <strong>{{ it.name }}</strong>
                <span class="badge">{{ KIND_LABEL[it.kind] ?? it.kind }}</span>
                <span class="badge" :class="{ 'badge-on': it.enabled }">{{ it.enabled ? '启用' : '停用' }}</span>
              </div>
              <code class="int-tpl">{{ it.url_template }}</code>
              <small class="muted">添加于 {{ formatDate(it.created_at) }}</small>
            </div>
            <button type="button" class="btn btn-sm btn-icon btn-danger" aria-label="删除入口" @click="remove(it.id, it.name)">
              <AppIcon name="trash" :size="15" />
            </button>
          </div>
        </div>
      </section>
    </div>

    <section class="card panel token-panel">
      <header class="panel-head">
        <div>
          <h2>接口与安全</h2>
          <p class="muted">所有接口均在 <code>/api/v1</code> 下以 JSON 提供，方便后续接入 Home Assistant、脚本或其他服务。</p>
        </div>
      </header>
      <div class="token-row">
        <label class="field">
          <span class="field-label">API Token（可选）</span>
          <input v-model="tokenDraft" class="input mono" type="password" placeholder="与后端 API_TOKEN 环境变量保持一致" autocomplete="off" />
          <span class="field-hint">后端未配置 <code>API_TOKEN</code> 时留空即可；配置后浏览器请求会携带 Bearer Token。代理节点使用单独的 <code>AGENT_TOKEN</code>。</span>
        </label>
        <button type="button" class="btn" @click="saveToken">
          <AppIcon name="check" :size="15" />
          {{ tokenSaved ? '已保存' : '保存 Token' }}
        </button>
      </div>
      <div class="api-list">
        <span class="badge">GET /api/v1/assets</span>
        <span class="badge">PATCH /api/v1/assets/{id}</span>
        <span class="badge">GET /api/v1/sources</span>
        <span class="badge">POST /api/v1/sources</span>
        <span class="badge">GET /api/v1/nodes</span>
        <span class="badge">POST /api/v1/agent/register</span>
        <span class="badge">POST /api/v1/agent/sync</span>
        <span class="badge">GET /api/v1/integrations</span>
        <span class="badge">GET /api/v1/stats</span>
      </div>
    </section>
  </div>
</template>

<style scoped>
.page-head {
  margin-bottom: 20px;
}

.page-head h1 {
  font-size: 24px;
  font-weight: 650;
  letter-spacing: -0.01em;
}

.page-head p {
  margin-top: 6px;
  max-width: 760px;
  font-size: 13px;
  line-height: 1.7;
}

.int-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.15fr);
  gap: 18px;
  align-items: start;
  margin-bottom: 18px;
}

.panel {
  padding: 20px 22px;
}

.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}

.panel-head h2 {
  font-size: 15px;
  font-weight: 600;
}

.panel-head p {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.65;
}

.preset-row {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-bottom: 16px;
}

.form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.form-row {
  display: grid;
  grid-template-columns: 1.4fr 1fr;
  gap: 12px;
}

.field-hint code,
.panel-head code {
  padding: 1px 5px;
  border-radius: 5px;
  background: var(--surface-2);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11px;
}

.field-error {
  font-size: 12px;
  color: var(--red);
}

.form-actions {
  display: flex;
  justify-content: flex-end;
}

.int-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.int-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 13px;
  border: 1px solid var(--border);
  border-radius: 12px;
}

.int-icon {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border-radius: 9px;
  background: var(--accent-soft);
  color: var(--accent);
  flex: none;
}

.int-main {
  flex: 1;
  min-width: 0;
}

.int-title {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.int-title strong {
  font-size: 14px;
  font-weight: 600;
}

.badge-on {
  color: var(--green);
  background: color-mix(in srgb, var(--green) 13%, transparent);
}

.int-tpl {
  display: block;
  margin: 7px 0 5px;
  padding: 6px 8px;
  border-radius: 7px;
  background: var(--surface-2);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11px;
  color: var(--text-2);
  word-break: break-all;
  line-height: 1.6;
}

.int-main small {
  font-size: 11px;
}

.token-row {
  display: flex;
  align-items: flex-end;
  gap: 12px;
  max-width: 640px;
}

.token-row .field {
  flex: 1;
}

.token-row .btn {
  flex: none;
  height: 40px;
}

.api-list {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid var(--border);
}

.api-list .badge {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11px;
}

@media (max-width: 1000px) {
  .int-grid {
    grid-template-columns: 1fr;
  }
}
</style>
