import { useEffect, useMemo, useRef, useState } from 'react'
import type { Volume } from '../backend/types'
import { complain } from './Toast'

/** How long it waits after an error. */
const AGAIN = 5000

/** Changes with everything that is known about a drive. */
export const keyOf = ({ id, scannedAt, revision, compared }: Volume): string => `${id} ${scannedAt} ${revision} ${compared}`

/** Asks about each drive that was read, and only again about one that has changed. Until then, its last answer stays, but is not fresh.
 * More is what else can change the answer. */
export function useEach<Answer>(volumes: Volume[], ask: (volume: string) => Promise<Answer>, more: (volume: Volume) => string = () => ''): [answers: Record<string, Answer>, isFresh: (volume: Volume) => boolean] {
  const [known, setKnown] = useState<Record<string, { key: string; answer: Answer }>>({})
  const [tries, setTries] = useState(0)
  const asked = useRef<Record<string, string>>({})
  const nameOf = (volume: Volume): string => keyOf(volume) + more(volume)
  const keys = volumes.map(nameOf).join('\n')
  useEffect(() => {
    for (const volume of volumes) {
      const key = nameOf(volume)
      if (!volume.scannedAt || asked.current[volume.id] === key) continue
      asked.current[volume.id] = key
      ask(volume.id).then(
        (answer) => asked.current[volume.id] === key && setKnown((now) => ({ ...now, [volume.id]: { key, answer } })),
        (reason: Error) => {
          delete asked.current[volume.id]
          complain(reason.message)
          setTimeout(() => setTries((now) => now + 1), AGAIN)
        },
      )
    }
    // The keys say everything that matters about the drives.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [keys, tries])
  const answers = useMemo(() => Object.fromEntries(Object.entries(known).map(([id, { answer }]) => [id, answer])), [known])
  return [answers, (volume) => !volume.scannedAt || known[volume.id]?.key === nameOf(volume)]
}
