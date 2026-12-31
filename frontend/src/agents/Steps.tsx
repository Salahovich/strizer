import { BookOpen, Copy, FolderSearch, Lightbulb, type LucideIcon, ScanEye, Search } from 'lucide-react'
import type { Act } from '../backend/types'
import { formatClock, formatWhen } from '../lib/format'
import { t } from '../lib/lang'

const ICONS: Record<Act['do'], LucideIcon> = { read: BookOpen, look: FolderSearch, search: Search, check: ScanEye, compare: Copy, recommend: Lightbulb }

export function ActIcon({ act, size = 16 }: { act: Act; size?: number }) {
  const Icon = ICONS[act.do] ?? BookOpen
  return <Icon size={size} aria-hidden />
}

export const textOf = ({ do: kind, text }: Act): string => (kind === 'recommend' ? t('Recommends: {0}', text) : text)

/** What an agent did, the newest first. In a review, the times count from its start. */
export const Steps = ({ steps, since }: { steps: Act[]; since?: number }) => (
  <ul className="agent-log">
    {steps.map((act, index) => (
      <li key={`${act.at} ${steps.length - index}`} data-do={act.do}>
        <ActIcon act={act} />
        <span title={act.path || act.text}>
          {since === undefined && <strong>{act.agent}</strong>} {textOf(act)}
        </span>
        <time>{since === undefined ? formatWhen(act.at) : formatClock(act.at - since)}</time>
      </li>
    ))}
  </ul>
)
