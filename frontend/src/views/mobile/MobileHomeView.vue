<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRouter } from 'vue-router'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import { formatSize, kindMeta } from '@/utils/format'

const store = useHubStore()
const router = useRouter()

const kinds = computed(() => {
  const rows = store.stats?.by_kind ?? []
  if (rows.length) return rows.slice(0, 6)
  return ['video', 'audio', 'book', 'image', 'doc', 'other'].map((kind) => ({ kind, count: 0, size: 0 }))
})

function goKind(kind: string) {
  store.filters.kind = kind
  void router.push('/m/library')
}
</script>

<template>
  <div class="m-home">
    <section class="m-hero">
      <div class="m-hero-copy">
        <span class="m-hero-kicker">我的资源库</span>
        <h1>找资源，从这里开始</h1>
        <p>本地与 NAS 文件统一索引，搜索、分类、标签一步到位。</p>
      </div>
      <RouterLink to="/m/library" class="m-hero-search">
        <AppIcon name="search" :size="18" />
        <span>搜索资源、作者、标签…</span>
      </RouterLink>
      <div class="m-hero-stats">
        <div>
          <strong>{{ store.stats?.total ?? '—' }}</strong>
          <span>资源总数</span>
        </div>
        <div>
          <strong>{{ store.stats ? formatSize(store.stats.total_size) : '—' }}</strong>
          <span>占用空间</span>
        </div>
        <div>
          <strong>{{ store.stats?.online_nodes ?? '—' }}</strong>
          <span>在线节点</span>
        </div>
      </div>
    </section>

    <section class="m-section">
      <header class="m-section-head">
        <h2>按类型浏览</h2>
      </header>
      <div class="m-kind-grid">
        <button v-for="k in kinds" :key="k.kind" type="button" class="m-kind-card" @click="goKind(k.kind)">
          <span class="m-kind-icon" :class="`tone-${kindMeta(k.kind).tone}`">
            <AppIcon :name="kindMeta(k.kind).icon" :size="22" />
          </span>
          <span class="m-kind-text">
            <strong>{{ kindMeta(k.kind).label }}</strong>
            <small>{{ k.count }} 个</small>
          </span>
        </button>
      </div>
    </section>

    <section class="m-section">
      <header class="m-section-head">
        <h2>快捷操作</h2>
      </header>
      <div class="m-actions">
        <RouterLink to="/m/nodes" class="m-action">
          <span class="m-action-icon tone-blue"><AppIcon name="folder" :size="19" /></span>
          <span>添加目录</span>
        </RouterLink>
        <RouterLink to="/m/nodes" class="m-action">
          <span class="m-action-icon tone-green"><AppIcon name="refresh" :size="19" /></span>
          <span>扫描索引</span>
        </RouterLink>
        <RouterLink to="/m/settings" class="m-action">
          <span class="m-action-icon tone-amber"><AppIcon name="link" :size="19" /></span>
          <span>第三方打开</span>
        </RouterLink>
      </div>
    </section>

    <section class="m-section">
      <header class="m-section-head">
        <h2>最近入库</h2>
        <RouterLink to="/m/library" class="m-more">全部 <AppIcon name="chevronRight" :size="14" /></RouterLink>
      </header>

      <div v-if="!store.stats" class="m-empty"><span class="spinner"></span>加载中…</div>
      <div v-else-if="!store.stats.recent.length" class="m-empty">
        <strong>还没有索引到资源</strong>
        <span>去「节点」添加一个本机目录，开始建立资源索引。</span>
        <RouterLink to="/m/nodes" class="btn btn-primary btn-sm">去添加目录</RouterLink>
      </div>
      <div v-else class="m-recent-list">
        <RouterLink v-for="a in store.stats.recent" :key="a.id" :to="`/m/assets/${a.id}`" class="m-recent-card">
          <span class="m-recent-icon" :class="`tone-${kindMeta(a.kind).tone}`">
            <AppIcon :name="kindMeta(a.kind).icon" :size="20" />
          </span>
          <span class="m-recent-main">
            <strong>{{ a.title || a.name }}</strong>
            <small>{{ a.source_name || a.rel_path }} · {{ formatSize(a.size) }}</small>
          </span>
          <span v-if="a.favorite" class="m-fav-dot"><AppIcon name="heart" :size="15" /></span>
          <AppIcon name="chevronRight" :size="16" class="m-chevron" />
        </RouterLink>
      </div>
    </section>
  </div>
