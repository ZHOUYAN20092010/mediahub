<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import type { Asset } from '@/types'
import { formatDateTime, formatSize, kindMeta } from '@/utils/format'

const route = useRoute()
const store = useHubStore()
const id = Number(route.params.id)

const asset = ref<Asset | null>(null)
const loading = ref(true)
const loadError = ref('')
const saving = ref(false)
const savedMsg = ref('')
const formError = ref('')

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
    window.setTimeout(() => (savedMsg.value = ''), 2000)
  } catch (err) {
    formError.value = err instanceof Error ? err.message : '保存失败'
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="detail">
    <RouterLink to="/pc/library" class="back-link">
      <AppIcon name="chevronLeft" :size="16" /> 返回资源库
    </RouterLink>

    <div v-if="loading" class="empty-state"><span class="spinner"></span>加载中…</div>
    <div v-else-if="loadError" class="error-banner">{{ loadError }}</div>

    <template v-else-if="asset">
      <div class="detail-grid">
        <section class="card preview">
          <div class="preview-top">
            <span class="preview-icon" :class="`tone-${kindMeta(asset.kind).tone}`">
              <AppIcon :name="kindMeta(asset.kind).icon" :size="34" />
            </span>
            <span class="kind-badge" :class="`tone-${kindMeta(asset.kind).tone}`">{{ kindMeta(asset.kind).label }} · {{ asset.ext || 'file' }}</span>
          </div>
          <h1>{{ asset.title || asset.name }}</h1>
          <p class="preview-path mono">{{ asset.path }}</p>

          <div class="preview-links">
            <template v-if="asset.links && asset.links.length">
              <a
                v-for="l in asset.links"
                :key="`${l.integration_id}-${l.url}`"
                :href="l.url"
                target="_blank"
                rel="noopener"
                class="btn btn-primary"
              >
                <AppIcon name="external" :size="15" />
                {{ l.name }}
              </a>
            </template>
            <RouterLink v-else to="/pc/integrations" class="btn">
              <AppIcon name="link" :size="15" />
              配置第三方打开方式
            </RouterLink>
          </div>

          <dl class="meta-list">
            <div><dt>所在目录</dt><dd>{{ asset.source_name || '—' }}<span v-if="asset.node_name"> · {{ asset.node_name }}</span></dd></div>
            <div><dt>相对路径</dt><dd class="mono">{{ asset.rel_path }}</dd></div>
            <div><dt>文件大小</dt><dd>{{ formatSize(asset.size) }}</dd></div>
            <div><dt>修改时间</dt><dd>{{ formatDateTime(asset.mtime) }}</dd></div>
            <div><dt>入库时间</dt><dd>{{ formatDateTime(asset.created_at) }}</dd></div>
            <div><dt>资源 ID</dt><dd>#{{ asset.id }}</dd></div>
          </dl>
        </section>

        <form class="card editor" @submit.prevent="save">
          <header class="editor-head">
            <div>
              <h2>资源信息</h2>
              <p class="muted">这里的修改只写入索引库，不会改名或移动原文件。</p>
            </div>
            <span v-if="savedMsg" class="saved-tag"><AppIcon name="check" :size="14" /> {{ savedMsg }}</span>
          </header>

          <div v-if="formError" class="error-banner" style="margin-bottom: 14px">{{ formError }}</div>

          <div class="form-grid">
            <label class="field span-2">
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
              <input v-model.number="year" class="input" type="number" min="0" max="3000" />
            </label>
            <div class="field">
              <span class="field-label">评分</span>
              <div class="stars">
                <button
                  v-for="i in 5"
                  :key="i"
                  type="button"
                  class="star"
                  :class="{ 'is-on': i <= rating }"
                  :aria-label="`${i} 星`"
                  @click="rating = rating === i ? 0 : i"
                >
                  <AppIcon name="star" :size="20" />
                </button>
              </div>
            </div>
            <label class="field span-2">
              <span class="field-label">标签</span>
              <input v-model="tagsText" class="input" placeholder="用逗号分隔，例如：待看, 收藏, 纪录片" />
              <span class="field-hint">标签用于快速筛选，也可以直接在卡片上点标签。</span>
            </label>
          </div>

          <div class="editor-foot">
            <button
              type="button"
              class="btn"
              :class="{ 'is-fav': favorite }"
              @click="favorite = !favorite"
            >
              <AppIcon name="heart" :size="16" />
              {{ favorite ? '已收藏' : '加入收藏' }}
            </button>
            <button type="submit" class="btn btn-primary" :disabled="saving">
              <span v-if="saving" class="spinner"></span>
              {{ saving ? '保存中…' : '保存修改' }}
            </button>
          </div>
        </form>
      </div>
    </template>
  </div>
</template>

<style scoped>
.back-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin-bottom: 16px;
  font-size: 13px;
  color: var(--text-2);
}

.back-link:hover {
  color: var(--accent);
}

.detail-grid {
  display: grid;
  grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.25fr);
  gap: 18px;
  align-items: start;
}

.preview,
.editor {
  padding: 24px;
}

.preview-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 18px;
}

.preview-icon {
  display: grid;
  place-items: center;
  width: 64px;
  height: 64px;
  border-radius: 16px;
  color: var(--tone);
  background: color-mix(in srgb, var(--tone) 13%, transparent);
}

.preview h1 {
  font-size: 20px;
  font-weight: 650;
  line-height: 1.35;
  word-break: break-word;
}

.preview-path {
  margin-top: 8px;
  font-size: 12px;
  color: var(--muted);
  word-break: break-all;
  line-height: 1.6;
}

.preview-links {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 18px 0;
}

.meta-list {
  margin: 0;
  border-top: 1px solid var(--border);
  padding-top: 8px;
}

.meta-list > div {
  display: flex;
  justify-content: space-between;
  gap: 18px;
  padding: 9px 0;
  border-bottom: 1px dashed var(--border);
  font-size: 13px;
}

.meta-list > div:last-child {
  border-bottom: 0;
}

.meta-list dt {
  color: var(--muted);
  flex: none;
}

.meta-list dd {
  margin: 0;
  text-align: right;
  word-break: break-all;
}

.editor-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 18px;
}

.editor-head h2 {
  font-size: 16px;
  font-weight: 600;
}

.editor-head p {
  margin-top: 4px;
  font-size: 12px;
}

.saved-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--green);
  flex: none;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px 16px;
}

.span-2 {
  grid-column: span 2;
}

.stars {
  display: flex;
  align-items: center;
  gap: 2px;
  height: 40px;
}

.star {
  display: grid;
  place-items: center;
  width: 30px;
  height: 32px;
  border: 0;
  background: transparent;
  color: var(--border-strong);
}

.star.is-on {
  color: var(--amber);
}

.star.is-on :deep(svg) {
  fill: currentColor;
}

.editor-foot {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--border);
}

.editor-foot .btn.is-fav {
  color: var(--pink);
  border-color: color-mix(in srgb, var(--pink) 40%, var(--border));
  background: color-mix(in srgb, var(--pink) 9%, transparent);
}

@media (max-width: 1000px) {
  .detail-grid {
    grid-template-columns: 1fr;
  }
}
</style>
