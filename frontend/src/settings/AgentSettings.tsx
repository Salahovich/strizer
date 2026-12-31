import { ChevronDown } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { AgentChoice } from '../agents/AgentChoice'
import { Steps } from '../agents/Steps'
import type { AgentsState, Settings } from '../backend/types'
import { t } from '../lib/lang'
import { Setting, Switch } from '../ui/Setting'
import { Shut } from '../ui/Shut'
import { cachedAgents, loadAgents } from './cache'
import { Connect } from './Connect'

/** Whether agents may look at all, which one does the analysis, and the apps that can use Strizer on their own. */
export function AgentSettings({ settings, onSave }: { settings: Settings; onSave: (changes: Partial<Settings>) => void }) {
  const [agents, setAgents] = useState<AgentsState | undefined>(cachedAgents)
  const [open, setOpen] = useState(false)

  const refresh = useCallback((fresh = true) => {
    void loadAgents(fresh).then(setAgents)
  }, [])

  useEffect(() => {
    refresh(!cachedAgents())
  }, [refresh])

  // Gate cold first render when agents are enabled so rows never pop in late and slam lower settings down.
  if (settings.agents && !agents) return null

  return (
    <>
      <Setting title={t('Let agents look at your drives')} note={t('They get names, sizes and dates, never what is in a file. They have no way to delete.')}>
        <Switch label={t('Let agents look at your drives')} checked={settings.agents} onChange={(on) => onSave({ agents: on })} />
      </Setting>
      {agents && settings.agents && (
        <>
          <div className="settings-group">
            <Setting title={t('Agent for the AI analysis')} note={t('It uses your account there, with the smallest model to spare your limits. Names of files go to the company behind it.')} />
            <AgentChoice reviewers={agents.reviewers} value={settings.agent} onChange={(agent) => onSave({ agent })} />
          </div>
          <div className="settings-group">
            <Setting title={t('Use Strizer in other apps')} note={t('Connect an app, then ask its agent something like “what fills my drive, and what can go?”')} />
            <Connect agents={agents} onChange={() => refresh(true)} />
          </div>
          {agents.steps.length > 0 && (
            <div className="settings-group">
              <button className="fold" aria-expanded={open} onClick={() => setOpen(!open)}>
                <ChevronDown size={15} aria-hidden /> {t('What agents did in these apps')}
              </button>
              <Shut open={open}>{() => <Steps steps={agents.steps.slice(0, 12)} />}</Shut>
            </div>
          )}
        </>
      )}
    </>
  )
}
