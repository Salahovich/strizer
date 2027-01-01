import type { Language } from '../backend/types'
import { AR_CORE } from './ar'
import { AR_MORE } from './arMore'

const LANG_KEY = 'strizer.lang'
const AR: Record<string, string> = { ...AR_CORE, ...AR_MORE }

export type ResolvedLanguage = 'en' | 'ar'

export function resolveLanguage(choice: Language | string | undefined): ResolvedLanguage {
  if (choice === 'ar') return 'ar'
  if (choice === 'en') return 'en'
  const nav = typeof navigator !== 'undefined' ? navigator.language.toLowerCase() : 'en'
  return nav.startsWith('ar') ? 'ar' : 'en'
}

function readStoredLanguage(): Language {
  try {
    const saved = localStorage.getItem(LANG_KEY)
    if (saved === 'en' || saved === 'ar' || saved === 'system') return saved
  } catch {
    // ignore
  }
  return 'system'
}

/** The language active for the current document render. */
export const activeLanguage: ResolvedLanguage = resolveLanguage(readStoredLanguage())

export function applyDocumentLanguage(choice: Language): ResolvedLanguage {
  const resolved = resolveLanguage(choice)
  try {
    localStorage.setItem(LANG_KEY, choice)
  } catch {
    // ignore
  }
  if (typeof document !== 'undefined') {
    document.documentElement.lang = resolved
    document.documentElement.dir = resolved === 'ar' ? 'rtl' : 'ltr'
  }
  return resolved
}

/** Switches language and reloads ONLY when the resolved effective language actually changed. */
export function changeLanguage(choice: Language): boolean {
  const next = applyDocumentLanguage(choice)
  if (next !== activeLanguage && typeof location !== 'undefined') {
    location.reload()
    return true
  }
  return false
}

/** Puts values into a text. {0} is the first one. All texts of the interface go through here. */
export const t = (text: string, ...values: (string | number)[]): string => {
  const template = activeLanguage === 'ar' ? (AR[text] ?? text) : text
  return template.replace(/\{(\d)\}/g, (_, index: string) => String(values[Number(index)]))
}

/** One text for one thing, and another one for every other number. {0} is the number. */
export const many = (count: number, one: string, other: string): string =>
  t(count === 1 ? one : other, count.toLocaleString('en'))

/** The keys that go on and back in a list (mirrored in RTL). */
export const onKey = activeLanguage === 'ar' ? 'ArrowLeft' : 'ArrowRight'
export const backKey = activeLanguage === 'ar' ? 'ArrowRight' : 'ArrowLeft'
