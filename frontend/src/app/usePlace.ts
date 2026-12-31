import { useCallback, useState } from 'react'
import type { Page, View } from '../lib/page'

const KEPT = 'view'

/** Where the person is: the page, and the folder of the explorer. */
export function usePlace() {
  const [page, setPage] = useState<Page>('overview')
  const [folder, setFolder] = useState(0)
  // Whether somebody likes the list or the map is kept for the next time.
  const [view, show] = useState<View>(() => (localStorage.getItem(KEPT) === 'map' ? 'map' : 'folders'))
  const setView = useCallback((next: View) => {
    if (next !== 'files') localStorage.setItem(KEPT, next)
    show(next)
  }, [])
  const explore = useCallback((id: number, next?: View) => {
    setFolder(id)
    show((now) => next ?? (now === 'files' ? 'folders' : now))
    setPage('explore')
  }, [])
  return { page, setPage, folder, setFolder, view, setView, explore }
}
