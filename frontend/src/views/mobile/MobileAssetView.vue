<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import type { Asset } from '@/types'
import { formatDateTime, formatSize, kindMeta } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const store = useHubStore()
const id = Number(route.params.id)

const asset = ref<Asset | null>(null)
const loading = ref(true)
const loadError = ref('')
const saving = ref(false)
const formError = ref('')
const savedMsg = ref('')

const title = ref('')
const creator = ref('')
const series = ref('')
const year = ref(0)
const tagsText = ref('')
const rating = ref(0)
const favorite = ref(false)

function fillForm(a: Asset) {
  title.value = a.title
  creator.value = a.creator
  series.value = a.series
  year.value = a.year
  tagsText.value = a.tags.join(', ')
  rating.value = a.rating
  favorite.value = a.favorite
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const a = await store.getAsset(id)
    asset.value = a
    fillForm(a)
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载失败'
  } finally {
    loading.value = false
  }
}

async function save() {
  formError.value = ''
  savedMsg.value = ''
  const tags = Array.from(
    new Set(
      tagsText.value
        .split(/[,，]/)
        .map((t) => t.trim())
        .filter(Boolean),
    ),
  )
  const y = Number(year.value) || 0
  if (y < 0 || y > 3000) {
    formError.value = '年份不合法'
    return
  }
  saving.value = true
  try {
    const updated = await store.updateAsset(id, {
      title: title.value.trim(),
      creator: creator.value.trim(),
      series: series.value.trim(),
      year: y,
      tags,
      rating: rating.value,
      favorite: favorite.value,
    })
    asset.value = updated
    fillForm(updated)
    savedMsg.value = '已保存'
    window.setTimeout(() => (savedMsg.value = ''), 1800)
  } catch (err) {
    formError.value = err instanceof Error ? err.message : '保存失败'
  } finally {
    saving.value = false
  }
}

function goBack() {
  if (window.history.length > 1) router.back()
  else void router.push('/m/library')
}

onMounted(load)
</script>

