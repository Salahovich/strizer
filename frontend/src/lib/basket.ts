import type { Choice, Finding, Place } from '../backend/types'

/** What the person has picked on any page: places of findings, and files. Both know their size. */
export interface Basket {
  findings: Record<string, Record<number, number>>
  files: Record<number, number>
}

export const EMPTY: Basket = { findings: {}, files: {} }

export const sum = (sizes: Record<number, number>): number => Object.values(sizes).reduce((all, size) => all + size, 0)

export function basketSize({ findings, files }: Basket): number {
  return Object.values(findings).reduce((all, places) => all + sum(places), sum(files))
}

export function basketCount({ findings, files }: Basket): number {
  return Object.values(findings).filter((places) => Object.keys(places).length).length + Object.keys(files).length
}

/** Whether all, some or none of the places of a finding are in it. */
export function picked(basket: Basket, finding: Finding): 'all' | 'some' | 'none' {
  const count = Object.keys(basket.findings[finding.id] ?? {}).length
  return count === 0 ? 'none' : count === finding.places.length ? 'all' : 'some'
}

/** The places of duplicates where the other file is picked instead, so that this one stays. */
export const turned = ({ findings, files }: Basket, { id, places }: Finding): Place[] =>
  places.filter(({ stays }, index) => stays && stays.id in files && !(index in (findings[id] ?? {})))

/** All of it, or nothing. What the person has turned around stays that way, and one of the copies always stays. */
export function pickFinding(basket: Basket, finding: Finding, on: boolean): Basket {
  const findings = { ...basket.findings }
  const files = { ...basket.files }
  const kept = new Set(on ? turned(basket, finding) : [])
  const without = new Set([...kept].map(({ stays }) => stays!.id))
  for (const { stays } of finding.places) if (stays && !without.has(stays.id)) delete files[stays.id]
  const places = finding.places.flatMap((place, index) => (on && !kept.has(place) ? [[index, place.size] as const] : []))
  if (places.length) findings[finding.id] = Object.fromEntries(places)
  else delete findings[finding.id]
  return { findings, files }
}

export function pickPlace(basket: Basket, finding: Finding, place: number, on: boolean): Basket {
  const places = { ...basket.findings[finding.id] }
  if (on) places[place] = finding.places[place]!.size
  else delete places[place]
  const findings = { ...basket.findings, [finding.id]: places }
  if (!Object.keys(places).length) delete findings[finding.id]
  return { ...basket, findings }
}

export function pickFiles(basket: Basket, files: { id: number; size: number }[], on: boolean): Basket {
  const next = { ...basket.files }
  for (const { id, size } of files) {
    if (on) next[id] = size
    else delete next[id]
  }
  return { ...basket, files: next }
}

export const toChoice = (basket: Basket, volume: string, revision: number, forGood: boolean): Choice => ({
  volume,
  revision,
  forGood,
  findings: Object.entries(basket.findings).map(([finding, places]) => ({
    finding,
    places: Object.keys(places).map(Number),
  })),
  files: Object.keys(basket.files).map(Number),
})

/** Whether Strizer can delete it itself. */
export const canGo = ({ how, verdict }: Finding): boolean => how !== 'advice' && verdict !== 'keep'
