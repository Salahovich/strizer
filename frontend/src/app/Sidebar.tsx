import { FolderTree, History, LayoutGrid, Settings, Sparkles, TrendingUp } from 'lucide-react'
import { type ReactNode, useRef } from 'react'
import type { AppState, UpdateStatus } from '../backend/types'
import { t } from '../lib/lang'
import type { Page } from '../lib/page'
import type { Scope } from '../lib/storage'
import { Logo } from '../ui/Logo'
import { useSlidingMark } from '../ui/useSlidingMark'
import { Devices } from './Devices'
import { ScanButton } from './ScanButton'

interface Props {
  state: AppState
  scope: Scope
  page: Page
  onPage: (page: Page) => void
  /** The chosen device, and the way to choose another one or none. */
  device?: string
  onDevice: (id: string) => void
  update?: UpdateStatus | null
  onUpdate?: () => void
}

export function Sidebar({ state, scope, page, onPage, device, onDevice, update, onUpdate }: Props) {
  const sidebar = useRef<HTMLElement>(null)
  useSlidingMark(sidebar, page)
  const entry = (to: Page, name: string, icon: ReactNode) => (
    <button className="view" aria-current={page === to || undefined} onClick={() => onPage(to)}>
      {icon}
      <span className="view-name">{name}</span>
    </button>
  )
  return (
    <aside ref={sidebar} className="sidebar">
      <div className="sidebar-inner">
        <div className="titlebar sidebar-title">
          <Logo size={20} />
          <span className="wordmark">Strizer</span>
        </div>
        <div className="views">
          <nav aria-label={t('Pages')} data-marks>
            {entry('overview', t('Overview'), <LayoutGrid size={16} aria-hidden />)}
            {entry('explore', t('Explore'), <FolderTree size={16} aria-hidden />)}
            {entry('trends', t('Trends'), <TrendingUp size={16} aria-hidden />)}
          </nav>
          <Devices state={state} chosen={device} onChoose={onDevice} />
        </div>
        <div className="sidebar-scan">
          <ScanButton state={state} scope={scope} />
        </div>
        <nav className="sidebar-end" aria-label={t('Application')} data-marks>
          {update?.ready && onUpdate && (
            <button type="button" className="view view-update" onClick={onUpdate}>
              <Sparkles size={16} aria-hidden />
              <span className="view-name">{t('Update ready')}</span>
              {update.version && (
                <span className="view-count" dir="ltr">
                  {update.version}
                </span>
              )}
            </button>
          )}
          {entry('history', t('History'), <History size={16} aria-hidden />)}
          {entry('settings', t('Settings'), <Settings size={16} aria-hidden />)}
        </nav>
      </div>
    </aside>
  )
}
