import { AppWindow, CircleAlert, Flame, Shield, Trash2, TriangleAlert } from 'lucide-react'
import { type ReactNode, useEffect, useRef, useState } from 'react'
import { backend } from '../backend'
import type { AppState, Plan, Result } from '../backend/types'
import { type Basket, toChoice } from '../lib/basket'
import { driveName, formatBytes, formatFiles } from '../lib/format'
import { many, t } from '../lib/lang'
import { Dialog } from '../ui/Dialog'
import { complain } from '../ui/Toast'

/** What is picked on one drive. The numbers in it belong to the list that the person has seen. */
export interface Batch {
  volume: string
  revision: number
  basket: Basket
}

interface Props {
  batches: Batch[]
  state: AppState
  /** Something was deleted on these drives, so the picks there are done. */
  onDone: (volumes: string[]) => void
  onClose: () => void
}

const choiceOf = ({ basket, volume, revision }: Batch, forGood: boolean) => toChoice(basket, volume, revision, forGood)

const joined = (plans: Plan[]): Plan =>
  plans.reduce((all, one) => ({
    forGood: all.forGood + one.forGood, recycled: all.recycled + one.recycled, files: all.files + one.files, items: all.items + one.items,
    open: [...all.open, ...one.open], refused: [...all.refused, ...one.refused], admin: all.admin + one.admin, last: [...all.last, ...one.last],
  }))

const added = (all: Result, one: Result): Result => ({
  freed: all.freed + one.freed, recycled: all.recycled + one.recycled, files: all.files + one.files,
  left: all.left + one.left, why: [...new Set([...all.why, ...one.why])],
})

