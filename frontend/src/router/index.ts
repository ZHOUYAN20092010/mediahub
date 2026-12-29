import { createRouter, createWebHistory } from 'vue-router'

import { INGRESS_PREFIX } from '@/utils/base'
import { preferMobile } from '@/utils/device'

const router = createRouter({
  history: createWebHistory(INGRESS_PREFIX || '/'),
  routes: [
    {
      path: '/',
      redirect: (to) => ({ path: preferMobile() ? '/m' : '/pc', query: to.query }),
    },
    {
      path: '/pc',
      component: () => import('@/layouts/PcLayout.vue'),
      children: [
        { path: '', name: 'pc-home', component: () => import('@/views/pc/PcHomeView.vue'), meta: { title: '总览' } },
        { path: 'library', name: 'pc-library', component: () => import('@/views/pc/PcLibraryView.vue'), meta: { title: '资源库' } },
        { path: 'assets/:id', name: 'pc-asset', component: () => import('@/views/pc/PcAssetView.vue'), meta: { title: '资源详情' } },
        { path: 'nodes', name: 'pc-nodes', component: () => import('@/views/pc/PcNodesView.vue'), meta: { title: '节点与目录' } },
        { path: 'integrations', name: 'pc-integrations', component: () => import('@/views/pc/PcIntegrationsView.vue'), meta: { title: '第三方接入' } },
      ],
    },
    {
      path: '/m',
      component: () => import('@/layouts/MobileLayout.vue'),
      children: [
        { path: '', name: 'm-home', component: () => import('@/views/mobile/MobileHomeView.vue'), meta: { title: '首页', tab: 'home' } },
        { path: 'library', name: 'm-library', component: () => import('@/views/mobile/MobileLibraryView.vue'), meta: { title: '资源', tab: 'library' } },
        { path: 'nodes', name: 'm-nodes', component: () => import('@/views/mobile/MobileNodesView.vue'), meta: { title: '节点', tab: 'nodes' } },
        { path: 'settings', name: 'm-settings', component: () => import('@/views/mobile/MobileSettingsView.vue'), meta: { title: '我的', tab: 'settings' } },
        { path: 'assets/:id', name: 'm-asset', component: () => import('@/views/mobile/MobileAssetView.vue'), meta: { title: '资源详情', hideTab: true } },
      ],
    },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
  scrollBehavior: () => ({ top: 0 }),
})

router.afterEach((to) => {
  const title = to.meta.title as string | undefined
  document.title = title ? `${title} · 家庭资源中心` : '家庭资源中心'
})

export default router
