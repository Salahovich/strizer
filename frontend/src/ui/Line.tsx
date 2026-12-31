import { ChevronDown } from 'lucide-react'
import { type ReactNode, useState } from 'react'
import { t } from '../lib/lang'
import { Checkbox } from './Checkbox'
import { Shut } from './Shut'
import { Size } from './Size'

interface Props {
  title: string
  icon: ReactNode
  /** Small signs behind the title, such as the drives. */
  tags?: ReactNode
  /** One more fact, in front of the size. */
  fact?: ReactNode
  size: number
  look: 'safe' | 'look' | 'keep'
  picked: 'all' | 'some' | 'none'
  /** Without it, it cannot be picked. */
  onPick?: () => void
  onLit?: (on: boolean) => void
  /** Everything else about it. */
  children: () => ReactNode
}

/** One thing that can go, in one line. The rest opens under it. */
export function Line({ title, icon, tags, fact, size, look, picked, onPick, onLit, children }: Props) {
  const [open, setOpen] = useState(false)
  return (
    <div
      className="line"
      data-verdict={look}
      data-open={open || undefined}
      data-picked={picked !== 'none' || undefined}
      onPointerEnter={() => onLit?.(true)}
      onPointerLeave={() => onLit?.(false)}
      onFocus={() => onLit?.(true)}
      onBlur={() => onLit?.(false)}
    >
      <div className="line-head" onClick={() => setOpen(!open)}>
        <span onClick={(event) => event.stopPropagation()}>{onPick && <Checkbox label={title} checked={picked === 'all'} mixed={picked === 'some'} onChange={onPick} />}</span>
        {icon}
        <h3>
          <span>{title}</span> {tags}
        </h3>
        <span className="line-fact">{fact}</span>
        <span className="number">
          <Size bytes={size} />
        </span>
        <button className="icon-button" aria-expanded={open} aria-label={t('Details: {0}', title)}>
          <ChevronDown size={16} />
        </button>
      </div>
      <Shut open={open}>{() => <div className="line-more">{children()}</div>}</Shut>
    </div>
  )
}

/** What is known about something, each with its name. Those without an answer are left out. */
export const Facts = ({ facts }: { facts: [name: string, says: ReactNode][] }) => (
  <dl className="line-facts">
    {facts.map(([name, says]) =>
      says ? (
        <div key={name}>
          <dt>{name}</dt>
          <dd>{says}</dd>
        </div>
      ) : null,
    )}
  </dl>
)

/** More of these stay closed at first. */
const FEW = 4

/** The files and folders of a line. */
export function Places({ name, count, children }: { name: string; count: number; children: ReactNode }) {
  const [open, setOpen] = useState(count <= FEW)
  return (
    <div className="line-places">
      <button className="fold" aria-expanded={open} onClick={() => setOpen(!open)}>
        <ChevronDown size={15} aria-hidden /> {name}
      </button>
      <Shut open={open}>{() => <ul className="places">{children}</ul>}</Shut>
    </div>
  )
}
