import type { ReactNode } from 'react'
import { backend } from '../backend'
import type { Job, Volume } from '../backend/types'
import type { Basket } from '../lib/basket'
import { driveName, formatBytes, formatFiles } from '../lib/format'
import { t } from '../lib/lang'
import type { Baskets } from '../lib/storage'
import { Drives } from './Drives'
import { run } from './run'
import { Titlebar } from './Titlebar'

/** What a page about one drive gets. */
export interface DriveProps {
  drive: Volume
  drives: Volume[]
  onDrive: (id: string) => void
  basket: Basket
  onBasket: (change: (basket: Basket) => Basket) => void
}

interface Props extends Pick<DriveProps, 'drive' | 'drives' | 'onDrive'> {
  title: string
  jobs: Job[]
  baskets: Baskets
  children: ReactNode
}

/** The top of a page with the drives to choose from, and its content once the drive was read. */
export function PageFrame({ title, drive, drives, onDrive, jobs, baskets, children }: Props) {
  const scanning = jobs.find(({ kind, volume }) => kind === 'scan' && volume === drive.id)
  return (
    <>
      <Titlebar title={title} />
      <div className="scroll">
        <div className="page">
          <Drives volumes={drives} {...{ jobs, baskets }} chosen={drive.id} onChoose={onDrive} />
          {drive.scannedAt ? (
            children
          ) : scanning ? (
            <Nothing title={t('Reading the drive…')}>{progressOf(scanning)}</Nothing>
          ) : (
            <Nothing title={t('{0} was not read yet', driveName(drive.id))}>
              <p>{t('Strizer has to know what is on a drive before it can show it.')}</p>
              <button className="button button-primary" onClick={() => void run(() => backend.scan(drive.id))}>
                {t('Read this drive')}
              </button>
            </Nothing>
          )}
        </div>
      </div>
    </>
  )
}

export const progressOf = ({ files, bytes }: Job): string => t('{0}, {1}', formatFiles(files), formatBytes(bytes))

/** An empty page says what to do. */
export function Nothing({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="nothing">
      <h2>{title}</h2>
      {children && <div>{children}</div>}
    </div>
  )
}
