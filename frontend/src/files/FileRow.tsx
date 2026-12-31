import { FolderOpen } from 'lucide-react'
import type { ReactNode } from 'react'
import { backend } from '../backend'
import type { FileItem } from '../backend/types'
import { KindIcon } from '../icons/KindIcon'
import { formatBytes, folderOf } from '../lib/format'
import { t } from '../lib/lang'
import { Checkbox } from '../ui/Checkbox'
import { run } from '../ui/run'
import { Verdict } from '../ui/Verdict'

interface Props {
  file: FileItem
  volume: string
  picked: boolean
  onPick: (on: boolean) => void
  /** Instead of the reason of Strizer, such as the one of an agent. */
  reason?: ReactNode
  /** Something in front of the buttons. */
  children?: ReactNode
}

/** A file with what Strizer thinks about it. */
export function FileRow({ file, volume, picked, onPick, reason, children }: Props) {
  const { id, name, path, size, kind, folder, fixed, verdict } = file
  return (
    <div className="row" data-picked={picked || undefined}>
      <div className="row-line">
        <span>
          <Checkbox label={path} checked={picked} disabled={fixed} onChange={() => onPick(!picked)} />
        </span>
        <KindIcon kind={kind} folder={folder} size={18} />
        <div className="row-text">
          <h3 title={path}>
            {name} <small>{folderOf(path)}</small>
          </h3>
          <p>
            <Verdict value={verdict} /> {reason ?? file.reason}
          </p>
        </div>
        <span className="number">{formatBytes(size)}</span>
        <span className="row-actions">
          {children}
          <button className="icon-button" aria-label={t('Show in its folder')} title={t('Show in its folder')} onClick={() => void run(() => backend.show(volume, id))}>
            <FolderOpen size={16} />
          </button>
        </span>
      </div>
    </div>
  )
}
