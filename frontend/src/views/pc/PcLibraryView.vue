<script setup lang="ts">
import { onBeforeUnmount, onMounted, watch } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import { formatDate, formatSize, kindMeta } from '@/utils/format'
import { KIND_META } from '@/utils/format'

const store = useHubStore()

const KIND_TABS = [
  { value: '', label: '全部' },
  { value: 'video', label: '视频' },
  { value: 'audio', label: '音乐' },
  { value: 'book', label: '书籍' },
  { value: 'image', label: '图片' },
  { value: 'doc', label: '文档' },
  { value: 'other', label: '其他' },
]

let qTimer: ReturnType<typeof setTimeout> | undefined

onMounted(() => {
  void store.fetchAssets(true)
})

watch(
  () => [store.filters.kind, store.filters.sourceId, store.filters.tag, store.filters.favorite, store.filters.sort],
  () => void store.fetchAssets(true),
)

watch(
  () => store.filters.q,
  () => {
    if (qTimer) clearTimeout(qTimer)
    qTimer = setTimeout(() => void store.fetchAssets(true), 220)
  },
)

onBeforeUnmount(() => {
  if (qTimer) clearTimeout(qTimer)
})

function kindCount(kind: string): number {
  if (!kind) return store.stats?.total ?? 0
  return store.stats?.by_kind.find((k) => k.kind === kind)?.count ?? 0
}

function toggleFavorite(assetId: number, current: boolean) {
  const item = store.assets.find((a) => a.id === assetId)
  void store.updateAsset(assetId, { favorite: !current }).then((updated) => {
    if (item) item.favorite = updated.favorite
  })
}

function tagChip(tag: string) {
  store.filters.tag = store.filters.tag === tag ? '' : tag
}
</script>

<template>
  <div class="library">
    <div class="lib-head">
      <div>
        <h1>资源库</h1>
        <p class="muted">共 {{ store.total }} 个资源，按类型、目录、标签快速筛选。</p>
      </div>
      <RouterLink to="/pc/nodes" class="btn">
        <AppIcon name="plus" :size="16" />
        添加目录
      </RouterLink>
    </div>

    <section class="card lib-filters">
      <div class="kind-tabs">
        <button
          v-for="t in KIND_TABS"
          :key="t.value"
          type="button"
          class="kind-tab"
          :class="{ 'is-active': store.filters.kind === t.value }"
          @click="store.filters.kind = t.value"
        >
          <i v-if="t.value" :class="`tone-${KIND_META[t.value]?.tone ?? 'gray'}`">
            <AppIcon :name="KIND_META[t.value]?.icon ?? 'other'" :size="15" />
          </i>
          {{ t.label }}
          <span class="kind-count">{{ kindCount(t.value) }}</span>
        </button>
      </div>

      <div class="filter-row">
        <div class="filter-search">
          <AppIcon name="search" :size="15" />
          <input v-model="store.filters.q" class="input" placeholder="在当前索引中搜索…" />
        </div>
        <select v-model.number="store.filters.sourceId" class="select filter-select" aria-label="按目录筛选">
          <option :value="0">全部目录</option>
          <option v-for="s in store.sources" :key="s.id" :value="s.id">{{ s.name }} ({{ s.asset_count }})</option>
        </select>
        <select v-model="store.filters.tag" class="select filter-select" aria-label="按标签筛选">
          <option value="">全部标签</option>
          <option v-for="t in store.tags" :key="t" :value="t"># {{ t }}</option>
        </select>
        <select v-model="store.filters.sort" class="select filter-select" aria-label="排序">
          <option value="recent">最近入库</option>
          <option value="mtime">修改时间</option>
          <option value="name">按标题</option>
          <option value="size">按大小</option>
          <option value="oldest">最早入库</option>
        </select>
        <button
          type="button"
          class="chip favorite-chip"
          :class="{ 'is-active': store.filters.favorite }"
          @click="store.filters.favorite = !store.filters.favorite"
        >
          <AppIcon name="heart" :size="14" /> 只看收藏
        </button>
        <button type="button" class="btn btn-sm btn-ghost" @click="store.resetFilters()">重置</button>
      </div>

      <div v-if="store.filters.tag" class="active-filter">
        <span>标签筛选：</span>
        <button type="button" class="chip is-active" @click="store.filters.tag = ''"># {{ store.filters.tag }} <AppIcon name="close" :size="12" /></button>
      </div>
    </section>

    <div v-if="store.loading" class="empty-state"><span class="spinner"></span>正在读取索引…</div>
    <div v-else-if="!store.assets.length" class="card empty-state">
      <strong>没有找到匹配的资源</strong>
      <span v-if="store.stats && store.stats.total === 0">还没有添加任何目录，先去「节点与目录」添加一个本地目录。</span>
      <span v-else>换个关键词或筛选条件试试。</span>
      <button v-if="store.filters.q || store.filters.kind || store.filters.sourceId || store.filters.tag || store.filters.favorite" type="button" class="btn btn-sm" style="margin-top: 8px" @click="store.resetFilters()">清空筛选</button>
    </div>

    <div v-else class="asset-grid">
      <article v-for="a in store.assets" :key="a.id" class="card asset-card" @click="$router.push(`/pc/assets/${a.id}`)">
        <div class="asset-top">
          <span class="asset-kind" :class="`tone-${kindMeta(a.kind).tone}`">
            <AppIcon :name="kindMeta(a.kind).icon" :size="20" />
          </span>
          <span class="kind-badge" :class="`tone-${kindMeta(a.kind).tone}`">{{ kindMeta(a.kind).label }}</span>
          <span class="asset-ext">{{ a.ext || 'FILE' }}</span>
          <button
            type="button"
            class="fav-btn"
            :class="{ 'is-on': a.favorite }"
            :aria-label="a.favorite ? '取消收藏' : '收藏'"
            @click.stop="toggleFavorite(a.id, a.favorite)"
          >
            <AppIcon name="heart" :size="17" />
          </button>
        </div>

        <h3 class="asset-title" :title="a.title">{{ a.title || a.name }}</h3>
        <p class="asset-sub" :title="a.creator ? `${a.creator}${a.series ? ' · ' + a.series : ''}` : a.rel_path">
          {{ a.creator || a.series || a.source_name || '未填写元数据' }}
        </p>

        <div v-if="a.tags.length" class="asset-tags">
          <button v-for="t in a.tags.slice(0, 3)" :key="t" type="button" class="tag-mini" @click.stop="tagChip(t)">#{{ t }}</button>
          <span v-if="a.tags.length > 3" class="tag-more">+{{ a.tags.length - 3 }}</span>
        </div>

        <div class="asset-foot">
          <span>{{ formatSize(a.size) }} · {{ formatDate(a.mtime) }}</span>
          <span class="asset-actions">
            <a
              v-if="a.links && a.links.length"
              :href="a.links[0].url"
              target="_blank"
              rel="noopener"
              class="asset-open"
              :title="`用「${a.links[0].name}」打开`"
              @click.stop
            >
              <AppIcon name="external" :size="14" /> {{ a.links[0].name }}
            </a>
            <RouterLink :to="`/pc/assets/${a.id}`" class="asset-edit" @click.stop>
              <AppIcon name="edit" :size="14" /> 编辑
            </RouterLink>
          </span>
        </div>
      </article>
    </div>

    <div v-if="store.assets.length" class="lib-more">
      <span class="muted">已显示 {{ store.assets.length }} / {{ store.total }}</span>
      <button
        v-if="store.assets.length < store.total"
        type="button"
        class="btn"
        :disabled="store.loadingMore"
        @click="store.loadMore()"
      >
        <span v-if="store.loadingMore" class="spinner"></span>
        {{ store.loadingMore ? '加载中…' : '加载更多' }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.lib-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 18px;
}

