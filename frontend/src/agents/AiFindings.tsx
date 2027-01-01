import { AlertTriangle, ChevronDown, FolderOpen, RotateCw, Sparkles, X } from 'lucide-react'
import { useState } from 'react'
import { backend } from '../backend'
import type { FileItem, Opinion, Settings, Verdict as Value, Volume } from '../backend/types'
import { AgentIcon } from '../icons/AgentIcon'
import { KindIcon } from '../icons/KindIcon'
import { pickFiles } from '../lib/basket'
import { driveName, formatBytes, formatDay, formatModel, formatPart, formatWhen } from '../lib/format'
import { many, t } from '../lib/lang'
import { basketOf, type Baskets, type ChangeBaskets } from '../lib/storage'
import { Checkbox } from '../ui/Checkbox'
import { Facts, Line, Places } from '../ui/Line'
import { run } from '../ui/run'
import { Shut } from '../ui/Shut'
import { CountedSize } from '../ui/Size'
import { Verdict } from '../ui/Verdict'
import { InlineOutcome, InlineSetup, InlineWorking, looksOf } from './AiWork'
import { Orb } from './Orb'
import { explained, spentOn, tokensOf, totalTokens } from './Spending'
import type { Agents } from './useAgents'

type Found = Opinion & { volume: string }

const ORDER: Value[] = ['safe', 'look', 'keep']
const free = ({ files }: Opinion): FileItem[] => files.filter(({ fixed }) => !fixed)
const canGo = (one: Opinion): boolean => one.verdict !== 'keep' && free(one).length > 0
const sizeOf = (list: Found[]): number => list.reduce((sum, { size }) => sum + size, 0)

function pickedOf(baskets: Baskets, one: Found): 'all' | 'some' | 'none' {
  const { files } = basketOf(baskets, one.volume)
  const count = free(one).filter(({ id }) => id in files).length
  return !count ? 'none' : count === free(one).length ? 'all' : 'some'
}
const pick = (baskets: Baskets, list: Found[], on: boolean): Baskets =>
  list.reduce((all, one) => ({ ...all, [one.volume]: pickFiles(basketOf(all, one.volume), free(one), on) }), baskets)

interface Props {
  volumes: string[]
  allVolumes: Volume[]
  settings: Settings
  agents: Agents
  baskets: Baskets
  onBaskets: ChangeBaskets
}

