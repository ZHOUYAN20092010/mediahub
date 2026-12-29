<script setup lang="ts">
import { ref } from 'vue'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import type { NodeInfo, Source } from '@/types'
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

function nodeOf(src: Source): NodeInfo | undefined {
  return store.nodes.find((n) => n.id === src.node_id)
}

function removeSource(src: Source) {
  if (!window.confirm(`确定移除目录「${src.name}」吗？只会删除索引记录，不会动原文件。`)) return
  void store.deleteSource(src.id)
}

function removeNode(node: NodeInfo) {
  if (!window.confirm(`确定移除节点「${node.name}」吗？它下面的目录索引也会一起移除。`)) return
  void store.deleteNode(node.id)
}

const agentCommand = 'mediahub -mode agent -hub http://<HA-IP>:8105 -token <AGENT_TOKEN> -name NAS -root /media'
</script>

<template>
  <div class="nodes-page">
    <div class="page-head">
      <div>
        <h1>节点与目录</h1>
        <p class="muted">本机目录由中心直接扫描；NAS、Windows 电脑等远程位置部署轻量代理节点，通过接口上报索引，实现分布式管理。</p>
      </div>
      <button type="button" class="btn" @click="store.refreshAll()">
        <AppIcon name="refresh" :size="16" /> 刷新
      </button>
    </div>

    <section class="card add-card">
      <div class="add-head">
        <div>
          <h2>添加本机目录</h2>
          <p class="muted">填写运行中心服务的机器上可访问的目录路径（HA 加载项里通常是挂载到 /media、/share 下的路径）。</p>
        </div>
        <span class="badge"><AppIcon name="server" :size="13" /> 中心节点扫描</span>
      </div>
      <form class="add-form" @submit.prevent="addSource">
        <label class="field path-field">
          <span class="field-label">目录路径</span>
          <input v-model="rootPath" class="input mono" placeholder="/media/movies 或 D:\Media" />
        </label>
        <label class="field name-field">
          <span class="field-label">显示名称（可选）</span>
          <input v-model="sourceName" class="input" placeholder="例如：电影仓库" />
        </label>
        <button type="submit" class="btn btn-primary add-btn" :disabled="adding || store.scanning !== null">
          <span v-if="adding" class="spinner"></span>
          <AppIcon v-else name="plus" :size="16" />
          添加并扫描
        </button>
      </form>
      <p v-if="formError" class="field-error">{{ formError }}</p>
      <p class="field-hint" style="margin-top: 10px">扫描只读取文件名、路径、大小与修改时间，不会修改或移动文件；写入的标题、标签、收藏会保留在索引库中。</p>
    </section>

    <section class="section">
      <header class="section-head">
        <h2>节点</h2>
        <span class="muted">{{ store.nodes.length }} 个节点 · {{ store.stats?.online_nodes ?? 0 }} 个在线</span>
      </header>
      <div class="node-grid">
        <article v-for="n in store.nodes" :key="n.id" class="card node-card">
          <div class="node-top">
            <span class="node-avatar" :class="n.kind === 'hub' ? 'is-hub' : ''">
              <AppIcon :name="n.kind === 'hub' ? 'server' : 'device'" :size="20" />
            </span>
            <div class="node-title">
              <strong>{{ n.name }}</strong>
              <small class="mono">{{ n.id }}</small>
            </div>
            <span class="status-pill" :class="n.status">
              <i></i>{{ n.status === 'online' ? '在线' : '离线' }}
            </span>
          </div>
          <div class="node-tags">
            <span class="badge">{{ n.kind === 'hub' ? '中心节点' : '扫描代理' }}</span>
            <span v-if="n.version" class="badge">v{{ n.version }}</span>
            <span v-for="c in n.capabilities" :key="c" class="badge">{{ c }}</span>
          </div>
          <dl class="node-meta">
            <div><dt>地址</dt><dd class="mono">{{ n.address || '—' }}</dd></div>
            <div><dt>最近心跳</dt><dd>{{ formatDateTime(n.last_seen) }}</dd></div>
            <div><dt>注册时间</dt><dd>{{ formatDateTime(n.created_at) }}</dd></div>
          </dl>
          <div v-if="n.kind !== 'hub'" class="node-foot">
            <button type="button" class="btn btn-sm btn-danger" @click="removeNode(n)">
              <AppIcon name="trash" :size="14" /> 移除节点
            </button>
          </div>
        </article>
      </div>
    </section>

    <section class="section">
      <header class="section-head">
        <h2>资源目录</h2>
        <span class="muted">{{ store.sources.length }} 个目录</span>
      </header>

      <div v-if="!store.sources.length" class="card empty-state">
        <strong>还没有添加目录</strong>
        <span>在上方填入一个本机目录路径开始建立索引。</span>
      </div>

      <div v-else class="card source-table">
        <div class="source-row source-head">
          <span>名称 / 路径</span>
          <span>节点</span>
          <span>资源数</span>
          <span>最近扫描</span>
          <span>操作</span>
        </div>
        <div v-for="s in store.sources" :key="s.id" class="source-row">
          <div class="source-main">
            <strong>{{ s.name }}</strong>
            <small class="mono" :title="s.root_path">{{ s.root_path }}</small>
            <small v-if="s.scan_error" class="scan-error">扫描失败：{{ s.scan_error }}</small>
          </div>
          <div class="source-node">
            <span>{{ nodeOf(s)?.name ?? s.node_name ?? '—' }}</span>
            <small class="muted">{{ nodeOf(s)?.kind === 'hub' ? '中心' : '代理' }}</small>
          </div>
          <div class="source-count">{{ s.asset_count }}</div>
          <div class="source-time">
            <span v-if="s.scan_running || store.scanning === s.id" class="scanning"><span class="spinner"></span>扫描中…</span>
            <span v-else>{{ formatDateTime(s.last_scan_at) }}</span>
          </div>
          <div class="source-actions">
            <button
              v-if="s.node_id === 'hub-local'"
              type="button"
              class="btn btn-sm"
              :disabled="s.scan_running || store.scanning !== null"
              @click="store.scanSource(s.id)"
            >
              <AppIcon name="refresh" :size="14" /> 扫描
            </button>
            <span v-else class="badge" title="代理节点的目录由代理自身按周期扫描并上报">由节点上报</span>
            <button type="button" class="btn btn-sm btn-icon btn-danger" aria-label="移除目录" :disabled="s.scan_running" @click="removeSource(s)">
              <AppIcon name="trash" :size="15" />
            </button>
          </div>
        </div>
      </div>
    </section>

    <section class="card agent-card">
      <div class="agent-info">
        <span class="agent-icon"><AppIcon name="nodes" :size="20" /></span>
        <div>
          <h2>接入远程扫描代理</h2>
          <p class="muted">
            代理节点和中心是同一个二进制文件，资源占用很低。在 NAS 或局域网电脑上运行下面命令，它只扫描本地目录并把索引批量上报给中心，不需要暴露文件服务，也不需要中心访问它的磁盘。
          </p>
        </div>
      </div>
      <pre class="agent-code mono">{{ agentCommand }}</pre>
      <ul class="agent-points">
        <li>分布式协议：<code>POST /api/v1/agent/register</code> 注册、<code>/heartbeat</code> 心跳保活、<code>/sync</code> 分批同步与清理过期索引。</li>
        <li>中心生成或配置 <code>AGENT_TOKEN</code> 后，代理请求必须带 <code>X-Agent-Token</code> 头。</li>
        <li>后续可在「第三方接入」里配置 Jellyfin / Emby / 本地播放器协议，把具体的播放能力交给外部服务。</li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.page-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 18px;
  margin-bottom: 20px;
}

