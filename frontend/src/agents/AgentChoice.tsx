import type { AgentsState } from '../backend/types'
import { AgentIcon } from '../icons/AgentIcon'
import { t } from '../lib/lang'

/** The agents on this computer, to choose the one that does the analysis. */
export function AgentChoice({ reviewers, value, onChange }: { reviewers: AgentsState['reviewers']; value: string; onChange: (id: string) => void }) {
  if (!reviewers.length)
    return (
      <p className="note">
        {t('There is no agent on this computer yet. Strizer works with Claude Code, Codex, Gemini CLI, GitHub Copilot and opencode. Install one, sign in, and come back.')}
      </p>
    )
  return (
    <div className="agent-choice" role="radiogroup" aria-label={t('Agent')}>
      {reviewers.map(({ id, name }) => (
        <label key={id}>
          <input type="radio" name="reviewer" checked={id === value} onChange={() => onChange(id)} />
          <AgentIcon name={name} size={20} /> {name}
        </label>
      ))}
    </div>
  )
}
