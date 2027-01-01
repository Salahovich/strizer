import type { Settings } from '../backend/types'
import { formatBytes, formatWhen } from '../lib/format'
import { t } from '../lib/lang'
import { Logo } from '../ui/Logo'
import { run } from '../ui/run'
import { Setting, Switch } from '../ui/Setting'
import { useUpdate } from '../ui/useUpdate'

interface Props {
  version: string
  settings: Settings
  save: (part: Partial<Settings>) => void
  onWelcome?: () => void
  onOpenUpdate?: () => void
}

export function AboutSection({ version, settings, save, onWelcome, onOpenUpdate }: Props) {
  const { status, checkNow, applyNow } = useUpdate()

  const titleOf = (): string => {
    if (!status) return t('Updates')
    if (status.ready && status.version) return t('Strizer {0} is ready', status.version)
    if (status.looking && status.version && status.size > 0) return t('Getting Strizer {0}', status.version)
    if (status.looking) return t('Looking for a newer version')
    return t('Updates')
  }

  const noteOf = (): string => {
    if (!status) return t('Not checked yet.')
    if (status.problem) return status.problem
    if (status.looking && status.version && status.size > 0) {
      return t('{0} of {1}', formatBytes(status.received), formatBytes(status.size))
    }
    if (status.looking) return t('One moment.')
    if (status.ready) {
      return settings.autoUpdate
        ? t('It is installed when you quit, or now.')
        : t('It is installed when you restart.')
    }
    if (status.checked) {
      return t('You have the newest version. Last checked: {0}.', formatWhen(status.checked))
    }
    return t('Not checked yet.')
  }

  const onReadyClick = (): void => {
    if (onOpenUpdate) {
      onOpenUpdate()
      return
    }
    void run(applyNow)
  }

  return (
    <>
      <div className="about">
        <Logo size={40} />
        <div>
          <h3>Strizer {version}</h3>
          <p className="note">{t('Strizer reads names, sizes and dates. Nothing leaves this computer, unless you ask an agent.')}</p>
        </div>
      </div>

      {status?.possible && (
        <div className="settings-group">
          <Setting title={titleOf()} note={noteOf()}>
            {status.ready ? (
              <button type="button" className="button button-primary" onClick={onReadyClick}>
                {t('Restart now')}
              </button>
            ) : (
              <button type="button" className="button" disabled={status.looking} onClick={() => void run(checkNow)}>
                {t('Check now')}
              </button>
            )}
          </Setting>
          <Setting
            title={t('Update by itself')}
            note={t('Looks twice a day, and installs a new version when you quit.')}
          >
            <Switch label={t('Update by itself')} checked={settings.autoUpdate} onChange={(autoUpdate) => save({ autoUpdate })} />
          </Setting>
        </div>
      )}

      {onWelcome && (
        <div className="settings-group">
          <Setting title={t('Welcome to Strizer')} note={t('Know what fills your drives, and clean safely.')}>
            <button type="button" className="button" onClick={onWelcome}>
              {t('Show welcome guide')}
            </button>
          </Setting>
        </div>
      )}
    </>
  )
}
