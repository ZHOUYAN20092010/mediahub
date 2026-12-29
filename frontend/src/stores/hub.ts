import { defineStore } from 'pinia'
import { reactive, ref } from 'vue'

import { api, getApiToken } from '@/api/client'
import type {
  Asset,
  AssetPatch,
  Integration,
  ListResponse,
  NodeInfo,
  Paginated,
  ScanStatus,
  ScanTrigger,
  Source,
  Stats,
  SystemInfo,
} from '@/types'

export interface AssetFilters {
  q: string
  kind: string
  sourceId: number
  tag: string
  favorite: boolean
  sort: string
}

const PAGE_SIZE = 24

function errorMessage(err: unknown): string {
  return err instanceof Error ? err.message : '操作失败'
}

export const useHubStore = defineStore('hub', () => {
  const stats = ref<Stats | null>(null)
  const system = ref<SystemInfo | null>(null)
  const nodes = ref<NodeInfo[]>([])
  const sources = ref<Source[]>([])
  const integrations = ref<Integration[]>([])
  const tags = ref<string[]>([])

  const assets = ref<Asset[]>([])
  const total = ref(0)
  const page = ref(1)
  const filters = reactive<AssetFilters>({
    q: '',
    kind: '',
    sourceId: 0,
    tag: '',
    favorite: false,
    sort: 'recent',
  })

  const loading = ref(false)
  const loadingMore = ref(false)
  const error = ref('')
  const scanning = ref<number | null>(null)
  const token = ref(getApiToken())

  function setToken(value: string) {
    token.value = value.trim()
    try {
      if (token.value) localStorage.setItem('mediahub:token', token.value)
      else localStorage.removeItem('mediahub:token')
    } catch {
      /* ignore private mode */
    }
  }

  function resetFilters() {
    filters.q = ''
    filters.kind = ''
    filters.sourceId = 0
    filters.tag = ''
    filters.favorite = false
    filters.sort = 'recent'
  }

  let fetchSeq = 0

  async function fetchAssets(reset = true) {
    const seq = ++fetchSeq
    if (reset) {
      loading.value = true
      page.value = 1
    } else {
      loadingMore.value = true
    }
    error.value = ''
    const params = new URLSearchParams()
    if (filters.q.trim()) params.set('q', filters.q.trim())
    if (filters.kind) params.set('kind', filters.kind)
    if (filters.sourceId) params.set('source_id', String(filters.sourceId))
    if (filters.tag) params.set('tag', filters.tag)
    if (filters.favorite) params.set('favorite', '1')
    params.set('sort', filters.sort)
    params.set('page', String(reset ? 1 : page.value + 1))
    params.set('page_size', String(PAGE_SIZE))
    try {
      const res = await api.get<Paginated<Asset>>(`/api/v1/assets?${params.toString()}`)
      if (seq !== fetchSeq) return
      if (reset) assets.value = res.items
      else {
        assets.value = [...assets.value, ...res.items]
        page.value = res.page
      }
      total.value = res.total
    } catch (err) {
      if (seq === fetchSeq) error.value = errorMessage(err)
    } finally {
      if (seq === fetchSeq) {
        loading.value = false
        loadingMore.value = false
      }
    }
  }

  async function loadMore() {
    if (loading.value || loadingMore.value || assets.value.length >= total.value) return
    await fetchAssets(false)
  }

  async function fetchStats() {
    try {
      stats.value = await api.get<Stats>('/api/v1/stats')
    } catch (err) {
      error.value = errorMessage(err)
    }
  }

  async function fetchSystem() {
    try {
      system.value = await api.get<SystemInfo>('/api/v1/system/info')
    } catch {
      /* non-blocking */
    }
  }

  async function fetchNodes() {
    try {
      const res = await api.get<ListResponse<NodeInfo>>('/api/v1/nodes')
      nodes.value = res.items
    } catch (err) {
      error.value = errorMessage(err)
    }
  }

  async function fetchSources() {
    try {
      const res = await api.get<ListResponse<Source>>('/api/v1/sources')
      sources.value = res.items
    } catch (err) {
      error.value = errorMessage(err)
    }
  }

  async function fetchIntegrations() {
    try {
      const res = await api.get<ListResponse<Integration>>('/api/v1/integrations')
      integrations.value = res.items
    } catch (err) {
      error.value = errorMessage(err)
    }
  }

  async function fetchTags() {
    try {
      const res = await api.get<{ tags: string[] }>('/api/v1/tags')
      tags.value = res.tags
    } catch {
      /* non-blocking */
    }
  }

  async function refreshAll() {
    await Promise.all([
      fetchStats(),
      fetchSystem(),
      fetchNodes(),
      fetchSources(),
      fetchIntegrations(),
      fetchTags(),
      fetchAssets(true),
    ])
  }

  async function waitForScan(sourceId: number) {
    scanning.value = sourceId
    try {
      for (let i = 0; i < 240; i++) {
        await new Promise((r) => setTimeout(r, 700))
        const st = await api.get<ScanStatus>(`/api/v1/sources/${sourceId}/status`)
        if (!st.running) {
          if (st.error) error.value = `扫描失败：${st.error}`
          break
        }
      }
    } catch {
      /* polling is best-effort */
    } finally {
      scanning.value = null
      await Promise.all([fetchSources(), fetchStats(), fetchAssets(true), fetchNodes()])
    }
  }

  async function createSource(rootPath: string, name = '') {
    const src = await api.post<Source>('/api/v1/sources', {
      root_path: rootPath.trim(),
      name: name.trim(),
      read_only: true,
    })
    await fetchSources()
    void waitForScan(src.id)
    return src
  }

  async function scanSource(id: number) {
    error.value = ''
    try {
      await api.post<ScanTrigger>(`/api/v1/sources/${id}/scan`)
      void waitForScan(id)
    } catch (err) {
      error.value = errorMessage(err)
    }
  }

  async function deleteSource(id: number) {
    error.value = ''
    try {
      await api.del(`/api/v1/sources/${id}`)
      await Promise.all([fetchSources(), fetchStats(), fetchAssets(true), fetchNodes()])
    } catch (err) {
      error.value = errorMessage(err)
    }
  }

  async function deleteNode(id: string) {
    error.value = ''
    try {
      await api.del(`/api/v1/nodes/${id}`)
      await Promise.all([fetchNodes(), fetchSources(), fetchStats()])
    } catch (err) {
      error.value = errorMessage(err)
    }
  }

  async function getAsset(id: number): Promise<Asset> {
    return api.get<Asset>(`/api/v1/assets/${id}`)
  }

  async function updateAsset(id: number, patch: AssetPatch): Promise<Asset> {
    const updated = await api.patch<Asset>(`/api/v1/assets/${id}`, patch)
    const idx = assets.value.findIndex((a) => a.id === id)
    if (idx >= 0) assets.value[idx] = updated
    if (stats.value) {
      const ri = stats.value.recent.findIndex((a) => a.id === id)
      if (ri >= 0) stats.value.recent[ri] = updated
    }
    void fetchTags()
    return updated
  }

  async function createIntegration(payload: { name: string; kind: string; url_template: string }) {
    const it = await api.post<Integration>('/api/v1/integrations', payload)
    await fetchIntegrations()
    if (assets.value.length) void fetchAssets(true)
    return it
  }

  async function deleteIntegration(id: number) {
    await api.del(`/api/v1/integrations/${id}`)
    await fetchIntegrations()
    if (assets.value.length) void fetchAssets(true)
  }

  return {
    stats,
    system,
    nodes,
    sources,
    integrations,
    tags,
    assets,
    total,
    page,
    filters,
    loading,
    loadingMore,
    error,
    scanning,
    token,
    setToken,
    resetFilters,
    fetchAssets,
    loadMore,
    fetchStats,
    fetchSystem,
    fetchNodes,
    fetchSources,
    fetchIntegrations,
    fetchTags,
    refreshAll,
    createSource,
    scanSource,
    deleteSource,
    deleteNode,
    getAsset,
    updateAsset,
    createIntegration,
    deleteIntegration,
  }
})
