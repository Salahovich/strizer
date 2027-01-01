import { Check, LayoutGrid, RefreshCw, Rows3, Sparkles } from 'lucide-react'
import { type ReactNode, useRef, useState } from 'react'
import type { Agents } from '../agents/useAgents'
import { backend } from '../backend'
import type { AppState, Verdict } from '../backend/types'
import { nameOf } from '../icons/DeviceIcon'
import { driveName, formatBytes, formatFiles, formatPart } from '../lib/format'
import { many, t } from '../lib/lang'
import { type Baskets, type ChangeBaskets, type Line, lineCanGo, pickedOf, pickedSize, pickLine, scanOf, type Scope, totalsOf } from '../lib/storage'
import { Gauge, type BlockSlice, type GaugeView, type Look } from '../ui/Gauge'
import { run } from '../ui/run'
import { CountedSize } from '../ui/Size'
import { useSlidingMark } from '../ui/useSlidingMark'

const VIEW_KEY = 'strizer.gaugeView'
const initialGaugeView = (): GaugeView => {
  try {
    return localStorage.getItem(VIEW_KEY) === 'blocks' ? 'blocks' : 'bar'
  } catch {
    return 'bar'
  }
}

interface Props {
  state: AppState
  scope: Scope
  agents: Agents
  lines: Line[]
  baskets: Baskets
  onBaskets: ChangeBaskets
  picks: Record<Verdict, number>
  /** The line that is pointed at. */
  lit?: string
  /** What to do when nothing can go. */
  children: ReactNode
}