.page-head h1 {
  font-size: 24px;
  font-weight: 650;
  letter-spacing: -0.01em;
}

.page-head p {
  margin-top: 6px;
  max-width: 680px;
  font-size: 13px;
  line-height: 1.65;
}

.add-card {
  padding: 20px 22px;
  margin-bottom: 22px;
}

.add-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 14px;
  margin-bottom: 16px;
}

.add-head h2,
.section-head h2,
.agent-card h2 {
  font-size: 15px;
  font-weight: 600;
}

.add-head p {
  margin-top: 4px;
  font-size: 12px;
}

.add-form {
  display: flex;
  align-items: flex-end;
  gap: 12px;
}

.path-field {
  flex: 1.7;
}

.name-field {
  flex: 1;
}

.add-btn {
  flex: none;
  height: 40px;
}

.field-error {
  margin-top: 10px;
  font-size: 12px;
  color: var(--red);
}

.section {
  margin-bottom: 22px;
}

.section-head {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin-bottom: 12px;
}

.section-head .muted {
  font-size: 12px;
}

.node-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 16px;
}

.node-card {
  padding: 18px;
}

.node-top {
  display: flex;
  align-items: center;
  gap: 10px;
}

.node-avatar {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: 10px;
  background: var(--surface-2);
  color: var(--text-2);
  flex: none;
}

