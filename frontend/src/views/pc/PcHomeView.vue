<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import { formatDate, formatSize, kindMeta } from '@/utils/format'

const store = useHubStore()

const maxKind = computed(() => {
  const rows = store.stats?.by_kind ?? []
  return Math.max(1, ...rows.map((r) => r.count))
})

const statCards = computed(() => [
  { label: '资源总数', value: String(store.stats?.total ?? '—'), hint: `${store.sources.length} 个目录`, icon: 'library', tone: 'blue' },
  { label: '占用空间', value: store.stats ? formatSize(store.stats.total_size) : '—', hint: '仅统计已索引文件', icon: 'server', tone: 'teal' },
  { label: '收藏', value: String(store.stats?.favorites ?? '—'), hint: '标星常用资源', icon: 'heart', tone: 'pink' },
  {
    label: '在线节点',
    value: store.stats ? `${store.stats.online_nodes} / ${store.stats.node_count}` : '—',
    hint: '支持分布式扫描',
    icon: 'nodes',
    tone: 'amber',
  },
])
</script>

<template>
  <div class="home">
    <section class="home-head">
      <div>
        <h1>资源总览</h1>
        <p class="muted">把散落在 NAS、电脑和各处硬盘里的资料，收拢成一个可查找、可整理的统一索引。</p>
      </div>
      <div class="home-head-actions">
        <button type="button" class="btn" @click="store.refreshAll()">
          <AppIcon name="refresh" :size="16" />
          刷新
        </button>
        <RouterLink to="/pc/library" class="btn btn-primary">
          <AppIcon name="library" :size="16" />
          进入资源库
        </RouterLink>
      </div>
    </section>

    <section class="stat-grid">
      <div v-for="c in statCards" :key="c.label" class="card stat-card" :class="`tone-${c.tone}`">
        <span class="stat-icon"><AppIcon :name="c.icon" :size="20" /></span>
        <div>
          <small>{{ c.label }}</small>
          <strong>{{ c.value }}</strong>
          <span class="stat-hint">{{ c.hint }}</span>
        </div>
      </div>
    </section>

    <div class="home-grid">
      <section class="card panel">
        <header class="panel-head">
          <div>
            <h2>最近入库</h2>
            <p class="muted">扫描发现的新文件会按时间排在最前</p>
          </div>
          <RouterLink to="/pc/library" class="panel-more">全部资源 <AppIcon name="chevronRight" :size="14" /></RouterLink>
        </header>

        <div v-if="!store.stats" class="empty-state"><span class="spinner"></span>加载中…</div>
        <div v-else-if="!store.stats.recent.length" class="empty-state">
          <strong>还没有索引到资源</strong>
          <span>先去「节点与目录」添加一个本机目录，或接入一个扫描代理节点。</span>
          <RouterLink to="/pc/nodes" class="btn btn-primary btn-sm" style="margin-top: 8px">
            <AppIcon name="plus" :size="15" />
            添加目录
          </RouterLink>
        </div>
        <ul v-else class="recent-list">
          <li v-for="a in store.stats.recent" :key="a.id">
            <RouterLink :to="`/pc/assets/${a.id}`" class="recent-row">
              <span class="kind-icon" :class="`tone-${kindMeta(a.kind).tone}`">
                <AppIcon :name="kindMeta(a.kind).icon" :size="18" />
              </span>
              <span class="recent-main">
                <strong>{{ a.title || a.name }}</strong>
                <small>{{ a.creator || a.source_name || a.rel_path }} · {{ formatSize(a.size) }} · {{ formatDate(a.mtime) }}</small>
              </span>
              <span class="kind-badge" :class="`tone-${kindMeta(a.kind).tone}`">{{ kindMeta(a.kind).label }}</span>
              <AppIcon name="chevronRight" :size="16" class="recent-arrow" />
            </RouterLink>
          </li>
        </ul>
      </section>

      <div class="home-aside">
        <section class="card panel">
          <header class="panel-head">
            <div>
              <h2>类型分布</h2>
              <p class="muted">按文件类型聚合</p>
            </div>
          </header>
          <div v-if="!store.stats" class="empty-state">加载中…</div>
          <div v-else-if="!store.stats.by_kind.length" class="empty-state" style="padding: 24px 8px">暂无数据</div>
          <div v-else class="kind-bars">
            <div v-for="row in store.stats.by_kind" :key="row.kind" class="kind-bar-row">
              <div class="kind-bar-top">
                <span class="kind-bar-label">
                  <i :class="`tone-${kindMeta(row.kind).tone}`"><AppIcon :name="kindMeta(row.kind).icon" :size="14" /></i>
                  {{ kindMeta(row.kind).label }}
                </span>
                <span class="muted">{{ row.count }} 个 · {{ formatSize(row.size) }}</span>
              </div>
              <div class="kind-bar-track">
                <div class="kind-bar-fill" :class="`tone-${kindMeta(row.kind).tone}`" :style="{ width: `${Math.max(4, (row.count / maxKind) * 100)}%` }"></div>
              </div>
            </div>
          </div>
        </section>

        <section class="card panel">
          <header class="panel-head">
            <div>
              <h2>节点</h2>
              <p class="muted">中心与本机 / 远程代理</p>
            </div>
            <RouterLink to="/pc/nodes" class="panel-more">管理 <AppIcon name="chevronRight" :size="14" /></RouterLink>
          </header>
          <div class="node-mini-list">
            <div v-for="n in store.nodes" :key="n.id" class="node-mini">
              <span class="node-mini-icon"><AppIcon :name="n.kind === 'hub' ? 'server' : 'device'" :size="17" /></span>
              <span class="node-mini-main">
                <strong>{{ n.name }}</strong>
                <small>{{ n.kind === 'hub' ? '中心节点' : '扫描代理' }} · {{ n.address || '待上报地址' }}</small>
              </span>
              <span class="status-pill" :class="n.status">
                <i></i>{{ n.status === 'online' ? '在线' : '离线' }}
              </span>
            </div>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.home-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 22px;
}

