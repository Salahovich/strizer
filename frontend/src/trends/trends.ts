import type { FileItem, Growth, TrendPoint, VolumeTrend } from '../backend/types'
import { formatBytes } from '../lib/format'
import { t } from '../lib/lang'

export type Horizon = 30 | 90

export interface CombinedTrend {
  total: number
  used: number
  free: number
  safe: number
  look: number
  dailyRate: number
  weekChange: number
  since: number
  rateSource: 'snapshots' | 'recent' | 'none'
  daysToWarn: number
  daysToFull: number
  projected30: number
  projected90: number
  runwayGainDays: number
  points: TrendPoint[]
  soonest?: VolumeTrend
  grown: (Growth & { volume: string })[]
  recentFiles: (FileItem & { volume: string })[]
}

const DAY = 86_400_000
const dayKey = (ms: number): string => new Date(ms).toISOString().slice(0, 10)

/** Merges one or more partition trends into a single summary and aligned daily curve. */
export function combineTrends(list: VolumeTrend[]): CombinedTrend {
  const total = list.reduce((s, one) => s + one.total, 0)
  const used = list.reduce((s, one) => s + one.used, 0)
  const free = list.reduce((s, one) => s + one.free, 0)
  const safe = list.reduce((s, one) => s + one.safe, 0)
  const look = list.reduce((s, one) => s + one.look, 0)
  const dailyRate = list.reduce((s, one) => s + one.dailyRate, 0)
  const weekChange = list.reduce((s, one) => s + one.weekChange, 0)
  const sinces = list.map((one) => one.since).filter((v) => v > 0)
  const since = sinces.length ? Math.min(...sinces) : 0
  const rateSource = list.some((o) => o.rateSource === 'snapshots')
    ? 'snapshots'
    : list.some((o) => o.rateSource === 'recent')
      ? 'recent'
      : 'none'

  // Pick the most urgent partition (already >=90% first, then fewest days to warn/full).
  const urgency = (one: VolumeTrend): number => {
    if (one.daysToFull === 0) return 0
    if (one.daysToWarn === 0) return 1 + (one.daysToFull > 0 ? one.daysToFull / 10_000 : 0.9)
    if (one.daysToWarn > 0) return 10 + one.daysToWarn
    return 100_000
  }
  const soonest = [...list].sort((a, b) => urgency(a) - urgency(b))[0]

  const warnTarget = total * 0.9
  const daysToWarn = used >= warnTarget ? 0 : dailyRate > 0 ? Math.ceil((warnTarget - used) / dailyRate) : -1
  const daysToFull = used >= total ? 0 : dailyRate > 0 ? Math.ceil((total - used) / dailyRate) : -1
  const projected30 = Math.min(total, Math.max(0, used + dailyRate * 30))
  const projected90 = Math.min(total, Math.max(0, used + dailyRate * 90))
  const runwayGainDays = dailyRate > 0 && safe > 0 ? Math.min(3650, Math.round(safe / dailyRate)) : 0

  // Align daily points across volumes by calendar day.
  const allKeys = [...new Set(list.flatMap((v) => v.points.map((p) => dayKey(p.at))))].sort()
  const points: TrendPoint[] = allKeys.map((key) => {
    let u = 0
    let tot = 0
    let at = new Date(`${key}T12:00:00Z`).getTime()
    for (const v of list) {
      const exact = v.points.find((p) => dayKey(p.at) === key)
      const fallback = exact ?? v.points.filter((p) => dayKey(p.at) < key).at(-1) ?? v.points[0]
      if (fallback) {
        u += fallback.used
        tot += fallback.total
        if (exact) at = exact.at
      } else {
        u += v.used
        tot += v.total
      }
    }
    return { at, used: u, total: tot, free: Math.max(0, tot - u) }
  })

  const grown = list
    .flatMap((v) => v.grown.map((one) => ({ ...one, volume: v.volume })))
    .sort((a, b) => b.by - a.by)
  const recentFiles = list
    .flatMap((v) => v.recentFiles.map((one) => ({ ...one, volume: v.volume })))
    .sort((a, b) => b.size - a.size)

  return {
    total, used, free, safe, look, dailyRate, weekChange, since, rateSource,
    daysToWarn, daysToFull, projected30, projected90, runwayGainDays,
    points, soonest, grown, recentFiles,
  }
}

export function formatRunway(days: number): string {
  if (days === 0) return t('Reached')
  if (days < 0) return t('Stable')
  if (days === 1) return t('~1 day')
  if (days < 45) return t('~{0} days', days)
  if (days < 540) return t('~{0} months', Math.round(days / 30))
  return t('~{0} years', (days / 365).toFixed(1))
}

export function formatRate(dailyBytes: number): string {
  if (Math.abs(dailyBytes) < 1024 * 1024) return t('Stable')
  const sign = dailyBytes > 0 ? '+' : '−'
  return `${sign}${formatBytes(Math.abs(dailyBytes))}/day`
}

export function formatWeekly(bytes: number): string {
  if (Math.abs(bytes) < 5 * 1024 * 1024) return t('Steady')
  const sign = bytes > 0 ? '+' : '−'
  return `${sign}${formatBytes(Math.abs(bytes))}/wk`
}

export function buildForecastPoints(points: TrendPoint[], dailyRate: number, total: number, horizon: Horizon): TrendPoint[] {
  const last = points.at(-1)
  if (!last) return []
  const steps = horizon === 30 ? [10, 20, 30] : [30, 60, 90]
  return steps.map((d) => {
    const u = Math.min(total, Math.max(0, Math.round(last.used + dailyRate * d)))
    return { at: last.at + d * DAY, used: u, total, free: Math.max(0, total - u) }
  })
}
