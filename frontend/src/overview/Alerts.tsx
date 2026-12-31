import { AlertTriangle, X } from 'lucide-react'
import { backend } from '../backend'
import type { Alert } from '../backend/types'
import { driveName } from '../lib/format'
import { t } from '../lib/lang'
import { run } from '../ui/run'

interface Props {
  alerts: Alert[]
  chosen?: string
  onDrive: (id: string) => void
}

/** Calm, actionable banners when a drive crosses a background monitoring threshold. */
export function Alerts({ alerts, chosen, onDrive }: Props) {
  if (!alerts.length) return null
  return (
    <div className="alerts" role="region" aria-label={t('Storage alerts')}>
      {alerts.map((alert) => (
        <div key={alert.id} className="alert" data-kind={alert.kind} role="status">
          <AlertTriangle size={17} aria-hidden />
          <div className="alert-text">
            <strong>{alert.title}</strong>
            <span>{alert.detail}</span>
          </div>
          {chosen !== alert.volume && (
            <button className="button button-quiet" onClick={() => onDrive(alert.volume)}>
              {t('Review {0}', driveName(alert.volume))}
            </button>
          )}
          <button
            className="icon-button"
            aria-label={t('Dismiss alert')}
            title={t('Dismiss')}
            onClick={() => void run(() => backend.dismissAlert(alert.id))}
          >
            <X size={15} />
          </button>
        </div>
      ))}
    </div>
  )
}
