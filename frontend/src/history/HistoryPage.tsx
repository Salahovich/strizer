import { Flame, Trash2 } from 'lucide-react'
import { backend } from '../backend'
import { formatBytes, formatDay, formatFiles, formatWhen } from '../lib/format'
import { t } from '../lib/lang'
import { Nothing } from '../ui/PageFrame'
import { run } from '../ui/run'
import { Titlebar } from '../ui/Titlebar'
import { useAsk } from '../ui/useAsk'

export function HistoryPage({ changes }: { changes: number }) {
  const { answer: past, again } = useAsk(() => backend.history(), String(changes))
  const freed = past?.filter(({ how }) => how === 'delete').reduce((sum, { size }) => sum + size, 0) ?? 0
  return (
    <>
      <Titlebar title={t('History')}>
        {past && past.length > 0 && (
          <button className="button button-quiet" onClick={() => void run(() => backend.forgetHistory()).then(again)}>
            {t('Clear history')}
          </button>
        )}
      </Titlebar>
      <div className="scroll">
        <div className="page">
          {past?.length === 0 && <Nothing title={t('Nothing deleted yet')}>{t('What you delete with Strizer is listed here.')}</Nothing>}
          {past && past.length > 0 && (
            <>
              <div className="headline">
                <div>
                  <h2>{t('{0} freed since {1}', formatBytes(freed), formatDay(past.at(-1)!.at))}</h2>
                </div>
              </div>
              {past.map(({ at, title, size, files, how }, index) => (
                <div key={index} className="row">
                  <div className="row-line history-line">
                    {how === 'recycle' ? <Trash2 size={18} aria-hidden /> : <Flame size={18} aria-hidden />}
                    <div className="row-text">
                      <h3 title={title}>{title}</h3>
                      <p>{how === 'recycle' ? t('{0} to the recycle bin', formatFiles(files)) : t('{0} for good', formatFiles(files))}</p>
                    </div>
                    <time className="quiet">{formatWhen(at)}</time>
                    <span className="number">{formatBytes(size)}</span>
                  </div>
                </div>
              ))}
            </>
          )}
        </div>
      </div>
    </>
  )
}
