export interface KindMeta {
  label: string
  tone: string
  icon: string
}

export const KIND_META: Record<string, KindMeta> = {
  video: { label: '视频', tone: 'blue', icon: 'video' },
  audio: { label: '音乐', tone: 'green', icon: 'audio' },
  book: { label: '书籍', tone: 'amber', icon: 'book' },
  image: { label: '图片', tone: 'pink', icon: 'image' },
  doc: { label: '文档', tone: 'teal', icon: 'doc' },
  other: { label: '其他', tone: 'gray', icon: 'other' },
}

export function kindMeta(kind: string): KindMeta {
  return KIND_META[kind] ?? KIND_META.other
}

export function formatSize(bytes: number): string {
  if (!bytes || bytes < 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  let value = bytes
  let i = 0
  while (value >= 1024 && i < units.length - 1) {
    value /= 1024
    i++
  }
  return `${value >= 100 || i === 0 ? value.toFixed(0) : value.toFixed(1)} ${units[i]}`
}

export function formatDate(iso: string): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

export function formatDateTime(iso: string): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${formatDate(iso)} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export function shortenPath(path: string, max = 42): string {
  if (path.length <= max) return path
  return '…' + path.slice(-(max - 1))
}
