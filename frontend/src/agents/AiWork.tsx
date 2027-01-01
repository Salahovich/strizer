import { Check, ChevronDown, Clock, Cpu, Eye, ListChecks, Sparkles, UserRound, X } from 'lucide-react'
import { useEffect, useState } from 'react'
import { backend } from '../backend'
import type { Act, Review, Settings, Volume } from '../backend/types'
import { driveName, formatClock, formatModel, formatPart } from '../lib/format'
import { many, t } from '../lib/lang'
import { Dialog } from '../ui/Dialog'
import { run } from '../ui/run'
import { Shut } from '../ui/Shut'
import { useAsk } from '../ui/useAsk'
import { AgentChoice } from './AgentChoice'
import { type Mood, Orb } from './Orb'
import { explained, spentOn, tokensOf, totalTokens } from './Spending'
import { Steps, textOf } from './Steps'
import type { Agents, Analysis } from './useAgents'

const STAGES: Record<Act['do'], string> = {
  read: t('Getting an overview'), look: t('Looking through your folders'), search: t('Searching'),
  check: t('Checking what it found'), compare: t('Comparing files'), recommend: t('Analyzing findings'),
}
const THINKING = 5000

export const namesOf = (volumes: string[]): string =>
  volumes.length > 1 ? t('{0} and {1}', volumes.slice(0, -1).map(driveName).join(', '), driveName(volumes.at(-1)!)) : driveName(volumes[0] ?? '')

export const looksOf = ({ reviews }: Agents, { volumes, began }: Analysis): Review[] =>
  reviews.filter(({ drive, since }) => volumes.includes(drive) && since >= began)

function useNow(): number {
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [])
  return now
}

/** Inline agent selection right inside the AI Hero banner when no agent is set yet. */
export function InlineSetup({ settings, volumes, onBegin, onCancel }: { settings: Settings; volumes: string[]; onBegin: () => void; onCancel: () => void }) {
  const { answer } = useAsk(backend.agents, '')
  const [chosen, setChosen] = useState(settings.agent)
  if (!answer) return null
  const who = answer.reviewers.find(({ id }) => id === chosen) ?? answer.reviewers[0]
  const start = () =>
    void run(async () => {
      await backend.saveSettings({ ...settings, agents: true, agent: who!.id })
      onBegin()
    })
  return (
    <section className="ai ai-setup" id="ai-findings" aria-label={t('AI analysis setup')}>
      <header className="ai-setup-head">
        <span className="ai-mark">
          <Sparkles size={22} aria-hidden />
        </span>
        <div>
          <h2>{t('Choose an AI agent to analyze {0}', namesOf(volumes))}</h2>
          <p>{t('Finds extra space savings that built-in rules cannot know.')}</p>
        </div>
        <button className="icon-button" aria-label={t('Close')} onClick={onCancel}>
          <X size={16} />
        </button>
      </header>
      <div className="ai-setup-body">
        <AgentChoice reviewers={answer.reviewers} value={who?.id ?? ''} onChange={setChosen} />
        <ul className="ai-promises">
          <li><Eye size={15} aria-hidden /> {t('Read-only: names, sizes and dates only')}</li>
          <li><ListChecks size={15} aria-hidden /> {t('Recommends only; you decide what goes')}</li>
          <li><UserRound size={15} aria-hidden /> {t('Uses your account with its smallest model')}</li>
        </ul>
      </div>
      {who && (
        <footer className="ai-setup-foot">
          <span className="note">{t('You can change your default agent anytime in Settings.')}</span>
          <button className="button button-ai button-large" onClick={start}>
            <Sparkles size={17} aria-hidden /> {t('Start with {0}', who.name)}
          </button>
        </footer>
      )}
    </section>
  )
}

