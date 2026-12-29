<script setup lang="ts">
import { onBeforeUnmount, onMounted, watch } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import { KIND_META, formatDate, formatSize, kindMeta } from '@/utils/format'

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

let timer: ReturnType<typeof setTimeout> | undefined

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
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => void store.fetchAssets(true), 240)
  },
)

onBeforeUnmount(() => {
  if (timer) clearTimeout(timer)
})

function toggleFavorite(assetId: number, current: boolean) {
  void store.updateAsset(assetId, { favorite: !current })
}
</script>

<template>
  <div class="m-lib">
    <div class="m-search">
      <AppIcon name="search" :size="17" />
      <input v-model="store.filters.q" type="search" placeholder="搜索标题、文件名、标签…" aria-label="搜索资源" />
      <button v-if="store.filters.q" type="button" class="m-clear" aria-label="清空搜索" @click="store.filters.q = ''">
        <AppIcon name="close" :size="15" />
      </button>
    </div>

    <div class="m-kind-scroll">
      <button
        v-for="t in KIND_TABS"
        :key="t.value"
        type="button"
        class="chip"
        :class="{ 'is-active': store.filters.kind === t.value }"
        @click="store.filters.kind = t.value"
      >
        <i v-if="t.value" :class="`tone-${KIND_META[t.value]?.tone ?? 'gray'}`">
          <AppIcon :name="KIND_META[t.value]?.icon ?? 'other'" :size="14" />
        </i>
        {{ t.label }}
      </button>
    </div>

    <div class="m-subbar">
      <span class="m-count">共 {{ store.total }} 个</span>
      <div class="m-subbar-right">
        <button
          type="button"
          class="m-pill-btn"
          :class="{ 'is-active': store.filters.favorite }"
          @click="store.filters.favorite = !store.filters.favorite"
        >
          <AppIcon name="heart" :size="14" /> 收藏
        </button>
        <select v-model="store.filters.sort" class="m-sort" aria-label="排序">
          <option value="recent">最近</option>
          <option value="mtime">修改时间</option>
          <option value="name">标题</option>
          <option value="size">大小</option>
        </select>
      </div>
    </div>

    <div v-if="store.loading" class="m-state"><span class="spinner"></span>正在读取索引…</div>
    <div v-else-if="!store.assets.length" class="m-state">
      <strong>没有找到资源</strong>
      <span v-if="store.stats && store.stats.total === 0">先去「节点」添加一个本地目录。</span>
      <span v-else>换个关键词或筛选试试。</span>
      <RouterLink v-if="store.stats && store.stats.total === 0" to="/m/nodes" class="btn btn-primary btn-sm">去添加目录</RouterLink>
      <button v-else type="button" class="btn btn-sm" @click="store.resetFilters()">清空筛选</button>
    </div>

    <div v-else class="m-list">
      <article v-for="a in store.assets" :key="a.id" class="m-card">
        <RouterLink :to="`/m/assets/${a.id}`" class="m-card-main">
          <span class="m-card-icon" :class="`tone-${kindMeta(a.kind).tone}`">
            <AppIcon :name="kindMeta(a.kind).icon" :size="21" />
          </span>
          <span class="m-card-body">
            <strong>{{ a.title || a.name }}</strong>
            <small>{{ a.creator || a.series || a.source_name || '未填写元数据' }}</small>
            <span class="m-card-meta">
              <em class="kind-badge" :class="`tone-${kindMeta(a.kind).tone}`">{{ kindMeta(a.kind).label }}</em>
              <em>{{ formatSize(a.size) }}</em>
              <em>{{ formatDate(a.mtime) }}</em>
            </span>
            <span v-if="a.tags.length" class="m-tags">
              <em v-for="t in a.tags.slice(0, 3)" :key="t">#{{ t }}</em>
            </span>
          </span>
        </RouterLink>
        <div class="m-card-side">
          <button
            type="button"
            class="m-fav"
            :class="{ 'is-on': a.favorite }"
            :aria-label="a.favorite ? '取消收藏' : '收藏'"
            @click="toggleFavorite(a.id, a.favorite)"
          >
            <AppIcon name="heart" :size="17" />
          </button>
          <a
            v-if="a.links && a.links.length"
            :href="a.links[0].url"
            target="_blank"
            rel="noopener"
            class="m-open"
            :aria-label="`用 ${a.links[0].name} 打开`"
          >
            <AppIcon name="external" :size="17" />
          </a>
        </div>
      </article>
    </div>

    <div v-if="store.assets.length" class="m-more-wrap">
      <span>已显示 {{ store.assets.length }} / {{ store.total }}</span>
      <button
        v-if="store.assets.length < store.total"
        type="button"
        class="btn btn-sm"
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
.m-lib {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.m-search {
  position: relative;
  display: flex;
  align-items: center;
  gap: 8px;
  height: 44px;
  padding: 0 12px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--surface);
  color: var(--muted);
  box-shadow: var(--shadow-sm);
}

