import { useState } from 'react'
import type { UpdateStatus } from '../backend/update'
import { t } from '../lib/lang'
import { Dialog } from './Dialog'
import { run } from './run'

interface Props {
  status: UpdateStatus
  onClose: () => void
  onRestart: () => Promise<void>
}

export function UpdateDialog({ status, onClose, onRestart }: Props) {
  const [restarting, setRestarting] = useState(false)
  const version = status.version ?? ''
  const title = t('Strizer {0} is ready', version)

  const restart = (): void => {
    setRestarting(true)
    void run(onRestart).catch(() => setRestarting(false))
  }

  return (
    <Dialog title={title} locked={restarting} onClose={onClose}>
      {(close) => (
        <>
          {status.notes.length > 0 && (
            <ul className="update-notes">
              {status.notes.map((line, i) => (
                <li key={i}>{line}</li>
              ))}
            </ul>
          )}
          <p className="note">{t('Strizer closes and opens again in a few seconds. Your work continues after that.')}</p>
          <div className="dialog-actions">
            <button type="button" className="button" disabled={restarting} onClick={close}>
              {t('Later')}
            </button>
            <button type="button" className="button button-primary" data-focus disabled={restarting} onClick={restart}>
              {t('Restart now')}
            </button>
          </div>
        </>
      )}
    </Dialog>
  )
}
