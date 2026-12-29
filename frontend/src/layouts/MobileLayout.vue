<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import { toggleTheme } from '@/utils/theme'

const store = useHubStore()
const route = useRoute()
const dark = ref(false)

const hideTab = computed(() => Boolean(route.meta.hideTab))

const TABS = [
  { to: '/m', tab: 'home', label: '首页', icon: 'home' },
  { to: '/m/library', tab: 'library', label: '资源', icon: 'library' },
  { to: '/m/nodes', tab: 'nodes', label: '节点', icon: 'nodes' },
  { to: '/m/settings', tab: 'settings', label: '我的', icon: 'settings' },
]

function onTheme() {
  dark.value = toggleTheme()
}

onMounted(() => {
  void store.refreshAll()
})
</script>

<template>
  <div class="m-shell">
    <header v-if="!hideTab" class="m-header">
      <div class="m-brand">
        <span class="m-logo"><AppIcon name="library" :size="18" /></span>
        <span>
          <strong>家庭资源中心</strong>
          <small>{{ store.stats?.total ?? 0 }} 个资源在库</small>
        </span>
      </div>
      <button type="button" class="m-theme" :aria-label="dark ? '浅色模式' : '深色模式'" @click="onTheme">
        <AppIcon :name="dark ? 'sun' : 'moon'" :size="18" />
      </button>
    </header>

    <main class="m-main" :class="{ 'has-tab': !hideTab }">
      <div v-if="store.error && !hideTab" class="error-banner m-error">
        <span>{{ store.error }}</span>
        <button type="button" class="btn btn-sm btn-ghost" @click="store.error = ''">关闭</button>
      </div>
      <RouterView v-slot="{ Component, route: current }">
        <component :is="Component" :key="current.fullPath" />
      </RouterView>
    </main>

    <nav v-if="!hideTab" class="m-tabbar" aria-label="底部导航">
      <RouterLink
        v-for="t in TABS"
        :key="t.tab"
        :to="t.to"
        class="m-tab"
        :class="{ 'is-active': route.meta.tab === t.tab }"
      >
        <AppIcon :name="t.icon" :size="21" />
        <span>{{ t.label }}</span>
      </RouterLink>
    </nav>
  </div>
</template>

<style scoped>
.m-shell {
  min-height: 100vh;
  max-width: 560px;
  margin: 0 auto;
  background: var(--bg);
  position: relative;
}

.m-header {
  position: sticky;
  top: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: calc(var(--safe-top) + 12px) 16px 12px;
  background: color-mix(in srgb, var(--bg) 88%, transparent);
  backdrop-filter: blur(14px);
  border-bottom: 1px solid var(--border);
}

.m-brand {
  display: flex;
  align-items: center;
  gap: 10px;
}

.m-logo {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: var(--accent);
  color: #fff;
}

.m-brand strong {
  display: block;
  font-size: 16px;
  font-weight: 600;
  line-height: 1.2;
}

.m-brand small {
  display: block;
  margin-top: 2px;
  font-size: 11px;
  color: var(--muted);
}

.m-theme {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border: 1px solid var(--border);
  border-radius: 50%;
  background: var(--surface);
  color: var(--text-2);
}

.m-main {
  padding: 14px 16px 24px;
}

.m-main.has-tab {
  padding-bottom: calc(84px + var(--safe-bottom));
}

.m-error {
  margin-bottom: 12px;
}

.m-tabbar {
  position: fixed;
  left: 50%;
  bottom: 0;
  transform: translateX(-50%);
  width: 100%;
  max-width: 560px;
  z-index: 30;
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  padding: 6px 8px calc(6px + var(--safe-bottom));
  background: color-mix(in srgb, var(--surface) 92%, transparent);
  backdrop-filter: blur(16px);
  border-top: 1px solid var(--border);
}

.m-tab {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  height: 54px;
  border-radius: 12px;
  color: var(--muted);
  font-size: 11px;
  font-weight: 500;
}

.m-tab.is-active {
  color: var(--accent);
  background: var(--accent-soft);
}
</style>
