import { formatBytes } from '../lib/format'
import { useCount } from './useCount'

/** A size whose number is louder than its unit. */
export function Size({ bytes }: { bytes: number }) {
  const [number, unit] = formatBytes(bytes).split(' ')
  return (
    <span className="size">
      {number}
      <small> {unit}</small>
    </span>
  )
}

/** One that counts to its new value. */
export const CountedSize = ({ bytes }: { bytes: number }) => <Size bytes={useCount(bytes)} />
