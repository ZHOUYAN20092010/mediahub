<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'

import AppIcon from '@/components/AppIcon.vue'
import { useHubStore } from '@/stores/hub'
import { toggleTheme } from '@/utils/theme'

const store = useHubStore()
const route = useRoute()
const dark = ref(false)

const hideTab = computed(() => Boolean(route.meta.hideTab))
const activeTab = computed(() => String(route.meta.tab ?? ''))

const bar = ref<HTMLElement | null>(null)
const indicator = ref({ left: 0, top: 0, width: 0, height: 0, ready: false })
const fading = ref(false)
const shaking = ref(false)
let observer: ResizeObserver | undefined
let fadeTimer: ReturnType<typeof setTimeout> | undefined
let shakeTimer: ReturnType<typeof setTimeout> | undefined
let frame = 0

const TABS = [
  { to: '/m', tab: 'home', label: '首页', icon: 'home' },
  { to: '/m/library', tab: 'library', label: '资源', icon: 'library' },
  { to: '/m/nodes', tab: 'nodes', label: '节点', icon: 'nodes' },
  { to: '/m/settings', tab: 'settings', label: '我的', icon: 'settings' },
]

function onTheme() {
  dark.value = toggleTheme()
}

function measure() {
  const el = bar.value
  if (!el) return
  const index = TABS.findIndex((t) => t.tab === activeTab.value)
  const link = el.querySelectorAll<HTMLElement>('a.m-tab')[index]
  if (!link) return
  indicator.value = {
    left: link.offsetLeft,
    top: link.offsetTop,
    width: link.offsetWidth,
    height: link.offsetHeight,
    ready: true,
  }
}

function triggerFade() {
  fading.value = false
  if (fadeTimer) clearTimeout(fadeTimer)
  requestAnimationFrame(() => {
    fading.value = true
    fadeTimer = setTimeout(() => (fading.value = false), 680)
  })
}

function shake() {
  shaking.value = false
  if (shakeTimer) clearTimeout(shakeTimer)
  cancelAnimationFrame(frame)
  frame = requestAnimationFrame(() => {
    shaking.value = true
    shakeTimer = setTimeout(() => (shaking.value = false), 460)
  })
}

function onTabClick(tab: string, event: MouseEvent) {
  if (tab !== activeTab.value) return
  event.preventDefault()
  shake()
}

watch(activeTab, () => {
  triggerFade()
  void nextTick(measure)
})

onMounted(() => {
  void store.refreshAll()
  void nextTick(measure)
  observer = new ResizeObserver(measure)
  if (bar.value) observer.observe(bar.value)
  void document.fonts.ready.then(measure)
})
onBeforeUnmount(() => {
  observer?.disconnect()
  if (fadeTimer) clearTimeout(fadeTimer)
  if (shakeTimer) clearTimeout(shakeTimer)
  cancelAnimationFrame(frame)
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

    <nav v-if="!hideTab" ref="bar" class="m-tabbar" :class="{ 'is-shaking': shaking }" aria-label="底部导航">
      <span
        class="m-tab-indicator"
        :class="{ 'is-ready': indicator.ready, 'is-fading': fading }"
        :style="{
          width: `${indicator.width}px`,
          height: `${indicator.height}px`,
          transform: `translate(${indicator.left}px, ${indicator.top}px)`,
        }"
        aria-hidden="true"
      />
      <RouterLink
        v-for="t in TABS"
        :key="t.tab"
        :to="t.to"
        class="m-tab"
        :class="{ 'is-active': route.meta.tab === t.tab, 'is-shaking': shaking && activeTab === t.tab }"
        @click="onTabClick(t.tab, $event)"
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

.m-tab-indicator {
  position: absolute;
  top: 0;
  left: 0;
  z-index: 0;
  border-radius: 12px;
  background: color-mix(in srgb, var(--text) 7%, transparent);
  opacity: 0;
  pointer-events: none;
  transition:
    transform 620ms cubic-bezier(0.22, 0.8, 0.24, 1),
    width 620ms cubic-bezier(0.22, 0.8, 0.24, 1),
    height 620ms cubic-bezier(0.22, 0.8, 0.24, 1),
    opacity 200ms ease;
}
.m-tab-indicator.is-ready { opacity: 1; }
.m-tab-indicator.is-fading { animation: m-tab-ind-fade 600ms cubic-bezier(0.22, 0.8, 0.24, 1); }
@keyframes m-tab-ind-fade { from { opacity: 0.25; } to { opacity: 1; } }

.m-tab {
  position: relative;
  z-index: 1;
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
  color: var(--text);
  background: transparent;
}

.m-tabbar.is-shaking { animation: m-bar-shake 360ms ease; }
.m-tab.is-shaking { animation: m-tab-shake 360ms ease; }
@keyframes m-bar-shake {
  0%, 100% { translate: 0 0; }
  25% { translate: -1px 0; }
  50% { translate: 1px 0; }
  75% { translate: -0.5px 0; }
}
@keyframes m-tab-shake {
  0%, 100% { translate: 0 0; scale: 1; }
  20% { translate: -2px 0; scale: 0.98; }
  40% { translate: 2px 0; scale: 1.01; }
  60% { translate: -1.5px 0; scale: 0.99; }
  80% { translate: 1px 0; scale: 1; }
}

/* 移动端主操作与选中态：中性半透明玻璃，替换高饱和蓝色 */
.m-logo {
  background: color-mix(in srgb, var(--text) 8%, transparent);
  color: var(--text);
  border: 1px solid var(--border);
  -webkit-backdrop-filter: blur(14px);
  backdrop-filter: blur(14px);
}
.m-shell :deep(.btn-primary) {
  background: color-mix(in srgb, var(--surface) 62%, transparent);
  border-color: var(--border-strong);
  color: var(--text);
  -webkit-backdrop-filter: blur(14px) saturate(150%);
  backdrop-filter: blur(14px) saturate(150%);
}
.m-shell :deep(.btn-primary:hover:not(:disabled)) {
  background: var(--surface-2);
  border-color: var(--border-strong);
}
.m-shell :deep(.chip.is-active) {
  background: color-mix(in srgb, var(--text) 8%, transparent);
  border-color: var(--border-strong);
  color: var(--text);
}
</style>