/** What is chosen in one look: how much is safe to delete, and how full it is. */
export function Hero({ state, scope, agents, lines, baskets, onBaskets, picks, lit, children }: Props) {
  const [gaugeView, setGaugeView] = useState<GaugeView>(initialGaugeView)
  const viewRef = useRef<HTMLDivElement>(null)
  useSlidingMark(viewRef, gaugeView)
  const chooseView = (next: GaugeView): void => {
    setGaugeView(next)
    try {
      localStorage.setItem(VIEW_KEY, next)
    } catch {
      // ignore storage errors
    }
  }
  const { volumes } = scope
  const { total, free, used, safe, look } = totalsOf(volumes)
  const picked = picks.safe + picks.look + picks.keep
  const { scans, part, files, phase } = scanOf(state.jobs, volumes)
  const busy = scans.length > 0
  const read = volumes.filter(({ scannedAt }) => scannedAt)
  const known = !busy && read.length > 0
  const name = scope.kind === 'all' ? t('All storage') : scope.kind === 'device' ? nameOf(scope.device!, volumes) : t('{0} {1}', driveName(volumes[0]!.id), volumes[0]!.name)

  const easy = lines.filter((line) => line.about.verdict === 'safe' && lineCanGo(line))
  const easySize = easy.reduce((sum, { size }) => sum + size, 0)
  const done = easy.length > 0 && easy.every((line) => pickedOf(baskets, line) === 'all')
  const atWork = agents.working.length > 0

  const parts: { look: Look; size: number }[] = busy
    ? [
        { look: 'used', size: used },
        { look: 'free', size: free },
      ]
    : [
        { look: 'used', size: used - safe - look - picks.keep },
        { look: 'choice', size: look - picks.look },
        { look: 'safe', size: safe - picks.safe },
        { look: 'goes', size: picked },
        { look: 'free', size: free },
      ]

  const slices: BlockSlice[] = busy
    ? [
        { key: 'used', look: 'used', size: used, label: t('Used storage'), detail: formatPart(used / (total || 1)) },
        { key: 'free', look: 'free', size: free, label: t('Free space'), detail: formatPart(free / (total || 1)) },
      ]
    : [
        { key: 'used', look: 'used', size: Math.max(0, used - safe - look - picks.keep), label: t('Used storage'), detail: formatPart(used / (total || 1)) },
        ...lines
          .filter((line) => line.about.verdict === 'look' && lineCanGo(line))
          .map((line) => ({
            key: `choice:${line.id}`,
            look: 'choice' as const,
            size: Math.max(0, line.size - pickedSize(baskets, line)),
            label: line.about.title,
            detail: t('Your decision'),
            lineId: line.id,
          }))
          .filter((s) => s.size > 0),
        ...lines
          .filter((line) => line.about.verdict === 'safe' && lineCanGo(line))
          .map((line) => ({
            key: `safe:${line.id}`,
            look: 'safe' as const,
            size: Math.max(0, line.size - pickedSize(baskets, line)),
            label: line.about.title,
            detail: t('Safe to delete'),
            lineId: line.id,
          }))
          .filter((s) => s.size > 0),
        ...(picked > 0 ? [{ key: 'goes', look: 'goes' as const, size: picked, label: t('Selected to delete') }] : []),
        { key: 'free', look: 'free', size: free, label: t('Free space'), detail: formatPart(free / (total || 1)) },
      ]

  const toggleLineById = (lineId: string): void => {
    const target = lines.find(({ id }) => id === lineId)
    if (!target || !lineCanGo(target)) return
    onBaskets((now) => pickLine(now, target, pickedOf(now, target) !== 'all'))
  }
  return (
    <section className="hero" aria-label={name}>
      <header>
        <div>
          <h2 data-quiet={!known || !safe || undefined}>
            {known && safe ? (
              <>
                <CountedSize bytes={safe} /> <span>{t('safe to delete')}</span>
              </>
            ) : known ? (
              look ? t('Nothing is safe to delete') : t('Nothing to clean up')
            ) : busy ? (
              phase === 'twins' ? t('Checking duplicates, {0}', formatPart(part)) : t('Reading, {0}', formatPart(part))
            ) : (
              t('Not read yet')
            )}
          </h2>
          <p>
            <span>
              {busy
                ? phase === 'twins'
                  ? t('Comparing files on {0}', scans.map(({ volume }) => driveName(volume)).join(', '))
                  : t('{0} read on {1}', formatFiles(files), scans.map(({ volume }) => driveName(volume)).join(', '))
                : volumes.length > 1
                  ? t('{0}, {1} on {2}', name, formatBytes(total), many(volumes.length, '{0} drive', '{0} drives'))
                  : t('{0}, {1}', name, formatBytes(total))}
            </span>
          </p>
        </div>
        {/* The button of the AI is the last one, so it always stays in its place. */}
        <div className="hero-actions">
          {!known && !busy ? (
            <button className="button button-primary button-large" onClick={() => volumes.forEach(({ id }) => void run(() => backend.scan(id)))}>
              <RefreshCw size={16} aria-hidden /> {volumes.length > 1 ? t('Read these drives') : t('Read this drive')}
            </button>
          ) : known && easySize > 0 ? (
            <button className="button button-large button-go" data-done={done || undefined} onClick={() => onBaskets((now) => easy.reduce((sum, line) => pickLine(sum, line, !done), now))}>
              {done && <Check size={17} aria-hidden />} {done ? t('{0} picked', formatBytes(easySize)) : t('Pick what is safe')}
            </button>
          ) : (
            known && children
          )}
          {(known || atWork) && (
            <button className="button button-large button-ai" data-busy={atWork || undefined} onClick={() => agents.analyze(read.map(({ id }) => id))}>
              <Sparkles size={17} aria-hidden /> {atWork ? t('AI is at work') : t('Analyze with AI')}
            </button>
          )}
        </div>
      </header>
      <Gauge
        big
        view={gaugeView}
        parts={parts}
        slices={slices}
        lit={busy ? undefined : litOf(lines, baskets, lit)}
        read={busy ? part : undefined}
        onSelectLine={known ? toggleLineById : undefined}
      />
      <div className="hero-foot">
        <dl className="figures">
          <Figure look="choice" name={t('Your decision')} note={known && picks.look > 0 && t('{0} picked', formatBytes(picks.look))}>
            {known ? <CountedSize bytes={look} /> : busy ? t('Scanning…') : t('Not known yet')}
          </Figure>
          <Figure look="used" name={t('Used')} note={formatPart(used / (total || 1))}>
            <CountedSize bytes={used} />
          </Figure>
          <Figure look="free" name={t('Free')} note={known && picked > 0 ? <b>{t('{0} after cleaning up', formatBytes(free + picked))}</b> : formatPart(free / (total || 1))}>
            <CountedSize bytes={free} />
          </Figure>
        </dl>
        <div ref={viewRef} className="range-pill gauge-toggle" role="radiogroup" aria-label={t('Storage bar view')} data-marks>
          <button
            type="button"
            role="radio"
            aria-checked={gaugeView === 'bar'}
            aria-label={t('Bar view')}
            title={t('Bar view')}
            onClick={() => chooseView('bar')}
          >
            <Rows3 size={14} aria-hidden />
          </button>
          <button
            type="button"
            role="radio"
            aria-checked={gaugeView === 'blocks'}
            aria-label={t('Blocks view')}
            title={t('Blocks view')}
            onClick={() => chooseView('blocks')}
          >
            <LayoutGrid size={14} aria-hidden />
          </button>
        </div>
      </div>
    </section>
  )
}

function Figure({ look, name, note, children }: { look: Look; name: string; note: ReactNode; children: ReactNode }) {
  return (
    <div data-look={look}>
      <dt>
        <i data-look={look} aria-hidden /> {name}
      </dt>
      <dd>
        {children} <small>{note}</small>
      </dd>
    </div>
  )
}

/** Where a line is in the bar. Its part is in the order of the list, without what is picked. */
function litOf(lines: Line[], baskets: Baskets, lit?: string): { look: Look; from: number; to: number; lineId: string } | undefined {
  const line = lines.find(({ id }) => id === lit)
  if (!line || line.about.verdict === 'keep') return undefined
  const isPicked = pickedOf(baskets, line) !== 'none'
  const same = lines.filter((other) => (isPicked || other.about.verdict === line.about.verdict) && (pickedOf(baskets, other) !== 'none') === isPicked)
  const sizeOf = (one: Line): number => (isPicked ? pickedSize(baskets, one) : one.size)
  const all = same.reduce((sum, one) => sum + sizeOf(one), 0) || 1
  const before = same.slice(0, same.indexOf(line)).reduce((sum, one) => sum + sizeOf(one), 0)
  return { look: isPicked ? 'goes' : line.about.verdict === 'safe' ? 'safe' : 'choice', from: before / all, to: (before + sizeOf(line)) / all, lineId: line.id }
}
