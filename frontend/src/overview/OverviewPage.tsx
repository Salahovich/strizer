import { useMemo, useState } from 'react'
import { AiFindings } from '../agents/AiFindings'
import type { Agents } from '../agents/useAgents'
import { backend } from '../backend'
import type { AppState } from '../backend/types'
import { CleanList } from '../clean/CleanList'
import { t } from '../lib/lang'
import type { View } from '../lib/page'
import { type Baskets, type ChangeBaskets, linesOf, picksOf, scanOf, type Scope } from '../lib/storage'
import { Drives } from '../ui/Drives'
import { Titlebar } from '../ui/Titlebar'
import { useEach } from '../ui/useEach'
import { Alerts } from './Alerts'
import { Grown } from './Grown'
import { Hero } from './Hero'

interface Props {
  state: AppState
  scope: Scope
  agents: Agents
  /** Chooses a drive, or none. */
  onDrive: (id: string) => void
  baskets: Baskets
  onBaskets: ChangeBaskets
  onExplore: (drive: string, id: number, view?: View) => void
}

/** What is chosen in one place: how much can go, what an agent has found, and what the rules have found. */
export function OverviewPage({ state, scope, agents, onDrive, baskets, onBaskets, onExplore }: Props) {
  const [lit, setLit] = useState<string>()
  const { volumes } = scope
  const [overviews] = useEach(state.volumes, backend.overview)
  const [findings, isFresh] = useEach(state.volumes, backend.findings)
  const lines = useMemo(
    () => linesOf(volumes.map(({ id, scannedAt }) => ({ volume: id, list: (scannedAt && findings[id]) || [] }))),
    [volumes, findings],
  )
  /** The places of a finding have numbers, so nothing can be picked from a list that is out of date. */
  const pick: ChangeBaskets = (change) => {
    if (volumes.every(isFresh)) onBaskets(change)
  }
  const picks = picksOf(baskets, lines, volumes)
  const known = volumes.flatMap(({ id }) => (overviews[id] ? [{ volume: id, about: overviews[id] }] : []))
  const read = volumes.filter(({ scannedAt }) => scannedAt)
  const busy = scanOf(state.jobs, volumes).scans.length > 0
  const largest = [...read].sort((a, b) => b.total - b.free - (a.total - a.free))[0]
  const chosen = scope.kind === 'drive' ? volumes[0]!.id : undefined
  const alerts = (state.alerts ?? []).filter(({ volume }) => volumes.some(({ id }) => id === volume))
  return (
    <>
      <Titlebar title={t('Overview')} />
      <div className="scroll">
        <div className="page overview">
          <Drives volumes={scope.within} jobs={state.jobs} baskets={baskets} chosen={chosen} onChoose={(id) => onDrive(id === chosen ? '' : id)} />
          {!busy && <Alerts alerts={alerts} chosen={chosen} onDrive={(id) => onDrive(id)} />}
          <Hero {...{ state, scope, agents, lines, baskets, picks, lit }} onBaskets={pick}>
            {largest && (
              <button className="button button-large" onClick={() => onExplore(largest.id, 0, 'files')}>
                {t('Show the largest files')}
              </button>
            )}
          </Hero>
          {!busy && read.length > 0 && (
            <>
              <AiFindings
                volumes={read.map(({ id }) => id)}
                allVolumes={state.volumes}
                settings={state.settings}
                agents={agents}
                {...{ baskets, onBaskets }}
              />
              <CleanList {...{ lines, volumes, baskets }} onBaskets={pick} jobs={state.jobs} onLit={setLit} />
              <Grown all={known} onExplore={onExplore} />
            </>
          )}
        </div>
      </div>
    </>
  )
}
