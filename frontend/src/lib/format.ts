import { activeLanguage, many, t } from './lang'

const DATE_LOCALE = activeLanguage === 'ar' ? 'ar-EG-u-nu-latn' : 'en'

const UNITS = ['bytes', 'KB', 'MB', 'GB', 'TB']

/** Counts in steps of 1024, so sizes match Windows Explorer. */
export function formatBytes(bytes: number): string {
  let value = Math.max(0, bytes)
  let unit = 0
  while (value >= 1000 && unit < UNITS.length - 1) {
    value /= 1024
    unit++
  }
  if (unit === 0) return `${Math.round(value)} bytes`
  return `${value < 10 ? value.toFixed(2) : value < 100 ? value.toFixed(1) : Math.round(value)} ${UNITS[unit]}`
}

export const formatFiles = (count: number): string => many(count, '{0} file', '{0} files')

export function formatPart(part: number): string {
  if (part > 0 && part < 0.01) return '<1%'
  return `${Math.min(part < 1 ? 99 : 100, Math.round(part * 100))}%`
}

const startOfDay = (time: number): number => new Date(time).setHours(0, 0, 0, 0)

export function formatWhen(time: number, now = Date.now()): string {
  const then = new Date(time)
  const clock = then.toLocaleTimeString(DATE_LOCALE, { hour: 'numeric', minute: '2-digit' })
  const days = Math.round((startOfDay(now) - startOfDay(time)) / 86_400_000)
  if (days === 0) return clock
  if (days === 1) return t('Yesterday, {0}', clock)
  return formatDay(time, now)
}

export function formatDay(time: number, now = Date.now()): string {
  const then = new Date(time)
  const sameYear = then.getFullYear() === new Date(now).getFullYear()
  return then.toLocaleDateString(DATE_LOCALE, { day: 'numeric', month: 'short', year: sameYear ? undefined : 'numeric' })
}

/** Minutes and seconds, such as 1:05. */
export function formatClock(time: number): string {
  const seconds = Math.max(0, Math.floor(time / 1000))
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`
}

/** C: for C:\, and the whole path of a drive on Linux. */
export const driveName = (id: string): string => (/^[A-Z]:\\$/i.test(id) ? id.slice(0, 2) : id)

/** The folder that a file is in. */
export function folderOf(path: string): string {
  const at = Math.max(path.lastIndexOf('\\'), path.lastIndexOf('/'))
  return at <= 0 ? path.slice(0, at + 1) : path.slice(0, at)
}

/** Many of something small, such as 31K. */
export const formatCount = (count: number): string =>
  count < 1000 ? String(count) : count < 999_500 ? `${Math.round(count / 1000)}K` : `${(count / 1e6).toFixed(1)}M`

/** Haiku 5.5 for claude-haiku-5-5. Others already have a name that people know. */
export function formatModel(id: string): string {
  const [, name, ...version] = /^claude-([a-z]+)-(\d+)-(\d{1,2})(?:-|$)/.exec(id) ?? []
  return name ? `${name[0]!.toUpperCase()}${name.slice(1)} ${version.join('.')}` : id
}
