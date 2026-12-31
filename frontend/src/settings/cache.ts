import { backend } from '../backend'
import type { AgentsState } from '../backend/types'

let kept: AgentsState | undefined
let pending: Promise<AgentsState> | undefined

/** Prefetches async Settings data so opening AI agents never pops in late. */
export function prefetchSettings(): void {
  if (!kept && !pending) {
    pending = backend
      .agents()
      .then((value) => {
        kept = value
        return value
      })
      .finally(() => {
        pending = undefined
      })
  }
}

export function cachedAgents(): AgentsState | undefined {
  return kept
}

export async function loadAgents(fresh = false): Promise<AgentsState> {
  if (!fresh && kept) return kept
  if (!fresh && pending) return pending
  const work = backend.agents().then((value) => {
    kept = value
    return value
  })
  pending = work
  try {
    return await work
  } finally {
    if (pending === work) pending = undefined
  }
}
