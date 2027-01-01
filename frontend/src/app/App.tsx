import { useState } from 'react'
import { useAgents } from '../agents/useAgents'
import { type Basket, EMPTY } from '../lib/basket'
import { ExplorePage } from '../explore/ExplorePage'
import { HistoryPage } from '../history/HistoryPage'
import { basketOf } from '../lib/storage'
import { OverviewPage } from '../overview/OverviewPage'
import { SettingsPage } from '../settings/SettingsPage'
import { TrendsPage } from '../trends/TrendsPage'
import { SidebarControl } from '../ui/Titlebar'
import { Toast } from '../ui/Toast'
import { UpdateDialog } from '../ui/UpdateDialog'
import { useTheme } from '../ui/useTheme'
import { useUpdate } from '../ui/useUpdate'
import { BasketBar } from './BasketBar'
import { Onboarding } from './Onboarding'
import { Sidebar } from './Sidebar'
import { usePlace } from './usePlace'
import { useSidebar } from './useSidebar'
import { useAppState, useBaskets, useStorage } from './useStorage'

export function App() {
  const state = useAppState()
  const { scope, device, setDevice, setPicked, drive, showDrive } = useStorage(state)
  const { page, setPage, folder, setFolder, view, setView, explore } = usePlace()
  const [baskets, setBaskets] = useBaskets(state?.volumes)
  const agents = useAgents(state)
  const sidebar = useSidebar()
  const { status: update, applyNow } = useUpdate()
  const [updateOpen, setUpdateOpen] = useState(false)
  const [welcomeOpen, setWelcomeOpen] = useState(false)
  const [welcomeDismissed, setWelcomeDismissed] = useState(false)
  useTheme(state?.settings)

  if (!state || !scope || !drive) return null
  const showWelcome = welcomeOpen || (!state.settings.onboarded && !welcomeDismissed)
  // The numbers of folders are only good for one drive.
  const choose = (id: string): void => {
    setPicked(id)
    setFolder(0)
  }
  return (
    <SidebarControl value={sidebar}>
      <div className="app" data-narrow={sidebar.narrow || undefined}>
        <Sidebar
          {...{ state, scope, page, device, update }}
          onPage={setPage}
          onUpdate={() => setUpdateOpen(true)}
          onDevice={(id) => {
            setDevice(id)
            setFolder(0)
            if (page !== 'explore' && page !== 'trends') setPage('overview')
          }}
        />
        <main className="main">
          {page === 'overview' && (
            <OverviewPage
              {...{ state, scope, baskets, agents }}
              onDrive={choose}
              onBaskets={setBaskets}
              onExplore={(id, at, next) => {
                showDrive(id)
                explore(at, next)
              }}
            />
          )}
          {page === 'explore' && (
            <ExplorePage
              {...{ state, drive, folder, view, baskets }}
              drives={scope.within}
              onDrive={choose}
              basket={basketOf(baskets, drive.id)}
              onBasket={(change: (basket: Basket) => Basket) => setBaskets((now) => ({ ...now, [drive.id]: change(basketOf(now, drive.id)) }))}
              onFolder={setFolder}
              onView={setView}
              onAnalyze={(note) => {
                setPage('overview')
                agents.analyze([drive.id], note)
              }}
            />
          )}
          {page === 'trends' && (
            <TrendsPage
              {...{ state, scope, baskets }}
              onDrive={choose}
              onExplore={(id, at) => {
                showDrive(id)
                explore(at, 'folders')
              }}
              onOverview={() => setPage('overview')}
            />
          )}
          {page === 'history' && (
            <HistoryPage
              changes={state.volumes.reduce((sum, { revision }) => sum + revision, 0)}
              volumes={state.volumes}
            />
          )}
          {page === 'settings' && (
            <SettingsPage state={state} onWelcome={() => setWelcomeOpen(true)} onOpenUpdate={() => setUpdateOpen(true)} />
          )}
          {(page === 'overview' || page === 'explore') && (
            <BasketBar baskets={baskets} state={state} onClear={(done) => setBaskets((now) => (done ? { ...now, ...Object.fromEntries(done.map((id) => [id, EMPTY])) } : {}))} />
          )}
        </main>
        {showWelcome && (
          <Onboarding
            settings={state.settings}
            onDone={() => {
              setWelcomeOpen(false)
              setWelcomeDismissed(true)
            }}
          />
        )}
        {updateOpen && update?.ready && (
          <UpdateDialog status={update} onClose={() => setUpdateOpen(false)} onRestart={applyNow} />
        )}
        <Toast />
      </div>
    </SidebarControl>
  )
}