</template>

<style scoped>
.m-home {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.m-hero {
  padding: 20px 18px 16px;
  border-radius: 22px;
  background: linear-gradient(140deg, #2563eb, #1e4fc7 65%, #173ea3);
  color: #fff;
  box-shadow: 0 12px 28px rgba(37, 99, 235, 0.24);
}

.m-hero-kicker {
  font-size: 11px;
  letter-spacing: 0.14em;
  opacity: 0.78;
}

.m-hero h1 {
  margin-top: 6px;
  font-size: 22px;
  font-weight: 650;
  letter-spacing: -0.01em;
  line-height: 1.3;
}

.m-hero p {
  margin-top: 6px;
  font-size: 12px;
  opacity: 0.82;
  line-height: 1.6;
}

.m-hero-search {
  display: flex;
  align-items: center;
  gap: 9px;
  height: 44px;
  margin-top: 16px;
  padding: 0 14px;
  border-radius: 13px;
  background: rgba(255, 255, 255, 0.18);
  color: #fff;
  font-size: 13px;
}

.m-hero-search:active {
  background: rgba(255, 255, 255, 0.26);
}

.m-hero-stats {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid rgba(255, 255, 255, 0.18);
}

.m-hero-stats strong {
  display: block;
  font-size: 18px;
  font-weight: 650;
  line-height: 1.25;
}

.m-hero-stats span {
  display: block;
  margin-top: 2px;
  font-size: 11px;
  opacity: 0.78;
}

.m-section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.m-section-head h2 {
  font-size: 15px;
  font-weight: 600;
}

.m-more {
  display: inline-flex;
  align-items: center;
  gap: 1px;
  font-size: 12px;
  color: var(--accent);
}

.m-kind-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
}

.m-kind-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
  padding: 13px 12px;
  border: 1px solid var(--border);
  border-radius: 16px;
  background: var(--surface);
  box-shadow: var(--shadow-sm);
  color: var(--text);
  text-align: left;
}

.m-kind-card:active {
  transform: scale(0.97);
}

.m-kind-icon {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: 11px;
  color: var(--tone);
  background: color-mix(in srgb, var(--tone) 13%, transparent);
}

.m-kind-text strong {
  display: block;
  font-size: 13px;
  font-weight: 550;
}

.m-kind-text small {
  display: block;
  margin-top: 1px;
  font-size: 11px;
  color: var(--muted);
}

.m-actions {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
}

.m-action {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 14px 8px;
  border: 1px solid var(--border);
  border-radius: 16px;
  background: var(--surface);
  box-shadow: var(--shadow-sm);
  font-size: 12px;
  font-weight: 500;
  color: var(--text-2);
}

.m-action:active {
  background: var(--surface-2);
}

.m-action-icon {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: 12px;
  color: var(--tone);
  background: color-mix(in srgb, var(--tone) 13%, transparent);
}

.m-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 28px 16px;
  border: 1px dashed var(--border-strong);
  border-radius: 16px;
  color: var(--muted);
  font-size: 12px;
  text-align: center;
}

.m-empty strong {
  color: var(--text);
  font-size: 14px;
}

.m-recent-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.m-recent-card {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 11px 12px;
  border: 1px solid var(--border);
  border-radius: 16px;
  background: var(--surface);
  box-shadow: var(--shadow-sm);
}

.m-recent-card:active {
  background: var(--surface-2);
}

.m-recent-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  color: var(--tone);
  background: color-mix(in srgb, var(--tone) 13%, transparent);
  flex: none;
}

.m-recent-main {
  flex: 1;
  min-width: 0;
}

.m-recent-main strong {
  display: block;
  font-size: 14px;
  font-weight: 550;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.m-recent-main small {
  display: block;
  margin-top: 2px;
  font-size: 11px;
  color: var(--muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.m-fav-dot {
  color: var(--pink);
  display: inline-flex;
  flex: none;
}

.m-fav-dot :deep(svg) {
  fill: currentColor;
}

.m-chevron {
  color: var(--muted);
  flex: none;
}
</style>
