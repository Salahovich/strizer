import type { Past, Volume } from '../backend/types'

export type RangeDays = 7 | 30 | 90

export const RANGES: { days: RangeDays; label: string }[] = [
  { days: 7, label: '7 days' },
  { days: 30, label: '30 days' },
  { days: 90, label: '90 days' },
]

const DAY = 86_400_000

const startOfDay = (ms: number): number => {
  const d = new Date(ms)
  d.setHours(0, 0, 0, 0)
  return d.getTime()
}

/** Infers partition for legacy entries missing an explicit volume field. */
export function volumeOf(entry: Past, volumes: Volume[]): string {
  if (entry.volume) return entry.volume
  const lower = entry.title.toLowerCase()
  let best = ''
  for (const v of volumes) {
    if (lower.startsWith(v.id.toLowerCase()) && v.id.length > best.length) best = v.id
  }
  return best
}

/** Infers a readable category label for an entry. */
export function groupOf(entry: Past): string {
  if (entry.group) return entry.group
  if (/^[A-Za-z]:\\|^\//.test(entry.title)) return 'Files'
  if (/recycle bin/i.test(entry.title)) return 'System'
  if (/cache|shader|temp/i.test(entry.title)) return 'Caches'
  if (/copy|copies|duplicate/i.test(entry.title)) return 'Duplicates'
  return 'Cleanup'
}

/** Filters entries to those inside the last N days (inclusive of today). */
export function inRange(entries: Past[], days: RangeDays, now = Date.now()): Past[] {
  const cutoff = startOfDay(now) - (days - 1) * DAY
  return entries.filter(({ at }) => at >= cutoff)
}

export interface PartitionSummary {
  volume: string
  name: string
  total: number
  freed: number
  recycled: number
  files: number
  actions: number
}

export function partitionSummaries(entries: Past[], volumes: Volume[]): PartitionSummary[] {
  const map = new Map<string, PartitionSummary>()
  for (const v of volumes) {
    map.set(v.id, { volume: v.id, name: v.name, total: 0, freed: 0, recycled: 0, files: 0, actions: 0 })
  }
  for (const entry of entries) {
    const id = volumeOf(entry, volumes)
    if (!id) continue
    let card = map.get(id)
    if (!card) {
      card = { volume: id, name: '', total: 0, freed: 0, recycled: 0, files: 0, actions: 0 }
      map.set(id, card)
    }
    card.total += entry.size
    if (entry.how === 'recycle') card.recycled += entry.size
    else card.freed += entry.size
    card.files += entry.files
    card.actions += 1
  }
  return [...map.values()]
}

export interface Bucket {
  start: number
  end: number
  label: string
  freed: number
  recycled: number
  total: number
  files: number
  actions: number
}

export function buildBuckets(entries: Past[], days: RangeDays, now = Date.now()): Bucket[] {
  const today = startOfDay(now)
  const stepDays = days === 7 ? 1 : days === 30 ? 2 : 7
  const count = Math.ceil(days / stepDays)
  const firstStart = today - (count * stepDays - 1) * DAY

  const buckets: Bucket[] = Array.from({ length: count }, (_, i) => {
    const start = firstStart + i * stepDays * DAY
    const end = start + stepDays * DAY - 1
    const d = new Date(start)
    const label =
      days === 7
        ? d.toLocaleDateString('en', { weekday: 'short' })
        : d.toLocaleDateString('en', { day: 'numeric', month: 'short' })
    return { start, end, label, freed: 0, recycled: 0, total: 0, files: 0, actions: 0 }
  })

  for (const entry of entries) {
    const idx = Math.floor((entry.at - firstStart) / (stepDays * DAY))
    if (idx < 0 || idx >= buckets.length) continue
    const b = buckets[idx]!
    b.total += entry.size
    if (entry.how === 'recycle') b.recycled += entry.size
    else b.freed += entry.size
    b.files += entry.files
    b.actions += 1
  }
  return buckets
}

export interface CategorySlice {
  group: string
  size: number
  files: number
  actions: number
  share: number
}

export function categoryBreakdown(entries: Past[]): CategorySlice[] {
  const byGroup = new Map<string, { size: number; files: number; actions: number }>()
  let grand = 0
  for (const entry of entries) {
    const g = groupOf(entry)
    const prev = byGroup.get(g) ?? { size: 0, files: 0, actions: 0 }
    prev.size += entry.size
    prev.files += entry.files
    prev.actions += 1
    byGroup.set(g, prev)
    grand += entry.size
  }
  return [...byGroup.entries()]
    .map(([group, stats]) => ({ group, ...stats, share: grand > 0 ? stats.size / grand : 0 }))
    .sort((a, b) => b.size - a.size)
}
