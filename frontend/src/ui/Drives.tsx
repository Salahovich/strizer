import type { Job, Volume } from '../backend/types'
import { basketSize } from '../lib/basket'
import { driveName, formatBytes } from '../lib/format'
import { t } from '../lib/lang'
import { basketOf, type Baskets, isFull, scanOf, totalsOf } from '../lib/storage'
import { Gauge } from './Gauge'

interface Props {
  /** The drives to choose from. One alone is no choice. */
  volumes: Volume[]
  jobs: Job[]
  baskets: Baskets
  chosen?: string
  onChoose: (id: string) => void
}

/** The drives next to each other, at the top of the pages that are about them. */
export function Drives({ volumes, jobs, baskets, chosen, onChoose }: Props) {
  if (volumes.length < 2) return null
  return (
    <div className="drives" role="group" aria-label={t('Drives')}>
      {volumes.map((volume) => (
        <Drive key={volume.id} {...{ volume, jobs }} picked={basketSize(basketOf(baskets, volume.id))} chosen={volume.id === chosen} onChoose={() => onChoose(volume.id)} />
      ))}
    </div>
  )
}

function Drive({ volume, jobs, picked, chosen, onChoose }: { volume: Volume; jobs: Job[]; picked: number; chosen: boolean; onChoose: () => void }) {
  const { id, name, total, scannedAt, removable, compared } = volume
  const { free, used, safe, look } = totalsOf([volume])
  const { scans } = scanOf(jobs, [volume])
  const busy = scans.length > 0
  const says = busy
    ? t('Scanning…')
    : !scannedAt
      ? removable ? t('Not read yet') : t('Waits to be read')
      : picked
        ? t('{0} picked', formatBytes(picked))
        : safe + look
          ? t('{0} can go', formatBytes(safe + look))
          : compared ? t('Nothing to clean up') : t('Nothing found yet')
  return (
    <button className="drive" aria-pressed={chosen} title={t('{0} {1}, {2}', driveName(id), name, formatBytes(total))} onClick={onChoose}>
      <span className="drive-name">
        <strong>{driveName(id)}</strong> {name}
      </span>
      <span className="drive-free" data-full={isFull(volume) || undefined}>
        {t('{0} free', formatBytes(free))}
      </span>
      <Gauge
        parts={
          busy
            ? [
                { look: 'used', size: used },
                { look: 'free', size: free },
              ]
            : [
                { look: 'used', size: used - safe - look },
                { look: 'choice', size: look },
                { look: 'safe', size: safe },
                { look: 'free', size: free },
              ]
        }
      />
      <span className="drive-go" data-known={(!busy && scannedAt > 0 && safe + look + picked > 0) || undefined}>
        {says}
      </span>
    </button>
  )
}
