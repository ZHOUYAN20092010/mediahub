<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import { formatDate } from '@/utils/format'

const store = useHubStore()

const PRESETS = [
  {
    label: 'Jellyfin',
    kind: 'jellyfin',
    name: 'Jellyfin',
    template: 'http://homeassistant.local:8096/web/index.html#!/search.html?query={title_enc}',
  },
  { label: 'Emby', kind: 'emby', name: 'Emby', template: 'http://emby.local:8096/web/index.html#!/search?query={title_enc}' },
  { label: 'VLC', kind: 'player', name: 'VLC', template: 'vlc://{path_enc}' },
  { label: '文件链接', kind: 'url', name: '文件链接', template: 'http://nas.local/files?path={path_enc}' },
]

const KIND_LABEL: Record<string, string> = {
  jellyfin: 'Jellyfin',
  emby: 'Emby',
  plex: 'Plex',
  player: '播放器',
  url: '链接',
}

const name = ref('')
const kind = ref('jellyfin')
const template = ref('')
const creating = ref(false)
const formError = ref('')
const showForm = ref(false)
const tokenDraft = ref(store.token)
const tokenSaved = ref(false)

function applyPreset(p: (typeof PRESETS)[number]) {
  name.value = p.name
  kind.value = p.kind
  template.value = p.template
  showForm.value = true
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
    showForm.value = false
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
  <div class="m-settings">
    <section class="m-profile">
      <span class="m-profile-icon"><AppIcon name="library" :size="24" /></span>
      <div>
        <strong>家庭资源中心</strong>
        <small>只做资源管理，播放交给第三方</small>
      </div>
      <span class="badge">v{{ store.system?.version ?? '0.1.0' }}</span>
    </section>

    <section class="m-card">
      <header class="m-card-head">
        <div>
          <h2>第三方打开方式</h2>
          <p>资源卡片和详情页会按模板生成外部打开按钮</p>
        </div>
        <button type="button" class="btn btn-sm" @click="showForm = !showForm">
          <AppIcon :name="showForm ? 'close' : 'plus'" :size="15" />
          {{ showForm ? '收起' : '新增' }}
        </button>
      </header>

      <div class="m-presets">
        <button v-for="p in PRESETS" :key="p.label" type="button" class="chip" @click="applyPreset(p)">{{ p.label }}</button>
      </div>

      <form v-if="showForm" class="m-form" @submit.prevent="create">
        <div class="m-form-row">
          <label class="field">
            <span class="field-label">名称</span>
            <input v-model="name" class="input" maxlength="60" placeholder="例如 Jellyfin" />
          </label>
          <label class="field">
            <span class="field-label">类型</span>
            <select v-model="kind" class="select">
              <option value="jellyfin">Jellyfin</option>
              <option value="emby">Emby</option>
              <option value="plex">Plex</option>
              <option value="player">播放器协议</option>
              <option value="url">通用链接</option>
            </select>
          </label>
        </div>
        <label class="field">
          <span class="field-label">链接模板</span>
          <input v-model="template" class="input mono" maxlength="1000" placeholder="http://...?query={title_enc}" />
          <span class="field-hint">占位符：{id} {path} {rel_path} {name} {title} {creator} {series} {ext}，以及 _enc / _path 编码形式。</span>
        </label>
        <p v-if="formError" class="m-err">{{ formError }}</p>
        <button type="submit" class="btn btn-primary m-full-btn" :disabled="creating">
          <span v-if="creating" class="spinner"></span>
          <AppIcon v-else name="plus" :size="16" />
          添加入口
        </button>
      </form>

      <div v-if="!store.integrations.length" class="m-empty">还没有入口，点上方预设快速添加。</div>
      <div v-else class="m-int-list">
        <div v-for="it in store.integrations" :key="it.id" class="m-int-item">
          <span class="m-int-icon"><AppIcon name="link" :size="17" /></span>
          <div class="m-int-main">
            <strong>{{ it.name }} <em>{{ KIND_LABEL[it.kind] ?? it.kind }}</em></strong>
            <code>{{ it.url_template }}</code>
            <small>添加于 {{ formatDate(it.created_at) }}</small>
          </div>
          <button type="button" class="m-del" aria-label="删除" @click="remove(it.id, it.name)">
            <AppIcon name="trash" :size="16" />
          </button>
        </div>
      </div>
    </section>

    <section class="m-card">
      <header class="m-card-head">
        <div>
          <h2>接口安全</h2>
          <p>后端配置 API_TOKEN 时，填写相同的 Token</p>
        </div>
      </header>
      <div class="m-token-row">
        <input v-model="tokenDraft" class="input mono" type="password" placeholder="API Token（可选）" autocomplete="off" />
        <button type="button" class="btn" @click="saveToken">{{ tokenSaved ? '已保存' : '保存' }}</button>
      </div>
    </section>

    <section class="m-card m-info">
      <div><span>中心节点 ID</span><code class="mono">{{ store.system?.node_id ?? '—' }}</code></div>
      <div><span>API 版本</span><code class="mono">{{ store.system?.api_version ?? 'v1' }}</code></div>
      <div><span>播放方式</span><code>第三方接口接入</code></div>
      <div><span>元数据扩展</span><code>{{ store.system?.metadata_providers?.length ? store.system.metadata_providers.join(', ') : '待接入' }}</code></div>
    </section>

    <RouterLink to="/pc" class="m-pc-link">
      <AppIcon name="device" :size="17" />
      切换到电脑版工作台
      <AppIcon name="chevronRight" :size="16" />
    </RouterLink>
  </div>
</template>

<style scoped>
.m-settings {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.m-profile {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 15px;
  border: 1px solid var(--border);
  border-radius: 18px;
  background: var(--surface);
  box-shadow: var(--shadow-sm);
}

.m-profile-icon {
  display: grid;
  place-items: center;
  width: 46px;
  height: 46px;
  border-radius: 14px;
  background: var(--accent);
  color: #fff;
  flex: none;
}

.m-profile > div {
  flex: 1;
  min-width: 0;
}

.m-profile strong {
  display: block;
  font-size: 15px;
  font-weight: 600;
}

.m-profile small {
  display: block;
  margin-top: 2px;
  font-size: 11px;
  color: var(--muted);
}

.m-card {
  padding: 15px;
  border: 1px solid var(--border);
  border-radius: 18px;
  background: var(--surface);
  box-shadow: var(--shadow-sm);
}

.m-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;
}

.m-card-head h2 {
  font-size: 15px;
  font-weight: 600;
}

.m-card-head p {
  margin-top: 3px;
  font-size: 11px;
  color: var(--muted);
}

.m-presets {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
}

.m-presets .chip {
  height: 32px;
}

.m-form {
  display: flex;
  flex-direction: column;
  gap: 11px;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--border);
}

