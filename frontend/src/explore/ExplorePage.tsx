import { ChevronRight, Sparkles } from 'lucide-react'
import { useEffect, useState } from 'react'
import { backend } from '../backend'
import type { AppState, FileItem } from '../backend/types'
import { KindIcon } from '../icons/KindIcon'
import { pickFiles } from '../lib/basket'
import { driveName, formatBytes, formatPart } from '../lib/format'
import { t } from '../lib/lang'
import type { View } from '../lib/page'
import type { Baskets } from '../lib/storage'
import { Checkbox } from '../ui/Checkbox'
import { type DriveProps, Nothing, PageFrame } from '../ui/PageFrame'
import { Segments } from '../ui/Setting'
import { useAsk } from '../ui/useAsk'
import { Verdict } from '../ui/Verdict'
import { LargestFiles } from './LargestFiles'
import { Treemap } from './Treemap'

interface Props extends DriveProps {
  folder: number
  onFolder: (id: number) => void
  view: View
  onView: (view: View) => void
  state: AppState
  baskets: Baskets
  /** Lets an agent look at the drive, with something that it should know. */
  onAnalyze: (note: string) => void
}

const VIEWS: Record<View, string> = { folders: t('Folders'), map: t('Map'), files: t('Largest files') }

export function ExplorePage({ state, baskets, drive, drives, onDrive, basket, onBasket, folder, onFolder, view, onView, onAnalyze }: Props) {
  const [lit, setLit] = useState<number>()
  const { answer: here } = useAsk(
    async () =>
      drive.scannedAt
        ? // After another scan or a cleanup, the folder may be gone.
          backend.folder(drive.id, folder).catch(() => {
            onFolder(0)
            return backend.folder(drive.id, 0)
          })
        : undefined,
    `${drive.id} ${drive.revision} ${folder}`,
  )
  // The numbers of folders are only good for one scan.
  const [scan, setScan] = useState(drive.scannedAt)
  useEffect(() => {
    if (scan === drive.scannedAt) return
    setScan(drive.scannedAt)
    if (scan) onFolder(0)
  }, [scan, drive.scannedAt, onFolder])

  const way = here?.way ?? []
  const up = way.at(-2)?.id
  useEffect(() => {
    const keyDown = (event: KeyboardEvent): void => {
      const wantsUp = event.key === 'Backspace' || (event.altKey && event.key === 'ArrowUp')
      if (up === undefined || !wantsUp || event.target instanceof HTMLInputElement) return
      event.preventDefault()
      onFolder(up)
    }
    window.addEventListener('keydown', keyDown)
    return () => window.removeEventListener('keydown', keyDown)
  }, [up, onFolder])

  const pick = (file: FileItem) => onBasket((now) => pickFiles(now, [file], !(file.id in now.files)))
  const open = (file: FileItem): void => {
    if (file.folder) onFolder(file.id)
    else if (!file.fixed) pick(file)
  }
  const views = <Segments label={t('Show')} options={VIEWS} value={view} onChange={onView} />
  const looked = here?.list.find(({ id }) => id === lit)

  return (
    <PageFrame title={t('Explore')} {...{ drive, drives, onDrive, baskets }} jobs={state.jobs}>
      {here && (
        <div className="explore">
          <nav className="way" aria-label={t('Folder')}>
            {way.map(({ id, name }, index) => (
              <span key={id}>
                {index > 0 && <ChevronRight size={14} aria-hidden />}
                <button aria-current={index === way.length - 1 || undefined} onClick={() => onFolder(id)}>
                  {index === 0 ? driveName(drive.id) : name}
                </button>
              </span>
            ))}
            <strong className="number">{formatBytes(here.self.size)}</strong>
          </nav>
          {view === 'files' ? (
            <LargestFiles drive={drive} folder={here.self.id} basket={basket} onBasket={onBasket}>
              {views}
            </LargestFiles>
          ) : (
            <div className="tools">
              {views}
              <button className="button button-quiet tools-end" onClick={() => onAnalyze(up === undefined ? '' : t('Look most closely at {0}', here.self.path))}>
                <Sparkles size={16} aria-hidden /> {up === undefined ? t('Analyze this drive with AI') : t('Analyze this folder with AI')}
              </button>
            </div>
          )}
          {view === 'files' ? null : !here.list.length ? (
            <Nothing title={t('This folder is empty')} />
          ) : view === 'map' ? (
            <>
              <Treemap files={here.list} rest={here.rest} lit={lit} onLit={setLit} onOpen={open} />
              <p className="explore-says">
                {looked ? (
                  <>
                    <strong>{looked.name}</strong> <Verdict value={looked.verdict} /> {looked.reason}
                  </>
                ) : (
                  t('Click a folder to open it. Backspace goes back. Amber is what can go.')
                )}
              </p>
            </>
          ) : (
            <ul className="folder-list">
              {here.list.map((file) => (
                <li key={file.id} data-picked={file.id in basket.files || undefined}>
                  <Checkbox label={file.name} checked={file.id in basket.files} disabled={file.fixed} onChange={() => pick(file)} />
                  <button onClick={() => open(file)} disabled={!file.folder}>
                    <KindIcon kind={file.kind} folder={file.folder} />
                    <span className="folder-name">{file.name}</span>
                  </button>
                  <span className="share" aria-hidden>
                    <i style={{ width: `${((file.size - file.go) / here.list[0]!.size) * 100}%` }} />
                    <i data-look="choice" style={{ width: `${(file.go / here.list[0]!.size) * 100}%` }} />
                  </span>
                  <span className="number">{formatBytes(file.size)}</span>
                  <span className="number quiet">{formatPart(file.size / here.self.size)}</span>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </PageFrame>
  )
}
