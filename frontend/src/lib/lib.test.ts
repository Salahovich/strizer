import { describe, expect, it } from 'vitest'
import type { AppState, Finding, Volume } from '../backend/types'
import { type Basket, basketCount, basketSize, canGo, EMPTY, pickFiles, pickFinding, pickPlace, picked, toChoice } from './basket'
import { driveName, folderOf, formatBytes, formatClock, formatCount, formatModel, formatPart } from './format'
import { basketOf, linesOf, pickedOf, pickLine, pickOne, picksOf, scanOf, scopeOf, totalsOf } from './storage'
import { squarify } from './treemap'

describe('squarify', () => {
  it('fills the space without overlaps', () => {
    const sizes = [60, 60, 40, 30, 20, 10, 1]
    const rects = squarify(sizes, { x: 0, y: 0, width: 600, height: 400 })
    expect(rects).toHaveLength(sizes.length)
    const total = sizes.reduce((a, b) => a + b)
    rects.forEach(({ x, y, width, height }, index) => {
      expect(width * height).toBeCloseTo((sizes[index]! / total) * 240_000, 3)
      expect(x >= -1e-6 && y >= -1e-6 && x + width <= 600.001 && y + height <= 400.001).toBe(true)
    })
    for (const [i, a] of rects.entries())
      for (const b of rects.slice(i + 1)) {
        const wide = Math.min(a.x + a.width, b.x + b.width) - Math.max(a.x, b.x)
        const high = Math.min(a.y + a.height, b.y + b.height) - Math.max(a.y, b.y)
        expect(wide > 0.001 && high > 0.001).toBe(false)
      }
  })
  it('survives nothing', () => {
    expect(squarify([], { x: 0, y: 0, width: 10, height: 10 })).toEqual([])
    expect(squarify([0], { x: 0, y: 0, width: 10, height: 10 })[0]!.width).toBe(0)
  })
  it('ends with empty sizes', () => {
    for (const sizes of [[5, 0, 0], [1e12, 3, 0, 0], [...Array(48)].map((_, i) => Math.floor(1e11 / (i + 1) ** 6))]) {
      const rects = squarify(sizes, { x: 0, y: 0, width: 860, height: 356 })
      expect(rects).toHaveLength(sizes.length)
      for (const r of rects) expect(Object.values(r).every((n) => Number.isFinite(n) && n >= -1e-6)).toBe(true)
    }
  })
})

const finding = (id: string, sizes: number[], more: Partial<Finding> = {}): Finding => ({
  id, title: id, group: '', verdict: 'safe', how: 'delete', what: '', effect: '', files: 1,
  size: sizes.reduce((a, b) => a + b, 0),
  places: sizes.map((size) => ({ path: '', size, files: 1, changed: 0 })), ...more,
})

describe('basket', () => {
  it('adds up findings, places and files', () => {
    const temp = finding('temp', [5, 3])
    let basket = pickFinding(EMPTY, temp, true)
    expect(picked(basket, temp)).toBe('all')
    basket = pickPlace(basket, temp, 0, false)
    expect(picked(basket, temp)).toBe('some')
    basket = pickFiles(basket, [{ id: 9, size: 10 }], true)
    expect([basketSize(basket), basketCount(basket)]).toEqual([13, 2])
    expect(toChoice(basket, 'C:\\', 4, false)).toEqual({
      volume: 'C:\\', revision: 4, forGood: false, findings: [{ finding: 'temp', places: [1] }], files: [9],
    })
    basket = pickPlace(basket, temp, 1, false)
    expect(picked(basket, temp)).toBe('none')
    expect(basketCount(basket)).toBe(1)
  })
  it('knows what Strizer cannot do itself', () => {
    expect(canGo(finding('a', [1]))).toBe(true)
    // Windows asks for that when it is time.
    expect(canGo(finding('a', [1], { admin: true }))).toBe(true)
    expect(canGo(finding('a', [1], { how: 'advice' }))).toBe(false)
  })
})

const volume = (id: string, total: number, free: number): Volume => ({
  id, name: '', total, free, removable: false, scannedAt: 1, revision: 1, safe: 1, look: 2, compared: true, opinions: 0,
})
const state: AppState = {
  volumes: [volume('C:\\', 100, 10), volume('D:\\', 50, 20), volume('E:\\', 30, 30)],
  devices: [
    { id: 'disk0', name: 'One', kind: 'nvme', size: 160, parts: [{ volume: 'C:\\', name: '', size: 100 }, { volume: '', name: 'Repairs Windows', size: 1 }, { volume: 'D:\\', name: '', size: 50 }] },
    { id: 'disk1', name: 'Two', kind: 'usb', size: 30, parts: [{ volume: 'E:\\', name: '', size: 30 }] },
  ],
  jobs: [],
  alerts: [],
  settings: {
    theme: 'system', palette: 'strizer', language: 'system', onboarded: true, unusedDays: 60, twinSize: 1, agents: true, agent: '',
    monitor: true, watchMinutes: 60, alertFullPercent: 90, alertCleanGB: 10, notifyDesktop: true, autoUpdate: true,
  },
  version: '',
}

