import { RefreshCw, X } from 'lucide-react'
import { backend } from '../backend'
import type { AppState } from '../backend/types'
import { driveName, formatWhen } from '../lib/format'
import { t } from '../lib/lang'
import { type Scope, scanOf } from '../lib/storage'
import { run } from '../ui/run'

/** Reads again what is chosen, or stops an active scan without showing a duplicate progress bar. */
export function ScanButton({ state, scope }: { state: AppState; scope: Scope }) {
  const { volumes, kind } = scope
  const { scans } = scanOf(state.jobs, volumes)
  const read = volumes.filter(({ scannedAt }) => scannedAt)
  if (scans.length)
    return (
      <button
        className="view scan"
        data-busy
        aria-label={t('Stop scanning')}
        title={t('Stop scanning')}
        onClick={() => scans.forEach(({ kind: jobKind, volume }) => void backend.stop(jobKind, volume))}
      >
        <RefreshCw size={16} aria-hidden />
        <span className="view-name">{t('Stop scan')}</span>
        <X size={15} aria-hidden />
      </button>
    )
  const start = () =>
    void run(async () => {
      if (kind === 'all') await backend.scanAll(true)
      else await Promise.all(volumes.map(({ id }) => backend.scan(id)))
    })
  return (
    <button className="view scan" onClick={start}>
      <RefreshCw size={16} aria-hidden />
      <span className="view-name">{kind === 'drive' ? t('Scan {0}', driveName(volumes[0]!.id)) : kind === 'device' ? t('Scan this device') : t('Scan all storage')}</span>
      <span className="view-count">{read.length > 0 && formatWhen(Math.min(...read.map(({ scannedAt }) => scannedAt)))}</span>
    </button>
  )
}
