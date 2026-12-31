import { KindIcon } from '../icons/KindIcon'
import { driveName, formatFiles } from '../lib/format'
import { type Baskets, type ChangeBaskets, type Line as Entry, pickedOf, pickLine } from '../lib/storage'
import { Line } from '../ui/Line'
import { Details } from './Details'

const ICONS: Record<string, string> = {
  Windows: 'system', System: 'system', Apps: 'programs', Browsers: 'browsers', 'Developer tools': 'developer', Projects: 'developer',
  Downloads: 'archives', Games: 'games', 'AI models': 'models', 'Virtual machines': 'machines', Duplicates: 'copies',
}

interface Props {
  line: Entry
  baskets: Baskets
  onBaskets: ChangeBaskets
  pickable: boolean
  /** Says on which drives it is. */
  tags: boolean
  onLit: (id?: string) => void
}

export function FindingRow({ line, baskets, onBaskets, pickable, tags, onLit }: Props) {
  const { about, size, from } = line
  const { title, group, verdict } = about
  const state = pickedOf(baskets, line)
  return (
    <Line
      {...{ title, size }}
      look={verdict}
      picked={state}
      icon={<KindIcon kind={line.id === 'bin' ? 'bin' : (ICONS[group] ?? 'other')} size={18} />}
      tags={tags && from.map(({ volume }) => <i key={volume} className="tag">{driveName(volume)}</i>)}
      fact={formatFiles(from.reduce((sum, { finding }) => sum + finding.files, 0))}
      onPick={pickable ? () => onBaskets((now) => pickLine(now, line, state !== 'all')) : undefined}
      onLit={(on) => onLit(on ? line.id : undefined)}
    >
      {() => <Details {...{ line, baskets, onBaskets, pickable }} />}
    </Line>
  )
}
