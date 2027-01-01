import { files, GB } from './sampleDrive'
import type { FileItem, Past, Volume, VolumeTrend } from './types'

const DAY = 86_400_000
const find = (name: string): FileItem | undefined => [...files.values()].find((file) => file.name === name)

/** Rich multi-partition cleanup history across the last 90 days for sample & live demo mode. */
export function samplePast(now = Date.now()): Past[] {
  return [
    { at: now - 1 * DAY + 3_600_000, title: 'Browser caches', size: 2.4 * GB, files: 11_420, how: 'delete', volume: 'C:\\', group: 'Caches' },
    { at: now - 2 * DAY, title: 'Go build cache', size: 6.8 * GB, files: 42_310, how: 'delete', volume: 'C:\\', group: 'Developer' },
    { at: now - 4 * DAY, title: 'D:\\Projects\\old-client\\node_modules', size: 3.1 * GB, files: 38_902, how: 'delete', volume: 'D:\\', group: 'Developer' },
    { at: now - 5 * DAY, title: 'Extra copies of files', size: 1.9 * GB, files: 14, how: 'recycle', volume: 'C:\\', group: 'Duplicates' },
    { at: now - 9 * DAY, title: 'Browser caches', size: 4.2 * GB, files: 18_204, how: 'delete', volume: 'C:\\', group: 'Caches' },
    { at: now - 9 * DAY, title: 'C:\\Users\\Nora\\Downloads\\old-backup.zip', size: 2.9 * GB, files: 1, how: 'recycle', volume: 'C:\\', group: 'Files' },
    { at: now - 16 * DAY, title: 'Windows update cache', size: 5.4 * GB, files: 6_180, how: 'delete', volume: 'C:\\', group: 'System' },
    { at: now - 21 * DAY, title: 'E:\\Archive\\2024-raw-takes.zip', size: 14.6 * GB, files: 1, how: 'recycle', volume: 'E:\\', group: 'Files' },
    { at: now - 26 * DAY, title: 'npm and pnpm caches', size: 3.7 * GB, files: 24_811, how: 'delete', volume: 'D:\\', group: 'Developer' },
    { at: now - 38 * DAY, title: 'Recycle bin', size: 8.3 * GB, files: 312, how: 'delete', volume: 'C:\\', group: 'System' },
    { at: now - 52 * DAY, title: 'E:\\Videos\\exports-draft-v2.mov', size: 19.2 * GB, files: 1, how: 'recycle', volume: 'E:\\', group: 'Files' },
    { at: now - 67 * DAY, title: 'Docker unused images', size: 11.4 * GB, files: 942, how: 'delete', volume: 'D:\\', group: 'Developer' },
    { at: now - 81 * DAY, title: 'Shader caches', size: 2.6 * GB, files: 4_810, how: 'delete', volume: 'C:\\', group: 'Caches' },
  ]
}

/** Realistic multi-day growth curves, forecasts, and recent heavy drivers for each sample partition. */
export function sampleTrends(volumes: Volume[], now = Date.now()): VolumeTrend[] {
  const rates: Record<string, number> = {
    'C:\\': 1.25 * GB,
    'D:\\': 0.55 * GB,
    'E:\\': 0.35 * GB,
    'F:\\': 0,
  }
  const grownByDrive: Record<string, [string, number][]> = {
    'C:\\': [['go-build', 6.4], ['Google', 2.1], ['Downloads', 1.4]],
    'D:\\': [['Projects', 3.6], ['Builds', 1.1]],
    'E:\\': [['Footage', 2.4]],
  }
  return volumes.map((v) => {
    const used = Math.max(0, v.total - v.free)
    const rate = rates[v.id] ?? 0
    const points = Array.from({ length: 14 }, (_, index) => {
      const daysAgo = 13 - index
      const jitter = Math.sin(index * 1.4) * rate * 0.25
      const u = Math.max(0, Math.min(v.total, Math.round(used - daysAgo * rate + (daysAgo === 0 ? 0 : jitter))))
      return { at: now - daysAgo * DAY, used: u, total: v.total, free: Math.max(0, v.total - u) }
    })
    const warnTarget = v.total * 0.9
    const daysToWarn = used >= warnTarget ? 0 : rate > 0 ? Math.ceil((warnTarget - used) / rate) : -1
    const daysToFull = used >= v.total ? 0 : rate > 0 ? Math.ceil((v.total - used) / rate) : -1
    const grown = (grownByDrive[v.id] ?? [])
      .map(([name, gb]) => ({ file: find(name), by: gb * GB }))
      .filter((one): one is { file: FileItem; by: number } => Boolean(one.file))
      .map(({ file, by }) => ({ id: file.id, path: file.path, size: file.size, by }))
    const recentFiles = [...files.values()]
      .filter((file) => file.path.startsWith(v.id) && !file.folder && file.kind !== 'bin' && file.size >= 50 * 1024 * 1024)
      .sort((a, b) => b.changed - a.changed || b.size - a.size)
      .slice(0, 8)
      .map((file, idx) => ({ ...file, changed: now - (idx * 2 + 1) * DAY }))

    return {
      volume: v.id,
      name: v.name,
      total: v.total,
      used,
      free: v.free,
      safe: v.safe,
      look: v.look,
      points,
      dailyRate: Math.round(rate),
      rateSource: rate > 0 ? 'snapshots' : 'none',
      weekChange: Math.round(rate * 7),
      since: now - 7 * DAY,
      daysToWarn,
      daysToFull,
      projected30: Math.min(v.total, Math.round(used + rate * 30)),
      projected90: Math.min(v.total, Math.round(used + rate * 90)),
      runwayGainDays: rate > 0 && v.safe > 0 ? Math.round(v.safe / rate) : 0,
      grown,
      recentFiles,
    }
  })
}