.node-avatar.is-hub {
  background: var(--accent-soft);
  color: var(--accent);
}

.node-title {
  flex: 1;
  min-width: 0;
}

.node-title strong {
  display: block;
  font-size: 14px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.node-title small {
  display: block;
  font-size: 11px;
  color: var(--muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  color: var(--muted);
  flex: none;
}

.status-pill i {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--muted);
}

.status-pill.online {
  color: var(--green);
}

.status-pill.online i {
  background: var(--green);
}

.node-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 14px;
}

.node-meta {
  margin: 14px 0 0;
}

.node-meta > div {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 5px 0;
  font-size: 12px;
}

.node-meta dt {
  color: var(--muted);
}

.node-meta dd {
  margin: 0;
  text-align: right;
  word-break: break-all;
}

.node-foot {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--border);
}

.source-table {
  overflow: hidden;
}

.source-row {
  display: grid;
  grid-template-columns: minmax(0, 2.2fr) 110px 80px 150px auto;
  align-items: center;
  gap: 14px;
  padding: 13px 18px;
  border-bottom: 1px solid var(--border);
  font-size: 13px;
}

.source-row:last-child {
  border-bottom: 0;
}

.source-head {
  background: var(--surface-2);
  padding-top: 10px;
  padding-bottom: 10px;
  font-size: 12px;
  font-weight: 500;
  color: var(--muted);
}

.source-main {
  min-width: 0;
}

.source-main strong {
  display: block;
  font-weight: 550;
}

.source-main small {
  display: block;
  margin-top: 2px;
  font-size: 12px;
  color: var(--muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.source-main .scan-error {
  color: var(--red);
  white-space: normal;
}

.source-node small {
  display: block;
  font-size: 11px;
}

.source-count {
  font-size: 15px;
  font-weight: 600;
}

.source-time {
  font-size: 12px;
  color: var(--muted);
}

.scanning {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--accent);
}

.source-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 6px;
}

.agent-card {
  padding: 22px;
}

.agent-info {
  display: flex;
  gap: 13px;
}

.agent-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 11px;
  background: var(--accent-soft);
  color: var(--accent);
  flex: none;
}

.agent-info p {
  margin-top: 5px;
  font-size: 13px;
  line-height: 1.7;
}

.agent-code {
  margin: 16px 0 12px;
  padding: 13px 15px;
  border-radius: 10px;
  background: #0f1623;
  color: #d5e2f5;
  font-size: 12px;
  line-height: 1.7;
  overflow-x: auto;
  white-space: pre-wrap;
  word-break: break-all;
}

.agent-points {
  margin: 0;
  padding-left: 18px;
  color: var(--text-2);
  font-size: 12px;
  line-height: 1.9;
}

.agent-points code {
  padding: 1px 5px;
  border-radius: 5px;
  background: var(--surface-2);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11px;
}
</style>