/** Inline AI Hero banner in Overview: setup, live processing (hiding findings until finished), and final novel AI findings. */
export function AiFindings({ volumes, allVolumes, settings, agents, baskets, onBaskets }: Props) {
  const [open, setOpen] = useState(true)
  const [choosing, setChoosing] = useState(false)
  const { analysis, working, opinions, reviews, begin, clear } = agents

  const busy = working.length > 0 || (!!analysis && analysis.began > 0 && !analysis.ended)

  // 1. Inline agent setup when no agent was chosen yet (or user asked to switch).
  if (!busy && analysis && (!analysis.began || choosing)) {
    return (
      <InlineSetup
        settings={settings}
        volumes={analysis.volumes}
        onBegin={() => {
          setChoosing(false)
          begin()
        }}
        onCancel={() => {
          setChoosing(false)
          clear()
        }}
      />
    )
  }

  // 2. Live inline AI processing banner — findings stay hidden until AI finishes.
  if (busy) {
    const active = analysis ?? {
      volumes: working,
      note: '',
      began: Math.min(...reviews.filter(({ state }) => state === 'working').map(({ since }) => since), Date.now()),
      ended: false,
    }
    const chosen = allVolumes.filter(({ id }) => active.volumes.includes(id))
    return <InlineWorking agents={agents} analysis={active} volumes={chosen} />
  }

  // 3. Only show the latest finished or cancelled AI process (never mixing two agents at once).
  const latestEnded = reviews
    .filter(({ drive, state }) => volumes.includes(drive) && (state === 'done' || state === 'stopped'))
    .sort((a, b) => (b.until || b.since) - (a.until || a.since))
  const activeAgent =
    latestEnded[0]?.agent ??
    volumes
      .flatMap((v) => opinions[v] ?? [])
      .sort((a, b) => b.at - a.at)[0]?.agent

  const found = volumes
    .flatMap((volume) => {
      const driveLatest = latestEnded.find(({ drive }) => drive === volume)
      return (opinions[volume] ?? [])
        .filter((one) => {
          if (activeAgent && one.agent !== activeAgent) return false
          if (driveLatest && one.at < driveLatest.since) return false
          return true
        })
        .map((one): Found => ({ ...one, volume }))
    })
    .sort((a, b) => ORDER.indexOf(a.verdict) - ORDER.indexOf(b.verdict) || b.size - a.size)

  const recentLooks = analysis && analysis.ended ? looksOf(agents, analysis) : []
  const runFailed =
    !!analysis &&
    analysis.ended &&
    (Boolean(analysis.error) || recentLooks.some(({ state }) => state === 'failed') || recentLooks.length === 0)
  const runStopped =
    !!analysis &&
    analysis.ended &&
    !runFailed &&
    recentLooks.length > 0 &&
    recentLooks.every(({ state }) => state === 'stopped')

  const stoppedReviews = latestEnded.filter(({ agent, state }) => agent === activeAgent && state === 'stopped')
  const isPartial = (runStopped || stoppedReviews.length > 0) && found.length > 0
  const partialCovered = stoppedReviews.length
    ? stoppedReviews.reduce((s, r) => s + r.covered, 0) / stoppedReviews.length
    : recentLooks.length
      ? recentLooks.reduce((s, r) => s + r.covered, 0) / recentLooks.length
      : 0

  // Show failure always; show stopped/empty outcome when there are no partial findings to display.
  const outcome =
    analysis && analysis.ended && (runFailed || (!found.length && (runStopped || !runFailed))) ? (
      <InlineOutcome
        agents={agents}
        analysis={analysis}
        onAgain={begin}
        onChoose={() => setChoosing(true)}
        onDismiss={clear}
      />
    ) : null

  if (!found.length) return outcome

  const freshDone = !!analysis && analysis.ended && !runFailed && !isPartial && recentLooks.some(({ state }) => state === 'done')
  const able = found.filter(canGo)
  const safe = able.filter(({ verdict }) => verdict === 'safe')
  const shownAgent = activeAgent ?? found[0]!.agent
  const matchingReviews = latestEnded.filter(({ agent }) => agent === shownAgent)
  const looks = matchingReviews.filter(({ drive, words }) => words && opinions[drive]?.length)
  const spent = spentOn(matchingReviews)
  const best = safe.length ? safe : able
  const isPicked = (list: Found[]): boolean => list.every((one) => pickedOf(baskets, one) === 'all')
  const button = (list: Found[], text: string, className: string) => (
    <button className={`button ${className}`} aria-pressed={isPicked(list)} onClick={() => onBaskets((now) => pick(now, list, !isPicked(list)))}>
      {className.includes('ai') && <Sparkles size={17} aria-hidden />}
      {isPicked(list) ? t('{0} picked', formatBytes(sizeOf(list))) : t('{0}, {1}', text, formatBytes(sizeOf(list)))}
    </button>
  )
  return (
    <>
      {outcome}
      <section className="ai" id={outcome ? undefined : 'ai-findings'} aria-label={t('What the AI found')}>
      <header>
        {freshDone ? (
          <Orb mood="done" compact part={1} />
        ) : (
          <span className="ai-mark">
            <AgentIcon name={shownAgent} size={24} />
          </span>
        )}
        <div>
          <h2>
            {able.length ? (
              <>
                <CountedSize bytes={sizeOf(able)} /> {isPartial ? t('found before stopping') : t('more, found by AI')}
              </>
            ) : (
              t('The AI found nothing else that can go')
            )}
          </h2>
          <p title={totalTokens(spent) ? explained(spent) : undefined}>
            {[shownAgent, spent.model && formatModel(spent.model), formatWhen(Math.max(...found.map(({ at }) => at))), totalTokens(spent) && tokensOf(spent)].filter(Boolean).join(', ')}
          </p>
        </div>
        <div className="ai-actions">
          {able.length > best.length && button(able, t('Pick everything'), 'button-quiet')}
          {best.length > 0 && button(best, t('Pick the AI’s choices'), 'button-ai button-large')}
        </div>
      </header>
      {isPartial && (
        <div className="ai-partial" role="note">
          <AlertTriangle size={15} aria-hidden />
          <span>
            {partialCovered > 0
              ? t('Analysis was stopped early ({0} inspected). Showing partial findings discovered before stopping — some folders were not checked.', formatPart(partialCovered))
              : t('Analysis was stopped early. Showing partial findings discovered before stopping — some folders were not checked.')}
          </span>
          <button className="button button-quiet" onClick={() => agents.analyze(volumes)}>
            <RotateCw size={13} aria-hidden /> {t('Run full analysis')}
          </button>
        </div>
      )}
      {looks.length > 0 && (
        <ul className="ai-says">
          {looks.map(({ drive, words }) => (
            <li key={drive}>
              {volumes.length > 1 && <i className="tag">{driveName(drive)}</i>} {words}
            </li>
          ))}
        </ul>
      )}
      <div className="ai-folds">
        <button className="fold" aria-expanded={open} onClick={() => setOpen(!open)}>
          <ChevronDown size={15} aria-hidden /> {many(found.length, '{0} finding', '{0} findings')}
        </button>
        <button
          className="fold ai-dismiss"
          onClick={() => {
            clear()
            void run(async () => void (await Promise.all(volumes.filter((id) => opinions[id]?.length).map((id) => backend.dismiss(id, '')))))
          }}
        >
          {t('Dismiss all')}
        </button>
      </div>
      <Shut open={open}>
        {() => found.map((one) => <Row key={one.volume + one.id} {...{ one, baskets, onBaskets }} tag={volumes.length > 1} />)}
      </Shut>
    </section>
    </>
  )
}

