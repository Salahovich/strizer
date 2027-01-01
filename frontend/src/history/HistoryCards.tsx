import { HardDrive, Layers } from 'lucide-react'
import { driveName, formatBytes } from '../lib/format'
import { many, t } from '../lib/lang'
import type { PartitionSummary } from './history'

interface Props {
  cards: PartitionSummary[]
  allTotal: number
  allFiles: number
  allActions: number
  selected: string
  onSelect: (volume: string) => void
}

/** Partition filter cards for History; defaults to All devices when none is selected. */
export function HistoryCards({ cards, allTotal, allFiles, allActions, selected, onSelect }: Props) {
  const maxCard = Math.max(allTotal, 1)
  return (
    <div className="history-cards" role="tablist" aria-label={t('Partitions')}>
      <button
        type="button"
        role="tab"
        className="history-card"
        aria-selected={selected === ''}
        onClick={() => onSelect('')}
      >
        <div className="history-card-top">
          <Layers size={15} aria-hidden />
          <span className="history-card-title">{t('All devices')}</span>
          <span className="history-card-badge">{many(cards.length, '{0} drive', '{0} drives')}</span>
        </div>
        <strong className="history-card-size" data-empty={allTotal === 0 || undefined}>
          {formatBytes(allTotal)}
        </strong>
        <span className="history-card-meta">
          {allActions > 0
            ? `${many(allActions, '{0} cleanup', '{0} cleanups')} · ${many(allFiles, '{0} file', '{0} files')}`
            : t('No cleanups in this period')}
        </span>
        <span className="history-card-bar" aria-hidden>
          <i style={{ width: allTotal > 0 ? '100%' : '0%' }} />
        </span>
      </button>

      {cards.map((card) => {
        const active = selected === card.volume
        const share = allTotal > 0 ? Math.min(100, Math.round((card.total / maxCard) * 100)) : 0
        return (
          <button
            key={card.volume}
            type="button"
            role="tab"
            className="history-card"
            aria-selected={active}
            onClick={() => onSelect(active ? '' : card.volume)}
          >
            <div className="history-card-top">
              <HardDrive size={15} aria-hidden />
              <span className="history-card-title">{driveName(card.volume)}</span>
              {card.name && <span className="history-card-badge">{card.name}</span>}
            </div>
            <strong className="history-card-size" data-empty={card.total === 0 || undefined}>
              {formatBytes(card.total)}
            </strong>
            <span className="history-card-meta">
              {card.actions > 0
                ? `${many(card.actions, '{0} cleanup', '{0} cleanups')} · ${many(card.files, '{0} file', '{0} files')}`
                : t('Nothing deleted')}
            </span>
            <span className="history-card-bar" aria-hidden>
              <i style={{ width: `${share}%` }} />
            </span>
          </button>
        )
      })}
    </div>
  )
}
