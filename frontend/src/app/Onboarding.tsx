import { ArrowLeft, ArrowRight, ShieldCheck, Sparkles, TrendingUp } from 'lucide-react'
import { useState } from 'react'
import { AgentChoice } from '../agents/AgentChoice'
import { backend } from '../backend'
import type { Language, Palette, Settings, Theme } from '../backend/types'
import { changeLanguage, t } from '../lib/lang'
import { PALETTES } from '../lib/palettes'
import { Dialog } from '../ui/Dialog'
import { Logo } from '../ui/Logo'
import { run } from '../ui/run'
import { Segments, Setting, Switch } from '../ui/Setting'
import { useAsk } from '../ui/useAsk'

const LANGUAGES: Record<Language, string> = { system: t('System'), en: 'English', ar: 'العربية' }
const THEMES: Record<Theme, string> = { system: t('System'), light: t('Light'), dark: t('Dark') }

interface Props {
  settings: Settings
  onDone: () => void
}

/** 3-step first-time welcome guide rendered inside a semi-blurred dialog. */
export function Onboarding({ settings, onDone }: Props) {
  const [step, setStep] = useState(0)
  const { answer: agents } = useAsk(backend.agents, '')
  const save = (changes: Partial<Settings>) => void run(() => backend.saveSettings({ ...settings, ...changes }))

  const finish = (close: () => void): void => {
    void run(() => backend.saveSettings({ ...settings, onboarded: true })).then(() => {
      onDone()
      close()
    })
  }

  return (
    <Dialog title="Strizer" className="dialog-onboarding" onClose={onDone}>
      {(close) => (
        <div className="onboarding">
          {step === 0 && (
            <div key="step-0" className="onboarding-step">
              <div className="onboarding-hero">
                <Logo size={44} />
                <div>
                  <h3>{t('Welcome to Strizer')}</h3>
                  <p>{t('Know what fills your drives, and clean safely.')}</p>
                </div>
              </div>

              <div className="onboarding-controls">
                <Setting title={t('Language')} note={t('Choose your display language.')}>
                  <Segments
                    label={t('Language')}
                    options={LANGUAGES}
                    value={settings.language || 'system'}
                    onChange={(language) => {
                      void run(() => backend.saveSettings({ ...settings, language })).then(() => changeLanguage(language))
                    }}
                  />
                </Setting>

                <Setting title={t('Light or dark')} note={t('System does the same as Windows.')}>
                  <Segments label={t('Light or dark')} options={THEMES} value={settings.theme} onChange={(theme) => save({ theme })} />
                </Setting>

                <div className="onboarding-palettes">
                  <span className="onboarding-label">{t('Theme')}</span>
                  <div className="onboarding-swatches" role="radiogroup" aria-label={t('Theme')}>
                    {(Object.entries(PALETTES) as [Palette, string][]).map(([id, name]) => (
                      <button
                        key={id}
                        type="button"
                        role="radio"
                        className="onboarding-swatch"
                        data-palette={id}
                        aria-checked={settings.palette === id}
                        onClick={() => save({ palette: id })}
                      >
                        <i aria-hidden />
                        <span>{name}</span>
                      </button>
                    ))}
                  </div>
                </div>
              </div>
            </div>
          )}

          {step === 1 && (
            <div key="step-1" className="onboarding-step">
              <div className="onboarding-head">
                <h3>{t('How Strizer keeps your files safe')}</h3>
                <p>{t('Strizer reads names, sizes and dates. Nothing leaves this computer, unless you ask an agent.')}</p>
              </div>
              <ul className="onboarding-pillars">
                <li>
                  <span className="onboarding-icon" data-tone="go">
                    <ShieldCheck size={18} aria-hidden />
                  </span>
                  <div>
                    <strong>{t('Deterministic cleanup rules')}</strong>
                    <p>{t('Separates Safe to delete, Your decision, and Better kept. Nothing is touched until you confirm.')}</p>
                  </div>
                </li>
                <li>
                  <span className="onboarding-icon" data-tone="accent">
                    <Sparkles size={18} aria-hidden />
                  </span>
                  <div>
                    <strong>{t('Read-only AI agents')}</strong>
                    <p>{t('Optionally analyze drives with your own local CLI agent — locked strictly to read-only recommendations.')}</p>
                  </div>
                </li>
                <li>
                  <span className="onboarding-icon" data-tone="accent">
                    <TrendingUp size={18} aria-hidden />
                  </span>
                  <div>
                    <strong>{t('Trends & gentle monitoring')}</strong>
                    <p>{t('Tracks storage growth over time, forecasts capacity, and alerts you quietly before a drive fills up.')}</p>
                  </div>
                </li>
              </ul>
            </div>
          )}

          {step === 2 && (
            <div key="step-2" className="onboarding-step">
              <div className="onboarding-head">
                <h3>{t('Ready to optimize')}</h3>
                <p>{t('You can change your default agent anytime in Settings.')}</p>
              </div>

              <div className="onboarding-controls">
                {agents && agents.reviewers.length > 0 && (
                  <div className="onboarding-agent">
                    <span className="onboarding-label">{t('Pick your default AI agent (optional)')}</span>
                    <AgentChoice
                      reviewers={agents.reviewers}
                      value={settings.agent}
                      onChange={(agent) => save({ agents: true, agent })}
                    />
                  </div>
                )}

                <Setting
                  title={t('Background storage monitoring')}
                  note={t('Tracks free space and runs a gentle, low-thread scan while Strizer is open. Never runs AI analysis.')}
                >
                  <Switch label={t('Background storage monitoring')} checked={settings.monitor} onChange={(monitor) => save({ monitor })} />
                </Setting>
              </div>
            </div>
          )}

          <footer className="onboarding-foot">
            <div>
              {step === 0 ? (
                <button type="button" className="button button-quiet" onClick={() => finish(close)}>
                  {t('Skip')}
                </button>
              ) : (
                <button type="button" className="button button-quiet" onClick={() => setStep(step - 1)}>
                  <ArrowLeft size={14} aria-hidden /> {t('Back')}
                </button>
              )}
            </div>

            <div className="onboarding-dots" aria-hidden>
              {[0, 1, 2].map((i) => (
                <i key={i} data-active={step === i || undefined} />
              ))}
            </div>

            <div>
              {step < 2 ? (
                <button type="button" className="button button-primary" data-focus onClick={() => setStep(step + 1)}>
                  {t('Next')} <ArrowRight size={14} aria-hidden />
                </button>
              ) : (
                <button type="button" className="button button-primary" data-focus onClick={() => finish(close)}>
                  {t('Start using Strizer')}
                </button>
              )}
            </div>
          </footer>
        </div>
      )}
    </Dialog>
  )
}
