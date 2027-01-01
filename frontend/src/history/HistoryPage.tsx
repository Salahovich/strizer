import { Flame, Trash2 } from 'lucide-react'
import { useMemo, useRef, useState } from 'react'
import { backend } from '../backend'
import type { Volume } from '../backend/types'
import { driveName, formatBytes, formatFiles, formatWhen } from '../lib/format'
import { many, t } from '../lib/lang'
import { Nothing } from '../ui/PageFrame'
import { run } from '../ui/run'
import { Titlebar } from '../ui/Titlebar'
import { useAsk } from '../ui/useAsk'
import { useSlidingMark } from '../ui/useSlidingMark'
import {
  buildBuckets,
  categoryBreakdown,
  groupOf,
  inRange,
  partitionSummaries,
  type RangeDays,
  RANGES,
  volumeOf,
} from './history'
import { HistoryCards } from './HistoryCards'
import { HistoryCharts } from './HistoryCharts'

interface Props {
  changes: number
  volumes: Volume[]
}

export function HistoryPage({ changes, volumes }: Props) {
  const { answer: past, again } = useAsk(() => backend.history(), String(changes))
  const [days, setDays] = useState<RangeDays>(30)
  const [selected, setSelected] = useState('')
  const rangeRef = useRef<HTMLDivElement>(null)
  useSlidingMark(rangeRef, String(days))

  const ranged = useMemo(() => inRange(past ?? [], days), [past, days])
  const cards = useMemo(() => partitionSummaries(ranged, volumes), [ranged, volumes])
  const activeSelected = cards.some((c) => c.volume === selected) ? selected : ''

  const visible = useMemo(
    () => (activeSelected ? ranged.filter((entry) => volumeOf(entry, volumes) === activeSelected) : ranged),
    [ranged, activeSelected, volumes],
  )

  const allTotal = ranged.reduce((sum, { size }) => sum + size, 0)
  const allFiles = ranged.reduce((sum, { files }) => sum + files, 0)
  const freed = visible.filter(({ how }) => how !== 'recycle').reduce((sum, { size }) => sum + size, 0)
  const recycled = visible.filter(({ how }) => how === 'recycle').reduce((sum, { size }) => sum + size, 0)
  const files = visible.reduce((sum, { files: count }) => sum + count, 0)

  const buckets = useMemo(() => buildBuckets(visible, days), [visible, days])
  const categories = useMemo(() => categoryBreakdown(visible), [visible])

  return (
    <>
      <Titlebar title={t('History')}>
        <div className="history-tools">
          <div ref={rangeRef} className="range-pill" role="radiogroup" aria-label={t('Date range')} data-marks>
            {RANGES.map((opt) => (
              <button
                key={opt.days}
                type="button"
                role="radio"
                aria-checked={days === opt.days}
                onClick={() => setDays(opt.days)}
              >
                {t(opt.label)}
              </button>
            ))}
          </div>
          {past && past.length > 0 && (
            <button className="button button-quiet" onClick={() => void run(() => backend.forgetHistory()).then(again)}>
              {t('Clear history')}
            </button>
          )}
        </div>
      </Titlebar>

      <div className="scroll">
        <div className="page history-page">
          {past?.length === 0 && (
            <Nothing title={t('Nothing deleted yet')}>{t('What you delete with Strizer is listed here.')}</Nothing>
          )}
          {past && past.length > 0 && (
            <>
              <HistoryCards
                cards={cards}
                allTotal={allTotal}
                allFiles={allFiles}
                allActions={ranged.length}
                selected={activeSelected}
                onSelect={setSelected}
              />

              <HistoryCharts
                buckets={buckets}
                categories={categories}
                days={days}
                freed={freed}
                recycled={recycled}
                files={files}
              />

              <section className="history-log" aria-label={t('Cleanup activity')}>
                <header className="history-log-head">
                  <h2>
                    {activeSelected
                      ? t('{0} activity ({1} days)', driveName(activeSelected), days)
                      : t('All activity ({0} days)', days)}
                  </h2>
                  <span className="quiet">{many(visible.length, '{0} entry', '{0} entries')}</span>
                </header>

                {visible.length === 0 ? (
                  <p className="history-empty">
                    {t('Nothing was deleted on this selection in the last {0} days.', days)}
                  </p>
                ) : (
                  visible.map((entry, index) => {
                    const vol = volumeOf(entry, volumes)
                    const group = groupOf(entry)
                    return (
                      <div key={`${entry.at}-${index}`} className="row">
                        <div className="row-line history-line" data-how={entry.how}>
                          {entry.how === 'recycle' ? <Trash2 size={17} aria-hidden /> : <Flame size={17} aria-hidden />}
                          <div className="row-text">
                            <h3 title={entry.title}>{entry.title}</h3>
                            <p className="history-row-meta">
                              {vol && <i className="tag">{driveName(vol)}</i>}
                              <i className="tag">{group}</i>
                              <span>
                                {entry.how === 'recycle'
                                  ? t('{0} to the recycle bin', formatFiles(entry.files))
                                  : t('{0} for good', formatFiles(entry.files))}
                              </span>
                            </p>
                          </div>
                          <time className="quiet">{formatWhen(entry.at)}</time>
                          <span className="number">{formatBytes(entry.size)}</span>
                        </div>
                      </div>
                    )
                  })
                )}
              </section>
            </>
          )}
        </div>
      </div>
    </>
  )
}
