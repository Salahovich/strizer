import { ChevronDown, Copy } from 'lucide-react'
import { type ReactNode, useState } from 'react'
import { backend } from '../backend'
import type { Job, Verdict as Value, Volume } from '../backend/types'
import { driveName, formatBytes } from '../lib/format'
import { many, t } from '../lib/lang'
import { type Baskets, type ChangeBaskets, type Line, lineCanGo, pickedOf, pickedSize, pickLine } from '../lib/storage'
import { run } from '../ui/run'
import { Shut } from '../ui/Shut'
import { Size } from '../ui/Size'
import { VERDICT_ICONS, VERDICTS } from '../ui/Verdict'
import { FindingRow } from './FindingRow'

const ORDER: Value[] = ['safe', 'look', 'keep']
const NOTES: Record<Value, string> = {
  safe: t('Comes back by itself, or nobody needs it'),
  look: t('Only you know if you still want it'),
  keep: t('Something stops working without it'),
}
/** Lines under this size wait behind a button, when there are enough others. */
const SMALL = 100 * 1024 ** 2
const ENOUGH = 5

interface Props {
  lines: Line[]
  volumes: Volume[]
  jobs: Job[]
  baskets: Baskets
  onBaskets: ChangeBaskets
  /** The line that is pointed at, for the big bar. */
  onLit: (id?: string) => void
}

/** Three horizontal selectable cards (Safe / Decision / Better kept) with one shared content pane beneath them. */
export function CleanList({ lines, volumes, jobs, baskets, onBaskets, onLit }: Props) {
  const [active, setActive] = useState<Value>('safe')

  const byVerdict = (verdict: Value) => lines.filter(({ about }) => about.verdict === verdict)
  const mine = byVerdict(active)
  const free = mine.filter((line) => lineCanGo(line))
  const states = free.map((line) => pickedOf(baskets, line))
  const all = free.length > 0 && states.every((state) => state === 'all')
  const large = mine.filter(({ size }, index) => index < ENOUGH || size >= SMALL)
  const small = mine.slice(large.length)
  const ActiveIcon = VERDICT_ICONS[active]
  const row = (line: Line) => (
    <FindingRow key={line.id} {...{ line, baskets, onBaskets, onLit }} tags={volumes.length > 1} pickable={lineCanGo(line)} />
  )

  return (
    <section className="clean" aria-label={t('Cleanup categories')}>
      <div className="choice-cards" role="tablist" aria-label={t('Cleanup categories')}>
        {ORDER.map((verdict) => {
          const list = byVerdict(verdict)
          const total = list.reduce((sum, { size }) => sum + size, 0)
          const picked = list.reduce((sum, line) => sum + pickedSize(baskets, line), 0)
          const Icon = VERDICT_ICONS[verdict]
          const selected = active === verdict
          return (
            <button
              key={verdict}
              type="button"
              role="tab"
              id={`tab-${verdict}`}
              aria-selected={selected}
              aria-controls="choice-panel"
              className="choice-card"
              data-verdict={verdict}
              data-empty={!list.length || undefined}
              onClick={() => setActive(verdict)}
            >
              <span className="choice-card-top">
                <Icon size={16} aria-hidden />
                <span className="choice-card-title">{VERDICTS[verdict]}</span>
                {picked > 0 && <span className="choice-card-picked">{t('{0} picked', formatBytes(picked))}</span>}
              </span>
              <span className="choice-card-size">
                <Size bytes={total} />
                <span className="choice-card-count">
                  {list.length ? many(list.length, '{0} item', '{0} items') : t('Nothing found')}
                </span>
              </span>
              <span className="choice-card-note">{NOTES[verdict]}</span>
            </button>
          )
        })}
      </div>

      {volumes.some(({ scannedAt, compared }) => scannedAt && !compared) && <Comparing volumes={volumes} jobs={jobs} />}

      <div id="choice-panel" role="tabpanel" aria-labelledby={`tab-${active}`} className="choice-panel" data-verdict={active}>
        <header className="choice-panel-head">
          <span className="choice-panel-lead">
            <ActiveIcon size={16} aria-hidden />
            <h2>{VERDICTS[active]}</h2>
            <p>{NOTES[active]}</p>
          </span>
          <span className="choice-panel-end">
            {free.length > 0 && (
              <button
                type="button"
                className="text-button"
                onClick={() => onBaskets((now) => free.reduce((sum, line) => pickLine(sum, line, !all), now))}
              >
                {all ? t('Clear picks') : t('Pick all')}
              </button>
            )}
            <span className="number">
              <Size bytes={mine.reduce((sum, { size }) => sum + size, 0)} />
            </span>
          </span>
        </header>
        {mine.length === 0 ? (
          <p className="choice-empty">{t('Nothing found under {0}.', VERDICTS[active])}</p>
        ) : (
          <div className="choice-rows">
            {large.map(row)}
            {small.length > 1 ? (
              <Folded lines={small} picked={small.reduce((sum, line) => sum + pickedSize(baskets, line), 0)}>
                {() => small.map(row)}
              </Folded>
            ) : (
              small.map(row)
            )}
          </div>
        )}
      </div>
    </section>
  )
}

/** Small lines stay closed until somebody wants to see them. */
function Folded({ lines, picked, children }: { lines: Line[]; picked: number; children: () => ReactNode }) {
  const [open, setOpen] = useState(false)
  return (
    <>
      <button className="folded" aria-expanded={open} onClick={() => setOpen(!open)}>
        <ChevronDown size={16} aria-hidden />
        <span>{many(lines.length, '{0} smaller one', '{0} smaller ones')}</span>
        <span className="folded-note">{picked > 0 && t('{0} picked', formatBytes(picked))}</span>
        <span className="number">{formatBytes(lines.reduce((sum, { size }) => sum + size, 0))}</span>
      </button>
      <Shut open={open}>{children}</Shut>
    </>
  )
}

/** Only shown if the user stopped duplicate checking earlier and wants to resume it. */
function Comparing({ volumes, jobs }: { volumes: Volume[]; jobs: Job[] }) {
  const busy = jobs.some(({ kind, volume }) => (kind === 'scan' || kind === 'twins') && volumes.some(({ id }) => id === volume))
  if (busy) return null
  const left = volumes.filter(({ scannedAt, compared }) => scannedAt && !compared)
  if (!left.length) return null
  const names = left.map(({ id }) => driveName(id)).join(', ')
  return (
    <div className="comparing">
      <Copy size={16} aria-hidden />
      <p>{t('Files on {0} were not compared, so duplicates are missing here.', names)}</p>
      <button className="button button-quiet" onClick={() => void run(async () => void (await Promise.all(left.map(({ id }) => backend.compare(id)))))}>
        {t('Look for duplicates')}
      </button>
    </div>
  )
}
