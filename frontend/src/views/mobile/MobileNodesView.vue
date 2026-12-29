<script setup lang="ts">
import { ref } from 'vue'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import type { Source } from '@/types'
import { formatDateTime } from '@/utils/format'

const store = useHubStore()
const rootPath = ref('')
const sourceName = ref('')
const adding = ref(false)
const formError = ref('')

async function addSource() {
  formError.value = ''
  const path = rootPath.value.trim()
  if (!path) {
    formError.value = '请填写要索引的目录路径'
    return
  }
  adding.value = true
  try {
    await store.createSource(path, sourceName.value)
    rootPath.value = ''
    sourceName.value = ''
  } catch (err) {
    formError.value = err instanceof Error ? err.message : '添加失败'
  } finally {
    adding.value = false
  }
}

function removeSource(src: Source) {
  if (!window.confirm(`确定移除目录「${src.name}」吗？只会删除索引，不会动原文件。`)) return
  void store.deleteSource(src.id)
}

function removeNode(id: string, name: string) {
  if (!window.confirm(`确定移除节点「${name}」吗？它的目录索引也会一起移除。`)) return
  void store.deleteNode(id)
}

const agentCommand = 'mediahub -mode agent -hub http://<HA-IP>:8105 -token <AGENT_TOKEN> -name NAS -root /media'
</script>

<template>
  <div class="m-nodes">
    <section class="m-card add-card">
      <h2>添加本机目录</h2>
      <p class="m-desc">中心服务所在机器可访问的目录路径，例如 HA 加载项挂载的 /media、/share。</p>
      <form class="m-add-form" @submit.prevent="addSource">
        <input v-model="rootPath" class="input mono" placeholder="/media/movies 或 D:\Media" />
        <input v-model="sourceName" class="input" placeholder="显示名称（可选）" />
        <button type="submit" class="btn btn-primary m-full-btn" :disabled="adding || store.scanning !== null">
          <span v-if="adding" class="spinner"></span>
          <AppIcon v-else name="plus" :size="17" />
          添加并扫描
        </button>
      </form>
      <p v-if="formError" class="m-err">{{ formError }}</p>
      <p class="m-hint">只建索引，不改动原文件；标题、标签和收藏会保留。</p>
    </section>

    <div v-if="store.scanning !== null" class="m-scanning-banner">
      <span class="spinner"></span>
      <span>正在扫描并同步索引，完成后会自动刷新…</span>
    </div>

    <section class="m-section">
      <header class="m-sec-head">
        <h2>资源目录</h2>
        <span>{{ store.sources.length }} 个</span>
      </header>
      <div v-if="!store.sources.length" class="m-empty">还没有目录，先在上方添加一个。</div>
      <div v-else class="m-list">
        <article v-for="s in store.sources" :key="s.id" class="m-item">
          <div class="m-item-top">
            <span class="m-item-icon tone-blue"><AppIcon name="folder" :size="19" /></span>
            <div class="m-item-main">
              <strong>{{ s.name }}</strong>
              <small class="mono">{{ s.root_path }}</small>
            </div>
            <span class="badge">{{ s.asset_count }} 个</span>
          </div>
          <div class="m-item-meta">
            <span>{{ s.node_name || (s.node_id === 'hub-local' ? '中心节点' : '代理节点') }}</span>
            <span v-if="s.scan_running || store.scanning === s.id" class="m-scan-tag"><span class="spinner"></span>扫描中…</span>
            <span v-else>上次扫描 {{ formatDateTime(s.last_scan_at) }}</span>
          </div>
          <p v-if="s.scan_error" class="m-err">扫描失败：{{ s.scan_error }}</p>
          <div class="m-item-actions">
            <button
              v-if="s.node_id === 'hub-local'"
              type="button"
              class="btn btn-sm"
              :disabled="s.scan_running || store.scanning !== null"
              @click="store.scanSource(s.id)"
            >
              <AppIcon name="refresh" :size="14" /> 立即扫描
            </button>
            <span v-else class="badge">由代理节点周期上报</span>
            <button type="button" class="btn btn-sm btn-danger" :disabled="s.scan_running" @click="removeSource(s)">
              <AppIcon name="trash" :size="14" /> 移除
            </button>
          </div>
        </article>
      </div>
    </section>

    <section class="m-section">
      <header class="m-sec-head">
        <h2>节点</h2>
        <span>{{ store.stats?.online_nodes ?? 0 }} / {{ store.nodes.length }} 在线</span>
      </header>
      <div class="m-list">
        <article v-for="n in store.nodes" :key="n.id" class="m-item">
          <div class="m-item-top">
            <span class="m-item-icon" :class="n.kind === 'hub' ? 'tone-blue' : 'tone-teal'">
              <AppIcon :name="n.kind === 'hub' ? 'server' : 'device'" :size="19" />
            </span>
            <div class="m-item-main">
              <strong>{{ n.name }}</strong>
              <small>{{ n.kind === 'hub' ? '中心节点' : '扫描代理' }} · v{{ n.version || '—' }}</small>
            </div>
            <span class="m-status" :class="n.status"><i></i>{{ n.status === 'online' ? '在线' : '离线' }}</span>
          </div>
          <div class="m-item-meta">
            <span class="mono">{{ n.address || '待上报地址' }}</span>
            <span>心跳 {{ formatDateTime(n.last_seen) }}</span>
          </div>
          <div v-if="n.kind !== 'hub'" class="m-item-actions">
            <button type="button" class="btn btn-sm btn-danger" @click="removeNode(n.id, n.name)">
              <AppIcon name="trash" :size="14" /> 移除节点
            </button>
          </div>
        </article>
      </div>
    </section>

    <section class="m-card agent-card">
      <h2>接入远程代理</h2>
      <p class="m-desc">在 NAS 或电脑上运行同一个二进制文件的 agent 模式，只扫描本地目录并分批上报索引，不需要开放文件服务。</p>
      <pre class="mono">{{ agentCommand }}</pre>
      <p class="m-hint">代理需携带与中心一致的 AGENT_TOKEN（请求头 X-Agent-Token），支持自动注册、心跳和定时增量扫描。</p>
    </section>
  </div>