<template>
  <div class="m-asset">
    <header class="m-asset-bar">
      <button type="button" class="m-bar-btn" aria-label="返回" @click="goBack">
        <AppIcon name="chevronLeft" :size="20" />
      </button>
      <span>资源详情</span>
      <button
        type="button"
        class="m-bar-btn"
        :class="{ 'is-on': favorite }"
        aria-label="收藏"
        @click="favorite = !favorite"
      >
        <AppIcon name="heart" :size="19" />
      </button>
    </header>

    <div v-if="loading" class="m-state"><span class="spinner"></span>加载中…</div>
    <div v-else-if="loadError" class="error-banner">{{ loadError }}</div>

    <template v-else-if="asset">
      <section class="m-hero-card" :class="`tone-${kindMeta(asset.kind).tone}`">
        <span class="m-hero-icon" :class="`tone-${kindMeta(asset.kind).tone}`">
          <AppIcon :name="kindMeta(asset.kind).icon" :size="30" />
        </span>
        <h1>{{ asset.title || asset.name }}</h1>
        <div class="m-hero-badges">
          <span class="kind-badge" :class="`tone-${kindMeta(asset.kind).tone}`">{{ kindMeta(asset.kind).label }} · {{ asset.ext || 'file' }}</span>
          <span class="badge">{{ formatSize(asset.size) }}</span>
          <span v-if="asset.year" class="badge">{{ asset.year }}</span>
        </div>
        <p class="m-hero-path mono">{{ asset.path }}</p>
      </section>

      <section class="m-block">
        <h2 class="m-block-title">第三方打开</h2>
        <div v-if="asset.links && asset.links.length" class="m-link-list">
          <a
            v-for="l in asset.links"
            :key="`${l.integration_id}-${l.url}`"
            :href="l.url"
            target="_blank"
            rel="noopener"
            class="m-link-btn"
          >
            <span class="m-link-icon"><AppIcon name="play" :size="17" /></span>
            <span class="m-link-main">
              <strong>{{ l.name }}</strong>
              <small>{{ l.kind }} · 交给外部应用打开</small>
            </span>
            <AppIcon name="external" :size="17" />
          </a>
        </div>
        <RouterLink v-else to="/m/settings" class="m-empty-link">
          <AppIcon name="link" :size="18" />
          <span>
            <strong>还没有配置第三方打开方式</strong>
            <small>点这里去「我的 → 第三方接入」添加 Jellyfin、VLC 等链接</small>
          </span>
          <AppIcon name="chevronRight" :size="16" />
        </RouterLink>
      </section>

      <form class="m-block" @submit.prevent="save">
        <h2 class="m-block-title">资源信息</h2>
        <p class="m-note">这里的修改只写入索引库，不会改名或移动原文件。</p>
        <div v-if="formError" class="error-banner m-form-err">{{ formError }}</div>

        <div class="m-form">
          <label class="field">
            <span class="field-label">标题</span>
            <input v-model="title" class="input" maxlength="200" />
          </label>
          <label class="field">
            <span class="field-label">作者 / 创作者</span>
            <input v-model="creator" class="input" maxlength="120" placeholder="导演、歌手、作者…" />
          </label>
          <label class="field">
            <span class="field-label">系列 / 合集</span>
            <input v-model="series" class="input" maxlength="120" placeholder="例如：某系列三部曲" />
          </label>
          <label class="field">
            <span class="field-label">年份</span>
            <input v-model.number="year" class="input" type="number" inputmode="numeric" min="0" max="3000" />
          </label>
          <div class="field">
            <span class="field-label">评分</span>
            <div class="m-stars">
              <button
                v-for="i in 5"
                :key="i"
                type="button"
                class="m-star"
                :class="{ 'is-on': i <= rating }"
                :aria-label="`${i} 星`"
                @click="rating = rating === i ? 0 : i"
              >
                <AppIcon name="star" :size="25" />
              </button>
            </div>
          </div>
          <label class="field">
            <span class="field-label">标签</span>
            <input v-model="tagsText" class="input" placeholder="用逗号分隔，例如：待看, 收藏" />
          </label>
        </div>
      </form>

      <section class="m-block">
        <h2 class="m-block-title">索引信息</h2>
        <dl class="m-meta">
          <div><dt>所在目录</dt><dd>{{ asset.source_name || '—' }}<span v-if="asset.node_name"> · {{ asset.node_name }}</span></dd></div>
          <div><dt>相对路径</dt><dd class="mono">{{ asset.rel_path }}</dd></div>
          <div><dt>修改时间</dt><dd>{{ formatDateTime(asset.mtime) }}</dd></div>
          <div><dt>入库时间</dt><dd>{{ formatDateTime(asset.created_at) }}</dd></div>
        </dl>
      </section>

      <div class="m-savebar">
        <span v-if="savedMsg" class="m-saved"><AppIcon name="check" :size="15" /> {{ savedMsg }}</span>
        <button type="button" class="btn" :class="{ 'is-fav': favorite }" @click="favorite = !favorite">
          <AppIcon name="heart" :size="17" />
        </button>
        <button type="button" class="btn btn-primary m-save-btn" :disabled="saving" @click="save">
          <span v-if="saving" class="spinner"></span>
          {{ saving ? '保存中…' : '保存修改' }}
        </button>
      </div>
    </template>
  </div>
</template>

<style scoped>
.m-asset {
  min-height: 100vh;
  padding-bottom: 104px;
}

.m-asset-bar {
  position: sticky;
  top: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: calc(var(--safe-top) + 54px);
  padding: var(--safe-top) 10px 0;
  background: color-mix(in srgb, var(--bg) 90%, transparent);
  backdrop-filter: blur(14px);
  border-bottom: 1px solid var(--border);
  font-size: 15px;
  font-weight: 600;
}

.m-bar-btn {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border: 0;
  border-radius: 12px;
  background: transparent;
  color: var(--text-2);
}

.m-bar-btn:active {
  background: var(--surface-2);
}

.m-bar-btn.is-on {
  color: var(--pink);
}

.m-bar-btn.is-on :deep(svg) {
  fill: currentColor;
}

.m-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 50px 16px;
  color: var(--muted);
  font-size: 13px;
}

.m-hero-card {
  margin: 14px 0;
  padding: 20px 16px 18px;
  border: 1px solid var(--border);
  border-radius: 20px;
  background: var(--surface);
  box-shadow: var(--shadow-sm);
}

