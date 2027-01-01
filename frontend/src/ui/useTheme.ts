import { useLayoutEffect } from 'react'
import type { Settings } from '../backend/types'
import { activeLanguage, applyDocumentLanguage, changeLanguage } from '../lib/lang'
import { still } from '../lib/motion'

type Look = Pick<Settings, 'theme' | 'palette'> & Partial<Pick<Settings, 'language'>>

/** Where the last look is kept, so that a window does not begin in other colours before the engine has answered. */
const KEPT = 'look'

function show({ theme, palette }: Pick<Settings, 'theme' | 'palette'>): void {
  document.documentElement.style.colorScheme = theme === 'system' ? 'light dark' : theme
  document.documentElement.dataset.palette = palette
}

/** Shows the look and language direction of the last time before React renders. */
export function showLastLook(): void {
  document.documentElement.lang = activeLanguage
  document.documentElement.dir = activeLanguage === 'ar' ? 'rtl' : 'ltr'
  try {
    const look = JSON.parse(localStorage.getItem(KEPT) ?? 'null') as Look | null
    if (look) show(look)
  } catch {
    // Then it begins with the usual one.
  }
}

/** The first look is there at once, and a change fades in. */
export function useTheme(settings: Look | undefined): void {
  const { theme, palette, language } = settings ?? {}
  useLayoutEffect(() => {
    if (!theme || !palette) return
    const kept = JSON.stringify({ theme, palette })
    const root = document.documentElement
    const changes = root.dataset.shown !== undefined && root.dataset.shown !== kept
    root.dataset.shown = kept
    localStorage.setItem(KEPT, kept)
    if (changes && !still.matches && !document.hidden)
      document.startViewTransition(() => show({ theme, palette })).finished.catch(() => {})
    else show({ theme, palette })
  }, [theme, palette])

  useLayoutEffect(() => {
    if (!language) return
    // Sync language from persisted backend settings without redundant reloads.
    if (!changeLanguage(language)) applyDocumentLanguage(language)
  }, [language])
}
