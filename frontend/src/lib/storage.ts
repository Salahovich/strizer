import type { AppState, Device, Finding, Job, Verdict, Volume } from '../backend/types'
import { type Basket, canGo, EMPTY, pickFinding, pickPlace, sum, turned } from './basket'

/** What the app is about: all storage, one device or one drive. */
export interface Scope {
  kind: 'all' | 'device' | 'drive'
  device?: Device
  volumes: Volume[]
  /** The drives to choose from: those of the device, or all of them without one. */
  within: Volume[]
}

/** The drives of a device, in the order in which they are on it. */
export const drivesOf = (device: Device, volumes: Volume[]): Volume[] =>
  device.parts.flatMap(({ volume }) => volumes.find(({ id }) => id === volume) ?? [])

/** What the person has chosen in the sidebar and above a page. What was taken out is as if nothing was chosen. */
export function scopeOf({ devices, volumes }: AppState, deviceId: string, driveId: string): Scope {
  // The only device is all storage.
  const device = devices.length > 1 ? devices.find(({ id }) => id === deviceId) : undefined
  const within = device ? drivesOf(device, volumes) : volumes
  const drive = within.find(({ id }) => id === driveId)
  if (drive) return { kind: 'drive', within, volumes: [drive], device: devices.find(({ parts }) => parts.some(({ volume }) => volume === drive.id)) }
  return { kind: device ? 'device' : 'all', device, within, volumes: within }
}

export interface Totals {
  total: number
  free: number
  used: number
  safe: number
  look: number
}

export function totalsOf(volumes: Volume[]): Totals {
  const add = (of: (volume: Volume) => number): number => volumes.reduce((all, one) => all + of(one), 0)
  const [total, free] = [add((one) => one.total), add((one) => one.free)]
  return { total, free, used: total - free, safe: add((one) => one.safe), look: add((one) => one.look) }
}

/** Less than a tenth is little, unless that is still a lot. */
export const isFull = ({ total, free }: Volume): boolean => free < total * 0.1 && free < 60 * 1024 ** 3

/** A finding of one or more drives. The rules are the same everywhere, so the drives share a line. */
export interface Line {
  id: string
  about: Finding
  size: number
  from: { volume: string; finding: Finding }[]
}

export function linesOf(findings: { volume: string; list: Finding[] }[]): Line[] {
  const lines = new Map<string, Line>()
  for (const { volume, list } of findings)
    for (const finding of list) {
      const line = lines.get(finding.id) ?? { id: finding.id, about: finding, size: 0, from: [] }
      lines.set(finding.id, { ...line, size: line.size + finding.size, from: [...line.from, { volume, finding }] })
    }
  return [...lines.values()].sort((a, b) => b.size - a.size)
}

/** What is picked, for each drive. */
export type Baskets = Record<string, Basket>
export type ChangeBaskets = (change: (baskets: Baskets) => Baskets) => void

export const basketOf = (baskets: Baskets, volume: string): Basket => baskets[volume] ?? EMPTY

/** Whether all, some or none of a line is picked. */
export function pickedOf(baskets: Baskets, { from }: Line): 'all' | 'some' | 'none' {
  let [picked, all] = [0, 0]
  for (const { volume, finding } of from) {
    const basket = basketOf(baskets, volume)
    picked += Object.keys(basket.findings[finding.id] ?? {}).length + turned(basket, finding).length
    all += finding.places.length
  }
  return !picked ? 'none' : picked === all ? 'all' : 'some'
}

export const pickLine = (baskets: Baskets, { from }: Line, on: boolean): Baskets =>
  from.reduce((all, { volume, finding }) => ({ ...all, [volume]: pickFinding(basketOf(all, volume), finding, on) }), baskets)

export const pickOne = (baskets: Baskets, volume: string, finding: Finding, place: number, on: boolean): Baskets => ({
  ...baskets,
  [volume]: pickPlace(basketOf(baskets, volume), finding, place, on),
})

/** Whether Strizer can delete it itself. */
export const lineCanGo = ({ about }: Line): boolean => canGo(about)

/** How much of a line is picked. */
export const pickedSize = (baskets: Baskets, line: Line): number => picksOf(baskets, [line], [])[line.about.verdict]

/** How much of what is safe, of what is to be decided, and of other files is picked. */
export function picksOf(baskets: Baskets, lines: Line[], volumes: Volume[]): Record<Verdict, number> {
  const picks = { safe: 0, look: 0, keep: 0 }
  for (const { about, from } of lines)
    for (const { volume, finding } of from) {
      const basket = basketOf(baskets, volume)
      // Each file only counts once, also when several copies are kept instead of it.
      const instead = sum(Object.fromEntries(turned(basket, finding).map(({ stays }) => [stays!.id, stays!.size])))
      picks[about.verdict] += sum(basket.findings[finding.id] ?? {}) + instead
      picks.keep -= instead
    }
  for (const { id } of volumes) picks.keep += sum(basketOf(baskets, id).files)
  return picks
}

/** How far the scans and duplicate checks of some drives are, strictly monotonic across drives. */
export function scanOf(jobs: Job[], volumes: Volume[]): { scans: Job[]; part: number; files: number; phase: 'scan' | 'twins' } {
  const scans = jobs.filter(({ kind, volume }) => (kind === 'scan' || kind === 'twins') && volumes.some(({ id }) => id === volume))
  if (!scans.length) return { scans, part: 0, files: 0, phase: 'scan' }
  const byVolume = new Map(scans.map((job) => [job.volume, job]))
  let done = 0
  let total = 0
  for (const v of volumes) {
    const job = byVolume.get(v.id)
    if (job) {
      const weight = Math.max(job.total, v.total - v.free, 1)
      const ratio = job.total > 0 ? Math.min(0.99, job.bytes / job.total) : 0
      done += weight * ratio
      total += weight
    } else if (v.scannedAt > 0 && v.compared) {
      const weight = Math.max(v.total - v.free, 1)
      done += weight
      total += weight
    }
  }
  const files = scans.reduce((sum, { files }) => sum + files, 0)
  const phase = scans.some(({ kind }) => kind === 'scan') ? 'scan' : 'twins'
  return { scans, part: Math.min(0.99, done / (total || 1)), files, phase }
}
