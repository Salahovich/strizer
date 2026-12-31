import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { backend } from '../backend'
import type { AppState, Volume } from '../backend/types'
import { type Basket, EMPTY } from '../lib/basket'
import { type Baskets, type ChangeBaskets, type Scope, scopeOf } from '../lib/storage'
import { run } from '../ui/run'

const KEPT = 'drive'

/** Follows the engine, and lets it read all drives, because without that there is nothing to see. */
export function useAppState(): AppState | undefined {
  const [state, setState] = useState<AppState>()
  useEffect(() => {
    void run(() => backend.state().then(setState))
    const forget = backend.onState(setState)
    void run(() => backend.scanAll(false))
    return forget
  }, [])
  return state
}

interface Storage {
  /** What the overview is about. */
  scope?: Scope
  /** The chosen device. An empty one is all storage. */
  device?: string
  setDevice: (id: string) => void
  /** Chooses a drive, or lets go of it. */
  setPicked: (id: string) => void
  /** The drive to explore. There always is one. */
  drive?: Volume
  /** Goes to a drive without changing what the overview is about, unless that was another drive. */
  showDrive: (id: string) => void
}

/** What the person has chosen: a device, a drive, or nothing, which is all storage. */
export function useStorage(state: AppState | undefined): Storage {
  const [device, setDevice] = useState('')
  const [picked, setPicked] = useState('')
  const [last, setLast] = useState(() => localStorage.getItem(KEPT) ?? '')
  const scope = useMemo(() => state && scopeOf(state, device, picked), [state, device, picked])
  const drive = scope?.volumes.find(({ id }) => id === last) ?? scope?.volumes.find(({ scannedAt }) => scannedAt) ?? scope?.volumes[0]

  const keep = (id: string): void => {
    localStorage.setItem(KEPT, id)
    setLast(id)
  }
  return {
    scope,
    device: scope?.kind === 'all' ? undefined : device || undefined,
    setDevice: (id) => {
      setDevice(id)
      setPicked('')
    },
    setPicked: (id) => {
      setPicked(id)
      if (id) keep(id)
    },
    drive,
    showDrive: (id) => {
      keep(id)
      setPicked((now) => now && id)
    },
  }
}

interface Kept {
  scan: number
  revision: number
  basket: Basket
}

/** What is picked belongs to one scan of a drive. The places of findings also change when something was deleted. */
function still({ scannedAt, revision }: Volume, kept: Kept | undefined): Basket {
  if (!kept || kept.scan !== scannedAt) return EMPTY
  return kept.revision === revision ? kept.basket : { findings: {}, files: kept.basket.files }
}

export function useBaskets(volumes: Volume[] | undefined): [Baskets, ChangeBaskets] {
  const [kept, setKept] = useState<Record<string, Kept>>({})
  const known = JSON.stringify(volumes?.map(({ id, scannedAt, revision }) => [id, scannedAt, revision]))
  const latest = useRef(volumes)
  latest.current = volumes
  const read = useCallback((from: Record<string, Kept>): Baskets => Object.fromEntries((latest.current ?? []).map((one) => [one.id, still(one, from[one.id])])), [])
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const baskets = useMemo(() => read(kept), [kept, known, read])
  const change = useCallback<ChangeBaskets>(
    (next) =>
      setKept((now) => {
        const after = next(read(now))
        return Object.fromEntries((latest.current ?? []).map(({ id, scannedAt, revision }) => [id, { scan: scannedAt, revision, basket: after[id] ?? EMPTY }]))
      }),
    [read],
  )
  return [baskets, change]
}