function Row({ one, tag, baskets, onBaskets }: { one: Found; tag: boolean; baskets: Baskets; onBaskets: ChangeBaskets }) {
  const { volume, id, title, why, lost, back, size, files, verdict } = one
  const picked = pickedOf(baskets, one)
  const basket = basketOf(baskets, volume)
  return (
    <Line
      {...{ title, size, picked }}
      look={verdict}
      icon={<KindIcon kind={files[0]?.kind ?? 'other'} folder={files[0]?.folder} size={18} />}
      tags={tag && <i className="tag">{driveName(volume)}</i>}
      fact={<Verdict value={verdict} />}
      onPick={canGo(one) ? () => onBaskets((now) => pick(now, [one], picked !== 'all')) : undefined}
    >
      {() => (
        <>
          <Facts facts={[[t('Why'), why], [t('You lose'), lost], [t('To get it back'), back]]} />
          <Places name={many(files.length, '{0} place', '{0} places')} count={files.length}>
            {files.map((file) => (
              <li key={file.id}>
                {canGo(one) && files.length > 1 ? (
                  <Checkbox
                    label={file.path}
                    checked={file.id in basket.files}
                    disabled={file.fixed}
                    onChange={() => onBaskets((now) => ({ ...now, [volume]: pickFiles(basketOf(now, volume), [file], !(file.id in basket.files)) }))}
                  />
                ) : (
                  <span />
                )}
                <span className="path-end" title={file.path}>
                  <bdi>{file.path}</bdi>
                </span>
                <span className="quiet">{file.changed > 0 && formatDay(file.changed)}</span>
                <span className="number">{formatBytes(file.size)}</span>
                <button className="icon-button" aria-label={t('Show in its folder')} title={t('Show in its folder')} onClick={() => void run(() => backend.show(volume, file.id))}>
                  <FolderOpen size={15} />
                </button>
              </li>
            ))}
          </Places>
          <button className="fold" onClick={() => void run(() => backend.dismiss(volume, id))}>
            <X size={15} aria-hidden /> {t('Dismiss')}
          </button>
        </>
      )}
    </Line>
  )
}
