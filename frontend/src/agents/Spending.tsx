import type { Review, Spent } from '../backend/types'
import { formatCount, formatModel } from '../lib/format'
import { t } from '../lib/lang'

/** What some looks have cost together. */
export function spentOn(looks: Review[]): Spent {
  const byTime = [...looks].sort((a, b) => a.since - b.since)
  const add = (of: (spent: Spent) => number): number => looks.reduce((sum, { spent }) => sum + of(spent), 0)
  return {
    model: byTime.findLast(({ spent }) => spent.model)?.spent.model ?? '',
    tokens: add(({ tokens }) => tokens),
    reused: add(({ reused }) => reused),
  }
}

export const totalTokens = ({ tokens, reused }: Spent): number => tokens + reused
export const tokensOf = (spent: Spent): string => t('{0} tokens', formatCount(totalTokens(spent)))
export const explained = ({ tokens, reused }: Spent): string =>
  reused > 0
    ? t('{0} total tokens ({1} new, {2} cached).', (tokens + reused).toLocaleString('en'), tokens.toLocaleString('en'), reused.toLocaleString('en'))
    : t('{0} tokens.', tokens.toLocaleString('en'))

/** The total tokens spent on an analysis. */
export function Spending({ spent }: { spent: Spent }) {
  if (!totalTokens(spent)) return null
  return (
    <div className="spending">
      <p title={explained(spent)}>
        <strong>{tokensOf(spent)}</strong> {spent.model && t('with {0}', formatModel(spent.model))}
      </p>
    </div>
  )
}
