import { useEffect, useRef, useState } from 'react'
import { still } from '../lib/motion'

const TIME = 520

/** Counts from the last value to the new one, so that one sees what a pick changes. */
export function useCount(value: number): number {
  const [shown, setShown] = useState(value)
  const at = useRef(value)
  useEffect(() => {
    const [from, begin] = [at.current, performance.now()]
    if (from === value) return
    let frame = 0
    const step = (now: number): void => {
      const part = still.matches ? 1 : Math.min(1, (now - begin) / TIME)
      at.current = from + (value - from) * (1 - (1 - part) ** 4)
      setShown(at.current)
      if (part < 1) frame = requestAnimationFrame(step)
    }
    frame = requestAnimationFrame(step)
    return () => cancelAnimationFrame(frame)
  }, [value])
  return shown
}