/** Inline live AI processing Hero banner. Findings stay hidden until analysis finishes. */
export function InlineWorking({ agents, analysis, volumes }: { agents: Agents; analysis: Analysis; volumes: Volume[] }) {
  const now = useNow()
  const [open, setOpen] = useState(false)
  const [confirmStop, setConfirmStop] = useState(false)
  const looks = looksOf(agents, analysis)
  const look = looks.find(({ state }) => state === 'working')
  const step = look?.steps[0]
  const usedOf = ({ total, free }: Volume): number => total - free
  const seen = volumes.reduce((sum, one) => {
    const mine = looks.find(({ drive }) => drive === one.id)
    return sum + usedOf(one) * (!mine ? 0 : mine.state === 'working' ? mine.covered : 1)
  }, 0)
  const part = seen / (volumes.reduce((sum, one) => sum + usedOf(one), 0) || 1)
  const spent = spentOn(looks)
  const thinks = step && now - step.at > THINKING
  const stage = !step ? (look ? t('Starting {0}', look.agent) : t('Starting AI analysis')) : thinks ? t('Thinking') : STAGES[step.do]
  const modelLabel = spent.model ? formatModel(spent.model) : ''
  return (
    <>
      <section className="ai ai-live" id="ai-findings" aria-label={t('AI analysis in progress')}>
        <div className="ai-live-row">
          <Orb mood="working" compact act={step} part={part} />
          <div className="ai-live-info" aria-live="polite">
            <h2 key={stage}>{stage}</h2>
            <p key={step?.text} className="ai-live-detail">
              {step ? textOf(step) : look?.thought || t('Scanning for novel cleanup opportunities beyond rules…')}
            </p>
            <div className="ai-live-meta">
              {volumes.length > 1 && (
                <ul className="turns">
                  {volumes.map(({ id }) => {
                    const mine = looks.find(({ drive }) => drive === id)
                    return (
                      <li key={id} data-state={mine?.state ?? 'waits'}>
                        {!mine ? <Clock size={12} aria-label={t('Waits')} /> : mine.state === 'working' ? <i aria-hidden /> : <Check size={13} aria-label={t('Done')} />}
                        {driveName(id)}
                      </li>
                    )
                  })}
                </ul>
              )}
              {modelLabel && (
                <span className="ai-live-model" title={spent.model}>
                  <Cpu size={13} aria-hidden /> {modelLabel}
                </span>
              )}
              <span className="ai-live-stat">{formatClock(now - analysis.began)}</span>
              <span className="ai-live-stat">{t('{0} seen', formatPart(part))}</span>
              {totalTokens(spent) > 0 && (
                <span className="ai-live-stat" title={explained(spent)}>
                  {tokensOf(spent)}
                </span>
              )}
            </div>
          </div>
          <div className="ai-live-actions">
            <button className="button" onClick={() => setConfirmStop(true)}>
              {t('Stop')}
            </button>
          </div>
        </div>
        {(look?.steps.length ?? 0) > 0 && (
          <div className="ai-live-steps">
            <button className="fold" aria-expanded={open} onClick={() => setOpen(!open)}>
              <ChevronDown size={15} aria-hidden /> {many(look?.steps.length ?? 0, '{0} step', '{0} steps')}
            </button>
            <Shut open={open && !!look}>{() => look && <Steps steps={look.steps} since={look.since} />}</Shut>
          </div>
        )}
      </section>
      {confirmStop && (
        <Dialog title={t('Stop AI analysis?')} className="dialog-narrow" onClose={() => setConfirmStop(false)}>
          {(close) => (
            <>
              <div className="dialog-content">
                <p>{t('The agent will stop right away and will not inspect the remaining folders.')}</p>
                <p className="note">{t('Any findings already discovered so far will remain available below, marked as partial.')}</p>
              </div>
              <div className="dialog-actions">
                <button type="button" className="button" data-focus onClick={close}>
                  {t('Keep running')}
                </button>
                <button
                  type="button"
                  className="button button-danger"
                  onClick={() => {
                    analysis.volumes.forEach((id) => void backend.stop('review', id))
                    close()
                  }}
                >
                  {t('Stop analysis')}
                </button>
              </div>
            </>
          )}
        </Dialog>
      )}
    </>
  )
}

/** Inline outcome when analysis stopped, failed, or finished with nothing new to add. */
export function InlineOutcome({
  agents, analysis, onAgain, onChoose, onDismiss,
}: {
  agents: Agents
  analysis: Analysis
  onAgain: () => void
  onChoose: () => void
  onDismiss: () => void
}) {
  const looks = looksOf(agents, analysis)
  const failed = looks.filter(({ state }) => state === 'failed')
  const problems = [...new Set([analysis.error, ...failed.map(({ problem }) => problem)].filter((one): one is string => Boolean(one)))]
  const mood: Mood = analysis.error || failed.length ? 'failed' : looks.some(({ state }) => state === 'done') ? 'done' : !looks.length ? 'failed' : 'stopped'
  const seen = looks.filter(({ state }) => state === 'done').map(({ drive }) => drive)
  const spent = spentOn(looks)
  const title =
    mood === 'done'
      ? t('Nothing new beyond Strizer’s rules')
      : mood === 'stopped'
        ? t('AI analysis stopped')
        : failed[0]?.agent
          ? t('{0} could not finish the analysis', failed[0].agent)
          : t('AI analysis could not finish')
  const subtitle =
    mood === 'done' && looks[0]
      ? t('{0} checked {1} in {2}.', looks[0].agent, namesOf(seen), formatClock(Math.max(...looks.map(({ until }) => until)) - analysis.began))
      : problems[0] || t('No changes were made to your files.')
  return (
    <section className="ai ai-live" data-mood={mood} id="ai-findings" role="status" aria-label={t('AI analysis result')}>
      <div className="ai-live-row">
        <Orb mood={mood} compact part={mood === 'done' ? 1 : 0} />
        <div className="ai-live-info">
          <h2>{title}</h2>
          <p className="ai-live-detail">{subtitle}</p>
          {totalTokens(spent) > 0 && (
            <div className="ai-live-meta">
              <span className="ai-live-stat" title={explained(spent)}>
                {tokensOf(spent)}
              </span>
            </div>
          )}
        </div>
        <div className="ai-live-actions">
          {mood !== 'done' && (
            <>
              <button className="button button-quiet" onClick={onChoose}>
                {t('Choose agent')}
              </button>
              <button className="button" onClick={onAgain}>
                {t('Try again')}
              </button>
            </>
          )}
          <button className="icon-button" aria-label={t('Dismiss')} title={t('Dismiss')} onClick={onDismiss}>
            <X size={16} />
          </button>
        </div>
      </div>
    </section>
  )
}
