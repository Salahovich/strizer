import { FolderOpen, Lock } from 'lucide-react'
import { backend } from '../backend'
import type { Finding, Place } from '../backend/types'
import { pickFiles, pickPlace } from '../lib/basket'
import { formatBytes, formatFiles, formatWhen } from '../lib/format'
import { many, t } from '../lib/lang'
import { basketOf, type Baskets, type ChangeBaskets, type Line, pickOne } from '../lib/storage'
import { Checkbox } from '../ui/Checkbox'
import { CopyLine } from '../ui/CopyLine'
import { Facts, Places } from '../ui/Line'
import { run } from '../ui/run'

/** More places than this do not help to decide. */
const MOST = 40

interface Props {
  line: Line
  baskets: Baskets
  onBaskets: ChangeBaskets
  pickable: boolean
}

/** What it is, what happens without it, and each place of it. */
export function Details({ line, baskets, onBaskets, pickable }: Props) {
  const { about, from } = line
  const { what, effect, command, how } = about
  const open = [...new Set(from.flatMap(({ finding }) => finding.open ?? []))]
  const places = from
    .flatMap(({ volume, finding }) => finding.places.map((place, index) => ({ volume, finding, place, index })))
    .sort((a, b) => b.place.size - a.place.size)
  return (
    <>
      <Facts
        facts={[
          [t('What it is'), what],
          [how === 'advice' ? t('What you can do') : t('Without it'), effect],
          [t('Goes to'), how === 'recycle' ? t('The recycle bin.') : how === 'delete' && t('Nowhere. It is deleted for good.')],
          [t('Open now'), open.length > 0 && t('{0}. What it uses right now stays.', open.join(', '))],
        ]}
      />
      {command && <CopyLine text={command} label={t('Copy the command')} />}
      <Places name={many(places.length, '{0} place', '{0} places')} count={places.length}>
        {places.slice(0, MOST).map((one) =>
          one.place.stays ? (
            <CopyPlace key={one.volume + one.index} {...one} stays={one.place.stays} {...{ baskets, onBaskets }} />
          ) : (
            <li key={one.volume + one.index}>
              {pickable && !about.admin && places.length > 1 ? <Pick {...one} {...{ baskets, onBaskets }} /> : <span />}
              <PathEnd path={one.place.path} />
              <span className="quiet">{one.place.files > 1 ? formatFiles(one.place.files) : one.place.changed > 0 && formatWhen(one.place.changed)}</span>
              <span className="number">{formatBytes(one.place.size)}</span>
              <ShowPlace volume={one.volume} path={one.place.path} />
            </li>
          ),
        )}
        {places.length > MOST && <li className="note">{many(places.length - MOST, 'And {0} smaller place', 'And {0} smaller places')}</li>}
      </Places>
    </>
  )
}

interface OnePlace {
  volume: string
  finding: Finding
  place: Place
  index: number
  baskets: Baskets
  onBaskets: ChangeBaskets
}

function Pick({ volume, finding, place, index, baskets, onBaskets }: OnePlace) {
  const picked = index in (basketOf(baskets, volume).findings[finding.id] ?? {})
  return <Checkbox label={place.path} checked={picked} onChange={() => onBaskets((now) => pickOne(now, volume, finding, index, !picked))} />
}

/** A copy, and the same file that stays. The person can turn that around. */
function CopyPlace(props: OnePlace & { stays: NonNullable<Place['stays']> }) {
  const { volume, finding, place, index, baskets, onBaskets, stays } = props
  const basket = basketOf(baskets, volume)
  const goes = index in (basket.findings[finding.id] ?? {})
  const otherGoes = stays.id in basket.files
  const turned = otherGoes && !goes
  /** Picks one of the two, and never both. */
  const turn = (other: boolean) =>
    onBaskets((now) => ({ ...now, [volume]: pickFiles(pickPlace(basketOf(now, volume), finding, index, !other), [stays], other) }))
  const pickNone = () => onBaskets((now) => ({ ...now, [volume]: pickFiles(basketOf(now, volume), [stays], false) }))
  const [gone, left] = turned ? [stays.path, place.path] : [place.path, stays.path]
  return (
    <li className="copy">
      {turned ? <Checkbox label={gone} checked onChange={pickNone} /> : <Pick {...props} />}
      <PathEnd path={gone} />
      <span className="quiet">{!turned && place.changed > 0 && formatWhen(place.changed)}</span>
      <span className="number">{formatBytes(place.size)}</span>
      <ShowPlace volume={volume} path={gone} />
      <Lock size={13} aria-hidden />
      <span className="copy-stays">
        {goes && otherGoes ? (
          t('Another copy stays, which you have chosen.')
        ) : (
          <>
            {t('Stays:')} <PathEnd path={left} />
          </>
        )}
      </span>
      {!(goes && otherGoes) && (
        <button className="text-button" onClick={() => turn(!turned)}>
          {t('Keep the other one')}
        </button>
      )}
    </li>
  )
}

const PathEnd = ({ path }: { path: string }) => (
  <span className="path-end" title={path}>
    <bdi>{path}</bdi>
  </span>
)

const ShowPlace = ({ volume, path }: { volume: string; path: string }) => (
  <button className="icon-button" aria-label={t('Show in its folder')} title={t('Show in its folder')} onClick={() => void run(() => backend.showPlace(volume, path))}>
    <FolderOpen size={15} />
  </button>
)
