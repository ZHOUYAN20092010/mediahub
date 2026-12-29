<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import { toggleTheme } from '@/utils/theme'

const store = useHubStore()
const route = useRoute()
const router = useRouter()
const draft = ref(store.filters.q)
const dark = ref(false)

const NAV = [
  { to: '/pc', name: 'pc-home', label: '总览', icon: 'home', exact: true },
  { to: '/pc/library', name: 'pc-library', label: '资源库', icon: 'library' },
  { to: '/pc/nodes', name: 'pc-nodes', label: '节点与目录', icon: 'nodes' },
  { to: '/pc/integrations', name: 'pc-integrations', label: '第三方接入', icon: 'link' },
]

watch(
  () => store.filters.q,
  (v) => {
    if (route.name !== 'pc-library') draft.value = v
  },
)

function submitSearch() {
  store.filters.q = draft.value.trim()
  if (route.name !== 'pc-library') {
    void router.push({ path: '/pc/library' })
  } else {
    void store.fetchAssets(true)
  }
}

function onTheme() {
  dark.value = toggleTheme()
}

onMounted(() => {
  void store.refreshAll()
})
</script>

<template>
  <div class="pc-shell">
    <aside class="pc-side">
      <RouterLink to="/pc" class="pc-logo">
        <span class="pc-logo-mark"><AppIcon name="library" :size="19" /></span>
        <span>
          <strong>家庭资源中心</strong>
          <small>RESOURCE HUB</small>
        </span>
      </RouterLink>

      <nav class="pc-nav" aria-label="主导航">
        <RouterLink
          v-for="item in NAV"
          :key="item.to"
          :to="item.to"
          class="pc-nav-item"
          :class="{ 'is-active': item.exact ? route.name === item.name : route.path.startsWith(item.to) }"
        >
          <AppIcon :name="item.icon" :size="18" />
          <span>{{ item.label }}</span>
        </RouterLink>
      </nav>

      <div class="pc-side-card">
        <div class="pc-side-card-head">
          <span class="dot" :class="{ online: (store.stats?.online_nodes ?? 0) > 0 }"></span>
          <span>节点状态</span>
        </div>
        <strong>{{ store.stats?.online_nodes ?? 0 }} / {{ store.stats?.node_count ?? 0 }} 在线</strong>
        <small>索引 {{ store.stats?.total ?? 0 }} 个资源 · {{ store.sources.length }} 个目录</small>
        <RouterLink to="/pc/nodes" class="pc-side-link">
          管理节点 <AppIcon name="chevronRight" :size="14" />
        </RouterLink>
      </div>

      <div class="pc-side-foot">
        <span>v{{ store.system?.version ?? '0.1.0' }}</span>
        <span>API {{ store.system?.api_version ?? 'v1' }}</span>
      </div>
    </aside>

    <div class="pc-main-col">
      <header class="pc-topbar">
        <div class="pc-crumb">
          <span class="pc-crumb-kicker">{{ store.system?.name ?? '家庭资源中心' }}</span>
          <span class="pc-crumb-title">{{ (route.meta.title as string) ?? '' }}</span>
        </div>

        <div class="pc-top-actions">
          <form class="pc-search" @submit.prevent="submitSearch">
            <AppIcon name="search" :size="16" />
            <input v-model="draft" placeholder="搜索标题、文件名、作者、标签…" aria-label="搜索资源" />
            <kbd>Enter</kbd>
          </form>
          <button type="button" class="btn btn-icon btn-ghost" :aria-label="dark ? '切换到浅色' : '切换到深色'" @click="onTheme">
            <AppIcon :name="dark ? 'sun' : 'moon'" :size="18" />
          </button>
          <RouterLink to="/pc/nodes" class="btn btn-primary">
            <AppIcon name="plus" :size="16" />
            添加目录
          </RouterLink>
        </div>
      </header>

      <main class="pc-content">
        <div v-if="store.error" class="error-banner" style="margin-bottom: 18px">
          <span>{{ store.error }}</span>
          <button type="button" class="btn btn-sm btn-ghost" @click="store.error = ''">关闭</button>
        </div>
        <RouterView v-slot="{ Component, route: current }">
          <component :is="Component" :key="current.fullPath" />
        </RouterView>
      </main>
    </div>
  </div>
