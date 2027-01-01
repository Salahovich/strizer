import { describe, expect, it } from 'vitest'
import type { VolumeTrend } from '../backend/types'
import { buildForecastPoints, combineTrends, formatRunway } from './trends'

const GB = 1024 ** 3
const DAY = 86_400_000
const NOW = new Date('2027-01-01T12:00:00Z').getTime()

describe('trends helpers', () => {
  const drives: VolumeTrend[] = [
    {
      volume: 'C:\\', name: 'Windows', total: 500 * GB, used: 460 * GB, free: 40 * GB, safe: 20 * GB, look: 5 * GB,
      points: [
        { at: NOW - 2 * DAY, used: 456 * GB, total: 500 * GB, free: 44 * GB },
        { at: NOW, used: 460 * GB, total: 500 * GB, free: 40 * GB },
      ],
      dailyRate: 2 * GB, rateSource: 'snapshots', weekChange: 14 * GB, since: NOW - 2 * DAY,
      daysToWarn: 0, daysToFull: 20, projected30: 500 * GB, projected90: 500 * GB, runwayGainDays: 10,
      grown: [{ id: 1, path: 'C:\\cache', size: 12 * GB, by: 4 * GB }],
      recentFiles: [],
    },
    {
      volume: 'D:\\', name: 'Work', total: 500 * GB, used: 200 * GB, free: 300 * GB, safe: 5 * GB, look: 0,
      points: [
        { at: NOW - 2 * DAY, used: 198 * GB, total: 500 * GB, free: 302 * GB },
        { at: NOW, used: 200 * GB, total: 500 * GB, free: 300 * GB },
      ],
      dailyRate: 1 * GB, rateSource: 'snapshots', weekChange: 7 * GB, since: NOW - 2 * DAY,
      daysToWarn: 250, daysToFull: 300, projected30: 230 * GB, projected90: 290 * GB, runwayGainDays: 5,
      grown: [{ id: 2, path: 'D:\\builds', size: 20 * GB, by: 6 * GB }],
      recentFiles: [],
    },
  ]

  it('combines multi-partition totals, soonest partition, and sorted growth drivers', () => {
    const combined = combineTrends(drives)
    expect(combined.total).toBe(1000 * GB)
    expect(combined.used).toBe(660 * GB)
    expect(combined.dailyRate).toBe(3 * GB)
    expect(combined.soonest?.volume).toBe('C:\\')
    expect(combined.grown[0]?.path).toBe('D:\\builds')
    expect(combined.points).toHaveLength(2)
    expect(combined.points[1]?.used).toBe(660 * GB)
  })

  it('builds clamped forecast points and readable runway labels', () => {
    const proj = buildForecastPoints(drives[0]!.points, 2 * GB, 500 * GB, 30)
    expect(proj).toHaveLength(3)
    expect(proj[2]?.used).toBe(500 * GB)
    expect(formatRunway(0)).toBe('Reached')
    expect(formatRunway(-1)).toBe('Stable')
    expect(formatRunway(14)).toBe('~14 days')
  })
})