.home-head h1 {
  font-size: 24px;
  font-weight: 650;
  letter-spacing: -0.01em;
}

.home-head p {
  margin-top: 6px;
  font-size: 13px;
  max-width: 600px;
}

.home-head-actions {
  display: flex;
  gap: 10px;
  flex: none;
}

.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
  margin-bottom: 20px;
}

.stat-card {
  display: flex;
  align-items: flex-start;
  gap: 13px;
  padding: 18px;
}

.stat-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 11px;
  color: var(--tone);
  background: color-mix(in srgb, var(--tone) 13%, transparent);
  flex: none;
}

.stat-card small {
  display: block;
  font-size: 12px;
  color: var(--muted);
}

.stat-card strong {
  display: block;
  margin-top: 2px;
  font-size: 26px;
  font-weight: 650;
  letter-spacing: -0.02em;
  line-height: 1.25;
}

.stat-hint {
  display: block;
  margin-top: 2px;
  font-size: 12px;
  color: var(--muted);
}

.home-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.65fr) minmax(0, 1fr);
  gap: 18px;
  align-items: start;
}

.home-aside {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.panel {
  padding: 20px;
}

.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.panel-head h2 {
  font-size: 15px;
  font-weight: 600;
}

.panel-head p {
  margin-top: 3px;
  font-size: 12px;
}

.panel-more {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  font-size: 13px;
  color: var(--accent);
  flex: none;
}

.recent-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}

.recent-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 8px;
  border-radius: 10px;
  transition: background 0.15s;
}

.recent-row:hover {
  background: var(--surface-2);
}

.kind-icon {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  color: var(--tone);
  background: color-mix(in srgb, var(--tone) 13%, transparent);
  flex: none;
}

.recent-main {
  flex: 1;
  min-width: 0;
}

.recent-main strong {
  display: block;
  font-size: 14px;
  font-weight: 550;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.recent-main small {
  display: block;
  margin-top: 2px;
  font-size: 12px;
  color: var(--muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.recent-arrow {
  color: var(--muted);
  flex: none;
}

.kind-bars {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.kind-bar-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  font-size: 12px;
  margin-bottom: 6px;
}

.kind-bar-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 500;
}

.kind-bar-label i {
  color: var(--tone);
  display: inline-flex;
}

.kind-bar-track {
  height: 8px;
  border-radius: 99px;
  background: var(--surface-2);
  overflow: hidden;
}

.kind-bar-fill {
  height: 100%;
  border-radius: 99px;
  background: var(--tone);
  opacity: 0.85;
}

.node-mini-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.node-mini {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px;
  border: 1px solid var(--border);
  border-radius: 11px;
}

.node-mini-icon {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border-radius: 9px;
  background: var(--surface-2);
  color: var(--text-2);
  flex: none;
}

.node-mini-main {
  flex: 1;
  min-width: 0;
}

.node-mini-main strong {
  display: block;
  font-size: 13px;
  font-weight: 550;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.node-mini-main small {
  display: block;
  margin-top: 1px;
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
  font-size: 11px;
  color: var(--muted);
  flex: none;
}

.status-pill i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--muted);
}

.status-pill.online {
  color: var(--green);
}

.status-pill.online i {
  background: var(--green);
}

@media (max-width: 1080px) {
  .stat-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .home-grid {
    grid-template-columns: 1fr;
  }
}
</style>
