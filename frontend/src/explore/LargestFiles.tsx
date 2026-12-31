import { Search } from 'lucide-react'
import { type ReactNode, useEffect, useState } from 'react'
import { backend } from '../backend'
import type { Volume } from '../backend/types'
import { FileRow } from '../files/FileRow'
import { type Basket, pickFiles } from '../lib/basket'
import { formatBytes } from '../lib/format'
import { many, t } from '../lib/lang'
import { Nothing } from '../ui/PageFrame'
import { Select } from '../ui/Select'
import { useAsk } from '../ui/useAsk'

const KINDS = [
  { value: '', name: t('All kinds') },
  { value: 'videos', name: t('Videos') },
  { value: 'pictures', name: t('Pictures') },
  { value: 'music', name: t('Music') },
  { value: 'documents', name: t('Documents') },
  { value: 'archives', name: t('Archives and installers') },
  { value: 'models', name: t('AI models') },
  { value: 'machines', name: t('Virtual machines') },
  { value: 'developer', name: t('Developer files') },
  { value: 'games', name: t('Games') },
  { value: 'appdata', name: t('App data') },
  { value: 'other', name: t('Other files') },
]
const AGES = [
  { value: 0, name: t('Any age') },
  { value: 30, name: t('Older than a month') },
  { value: 180, name: t('Older than 6 months') },
  { value: 365, name: t('Older than a year') },
  { value: 1095, name: t('Older than 3 years') },
]
const LEAST = 10 * 1024 ** 2
const MOST = 200

/** Waits until the person stops typing. */
function useSettled(text: string): string {
  const [settled, setSettled] = useState(text)
  useEffect(() => {
    const timer = setTimeout(() => setSettled(text), 200)
    return () => clearTimeout(timer)
  }, [text])
  return settled
}

interface Props {
  drive: Volume
  folder: number
  basket: Basket
  onBasket: (change: (basket: Basket) => Basket) => void
  /** The switch between the views, which is in the same row. */
  children: ReactNode
}

/** The largest files in a folder and everything below it. */
export function LargestFiles({ drive, folder, basket, onBasket, children }: Props) {
  const [kind, setKind] = useState('')
  const [days, setDays] = useState(0)
  const [typed, setTyped] = useState('')
  const filter = { kind, days, text: useSettled(typed), least: LEAST, limit: MOST, under: folder }
  const { answer: files } = useAsk(() => backend.large(drive.id, filter), `${drive.id} ${drive.revision} ${JSON.stringify(filter)}`)
  return (
    <>
      <div className="tools">
        {children}
        <label className="box search-box">
          <Search size={15} aria-hidden />
          <input type="search" placeholder={t('Name or folder')} spellCheck={false} value={typed} onChange={(event) => setTyped(event.target.value)} />
        </label>
        <Select label={t('Kind')} value={kind} choices={KINDS} onChange={setKind} />
        <Select label={t('Age')} value={days} choices={AGES} onChange={setDays} />
        {files && files.length > 0 && (
          <span className="tools-end" title={many(files.length, '{0} file', '{0} files')}>
            {formatBytes(files.reduce((sum, { size }) => sum + size, 0))}
          </span>
        )}
      </div>
      {files?.map((file) => (
        <FileRow
          key={file.id}
          file={file}
          volume={drive.id}
          picked={file.id in basket.files}
          onPick={(on) => onBasket((now) => pickFiles(now, [file], on))}
        />
      ))}
      {files?.length === 0 && <Nothing title={t('No file fits')}>{t('Files under 10 MB are not listed here.')}</Nothing>}
    </>
  )
}
