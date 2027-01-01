import { describe, expect, it } from 'vitest'
import type { Past, Volume } from '../backend/types'
import { buildBuckets, categoryBreakdown, inRange, partitionSummaries, volumeOf } from './history'

const DAY = 86_400_000
const NOW = new Date('2027-01-01T12:00:00Z').getTime()
const VOLS: Volume[] = [
  { id: 'C:\\', name: 'Windows', total: 500, free: 100, removable: false, scannedAt: NOW, revision: 1, safe: 0, look: 0, compared: true, opinions: 0 },
  { id: 'D:\\', name: 'Work', total: 500, free: 200, removable: false, scannedAt: NOW, revision: 1, safe: 0, look: 0, compared: true, opinions: 0 },
]

describe('history helpers', () => {
  const sample: Past[] = [
    { at: NOW - 1 * DAY, title: 'Browser caches', size: 200, files: 10, how: 'delete', volume: 'C:\\', group: 'Caches' },
    { at: NOW - 12 * DAY, title: 'D:\\games\\setup.bin', size: 500, files: 1, how: 'recycle' },
    { at: NOW - 60 * DAY, title: 'Old builds', size: 900, files: 40, how: 'delete', volume: 'C:\\', group: 'Developer' },
  ]

  it('infers volume from legacy file paths when missing', () => {
    expect(volumeOf(sample[1]!, VOLS)).toBe('D:\\')
  })

  it('filters accurately across 7, 30, and 90 day windows', () => {
    expect(inRange(sample, 7, NOW)).toHaveLength(1)
    expect(inRange(sample, 30, NOW)).toHaveLength(2)
    expect(inRange(sample, 90, NOW)).toHaveLength(3)
  })

  it('summarizes per partition and builds time buckets', () => {
    const cards = partitionSummaries(inRange(sample, 30, NOW), VOLS)
    expect(cards.find((c) => c.volume === 'C:\\')?.freed).toBe(200)
    expect(cards.find((c) => c.volume === 'D:\\')?.recycled).toBe(500)
    const buckets = buildBuckets(inRange(sample, 7, NOW), 7, NOW)
    expect(buckets).toHaveLength(7)
    expect(buckets.reduce((s, b) => s + b.total, 0)).toBe(200)
  })

  it('breaks down categories sorted largest first', () => {
    const cats = categoryBreakdown(sample)
    expect(cats[0]?.group).toBe('Developer')
    expect(cats[0]?.size).toBe(900)
  })
})
