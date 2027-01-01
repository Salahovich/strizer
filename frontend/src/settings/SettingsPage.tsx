import { Bell, Bot, Info, type LucideIcon, Palette, SlidersHorizontal } from 'lucide-react'
import { type ReactNode, useEffect, useRef, useState } from 'react'
import { backend } from '../backend'
import type { AppState, Language, Settings, Theme } from '../backend/types'
import { changeLanguage, t } from '../lib/lang'
import { Logo } from '../ui/Logo'
import { run } from '../ui/run'
import { Segments, Setting, Switch } from '../ui/Setting'
import { Titlebar } from '../ui/Titlebar'
import { useSlidingMark } from '../ui/useSlidingMark'
import { AgentSettings } from './AgentSettings'
import { prefetchSettings } from './cache'
import { PaletteChoice } from './PaletteChoice'

export type Section = 'appearance' | 'search' | 'monitoring' | 'agents' | 'about'

const SECTIONS: Record<Section, { name: string; icon: LucideIcon }> = {
  appearance: { name: t('Appearance'), icon: Palette },
  search: { name: t('Search'), icon: SlidersHorizontal },
  monitoring: { name: t('Monitoring'), icon: Bell },
  agents: { name: t('AI agents'), icon: Bot },
  about: { name: t('About'), icon: Info },
}

const THEMES: Record<Theme, string> = { system: t('System'), light: t('Light'), dark: t('Dark') }
const LANGUAGES: Record<Language, string> = { system: t('System'), en: 'English', ar: 'العربية' }
const DAYS = { '30': t('30 days'), '60': t('60 days'), '180': t('6 months'), '365': t('A year') }
const SIZES = { '102400': '100 KB', '1048576': '1 MB', '10485760': '10 MB', '104857600': '100 MB' }
const INTERVALS = { '30': t('30 min'), '60': t('1 hour'), '180': t('3 hours'), '360': t('6 hours') }
const FULL_AT = { '0': t('Off'), '80': '80%', '85': '85%', '90': '90%', '95': '95%' }
const CLEAN_AT = { '0': t('Off'), '5': '5 GB', '10': '10 GB', '25': '25 GB', '50': '50 GB' }

interface SectionProps {
  settings: Settings
  version: string
  save: (changes: Partial<Settings>) => void
  onWelcome?: () => void
}

/** Cosmic-style two-column settings: sticky section navigation on the left, focused settings column on the right. */
export function SettingsPage({ state, onWelcome }: { state: AppState; onWelcome?: () => void }) {
  const [section, setSection] = useState<Section>('appearance')
  const nav = useRef<HTMLElement>(null)
  const scroll = useRef<HTMLDivElement>(null)
  useSlidingMark(nav, section)
  useEffect(() => {
    prefetchSettings()
  }, [])
  useEffect(() => {
    scroll.current?.scrollTo(0, 0)
  }, [section])
  const { settings, version } = state
  const save = (changes: Partial<Settings>) => void run(() => backend.saveSettings({ ...settings, ...changes }))
  const Content = CONTENT[section]
  return (
    <>
      <Titlebar title={t('Settings')} />
      <div ref={scroll} className="scroll">
        <div className="settings">
          <nav ref={nav} className="settings-nav" aria-label={t('Settings')} data-marks>
            {(Object.keys(SECTIONS) as Section[]).map((key) => {
              const { name, icon: Icon } = SECTIONS[key]
              return (
                <button
                  key={key}
                  className="view"
                  aria-current={key === section || undefined}
                  onClick={() => setSection(key)}
                >
                  <Icon size={16} aria-hidden />
                  <span>{name}</span>
                </button>
              )
            })}
          </nav>
          <div className="settings-content">
            <div key={section} className="settings-column">
              <h2>{SECTIONS[section].name}</h2>
              <Content settings={settings} version={version} save={save} onWelcome={onWelcome} />
            </div>
          </div>
        </div>
      </div>
    </>
  )
}

const CONTENT: Record<Section, (props: SectionProps) => ReactNode> = {
  appearance: ({ settings, save }) => (
    <>
      <PaletteChoice value={settings.palette} onChange={(palette) => save({ palette })} />
      <Setting title={t('Light or dark')} note={t('System does the same as Windows.')}>
        <Segments label={t('Light or dark')} options={THEMES} value={settings.theme} onChange={(theme) => save({ theme })} />
      </Setting>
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
    </>
  ),
  search: ({ settings, save }) => (
    <>
      <Setting title={t('Left alone means')} note={t('Projects and files that have not changed for this long are worth a look.')}>
        <Segments label={t('Left alone means')} options={DAYS} value={String(settings.unusedDays) as keyof typeof DAYS} onChange={(days) => save({ unusedDays: Number(days) })} />
      </Setting>
      <Setting title={t('Smallest duplicate')} note={t('Smaller files are not compared. A small size takes longer and frees little.')}>
        <Segments label={t('Smallest duplicate')} options={SIZES} value={String(settings.twinSize) as keyof typeof SIZES} onChange={(size) => save({ twinSize: Number(size) })} />
      </Setting>
    </>
  ),
  monitoring: ({ settings, save }) => (
    <>
      <Setting
        title={t('Background storage monitoring')}
        note={t('Tracks free space and runs a gentle, low-thread scan while Strizer is open. Never runs AI analysis.')}
      >
        <Switch label={t('Background storage monitoring')} checked={settings.monitor} onChange={(monitor) => save({ monitor })} />
      </Setting>
      {settings.monitor && (
        <>
          <Setting title={t('Scan interval')} note={t('How often Strizer quietly checks drives when idle.')}>
            <Segments
              label={t('Scan interval')}
              options={INTERVALS}
              value={String(settings.watchMinutes) as keyof typeof INTERVALS}
              onChange={(minutes) => save({ watchMinutes: Number(minutes) })}
            />
          </Setting>
          <Setting title={t('Low free space alert')} note={t('Alert when an internal drive fills past this level.')}>
            <Segments
              label={t('Low free space alert')}
              options={FULL_AT}
              value={String(settings.alertFullPercent) as keyof typeof FULL_AT}
              onChange={(pct) => save({ alertFullPercent: Number(pct) })}
            />
          </Setting>
          <Setting title={t('Cleanup alert')} note={t('Alert when safe-to-delete files on a drive reach this size.')}>
            <Segments
              label={t('Cleanup alert')}
              options={CLEAN_AT}
              value={String(settings.alertCleanGB) as keyof typeof CLEAN_AT}
              onChange={(gb) => save({ alertCleanGB: Number(gb) })}
            />
          </Setting>
          <Setting title={t('Desktop notifications')} note={t('Show a system notification when a threshold is crossed.')}>
            <Switch label={t('Desktop notifications')} checked={settings.notifyDesktop} onChange={(notifyDesktop) => save({ notifyDesktop })} />
          </Setting>
        </>
      )}
    </>
  ),
  agents: ({ settings, save }) => <AgentSettings settings={settings} onSave={save} />,
  about: ({ version, onWelcome }) => (
    <>
      <div className="about">
        <Logo size={40} />
        <div>
          <h3>Strizer {version}</h3>
          <p className="note">{t('Strizer reads names, sizes and dates. Nothing leaves this computer, unless you ask an agent.')}</p>
        </div>
      </div>
      {onWelcome && (
        <div className="settings-group">
          <Setting title={t('Welcome to Strizer')} note={t('Know what fills your drives, and clean safely.')}>
            <button type="button" className="button" onClick={onWelcome}>
              {t('Show welcome guide')}
            </button>
          </Setting>
        </div>
      )}
    </>
  ),
}
