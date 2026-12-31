import { Check, Copy } from 'lucide-react'
import { type ReactNode, useEffect, useState } from 'react'
import { t } from '../lib/lang'

interface Props {
  text: string
  /** For the button, such as "Copy the address". */
  label: string
  /** Something shorter to show. The whole text is in the tooltip then. */
  shown?: string
  children?: ReactNode
}

/** A text in one line with a button that copies it. */
export function CopyLine({ text, label, shown = text, children }: Props) {
  const [copied, setCopied] = useState(false)
  useEffect(() => {
    if (!copied) return
    const timer = setTimeout(() => setCopied(false), 1600)
    return () => clearTimeout(timer)
  }, [copied])
  const says = copied ? t('Copied') : label
  return (
    <div className="copy-line">
      <code title={text}>{shown}</code>
      <button
        type="button"
        className="icon-button"
        aria-label={says}
        title={says}
        onClick={() => void navigator.clipboard.writeText(text).then(() => setCopied(true))}
      >
        {copied ? <Check size={16} /> : <Copy size={16} />}
      </button>
      {children}
    </div>
  )
}
