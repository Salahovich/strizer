import { ArrowUpRight, FolderOpen, HardDrive, Sparkles, TrendingUp } from 'lucide-react'
import { useMemo, useRef, useState } from 'react'
import { backend } from '../backend'
import type { AppState } from '../backend/types'
import { KindIcon } from '../icons/KindIcon'
import { driveName, folderOf, formatBytes, formatDay } from '../lib/format'
import { t } from '../lib/lang'
import { type Baskets, type Scope } from '../lib/storage'
import { Drives } from '../ui/Drives'
import { Nothing } from '../ui/PageFrame'
import { run } from '../ui/run'
import { Titlebar } from '../ui/Titlebar'
import { useAsk } from '../ui/useAsk'
import { useSlidingMark } from '../ui/useSlidingMark'
import { Verdict } from '../ui/Verdict'
import { combineTrends, formatRate, formatRunway, formatWeekly, type Horizon } from './trends'
import { TrendsChart } from './TrendsChart'

interface Props {
  state: AppState
  scope: Scope
  baskets: Baskets
  onDrive: (id: string) => void
  onExplore: (drive: string, id: number) => void
  onOverview: () => void
}

type DriverTab = 'folders' | 'files'

export function TrendsPage({ state, scope, baskets, onDrive, onExplore, onOverview }: Props) {
  const revKey = state.volumes.map(({ id, revision, scannedAt }) => `${id}:${revision}:${scannedAt}`).join('|')
  const { answer: allTrends } = useAsk(backend.trends, revKey)
  const [horizon, setHorizon] = useState<Horizon>(30)
  const [driverTab, setDriverTab] = useState<DriverTab>('folders')
  const horizonRef = useRef<HTMLDivElement>(null)
  const driverRef = useRef<HTMLDivElement>(null)
  useSlidingMark(horizonRef, String(horizon))
  useSlidingMark(driverRef, driverTab)

  const chosen = scope.kind === 'drive' ? scope.volumes[0]!.id : undefined
  const scopedIds = useMemo(() => new Set(scope.volumes.map(({ id }) => id)), [scope.volumes])
  const scopedTrends = useMemo(
    () => (allTrends ?? []).filter((one) => scopedIds.has(one.volume)),
    [allTrends, scopedIds],
  )
  const summary = useMemo(() => combineTrends(scopedTrends), [scopedTrends])
  const projected = horizon === 30 ? summary.projected30 : summary.projected90
  const projectedPct = summary.total > 0 ? Math.min(100, Math.round((projected / summary.total) * 100)) : 0
  const usedPct = summary.total > 0 ? Math.round((summary.used / summary.total) * 100) : 0
  const maxGrowth = Math.max(...summary.grown.map((g) => g.by), 1)

  const headline =
    summary.dailyRate > 1024 * 1024
      ? t('Growing {0}', formatWeekly(summary.dailyRate * 7))
      : summary.dailyRate < -1024 * 1024
        ? t('Shrinking {0}', formatWeekly(summary.dailyRate * 7))
        : t('Storage usage is steady')

  const runwayNote = (() => {
    const focus = scope.kind === 'drive' ? scopedTrends[0] : summary.soonest
    if (!focus) return t('Scan your drives to track growth over time.')
    const label = driveName(focus.volume)
    if (focus.daysToWarn === 0 && focus.daysToFull > 0) {
      return t('{0} is already above 90% full — {1} until full at the current pace.', label, formatRunway(focus.daysToFull))
    }
    if (focus.daysToWarn === 0) {
      return t('{0} is already above 90% full. Freeing space is recommended.', label)
    }
    if (focus.daysToWarn > 0) {
      return t('{0} reaches 90% full in {1} ({2} until full).', label, formatRunway(focus.daysToWarn), formatRunway(focus.daysToFull))
    }
    return t('No partition is on pace to fill up soon.')
  })()

  return (
    <>
      <Titlebar title={t('Trends')}>
        <div ref={horizonRef} className="range-pill" role="radiogroup" aria-label={t('Outlook window')} data-marks>
          {([30, 90] as Horizon[]).map((days) => (
            <button
              key={days}
              type="button"
              role="radio"
              aria-checked={horizon === days}
              onClick={() => setHorizon(days)}
            >
              {t('{0}-day outlook', days)}
            </button>
          ))}
        </div>
      </Titlebar>

      <div className="scroll">
        <div className="page trends-page">
          <Drives
            volumes={scope.within}
            jobs={state.jobs}
            baskets={baskets}
            chosen={chosen}
            onChoose={(id) => onDrive(id === chosen ? '' : id)}
          />

          {!scopedTrends.length ? (
            <Nothing title={t('No storage trends yet')}>{t('Scan a drive first to measure growth and forecast capacity.')}</Nothing>
          ) : (
            <>
              <section className="trends-hero" aria-label={t('Growth outlook')}>
                <div className="trends-hero-main">
                  <div className="trends-hero-eyebrow">
                    <TrendingUp size={15} aria-hidden />
                    <span>
                      {summary.rateSource === 'snapshots'
                        ? t('Based on scan history since {0}', formatDay(summary.since))
                        : summary.rateSource === 'recent'
                          ? t('Estimated from recent files written in the last 30 days')
                          : t('Baseline recorded today — check back after your next scan')}
                    </span>
                  </div>
                  <h2>{headline}</h2>
                  <p className="trends-hero-note">{runwayNote}</p>
                  <div className="trends-hero-stats">
                    <div>
                      <span>{t('Current usage')}</span>
                      <strong>{formatBytes(summary.used)} ({usedPct}%)</strong>
                    </div>
                    <div>
                      <span>{t('Daily pace')}</span>
                      <strong>{formatRate(summary.dailyRate)}</strong>
                    </div>
                    <div>
                      <span>{t('In {0} days', horizon)}</span>
                      <strong className={projectedPct >= 90 ? 'trends-stat-go' : undefined}>
                        {formatBytes(projected)} ({projectedPct}%)
                      </strong>
                    </div>
                    <div>
                      <span>{t('Time to 90%')}</span>
                      <strong>{formatRunway(summary.daysToWarn)}</strong>
                    </div>
                  </div>
                </div>

                {summary.safe > 0 && (
                  <aside className="trends-recovery">
                    <span className="trends-recovery-eyebrow">
                      <Sparkles size={14} aria-hidden /> {t('Reclaimable runway')}
                    </span>
                    <strong className="trends-recovery-size">{formatBytes(summary.safe)}</strong>
                    <p>
                      {summary.runwayGainDays > 0
                        ? t('Cleaning safe items right now buys {0} of extra runway.', formatRunway(summary.runwayGainDays))
                        : t('Safe to delete right now to widen your free headroom.')}
                    </p>
                    <button className="button button-primary" onClick={onOverview}>
                      {t('Clean up in Overview')}
                    </button>
                  </aside>
                )}
              </section>

              {scopedTrends.length > 1 && (
                <section className="trends-partitions" aria-label={t('Partition growth')}>
                  {scopedTrends.map((tr) => {
                    const pct = tr.total > 0 ? Math.round((tr.used / tr.total) * 100) : 0
                    const proj = horizon === 30 ? tr.projected30 : tr.projected90
                    const projPct = tr.total > 0 ? Math.min(100, Math.round((proj / tr.total) * 100)) : pct
                    const addPct = Math.max(0, projPct - pct)
                    return (
                      <button
                        key={tr.volume}
                        type="button"
                        className="trends-part-card"
                        data-urgent={tr.daysToWarn === 0 || (tr.daysToWarn > 0 && tr.daysToWarn <= 30) || undefined}
                        onClick={() => onDrive(tr.volume)}
                      >
                        <div className="trends-part-top">
                          <HardDrive size={15} aria-hidden />
                          <strong>{driveName(tr.volume)}</strong>
                          {tr.name && <span className="trends-part-name">{tr.name}</span>}
                          <span className="trends-part-pct">{pct}%</span>
                        </div>
                        <div className="trends-part-rate">
                          <strong>{formatWeekly(tr.dailyRate * 7)}</strong>
                          <span>
                            {tr.daysToWarn === 0
                              ? t('≥90% · {0} to full', formatRunway(tr.daysToFull))
                              : tr.daysToWarn > 0
                                ? t('{0} to 90%', formatRunway(tr.daysToWarn))
                                : t('Stable')}
                          </span>
                        </div>
                        <div className="trends-part-bar" aria-hidden>
                          <i className="trends-part-used" style={{ width: `${pct}%` }} />
                          {addPct > 0 && <i className="trends-part-proj" style={{ width: `${addPct}%` }} />}
                        </div>
                        <span className="trends-part-foot">
                          {t('{0} free · {1} projected in {2}d', formatBytes(tr.free), formatBytes(proj), horizon)}
                        </span>
                      </button>
                    )
                  })}
                </section>
              )}

              <TrendsChart
                points={summary.points}
                dailyRate={summary.dailyRate}
                total={summary.total}
                horizon={horizon}
                title={
                  chosen
                    ? t('{0} storage trajectory & {1}-day outlook', driveName(chosen), horizon)
                    : t('Storage trajectory & {0}-day outlook', horizon)
                }
              />

              <section className="trends-drivers" aria-label={t('What is driving growth')}>
                <header className="trends-drivers-head">
                  <div ref={driverRef} className="range-pill" role="radiogroup" aria-label={t('Growth drivers')} data-marks>
                    <button
                      type="button"
                      role="radio"
                      aria-checked={driverTab === 'folders'}
                      onClick={() => setDriverTab('folders')}
                    >
                      {t('Growing folders')} ({summary.grown.length})
                    </button>
                    <button
                      type="button"
                      role="radio"
                      aria-checked={driverTab === 'files'}
                      onClick={() => setDriverTab('files')}
                    >
                      {t('Recent heavy files')} ({summary.recentFiles.length})
                    </button>
                  </div>
                  <span className="quiet">
                    {driverTab === 'folders'
                      ? summary.since
                        ? t('Compared with {0}', formatDay(summary.since))
                        : t('Folder growth appears after a second scan')
                      : t('Largest files modified in the last 30 days')}
                  </span>
                </header>

                {driverTab === 'folders' ? (
                  summary.grown.length === 0 ? (
                    <p className="trends-empty">
                      {t('No folders grew by more than 64 MB since the previous snapshot.')}
                    </p>
                  ) : (
                    <ul className="trends-list">
                      {summary.grown.map(({ id, path, size, by, volume }) => (
                        <li key={`${volume}-${path}`}>
                          <button className="trends-row" title={path} onClick={() => onExplore(volume, id)}>
                            <div className="trends-row-text">
                              <div className="trends-row-title">
                                {scopedTrends.length > 1 && <i className="tag">{driveName(volume)}</i>}
                                <span className="path-end">
                                  <bdi>{path}</bdi>
                                </span>
                              </div>
                              <div className="trends-row-bar" aria-hidden>
                                <i style={{ width: `${Math.max(4, Math.round((by / maxGrowth) * 100))}%` }} />
                              </div>
                            </div>
                            <span className="quiet">{t('{0} total', formatBytes(size))}</span>
                            <span className="number trends-delta">
                              <ArrowUpRight size={13} aria-hidden /> +{formatBytes(by)}
                            </span>
                          </button>
                        </li>
                      ))}
                    </ul>
                  )
                ) : summary.recentFiles.length === 0 ? (
                  <p className="trends-empty">{t('No large files were written in the last 30 days.')}</p>
                ) : (
                  <ul className="trends-list">
                    {summary.recentFiles.map((file) => (
                      <li key={`${file.volume}-${file.id}`} className="trends-file-row">
                        <KindIcon kind={file.kind} folder={file.folder} size={17} />
                        <div className="trends-row-text">
                          <div className="trends-row-title">
                            {scopedTrends.length > 1 && <i className="tag">{driveName(file.volume)}</i>}
                            <strong title={file.path}>{file.name}</strong>
                          </div>
                          <span className="trends-file-path" title={file.path}>
                            <bdi>{folderOf(file.path)}</bdi>
                          </span>
                        </div>
                        <Verdict value={file.verdict} />
                        <span className="quiet">{formatDay(file.changed)}</span>
                        <span className="number">{formatBytes(file.size)}</span>
                        <button
                          className="icon-button"
                          aria-label={t('Show in its folder')}
                          title={t('Show in its folder')}
                          onClick={() => void run(() => backend.show(file.volume, file.id))}
                        >
                          <FolderOpen size={15} />
                        </button>
                      </li>
                    ))}
                  </ul>
                )}
              </section>
            </>
          )}
        </div>
      </div>
    </>
  )
}
