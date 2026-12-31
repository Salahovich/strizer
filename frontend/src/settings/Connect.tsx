import { Plug } from 'lucide-react'
import { useState } from 'react'
import { backend } from '../backend'
import type { AgentsState } from '../backend/types'
import { AgentIcon } from '../icons/AgentIcon'
import { formatWhen } from '../lib/format'
import { t } from '../lib/lang'
import { CopyLine } from '../ui/CopyLine'
import { run } from '../ui/run'

function statusOf({ setUp, seen, name }: AgentsState['apps'][number]): string {
  if (!setUp) return t('Not connected.')
  return seen ? t('Connected. Last used: {0}.', formatWhen(seen)) : t('Added. Start {0} again to use it.', name)
}

/** The apps on this computer that have agents, and how to add another one. */
export function Connect({ agents, onChange }: { agents: AgentsState; onChange: () => void }) {
  /** The app that is busy with its settings. Some need a few seconds. */
  const [busy, setBusy] = useState<string>()
  const change = (id: string, work: () => Promise<void>): void => {
    setBusy(id)
    void run(work).then(() => {
      setBusy(undefined)
      onChange()
    })
  }
  const command = `"${agents.program}" ${agents.arguments.join(' ')}`
  return (
    <>
      {agents.apps.map((app) => (
        <div key={app.id} className="browser">
          <AgentIcon name={app.name} size={28} />
          <div>
            <h3>{app.name}</h3>
            <p>{statusOf(app)}</p>
          </div>
          <button
            className={app.setUp ? 'button button-quiet' : 'button'}
            aria-label={app.setUp ? t('Disconnect {0}', app.name) : t('Connect {0}', app.name)}
            disabled={busy !== undefined}
            onClick={() => change(app.id, () => (app.setUp ? backend.disconnect(app.id) : backend.connect(app.id)))}
          >
            {busy === app.id ? t('One moment…') : app.setUp ? t('Disconnect') : t('Connect')}
          </button>
        </div>
      ))}
      <div className="browser">
        <Plug aria-hidden />
        <div>
          <h3>{t('Another app')}</h3>
          <p>{t('Any app that can use MCP servers. Add one of the type stdio with this command.')}</p>
        </div>
      </div>
      <CopyLine text={command} label={t('Copy the command')} />
    </>
  )
}
