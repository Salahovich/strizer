import { type CSSProperties, useLayoutEffect, useMemo, useRef, useState } from 'react'
import type { FileItem } from '../backend/types'
import { formatBytes } from '../lib/format'
import { t } from '../lib/lang'
import { type Rect, squarify } from '../lib/treemap'

const GAP = 3
const HEAD = 24

interface Props {
  files: FileItem[]
  rest: number
  lit?: number
  onLit: (id?: number) => void
  onOpen: (file: FileItem) => void
}

/** Every rectangle is as big as what it stands for. Amber rises in it as far as it can go. */
export function Treemap({ files, rest, lit, onLit, onOpen }: Props) {
  const root = useRef<HTMLDivElement>(null)
  const [space, setSpace] = useState({ width: 0, height: 0 })
  useLayoutEffect(() => {
    const measure = (): void => setSpace({ width: root.current!.clientWidth, height: root.current!.clientHeight })
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(root.current!)
    return () => observer.disconnect()
  }, [])
  const tiles = useMemo(() => {
    const shown = files.slice(0, 48)
    const others = files.slice(48).reduce((sum, { size }) => sum + size, rest)
    const rects = squarify([...shown.map(({ size }) => size), ...(others ? [others] : [])], { x: 0, y: 0, ...space })
    return shown.map((file, index) => ({ file, rect: rects[index]! }))
  }, [files, rest, space])

  return (
    <div ref={root} className="treemap" onPointerLeave={() => onLit(undefined)}>
      {tiles.map(({ file, rect }) => (
        <Tile key={file.id} file={file} rect={rect} lit={lit === file.id} onLit={onLit} onOpen={onOpen} />
      ))}
    </div>
  )
}

const inset = ({ x, y, width, height }: Rect): CSSProperties => ({
  left: x, top: y, width: Math.max(0, width - GAP), height: Math.max(0, height - GAP),
})

function Tile({ file, rect, lit, onLit, onOpen }: { file: FileItem; rect: Rect; lit: boolean } & Pick<Props, 'onLit' | 'onOpen'>) {
  const { width, height } = rect
  const named = width > 56 && height > 26
  const inside = useMemo(() => {
    const children = file.children ?? []
    if (width < 110 || height < 84 || children.length < 2) return []
    const known = children.reduce((sum, { size }) => sum + size, 0)
    const space = { x: 6, y: HEAD + 2, width: width - GAP - 12 + GAP, height: height - GAP - HEAD - 8 + GAP }
    const others = Math.max(0, file.size - known)
    const rects = squarify([...children.map(({ size }) => size), ...(others ? [others] : [])], space)
    return children.map((child, index) => ({ child, rect: rects[index]! })).filter(({ rect }) => rect.width > 6 && rect.height > 6)
  }, [file, width, height])
  if (width < 4 || height < 4) return null
  return (
    <button
      className="tile"
      style={{ ...inset(rect), '--go-part': inside.length ? 0 : file.size ? file.go / file.size : 0 } as CSSProperties}
      data-lit={lit || undefined}
      data-folder={file.folder || undefined}
      title={`${file.name}\n${formatBytes(file.size)}${file.go ? `\n${t('{0} can go', formatBytes(file.go))}` : ''}`}
      onPointerEnter={() => onLit(file.id)}
      onClick={() => onOpen(file)}
    >
      {named && (
        <span className="tile-name">
          {file.name} {width > 120 && <small>{formatBytes(file.size)}</small>}
        </span>
      )}
      {inside.map(({ child, rect }) => (
        <span
          key={child.id}
          className="tile tile-inside"
          style={{ ...inset(rect), '--go-part': child.size ? child.go / child.size : 0 } as CSSProperties}
          title={`${child.name}\n${formatBytes(child.size)}`}
        >
          {rect.width > 60 && rect.height > 24 && <span className="tile-name">{child.name}</span>}
        </span>
      ))}
    </button>
  )
}
