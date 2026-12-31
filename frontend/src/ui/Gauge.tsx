/** What a part of the storage is. Each has its own colour and its own pattern. */
export type Look = 'used' | 'hidden' | 'choice' | 'safe' | 'goes' | 'free'

interface Props {
  parts: { look: Look; size: number }[]
  /** A stripe in one of the parts, from 0 to 1 of it. */
  lit?: { look: Look; from: number; to: number }
  /** How much was read so far, from 0 to 1 of what is used. */
  read?: number
  big?: boolean
}

/** A bar of all space, from what stays to what is free. */
export function Gauge({ parts, lit, read, big }: Props) {
  const all = parts.reduce((sum, { size }) => sum + Math.max(0, size), 0) || 1
  return (
    <span className="gauge" data-big={big || undefined} data-reading={read !== undefined || undefined} aria-hidden>
      {parts.map(({ look, size }) => (
        <i key={look} data-look={look} data-empty={size <= 0 || undefined} style={{ flexGrow: Math.max(0, size) / all }}>
          {look === 'used' && read !== undefined && <b className="gauge-read" style={{ scale: `${read} 1` }} />}
          {lit?.look === look && <b className="gauge-lit" style={{ insetInline: `${lit.from * 100}% ${(1 - lit.to) * 100}%` }} />}
        </i>
      ))}
    </span>
  )
}
