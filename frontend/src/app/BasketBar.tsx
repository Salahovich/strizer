import { X } from 'lucide-react'
import { useState } from 'react'
import type { AppState } from '../backend/types'
import { basketCount, basketSize } from '../lib/basket'
import { driveName } from '../lib/format'
import { t } from '../lib/lang'
import type { Baskets } from '../lib/storage'
import { CountedSize } from '../ui/Size'
import { type Batch, DeleteDialog } from './DeleteDialog'

interface Props {
  baskets: Baskets
  state: AppState
  /** Forgets the picks on these drives, or all of them. */
  onClear: (volumes?: string[]) => void
}

/** What is picked on all pages and all drives, and the only way to delete it. */
export function BasketBar({ baskets, state, onClear }: Props) {
  /** The dialog keeps what it began with, because the picks are gone when they are deleted. */
  const [deleting, setDeleting] = useState<Batch[]>()
  const batches = state.volumes.flatMap(({ id, revision }) => {
    const basket = baskets[id]
    return basket && basketCount(basket) ? [{ volume: id, revision, basket }] : []
  })
  const names = batches.map(({ volume }) => driveName(volume))
  return (
    <>
      {batches.length > 0 && (
        <div className="basket" role="region" aria-label={t('Picked')}>
          <button className="icon-button" aria-label={t('Clear the picks')} title={t('Clear the picks')} onClick={() => onClear()}>
            <X size={16} />
          </button>
          <span className="basket-text">
            <strong>
              <CountedSize bytes={batches.reduce((sum, { basket }) => sum + basketSize(basket), 0)} />
            </strong>{' '}
            {t('picked on {0}', names.length > 1 ? t('{0} and {1}', names.slice(0, -1).join(', '), names.at(-1)!) : names[0]!)}
          </span>
          <button className="button button-primary button-large" onClick={() => setDeleting(batches)}>
            {t('Review and delete')}
          </button>
        </div>
      )}
      {deleting && <DeleteDialog batches={deleting} state={state} onDone={onClear} onClose={() => setDeleting(undefined)} />}
    </>
  )
}
