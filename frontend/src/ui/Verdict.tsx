import { Check, Lock, UserRound } from 'lucide-react'
import type { Verdict as Value } from '../backend/types'
import { t } from '../lib/lang'

export const VERDICTS: Record<Value, string> = {
  safe: t('Safe to delete'),
  look: t('Your decision'),
  keep: t('Better kept'),
}
export const VERDICT_ICONS = { safe: Check, look: UserRound, keep: Lock }

/** Never only a colour: the icon and the words say the same. */
export function Verdict({ value }: { value: Value }) {
  const Icon = VERDICT_ICONS[value]
  return (
    <span className="verdict" data-verdict={value}>
      <Icon size={13} aria-hidden />
      {VERDICTS[value]}
    </span>
  )
}