/** Says exactly what will happen, does it, and says what has happened. */
export function DeleteDialog({ batches: given, state, onDone, onClose }: Props) {
  const [forGood, setForGood] = useState(false)
  const [plan, setPlan] = useState<Plan>()
  const [busy, setBusy] = useState(false)
  const [result, setResult] = useState<Result & { volumes: string[] }>()
  const batches = useRef(given).current
  const stopped = useRef(false)

  useEffect(() => {
    let mine = true
    Promise.all(batches.map((one) => backend.plan(choiceOf(one, forGood)))).then(
      (next) => mine && setPlan(joined(next)),
      (reason: Error) => {
        if (!mine) return
        complain(reason.message)
        onClose()
      },
    )
    return () => void (mine = false)
    // The dialog does not change what it is about.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [forGood])

  const start = async (): Promise<void> => {
    setBusy(true)
    let all: Result = { freed: 0, recycled: 0, files: 0, left: 0, why: [] }
    const volumes: string[] = []
    for (const one of batches) {
      if (stopped.current) break
      try {
        all = added(all, await backend.clean(choiceOf(one, forGood)))
        volumes.push(one.volume)
      } catch (reason) {
        complain((reason as Error).message)
      }
    }
    setBusy(false)
    if (!volumes.length) return
    setResult({ ...all, volumes })
    onDone(volumes)
  }

  if (!plan) return null
  const picksFiles = batches.some(({ basket }) => Object.keys(basket.files).length > 0)
  const working = state.jobs.filter(({ kind }) => kind === 'clean')
  const all = plan.forGood + plan.recycled
  return (
    <Dialog title={result ? t('Done') : busy ? t('Deleting…') : t('Delete {0}?', formatBytes(all))} locked={busy} onClose={onClose}>
      {(close) =>
        result ? (
          <Outcome result={result} free={result.volumes.map((volume) => ({ volume, free: state.volumes.find(({ id }) => id === volume)?.free ?? 0 }))} onClose={close} />
        ) : busy ? (
          <Working
            bytes={working.reduce((sum, { bytes }) => sum + bytes, 0)}
            total={working.reduce((sum, { total }) => sum + total, 0)}
            place={working.map(({ volume }) => driveName(volume)).join(', ')}
            onStop={() => {
              stopped.current = true
              batches.forEach(({ volume }) => void backend.stop('clean', volume))
            }}
          />
        ) : (
          <>
            <ul className="facts">
              {plan.forGood > 0 && (
                <Fact icon={<Flame size={18} />} title={t('{0} for good', formatBytes(plan.forGood))}>
                  {t('You cannot bring it back.')}
                </Fact>
              )}
              {plan.recycled > 0 && (
                <Fact icon={<Trash2 size={18} />} title={t('{0} to the recycle bin', formatBytes(plan.recycled))}>
                  {t('You can bring it back. The space is only free after you empty the bin.')}
                </Fact>
              )}
              {plan.open.length > 0 && (
                <Fact icon={<AppWindow size={18} />} title={t('{0} is open', [...new Set(plan.open)].join(', '))}>
                  {t('What it uses right now stays. Close it first to delete everything.')}
                </Fact>
              )}
              {plan.last.length > 0 && (
                <Fact warns icon={<TriangleAlert size={18} />} title={many(plan.last.length, 'All copies of {0} file', 'All copies of {0} files')}>
                  {plan.last.slice(0, 3).join(', ')}
                </Fact>
              )}
              {plan.admin > 0 && (
                <Fact icon={<Shield size={18} />} title={t('Windows will ask for your permission')}>
                  {t('{0} of it belongs to Windows. If you say no, only that stays.', formatBytes(plan.admin))}
                </Fact>
              )}
              {plan.refused.length > 0 && (
                <Fact icon={<Shield size={18} />} title={many(plan.refused.length, '{0} pick stays', '{0} picks stay')}>
                  {t('The system or your account needs it: {0}', plan.refused.slice(0, 3).join(', '))}
                </Fact>
              )}
            </ul>
            {picksFiles && (
              <label className="check">
                <input type="checkbox" checked={forGood} onChange={(event) => setForGood(event.target.checked)} />
                {t('Delete the files I picked for good, without the recycle bin')}
              </label>
            )}
            <div className="dialog-actions">
              <button className="button" onClick={close}>
                {t('Cancel')}
              </button>
              <button className="button button-danger" disabled={!all && !plan.files} onClick={() => void start()}>
                {plan.forGood ? t('Delete {0}', formatBytes(all)) : t('Move to the recycle bin')}
              </button>
            </div>
          </>
        )
      }
    </Dialog>
  )
}

function Fact(props: { icon: ReactNode; title: string; warns?: boolean; children: ReactNode }) {
  return (
    <li data-warns={props.warns || undefined}>
      {props.icon}
      <div>
        <h3>{props.title}</h3>
        <p>{props.children}</p>
      </div>
    </li>
  )
}

function Working({ bytes, total, place, onStop }: { bytes: number; total: number; place: string; onStop: () => void }) {
  const part = total ? Math.min(1, bytes / total) : 0
  return (
    <>
      <div className="progress" role="progressbar" aria-valuenow={Math.round(part * 100)}>
        <i style={{ scale: `${part} 1` }} />
      </div>
      <p className="note">{place && t('{0} on {1}', formatBytes(bytes), place)}</p>
      <div className="dialog-actions">
        <button className="button" onClick={onStop}>
          {t('Stop')}
        </button>
      </div>
    </>
  )
}

function Outcome({ result, free, onClose }: { result: Result; free: { volume: string; free: number }[]; onClose: () => void }) {
  const { freed, recycled, files, left, why } = result
  return (
    <>
      <div className="outcome">
        <strong>{freed || !recycled ? t('{0} freed', formatBytes(freed)) : t('{0} in the recycle bin', formatBytes(recycled))}</strong>
        <p>
          {t('{0} deleted.', formatFiles(files))} {free.map(({ volume, free }) => t('{0} has {1} free now.', driveName(volume), formatBytes(free))).join(' ')}
          {recycled > 0 && ` ${t('Empty the recycle bin to free {0} more.', formatBytes(recycled))}`}
        </p>
      </div>
      {left > 0 && (
        <ul className="facts">
          <Fact icon={<CircleAlert size={18} />} title={many(left, '{0} file is still there', '{0} files are still there')}>
            {why.join(' ')}
          </Fact>
        </ul>
      )}
      <div className="dialog-actions">
        <button className="button button-primary" onClick={onClose}>
          {t('Close')}
        </button>
      </div>
    </>
  )
}