.m-form-row {
  display: grid;
  grid-template-columns: 1.2fr 1fr;
  gap: 9px;
}

.m-err {
  font-size: 12px;
  color: var(--red);
}

.m-full-btn {
  height: 42px;
}

.m-empty {
  margin-top: 12px;
  padding: 18px 12px;
  border: 1px dashed var(--border-strong);
  border-radius: 13px;
  text-align: center;
  font-size: 12px;
  color: var(--muted);
}

.m-int-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 12px;
}

.m-int-item {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  padding: 10px;
  border: 1px solid var(--border);
  border-radius: 13px;
}

.m-int-icon {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border-radius: 9px;
  background: var(--accent-soft);
  color: var(--accent);
  flex: none;
}

.m-int-main {
  flex: 1;
  min-width: 0;
}

.m-int-main strong {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 550;
}

.m-int-main strong em {
  font-style: normal;
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--surface-2);
  color: var(--muted);
  font-size: 10px;
  font-weight: 500;
}

.m-int-main code {
  display: block;
  margin: 5px 0 4px;
  padding: 5px 7px;
  border-radius: 6px;
  background: var(--surface-2);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 10px;
  color: var(--text-2);
  word-break: break-all;
  line-height: 1.55;
}

.m-int-main small {
  font-size: 10px;
  color: var(--muted);
}

.m-del {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: var(--red);
  flex: none;
}

.m-token-row {
  display: flex;
  gap: 8px;
}

.m-token-row .input {
  flex: 1;
  min-width: 0;
}

.m-token-row .btn {
  flex: none;
  height: 40px;
}

.m-info {
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.m-info > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  font-size: 13px;
}

.m-info span {
  color: var(--muted);
  flex: none;
}

.m-info code {
  font-size: 12px;
  color: var(--text-2);
  text-align: right;
  word-break: break-all;
}

.m-pc-link {
  display: flex;
  align-items: center;
  gap: 9px;
  height: 48px;
  padding: 0 14px;
  border: 1px solid var(--border);
  border-radius: 15px;
  background: var(--surface);
  color: var(--text-2);
  font-size: 13px;
}

.m-pc-link :last-child {
  margin-left: auto;
  color: var(--muted);
}
</style>
