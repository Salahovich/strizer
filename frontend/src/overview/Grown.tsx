import { ArrowUpRight } from 'lucide-react'
import type { Overview } from '../backend/types'
import { formatBytes, formatDay } from '../lib/format'
import { t } from '../lib/lang'

const MOST_GROWN = 6

/** The folders that got bigger since an earlier scan. */
export function Grown({ all, onExplore }: { all: { volume: string; about: Overview }[]; onExplore: (drive: string, id: number) => void }) {
  const since = Math.min(...all.filter(({ about }) => about.since).map(({ about }) => about.since))
  const list = all.flatMap(({ volume, about }) => about.grown.map((one) => ({ ...one, volume }))).sort((a, b) => b.by - a.by)
  if (!list.length) return null
  return (
    <section className="grown">
      <h2 className="section-title">{t('Grown since {0}', formatDay(since))}</h2>
      <ul className="links">
        {list.slice(0, MOST_GROWN).map(({ id, path, by, volume }) => (
          <li key={path}>
            <button title={path} onClick={() => onExplore(volume, id)}>
              <span className="path-end">
                <bdi>{path}</bdi>
              </span>
              <span className="number">
                <ArrowUpRight size={13} aria-hidden /> {formatBytes(by)}
              </span>
            </button>
          </li>
        ))}
      </ul>
    </section>
  )
}
