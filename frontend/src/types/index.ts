export interface AssetLink {
  integration_id: number
  name: string
  kind: string
  url: string
}

export interface Asset {
  id: number
  node_id: string
  node_name?: string
  source_id: number
  source_name?: string
  path: string
  rel_path: string
  name: string
  ext: string
  kind: string
  size: number
  mtime: string
  title: string
  creator: string
  year: number
  series: string
  tags: string[]
  favorite: boolean
  rating: number
  meta: Record<string, unknown>
  links?: AssetLink[]
  created_at: string
  updated_at: string
}

export interface AssetPatch {
  title?: string
  creator?: string
  series?: string
  year?: number
  tags?: string[]
  favorite?: boolean
  rating?: number
}

export interface NodeInfo {
  id: string
  name: string
  kind: 'hub' | 'agent'
  address: string
  version: string
  capabilities: string[]
  status: 'online' | 'offline'
  last_seen: string
  created_at: string
}

export interface Source {
  id: number
  node_id: string
  node_name?: string
  name: string
  root_path: string
  read_only: boolean
  enabled: boolean
  last_scan_at: string
  asset_count: number
  created_at: string
  scan_running: boolean
  scan_error?: string
}

export interface ScanStatus {
  source_id: number
  running: boolean
  started_at?: string
  scanned: number
  added: number
  updated: number
  removed: number
  error?: string
}

export interface Integration {
  id: number
  name: string
  kind: string
  url_template: string
  enabled: boolean
  created_at: string
}

export interface KindStat {
  kind: string
  count: number
  size: number
}

export interface Stats {
  total: number
  total_size: number
  favorites: number
  node_count: number
  online_nodes: number
  source_count: number
  by_kind: KindStat[]
  recent: Asset[]
}

export interface Paginated<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export interface ListResponse<T> {
  items: T[]
}

export interface SystemInfo {
  name: string
  version: string
  mode: string
  node_id: string
  api_version: string
  metadata_providers: string[]
  integration_kinds: string[]
  playback: string
}

export interface ScanTrigger {
  source_id: number
  running: boolean
  message: string
  started_at?: string
}