describe('storage', () => {
  it('knows what is chosen', () => {
    const names = (device: string, drive: string) => scopeOf(state, device, drive).volumes.map(({ id }) => driveName(id)).join()
    expect([names('', ''), names('disk0', ''), names('', 'E:\\'), names('disk0', 'D:\\')]).toEqual(['C:,D:,E:', 'C:,D:', 'E:', 'D:'])
    // What is not there any more, or not on the device, is not chosen.
    expect([names('disk9', 'Z:\\'), names('disk0', 'E:\\')]).toEqual(['C:,D:,E:', 'C:,D:'])
    expect(scopeOf(state, 'disk0', 'D:\\').within).toHaveLength(2)
    expect(totalsOf(scopeOf(state, 'disk0', '').volumes)).toEqual({ total: 150, free: 30, used: 120, safe: 2, look: 4 })
    expect(scopeOf({ ...state, devices: state.devices.slice(0, 1) }, 'disk0', '').kind).toBe('all')
  })
  it('puts the same finding of two drives into one line', () => {
    const lines = linesOf([{ volume: 'C:\\', list: [finding('temp', [5, 3]), finding('npm', [9])] }, { volume: 'D:\\', list: [finding('temp', [4])] }])
    expect(lines.map(({ id, size }) => [id, size])).toEqual([['temp', 12], ['npm', 9]])
    const some = pickOne({}, 'D:\\', lines[0]!.from[1]!.finding, 0, true)
    expect(pickedOf(some, lines[0]!)).toBe('some')
    const all = pickLine(some, lines[0]!, true)
    expect(pickedOf(all, lines[0]!)).toBe('all')
    expect(picksOf(all, lines, state.volumes)).toEqual({ safe: 12, look: 0, keep: 0 })
  })
  it('never picks both of two copies', () => {
    const copies = finding('copies', [6])
    copies.places[0]!.stays = { id: 7, path: '', size: 6 }
    const [line] = linesOf([{ volume: 'C:\\', list: [copies] }])
    // The person keeps the copy instead of the other file.
    const other = { 'C:\\': pickFiles(EMPTY, [{ id: 7, size: 6 }], true) }
    expect(pickedOf(other, line!)).toBe('all')
    expect(picksOf(other, [line!], state.volumes)).toEqual({ safe: 6, look: 0, keep: 0 })
    expect(basketSize(basketOf(pickLine(other, line!, true), 'C:\\'))).toBe(6)
    expect(basketSize(basketOf(pickLine(other, line!, false), 'C:\\'))).toBe(0)
  })
  it('keeps what was turned around when everything is picked', () => {
    const copies = finding('copies', [6, 6, 5])
    for (const at of [0, 1]) copies.places[at]!.stays = { id: 7, path: '', size: 6 }
    copies.places[2]!.stays = { id: 8, path: '', size: 5 }
    const [line] = linesOf([{ volume: 'C:\\', list: [copies] }])
    const picks = (basket: Basket) => {
      const { findings, files } = basketOf(pickLine({ 'C:\\': basket }, line!, true), 'C:\\')
      return [Object.keys(findings['copies'] ?? {}), Object.keys(files)].join(' and ')
    }
    // The first copy goes, the second one stays instead of the file 7.
    const one = pickFiles(pickPlace(EMPTY, copies, 0, true), [{ id: 7, size: 6 }], true)
    expect(picks(one)).toBe('0,2 and 7')
    // With both copies and the file picked, the file stays.
    expect(picks(pickPlace(one, copies, 1, true))).toBe('0,1,2 and ')
  })
  it('tracks scan and duplicate progress monotonically without dropping when a drive finishes', () => {
    const c: Volume = { ...volume('C:\\', 100, 20), scannedAt: 0, compared: false }
    const d: Volume = { ...volume('D:\\', 100, 20), scannedAt: 0, compared: false }
    const start = scanOf(
      [
        { kind: 'scan', volume: 'C:\\', files: 10, bytes: 40, total: 80, place: '' },
        { kind: 'scan', volume: 'D:\\', files: 0, bytes: 0, total: 80, place: '' },
      ],
      [c, d],
    )
    const afterC = scanOf(
      [{ kind: 'twins', volume: 'D:\\', files: 5, bytes: 64, total: 80, place: '' }],
      [{ ...c, scannedAt: 1, compared: true }, d],
    )
    expect(start.part).toBeCloseTo(0.25, 3)
    expect(afterC.part).toBeGreaterThan(start.part)
    expect(afterC.part).toBeCloseTo(0.9, 3)
    expect(afterC.phase).toBe('twins')
  })
})

describe('formats', () => {
  it('names models and counts tokens', () => {
    expect(['claude-haiku-5-5', 'claude-haiku-4-5-20251001', 'gpt-5-mini'].map(formatModel)).toEqual(['Haiku 5.5', 'Haiku 4.5', 'gpt-5-mini'])
    expect([formatCount(940), formatCount(31_471), formatCount(2_400_000)]).toEqual(['940', '31K', '2.4M'])
  })
  it('counts minutes', () => {
    expect(formatClock(65_400)).toBe('1:05')
    expect(formatClock(-3)).toBe('0:00')
  })
  it('counts like Windows', () => {
    expect([formatBytes(0), formatBytes(1536), formatBytes(23.4 * 1024 ** 3)]).toEqual(['0 bytes', '1.50 KB', '23.4 GB'])
    expect([formatPart(0), formatPart(0.001), formatPart(0.999), formatPart(1)]).toEqual(['0%', '<1%', '99%', '100%'])
    expect([driveName('C:\\'), driveName('/home')]).toEqual(['C:', '/home'])
    expect([folderOf('C:\\a\\b.txt'), folderOf('/b.txt')]).toEqual(['C:\\a', '/'])
  })
})
