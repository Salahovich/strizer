import type { InputHTMLAttributes, ReactNode, Ref } from 'react'
import { flushSync } from 'react-dom'

interface Props extends InputHTMLAttributes<HTMLInputElement> {
  /** Of the text field. */
  label: string
  /** Of the button. */
  action: string
  hint?: string
  icon: ReactNode
  open: boolean
  onOpen: (open: boolean) => void
  /** The button is a setting that is on or off, not only a way to the field. */
  setting?: boolean
  ref?: Ref<HTMLInputElement>
  /** What comes after the text. */
  children?: ReactNode
}

/** Only an icon until it is clicked. Then a text field swipes out of it, with the icon inside. */
export function SwipeField(props: Props) {
  const { label, action, hint, icon, open, onOpen, setting, className, disabled, children, ...input } = props
  return (
    <div className={`swipe-field ${className}`} data-open={open || undefined}>
      <button
        type="button"
        className="icon-button"
        aria-label={action}
        title={hint ?? action}
        aria-expanded={setting ? undefined : open}
        aria-pressed={setting ? open : undefined}
        disabled={disabled}
        // The field keeps the focus, so that leaving it does not already close it.
        onMouseDown={(event) => event.preventDefault()}
        onClick={(event) => {
          const field = event.currentTarget.nextElementSibling as HTMLInputElement
          if (open) field.blur()
          // It cannot have the focus while it is closed.
          flushSync(() => onOpen(!open))
          if (open) return
          field.focus({ preventScroll: true })
          field.select()
        }}
      >
        {icon}
      </button>
      <input type="text" aria-label={label} spellCheck={false} autoComplete="off" inert={!open} {...input} />
      {open && children}
    </div>
  )
}