</template>

<style scoped>
.m-nodes {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.m-card {
  padding: 16px;
  border: 1px solid var(--border);
  border-radius: 18px;
  background: var(--surface);
  box-shadow: var(--shadow-sm);
}

.m-card h2 {
  font-size: 15px;
  font-weight: 600;
}

.m-desc {
  margin-top: 5px;
  font-size: 12px;
  color: var(--muted);
  line-height: 1.65;
}

.m-add-form {
  display: flex;
  flex-direction: column;
  gap: 9px;
  margin-top: 12px;
}

.m-full-btn {
  height: 44px;
  font-size: 15px;
}

.m-err {
  margin-top: 8px;
  font-size: 12px;
  color: var(--red);
}

.m-hint {
  margin-top: 9px;
  font-size: 11px;
  color: var(--muted);
  line-height: 1.6;
}

.m-scanning-banner {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 11px 13px;
  border-radius: 13px;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 12px;
}

.m-sec-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 9px;
}

.m-sec-head h2 {
  font-size: 15px;
  font-weight: 600;
}

.m-sec-head span {
  font-size: 12px;
  color: var(--muted);
}

.m-empty {
  padding: 22px 14px;
  border: 1px dashed var(--border-strong);
  border-radius: 15px;
  text-align: center;
  font-size: 12px;
  color: var(--muted);
}

.m-list {
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.m-item {
  padding: 13px;
  border: 1px solid var(--border);
  border-radius: 16px;
  background: var(--surface);
  box-shadow: var(--shadow-sm);
}

.m-item-top {
  display: flex;
  align-items: center;
  gap: 10px;
}

.m-item-icon {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: 11px;
  color: var(--tone);
  background: color-mix(in srgb, var(--tone) 13%, transparent);
  flex: none;
}

.m-item-main {
  flex: 1;
  min-width: 0;
}

.m-item-main strong {
  display: block;
  font-size: 14px;
  font-weight: 550;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.m-item-main small {
  display: block;
  margin-top: 2px;
  font-size: 11px;
  color: var(--muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.m-item-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  margin-top: 10px;
  font-size: 11px;
  color: var(--muted);
  word-break: break-all;
}

.m-scan-tag {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--accent);
}

.m-status {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  color: var(--muted);
  flex: none;
}

.m-status i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--muted);
}

.m-status.online {
  color: var(--green);
}

.m-status.online i {
  background: var(--green);
}

.m-item-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 11px;
  padding-top: 11px;
  border-top: 1px solid var(--border);
}

.m-item-actions .btn {
  height: 36px;
  flex: 1;
}

.agent-card pre {
  margin: 11px 0 0;
  padding: 11px 12px;
  border-radius: 11px;
  background: #0f1623;
  color: #d5e2f5;
  font-size: 11px;
  line-height: 1.7;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