.m-hero-icon {
  display: grid;
  place-items: center;
  width: 58px;
  height: 58px;
  border-radius: 16px;
  color: var(--tone);
  background: color-mix(in srgb, var(--tone) 13%, transparent);
}

.m-hero-card h1 {
  margin-top: 14px;
  font-size: 20px;
  font-weight: 650;
  line-height: 1.35;
  word-break: break-word;
}

.m-hero-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 10px;
}

.m-hero-path {
  margin-top: 12px;
  font-size: 11px;
  color: var(--muted);
  word-break: break-all;
  line-height: 1.6;
}

.m-block {
  margin-bottom: 14px;
  padding: 16px;
  border: 1px solid var(--border);
  border-radius: 18px;
  background: var(--surface);
  box-shadow: var(--shadow-sm);
}

.m-block-title {
  font-size: 15px;
  font-weight: 600;
  margin-bottom: 12px;
}

.m-note {
  margin: -6px 0 12px;
  font-size: 11px;
  color: var(--muted);
  line-height: 1.6;
}

.m-form-err {
  margin-bottom: 12px;
}

.m-link-list {
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.m-link-btn {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 11px 12px;
  border-radius: 13px;
  background: var(--accent-soft);
  color: var(--accent);
}

.m-link-btn:active {
  opacity: 0.8;
}

.m-link-icon {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: var(--accent);
  color: #fff;
  flex: none;
}

.m-link-main {
  flex: 1;
  min-width: 0;
}

.m-link-main strong {
  display: block;
  font-size: 14px;
  font-weight: 550;
  color: var(--text);
}

.m-link-main small {
  display: block;
  margin-top: 1px;
  font-size: 11px;
  color: var(--muted);
}

.m-empty-link {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px;
  border: 1px dashed var(--border-strong);
  border-radius: 13px;
  color: var(--muted);
}

.m-empty-link > span {
  flex: 1;
  min-width: 0;
}

.m-empty-link strong {
  display: block;
  font-size: 13px;
  font-weight: 550;
  color: var(--text);
}

.m-empty-link small {
  display: block;
  margin-top: 2px;
  font-size: 11px;
  line-height: 1.5;
}

.m-form {
  display: flex;
  flex-direction: column;
  gap: 13px;
}

.m-stars {
  display: flex;
  gap: 4px;
}

.m-star {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border: 0;
  border-radius: 10px;
  background: var(--surface-2);
  color: var(--border-strong);
}

.m-star.is-on {
  color: var(--amber);
}

.m-star.is-on :deep(svg) {
  fill: currentColor;
}

.m-meta {
  margin: 0;
}

.m-meta > div {
  display: flex;
  justify-content: space-between;
  gap: 14px;
  padding: 8px 0;
  border-bottom: 1px dashed var(--border);
  font-size: 13px;
}

.m-meta > div:last-child {
  border-bottom: 0;
}

.m-meta dt {
  color: var(--muted);
  flex: none;
}

.m-meta dd {
  margin: 0;
  text-align: right;
  word-break: break-all;
}

.m-savebar {
  position: fixed;
  left: 50%;
  bottom: 0;
  transform: translateX(-50%);
  width: 100%;
  max-width: 560px;
  z-index: 30;
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 10px 16px calc(10px + var(--safe-bottom));
  background: color-mix(in srgb, var(--surface) 94%, transparent);
  backdrop-filter: blur(14px);
  border-top: 1px solid var(--border);
}

.m-savebar .btn.is-fav {
  color: var(--pink);
  border-color: color-mix(in srgb, var(--pink) 40%, var(--border));
}

.m-savebar .btn.is-fav :deep(svg) {
  fill: currentColor;
}

.m-save-btn {
  flex: 1;
  height: 44px;
  font-size: 15px;
}

.m-saved {
  position: absolute;
  top: -30px;
  left: 50%;
  transform: translateX(-50%);
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border-radius: 999px;
  background: var(--surface);
  border: 1px solid var(--border);
  color: var(--green);
  font-size: 12px;
  white-space: nowrap;
  box-shadow: var(--shadow-sm);
}
</style>