.lib-head h1 {
  font-size: 24px;
  font-weight: 650;
  letter-spacing: -0.01em;
}

.lib-head p {
  margin-top: 5px;
  font-size: 13px;
}

.lib-filters {
  padding: 16px 18px;
  margin-bottom: 18px;
}

.kind-tabs {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--border);
}

.kind-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 12px;
  border: 1px solid transparent;
  border-radius: 9px;
  background: transparent;
  color: var(--text-2);
  font-size: 13px;
  font-weight: 500;
}

.kind-tab i {
  display: inline-flex;
  color: var(--tone);
}

.kind-tab:hover {
  background: var(--surface-2);
}

.kind-tab.is-active {
  background: var(--accent-soft);
  border-color: color-mix(in srgb, var(--accent) 35%, transparent);
  color: var(--accent);
}

.kind-count {
  font-size: 11px;
  color: var(--muted);
  font-weight: 500;
}

.kind-tab.is-active .kind-count {
  color: var(--accent);
}

.filter-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-top: 14px;
}

.filter-search {
  position: relative;
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 200px;
  color: var(--muted);
}

.filter-search > :first-child {
  position: absolute;
  left: 11px;
  pointer-events: none;
}

.filter-search input {
  padding-left: 32px;
}

.filter-select {
  width: auto;
  min-width: 130px;
  height: 38px;
}

.favorite-chip {
  height: 38px;
  border-radius: 10px;
}

.active-filter {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  font-size: 12px;
  color: var(--muted);
}

.asset-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(248px, 1fr));
  gap: 16px;
}

.asset-card {
  padding: 16px;
  cursor: pointer;
  transition: transform 0.15s, box-shadow 0.15s, border-color 0.15s;
  display: flex;
  flex-direction: column;
  min-height: 186px;
}

.asset-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
  border-color: var(--border-strong);
}

.asset-top {
  display: flex;
  align-items: center;
  gap: 8px;
}

.asset-kind {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: 10px;
  color: var(--tone);
  background: color-mix(in srgb, var(--tone) 13%, transparent);
  flex: none;
}

.asset-ext {
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.06em;
  color: var(--muted);
  text-transform: uppercase;
}

.fav-btn {
  margin-left: auto;
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--muted);
}

.fav-btn:hover {
  background: var(--surface-2);
}

.fav-btn.is-on {
  color: var(--pink);
}

.fav-btn.is-on :deep(svg) {
  fill: currentColor;
}

.asset-title {
  margin-top: 13px;
  font-size: 15px;
  font-weight: 600;
  line-height: 1.4;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.asset-sub {
  margin-top: 4px;
  font-size: 12px;
  color: var(--muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.asset-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin-top: 10px;
}

.tag-mini {
  border: 0;
  padding: 2px 7px;
  border-radius: 6px;
  background: var(--surface-2);
  color: var(--text-2);
  font-size: 11px;
}

.tag-mini:hover {
  background: var(--accent-soft);
  color: var(--accent);
}

.tag-more {
  font-size: 11px;
  color: var(--muted);
  padding: 2px 2px;
}

.asset-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-top: auto;
  padding-top: 12px;
  font-size: 11px;
  color: var(--muted);
}

.asset-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.asset-open,
.asset-edit {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  color: var(--accent);
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
}

.asset-open {
  max-width: 92px;
  overflow: hidden;
  text-overflow: ellipsis;
}

.lib-more {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  padding: 26px 0 6px;
  font-size: 12px;
}
</style>
