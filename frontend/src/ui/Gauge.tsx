import { useState } from 'react'
import { formatBytes, formatPart } from '../lib/format'
import { t } from '../lib/lang'

/** What a part of the storage is. Each has its own colour and its own pattern. */
export type Look = 'used' | 'hidden' | 'choice' | 'safe' | 'goes' | 'free'

export type GaugeView = 'bar' | 'blocks'

export interface BlockSlice {
  key: string
  look: Look
  size: number
  label: string
  detail?: string
  lineId?: string
}

interface Props {
  parts: { look: Look; size: number }[]
  /** Optional granular slices for the interactive 5-row Blocks view. */
  slices?: BlockSlice[]
  /** A stripe in one of the parts, from 0 to 1 of it. */
  lit?: { look: Look; from: number; to: number; lineId?: string }
  /** How much was read so far, from 0 to 1 of what is used. */
  read?: number
  big?: boolean
  view?: GaugeView
  onSelectLine?: (lineId: string) => void
}

const BLOCK_COUNT = 160 // 5 rows × 32 columns

/** Allocates N discrete rectangles proportionally using largest-remainder rounding. */
function allocateBlocks<T extends { look: Look; size: number }>(items: T[], count: number): (T & { count: number })[] {
  const positive = items.filter((one) => one.size > 0)
  const total = positive.reduce((sum, { size }) => sum + size, 0)
  if (total <= 0) return []
  const raw = positive.map((item) => {
    const exact = (item.size / total) * count
    const base = Math.floor(exact)
    return { ...item, count: base, rem: exact - base }
  })
  // Give any meaningful slice (>= 0.35% of drive) at least 1 visible block.
  for (const one of raw) {
    if (one.size / total >= 0.0035 && one.count === 0) one.count = 1
  }
  let diff = count - raw.reduce((s, o) => s + o.count, 0)
  while (diff > 0) {
    const best = [...raw].sort((a, b) => b.rem - a.rem)[0]!
    best.count++
    best.rem = -1
    diff--
  }
  while (diff < 0) {
    const largest = [...raw].filter((o) => o.count > 1).sort((a, b) => b.count - a.count)[0]
    if (!largest) break
    largest.count--
    diff++
  }
  return raw.filter((o) => o.count > 0)
}

/** A bar (or interactive 5-row small-rectangle storage matrix) of all space. */
export function Gauge({ parts, slices, lit, read, big, view = 'bar', onSelectLine }: Props) {
  const [hoveredKey, setHoveredKey] = useState<string | null>(null)
  const all = parts.reduce((sum, { size }) => sum + Math.max(0, size), 0) || 1

  if (big && view === 'blocks') {
    const source: BlockSlice[] =
      slices && slices.length > 0
        ? slices
        : parts.map(({ look, size }) => ({ key: look, look, size, label: look }))
    const groups = allocateBlocks(source, BLOCK_COUNT)
    const cells: { key: string; look: Look; unread?: boolean; lit?: boolean; slice: BlockSlice }[] = []

    // Track used blocks globally so scan progress fills smoothly across all used rectangles.
    const totalUsedBlocks = groups.filter((g) => g.look === 'used').reduce((s, g) => s + g.count, 0)
    const readLimit = read !== undefined ? Math.round(totalUsedBlocks * read) : totalUsedBlocks
    let seenUsed = 0

    for (const group of groups) {
      for (let idx = 0; idx < group.count; idx++) {
        const unread = group.look === 'used' && read !== undefined && seenUsed >= readLimit
        if (group.look === 'used') seenUsed++
        const isLit =
          hoveredKey === group.key ||
          (hoveredKey === null && !!lit?.lineId && group.lineId === lit.lineId)
        cells.push({ key: group.key, look: group.look, unread, lit: isLit, slice: group })
      }
    }

    const activeSlice = hoveredKey ? groups.find((g) => g.key === hoveredKey) : undefined
    const blockBytes = all / BLOCK_COUNT

    return (
      <div className="gauge-blocks-wrap" onMouseLeave={() => setHoveredKey(null)}>
        <div
          className="gauge gauge-blocks"
          data-big
          data-reading={read !== undefined || undefined}
          role="img"
          aria-label={t('{0} blocks · 1 block ≈ {1}', BLOCK_COUNT, formatBytes(blockBytes))}
        >
          {cells.map((cell, index) => (
            <i
              key={index}
              data-look={cell.look}
              data-unread={cell.unread || undefined}
              data-lit={cell.lit || undefined}
              data-interactive={cell.slice.lineId && onSelectLine ? true : undefined}
              onMouseEnter={() => setHoveredKey(cell.key)}
              onClick={() => cell.slice.lineId && onSelectLine?.(cell.slice.lineId)}
            />
          ))}
        </div>
        <div className="gauge-blocks-bar" aria-live="polite">
          {activeSlice ? (
            <span className="gauge-blocks-readout">
              <i data-look={activeSlice.look} aria-hidden />
              <strong>{activeSlice.label}</strong>
              <span>{formatBytes(activeSlice.size)}</span>
              {activeSlice.detail && <small>· {activeSlice.detail}</small>}
            </span>
          ) : (
            <span className="gauge-blocks-scale">
              {read !== undefined
                ? t('Scanning blocks… {0}', formatPart(read))
                : t('{0} blocks · 1 block ≈ {1}', BLOCK_COUNT, formatBytes(blockBytes))}
            </span>
          )}
        </div>
      </div>
    )
  }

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