.m-search:focus-within {
  border-color: var(--accent);
}

.m-search input {
  flex: 1;
  min-width: 0;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--text);
  font-size: 14px;
}

.m-search input::-webkit-search-cancel-button {
  display: none;
}

.m-clear {
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  border: 0;
  border-radius: 50%;
  background: var(--surface-2);
  color: var(--text-2);
}

.m-kind-scroll {
  display: flex;
  gap: 7px;
  overflow-x: auto;
  padding-bottom: 2px;
  scrollbar-width: none;
}

.m-kind-scroll::-webkit-scrollbar {
  display: none;
}

.m-kind-scroll .chip {
  flex: none;
  height: 34px;
}

.m-kind-scroll .chip i {
  display: inline-flex;
  color: var(--tone);
}

.m-subbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.m-count {
  font-size: 12px;
  color: var(--muted);
}

.m-subbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.m-pill-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 30px;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: var(--surface);
  color: var(--text-2);
  font-size: 12px;
}

.m-pill-btn.is-active {
  color: var(--pink);
  border-color: color-mix(in srgb, var(--pink) 40%, var(--border));
  background: color-mix(in srgb, var(--pink) 10%, transparent);
}

.m-pill-btn.is-active :deep(svg) {
  fill: currentColor;
}

.m-sort {
  height: 30px;
  padding: 0 8px;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: var(--surface);
  font-size: 12px;
  color: var(--text-2);
}

.m-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 46px 16px;
  color: var(--muted);
  text-align: center;
  font-size: 13px;
}

.m-state strong {
  color: var(--text);
  font-size: 15px;
}

.m-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.m-card {
  display: flex;
  align-items: stretch;
  border: 1px solid var(--border);
  border-radius: 17px;
  background: var(--surface);
  box-shadow: var(--shadow-sm);
  overflow: hidden;
}

.m-card-main {
  flex: 1;
  min-width: 0;
  display: flex;
  gap: 11px;
  padding: 12px 8px 12px 12px;
}

.m-card-main:active {
  background: var(--surface-2);
}

.m-card-icon {
  display: grid;
  place-items: center;
  width: 42px;
  height: 42px;
  border-radius: 12px;
  color: var(--tone);
  background: color-mix(in srgb, var(--tone) 13%, transparent);
  flex: none;
}

.m-card-body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.m-card-body strong {
  font-size: 14px;
  font-weight: 550;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.m-card-body small {
  font-size: 11px;
  color: var(--muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.m-card-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 2px;
}

.m-card-meta em {
  font-style: normal;
  font-size: 11px;
  color: var(--muted);
}

.m-card-meta .kind-badge {
  padding: 1px 7px;
  font-size: 11px;
}

.m-tags {
  display: flex;
  gap: 6px;
  margin-top: 1px;
}

.m-tags em {
  font-style: normal;
  font-size: 11px;
  color: var(--accent);
}

.m-card-side {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 6px 8px 6px 2px;
  flex: none;
}

.m-fav,
.m-open {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border: 0;
  border-radius: 10px;
  background: transparent;
  color: var(--muted);
}

.m-fav.is-on {
  color: var(--pink);
}

.m-fav.is-on :deep(svg) {
  fill: currentColor;
}

.m-open {
  color: var(--accent);
  background: var(--accent-soft);
}

.m-more-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 10px 0 4px;
  font-size: 11px;
  color: var(--muted);
}
</style>