</template>

<style scoped>
.pc-shell {
  display: flex;
  min-height: 100vh;
  background: var(--bg);
}

.pc-side {
  position: sticky;
  top: 0;
  align-self: flex-start;
  width: 236px;
  height: 100vh;
  display: flex;
  flex-direction: column;
  gap: 22px;
  padding: 22px 16px 18px;
  background: #0f1623;
  color: #e6edf7;
  flex: none;
}

.pc-logo {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 2px 6px;
}

.pc-logo-mark {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border-radius: 11px;
  background: #2563eb;
  color: #fff;
  flex: none;
}

.pc-logo strong {
  display: block;
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0.01em;
}

.pc-logo small {
  display: block;
  margin-top: 1px;
  font-size: 10px;
  letter-spacing: 0.16em;
  color: #7f8da3;
}

.pc-nav {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.pc-nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 40px;
  padding: 0 12px;
  border-radius: 10px;
  color: #a8b5c8;
  font-size: 14px;
  transition: background 0.15s, color 0.15s;
}

.pc-nav-item:hover {
  background: rgba(255, 255, 255, 0.06);
  color: #fff;
}

.pc-nav-item.is-active {
  background: rgba(79, 140, 255, 0.18);
  color: #fff;
  font-weight: 500;
  box-shadow: inset 2px 0 0 #4f8cff;
}

.pc-side-card {
  margin-top: auto;
  padding: 14px;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.08);
}

.pc-side-card-head {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #93a2b8;
}

.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #64748b;
}

.dot.online {
  background: #34d399;
  box-shadow: 0 0 0 3px rgba(52, 211, 153, 0.18);
}

.pc-side-card strong {
  display: block;
  margin-top: 8px;
  font-size: 18px;
  font-weight: 600;
}

.pc-side-card small {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  color: #93a2b8;
  line-height: 1.5;
}

.pc-side-link {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  margin-top: 10px;
  font-size: 12px;
  color: #8fb4ff;
}

.pc-side-link:hover {
  color: #c4d9ff;
}

.pc-side-foot {
  display: flex;
  justify-content: space-between;
  padding: 0 6px;
  font-size: 11px;
  color: #607087;
}

.pc-main-col {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.pc-topbar {
  position: sticky;
  top: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  height: 66px;
  padding: 0 28px;
  background: color-mix(in srgb, var(--bg) 86%, transparent);
  backdrop-filter: blur(12px);
  border-bottom: 1px solid var(--border);
}

.pc-crumb {
  min-width: 0;
}

.pc-crumb-kicker {
  display: block;
  font-size: 11px;
  color: var(--muted);
  letter-spacing: 0.08em;
}

.pc-crumb-title {
  display: block;
  font-size: 16px;
  font-weight: 600;
}

.pc-top-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.pc-search {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 340px;
  height: 38px;
  padding: 0 10px 0 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
  color: var(--muted);
}

.pc-search:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 14%, transparent);
}

.pc-search input {
  flex: 1;
  min-width: 0;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--text);
  font-size: 13px;
}

.pc-search kbd {
  padding: 1px 6px;
  border: 1px solid var(--border);
  border-radius: 5px;
  font-size: 11px;
  font-family: inherit;
  color: var(--muted);
  background: var(--surface-2);
}

.pc-content {
  padding: 26px 28px 40px;
  max-width: 1400px;
  width: 100%;
}

@media (max-width: 1080px) {
  .pc-side {
    width: 204px;
  }
  .pc-search {
    width: 240px;
  }
}
</style>
