import { useEffect, useState } from 'react'
import { backend } from '../backend'
import type { UpdateStatus } from '../backend/update'

// Module-level cache so switching to Settings -> About renders immediately on frame 1 with zero jump.
let cached: UpdateStatus | null = null
const listeners = new Set<(status: UpdateStatus) => void>()
let wired = false

function publish(next: UpdateStatus): void {
  cached = next
  listeners.forEach((fn) => fn(next))
}

function ensureWired(): void {
  if (wired) return
  wired = true
  backend.onUpdate(publish)
  void backend.updateStatus().then(publish).catch(() => {})
}

/** Subscribes to cached UpdateStatus and triggers check/apply actions. */
export function useUpdate() {
  ensureWired()
  const [status, setStatus] = useState<UpdateStatus | null>(cached)
  useEffect(() => {
    listeners.add(setStatus)
    if (cached && cached !== status) setStatus(cached)
    return () => void listeners.delete(setStatus)
  }, [])
  const checkNow = async (): Promise<void> => {
    const next = await backend.checkForUpdate()
    publish(next)
  }
  const applyNow = async (): Promise<void> => {
    await backend.applyUpdate()
  }
  return { status, checkNow, applyNow }
}
