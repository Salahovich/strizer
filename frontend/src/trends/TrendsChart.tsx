import { useId, useState } from 'react'
import type { TrendPoint } from '../backend/types'
import { formatBytes, formatDay } from '../lib/format'
import { t } from '../lib/lang'
import { buildForecastPoints, type Horizon } from './trends'

interface Props {
  points: TrendPoint[]
  dailyRate: number
  total: number
  horizon: Horizon
  title: string
}

/** Trajectory & outlook SVG chart: solid accent history + dashed warm-gold forecast. */
export function TrendsChart({ points, dailyRate, total, horizon, title }: Props) {
  const [hover, setHover] = useState<number | null>(null)
  const gradId = useId()
  const forecast = buildForecastPoints(points, dailyRate, total, horizon)
  const all = [
    ...points.map((p) => ({ ...p, projected: false })),
    ...forecast.map((p) => ({ ...p, projected: true })),
  ]
  if (all.length < 2 || total <= 0) return null

  const width = 680
  const height = 212
  const padL = 8
  const padR = 64
  const padT = 18
  const padB = 28
  const plotW = width - padL - padR
  const plotH = height - padT - padB

  const usedVals = all.map((p) => p.used)
  const minVal = Math.max(0, Math.min(...usedVals) - total * 0.12)
  const maxVal = Math.max(total, ...usedVals)
  const span = Math.max(maxVal - minVal, 1)

  const xOf = (i: number): number => padL + (i / (all.length - 1)) * plotW
  const yOf = (val: number): number => padT + plotH - ((val - minVal) / span) * plotH

  const histEnd = points.length - 1
  const histPath = points.map((p, i) => `${i === 0 ? 'M' : 'L'}${xOf(i).toFixed(1)},${yOf(p.used).toFixed(1)}`).join(' ')
  const areaPath =
    histPath +
    ` L${xOf(histEnd).toFixed(1)},${(padT + plotH).toFixed(1)} L${xOf(0).toFixed(1)},${(padT + plotH).toFixed(1)} Z`

  const projPath = [points[histEnd]!, ...forecast]
    .map((p, idx) => `${idx === 0 ? 'M' : 'L'}${xOf(histEnd + idx).toFixed(1)},${yOf(p.used).toFixed(1)}`)
    .join(' ')

  const warnY = yOf(total * 0.9)
  const fullY = yOf(total)
  const active = hover !== null ? all[hover] : all.at(-1)

  return (
    <section className="trends-panel" aria-label={title}>
      <header className="trends-panel-head">
        <div>
          <h3>{title}</h3>
          <p className="trends-panel-sub">
            {active && (
              <>
                <strong>{active.projected ? t('Projected · {0}', formatDay(active.at)) : formatDay(active.at)}</strong>
                {' · '}
                {t('{0} used ({1} free)', formatBytes(active.used), formatBytes(active.free))}
              </>
            )}
          </p>
        </div>
        <div className="trends-legend" aria-hidden>
          <span><i data-kind="actual" /> {t('Recorded')}</span>
          <span><i data-kind="projected" /> {t('{0}-day outlook', horizon)}</span>
        </div>
      </header>

      <svg
        className="trends-svg"
        viewBox={`0 0 ${width} ${height}`}
        role="img"
        aria-label={title}
        onMouseLeave={() => setHover(null)}
      >
        <defs>
          <linearGradient id={gradId} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" className="trends-area-top" />
            <stop offset="100%" className="trends-area-bottom" />
          </linearGradient>
        </defs>

        <line x1={padL} x2={padL + plotW} y1={fullY} y2={fullY} className="trends-cap" />
        <text x={padL + plotW + 6} y={fullY + 3.5} className="trends-axis">
          {t('100%')}
        </text>

        {warnY > fullY + 12 && warnY < padT + plotH - 6 && (
          <>
            <line x1={padL} x2={padL + plotW} y1={warnY} y2={warnY} className="trends-warn" />
            <text x={padL + plotW + 6} y={warnY + 3.5} className="trends-axis trends-axis-warn">
              {t('90%')}
            </text>
          </>
        )}

        <line x1={padL} x2={padL + plotW} y1={padT + plotH} y2={padT + plotH} className="chart-grid" />
        <text x={padL + plotW + 6} y={padT + plotH + 3.5} className="trends-axis">
          {formatBytes(minVal)}
        </text>

        {points.length > 1 && <path d={areaPath} fill={`url(#${gradId})`} />}
        {points.length > 1 && <path d={histPath} className="trends-line-actual" />}
        <path d={projPath} className="trends-line-proj" />

        <line x1={xOf(histEnd)} x2={xOf(histEnd)} y1={padT} y2={padT + plotH} className="trends-now-line" />

        {all.map((p, i) => {
          const x = xOf(i)
          const y = yOf(p.used)
          const lit = hover === i
          const showLabel = i === 0 || i === histEnd || i === all.length - 1
          const slotW = plotW / Math.max(all.length - 1, 1)
          return (
            <g key={`${p.at}-${i}`} onMouseEnter={() => setHover(i)}>
              <rect x={x - slotW / 2} y={padT} width={slotW} height={plotH} className="chart-hit" />
              {(lit || i === histEnd || i === all.length - 1) && (
                <circle cx={x} cy={y} r={lit ? 4.5 : 3.2} className={p.projected ? 'trends-dot-proj' : 'trends-dot-actual'} />
              )}
              {showLabel && (
                <text
                  x={x}
                  y={height - 6}
                  textAnchor={i === 0 ? 'start' : i === all.length - 1 ? 'end' : 'middle'}
                  className="chart-label"
                >
                  {i === histEnd ? t('Today') : formatDay(p.at)}
                </text>
              )}
            </g>
          )
        })}
      </svg>
    </section>
  )
}
