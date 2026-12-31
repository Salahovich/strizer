import { useAgents } from '../agents/useAgents'
import { type Basket, EMPTY } from '../lib/basket'
import { ExplorePage } from '../explore/ExplorePage'
import { HistoryPage } from '../history/HistoryPage'
import { basketOf } from '../lib/storage'
import { OverviewPage } from '../overview/OverviewPage'
import { SettingsPage } from '../settings/SettingsPage'
import { SidebarControl } from '../ui/Titlebar'
import { Toast } from '../ui/Toast'
import { useTheme } from '../ui/useTheme'
import { BasketBar } from './BasketBar'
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
  useTheme(state?.settings)

  if (!state || !scope || !drive) return null
  // The numbers of folders are only good for one drive.
  const choose = (id: string): void => {
    setPicked(id)
    setFolder(0)
  }
  return (
    <SidebarControl value={sidebar}>
      <div className="app" data-narrow={sidebar.narrow || undefined}>
        <Sidebar
          {...{ state, scope, page, device }}
          onPage={setPage}
          onDevice={(id) => {
            setDevice(id)
            setFolder(0)
            if (page !== 'explore') setPage('overview')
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
          {page === 'history' && <HistoryPage changes={state.volumes.reduce((sum, { revision }) => sum + revision, 0)} />}
          {page === 'settings' && <SettingsPage state={state} />}
          {(page === 'overview' || page === 'explore') && (
            <BasketBar baskets={baskets} state={state} onClear={(done) => setBaskets((now) => (done ? { ...now, ...Object.fromEntries(done.map((id) => [id, EMPTY])) } : {}))} />
          )}
        </main>
        <Toast />
      </div>
    </SidebarControl>
  )
}
