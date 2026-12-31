import { useEffect, useRef } from 'react'

interface Props {
  label: string
  checked: boolean
  /** Some but not all of the things it stands for are checked. */
  mixed?: boolean
  disabled?: boolean
  onChange: (range: boolean) => void
}

export function Checkbox({ label, checked, mixed = false, disabled, onChange }: Props) {
  const ref = useRef<HTMLInputElement>(null)
  useEffect(() => {
    ref.current!.indeterminate = mixed
  }, [mixed])
  return (
    <label className="checkbox">
      <input
        ref={ref}
        type="checkbox"
        aria-label={label}
        checked={checked}
        disabled={disabled}
        onChange={(event) => onChange((event.nativeEvent as MouseEvent).shiftKey)}
      />
    </label>
  )
}
