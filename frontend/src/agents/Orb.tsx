import { CircleAlert, Sparkles, Square } from 'lucide-react'
import type { Act } from '../backend/types'
import { ActIcon } from './Steps'

export type Mood = 'working' | 'done' | 'stopped' | 'failed'

/** The agent as a picture: a ring that fills up as far as it has looked, and in it what it does right now. */
export function Orb({ mood, act, part, compact = false }: { mood: Mood; act?: Act; part: number; compact?: boolean }) {
  const icon = compact ? 24 : 42
  return (
    <div className="orb" data-mood={mood} data-compact={compact || undefined} aria-hidden>
      {mood === 'working' && (
        <>
          <i className="orb-wave" />
          <i className="orb-wave" />
        </>
      )}
      <svg viewBox="0 0 160 160">
        <circle className="orb-track" cx="80" cy="80" r="70" />
        <circle className="orb-part" cx="80" cy="80" r="70" pathLength="100" strokeDasharray={`${mood === 'done' ? 100 : Math.max(2, part * 100)} 100`} />
        {mood === 'working' && <circle className="orb-sweep" cx="80" cy="80" r="56" pathLength="100" strokeDasharray="18 82" />}
        {mood === 'done' && <path className="orb-check" d="M54 82 L73 101 L108 62" pathLength="100" />}
      </svg>
      {mood !== 'done' && (
        <span className="orb-icon" key={mood + (act?.do ?? '')}>
          {mood === 'failed' ? <CircleAlert size={icon} /> : mood === 'stopped' ? <Square size={compact ? 20 : 36} /> : act ? <ActIcon act={act} size={icon} /> : <Sparkles size={icon} />}
        </span>
      )}
    </div>
  )
}
