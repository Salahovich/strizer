import { useCallback, useRef, useState } from 'react'
import { backend } from '../backend'
import type { AppState, Opinion, Review } from '../backend/types'
import { run } from '../ui/run'
import { useAsk } from '../ui/useAsk'
import { useEach } from '../ui/useEach'

/** One time that the person has asked for an analysis. */
export interface Analysis {
  volumes: string[]
  note: string
  /** When it began. 0 before an agent was chosen. */
  began: number
  ended: boolean
}

export interface Agents {
  /** What agents recommend, for each drive. */
  opinions: Record<string, Opinion[]>
  /** The last look at each drive. */
  reviews: Review[]
  /** The drives that an agent looks at, or that wait for it. */
  working: string[]
  analysis?: Analysis
  /** Starts an inline analysis (or opens inline setup when no agent is chosen yet). */
  analyze: (volumes: string[], note?: string) => void
  /** Starts or restarts the active analysis. */
  begin: () => void
  /** Closes an inline setup / stopped / failed / empty-done state. */
  clear: () => void
}

/** Everything about the agent that looks for more. It works on, whichever page is open. */
export function useAgents(state: AppState | undefined): Agents {
  const volumes = state?.volumes ?? []
  const working = state?.jobs.filter(({ kind }) => kind === 'review').map(({ volume }) => volume) ?? []
  // Its steps come with every message of the engine.
  const seen = useRef({ state, count: 0 })
  if (seen.current.state !== state) seen.current = { state, count: seen.current.count + 1 }
  const { answer: reviews = [] } = useAsk(backend.reviews, working.length ? String(seen.current.count) : `rest ${volumes.length}`)
  const [opinions] = useEach(volumes, backend.opinions, ({ opinions }) => `${opinions} ${working.length}`)

  const [analysis, setAnalysis] = useState<Analysis>()
  const start = useCallback((next: Analysis) => {
    const mine = { ...next, began: Date.now(), ended: false }
    setAnalysis(mine)
    void run(() => backend.review(mine.volumes, mine.note, mine.began)).finally(() => setAnalysis((now) => (now === mine ? { ...mine, ended: true } : now)))
  }, [])
  const analyze = (chosen: string[], note = ''): void => {
    if (working.length) {
      setAnalysis((now) => now ?? { volumes: working, note: '', began: Math.min(...reviews.filter(({ state }) => state === 'working').map(({ since }) => since), Date.now()), ended: false })
      setTimeout(() => document.getElementById('ai-findings')?.scrollIntoView({ block: 'nearest', behavior: 'smooth' }), 60)
      return
    }
    const next = { volumes: chosen, note, began: 0, ended: false }
    if (state?.settings.agents && state.settings.agent) start(next)
    else setAnalysis(next)
    setTimeout(() => document.getElementById('ai-findings')?.scrollIntoView({ block: 'nearest', behavior: 'smooth' }), 60)
  }
  return {
    opinions, reviews, working, analysis, analyze,
    begin: () => analysis && start(analysis),
    clear: () => setAnalysis(undefined),
  }
}

/** What an agent has found in one look. */
export const foundIn = (review: Review, opinions: Opinion[] = []): Opinion[] =>
  opinions.filter(({ agent, at, verdict }) => agent === review.agent && at >= review.since && verdict !== 'keep')
