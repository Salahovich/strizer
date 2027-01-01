import { useState } from 'react'
import { formatBytes, formatDay, formatFiles, formatPart } from '../lib/format'
import { many, t } from '../lib/lang'
import type { Bucket, CategorySlice, RangeDays } from './history'

interface Props {
  buckets: Bucket[]
  categories: CategorySlice[]
  days: RangeDays
  freed: number
  recycled: number
  files: number
}

/** Strict 2-color cleanup charts: freed-over-time column chart + category breakdown. */
export function HistoryCharts({ buckets, categories, days, freed, recycled, files }: Props) {
  const [hover, setHover] = useState<number | null>(null)
  const total = freed + recycled
  const maxVal = Math.max(...buckets.map((b) => b.total), 1)
  const peak = buckets.reduce<Bucket | undefined>((best, one) => (!best || one.total > best.total ? one : best), undefined)
  const active = hover !== null ? buckets[hover] : undefined

  const width = 560
  const height = 166
  const padTop = 12
  const padBottom = 26
  const plotH = height - padTop - padBottom
  const slotW = width / Math.max(buckets.length, 1)
  const barW = Math.min(28, Math.max(10, slotW * 0.58))
  const labelEvery = buckets.length <= 7 ? 1 : buckets.length <= 15 ? 3 : 2

  return (
    <div className="history-charts">
      <section className="history-panel history-panel-main" aria-label={t('Deleted over time')}>
        <header className="history-panel-head">
          <div>
            <h3>{t('Cleared over last {0} days', days)}</h3>
            <p className="history-panel-sub">
              {active ? (
                <>
                  <strong>{days === 7 ? formatDay(active.start) : `${formatDay(active.start)} – ${formatDay(active.end)}`}</strong>
                  {' · '}
                  {active.total > 0 ? `${formatBytes(active.total)} (${formatFiles(active.files)})` : t('No activity')}
                </>
              ) : peak && peak.total > 0 ? (
                t('Peak {0} on {1} · Avg {2}/day', formatBytes(peak.total), formatDay(peak.start), formatBytes(total / days))
              ) : (
                t('No cleanup activity recorded in this window')
              )}
            </p>
          </div>
          <div className="history-legend" aria-hidden>
            <span><i data-kind="freed" /> {t('Deleted')}</span>
            <span><i data-kind="recycled" /> {t('Recycled')}</span>
          </div>
        </header>

        <div className="history-kpis">
          <div>
            <span>{t('Total cleared')}</span>
            <strong className="history-kpi-go">{formatBytes(total)}</strong>
          </div>
          <div>
            <span>{t('Deleted for good')}</span>
            <strong>{formatBytes(freed)}</strong>
          </div>
          <div>
            <span>{t('Sent to recycle bin')}</span>
            <strong>{formatBytes(recycled)}</strong>
          </div>
          <div>
            <span>{t('Files removed')}</span>
            <strong>{files.toLocaleString('en')}</strong>
          </div>
        </div>

        <svg
          className="history-svg"
          viewBox={`0 0 ${width} ${height}`}
          role="img"
          aria-label={t('Chart of cleared storage over the last {0} days', days)}
          onMouseLeave={() => setHover(null)}
        >
          {[0.25, 0.5, 0.75, 1].map((frac) => {
            const y = padTop + plotH * (1 - frac)
            return <line key={frac} x1={0} x2={width} y1={y} y2={y} className="chart-grid" />
          })}
          {buckets.map((b, i) => {
            const x = i * slotW + (slotW - barW) / 2
            const totalH = b.total > 0 ? Math.max(4, (b.total / maxVal) * plotH) : 0
            const freedH = b.total > 0 ? (b.freed / b.total) * totalH : 0
            const recH = totalH - freedH
            const yFreed = padTop + plotH - freedH
            const yRec = yFreed - recH
            const lit = hover === i
            return (
              <g
                key={b.start}
                className="chart-col"
                data-lit={lit || undefined}
                onMouseEnter={() => setHover(i)}
              >
                <rect x={i * slotW} y={padTop} width={slotW} height={plotH} className="chart-hit" />
                {totalH === 0 && <rect x={x} y={padTop + plotH - 2} width={barW} height={2} rx={1} className="chart-zero" />}
                {recH > 0 && <rect x={x} y={yRec} width={barW} height={recH} rx={3} className="chart-bar-accent" />}
                {freedH > 0 && <rect x={x} y={yFreed} width={barW} height={freedH} rx={3} className="chart-bar-go" />}
                {(i % labelEvery === 0 || i === buckets.length - 1) && (
                  <text x={i * slotW + slotW / 2} y={height - 6} textAnchor="middle" className="chart-label">
                    {b.label}
                  </text>
                )}
              </g>
            )
          })}
        </svg>
      </section>

      <section className="history-panel history-panel-side" aria-label={t('Breakdown by category')}>
        <header className="history-panel-head">
          <div>
            <h3>{t('By category')}</h3>
            <p className="history-panel-sub">
              {categories.length > 0 ? many(categories.length, '{0} category', '{0} categories') : t('No items')}
            </p>
          </div>
        </header>
        {categories.length === 0 ? (
          <p className="history-side-empty">{t('Cleanups in this period will break down here.')}</p>
        ) : (
          <ul className="history-cats">
            {categories.slice(0, 6).map((cat) => (
              <li key={cat.group}>
                <div className="history-cat-top">
                  <span>{cat.group}</span>
                  <strong>{formatBytes(cat.size)}</strong>
                </div>
                <div className="history-cat-track" aria-hidden>
                  <i style={{ width: `${Math.max(4, Math.round(cat.share * 100))}%` }} />
                </div>
                <div className="history-cat-meta">
                  <span>{many(cat.actions, '{0} action', '{0} actions')}</span>
                  <span>{formatPart(cat.share)}</span>
                </div>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  )
}
