/** The contract with the engine. The Go side is internal/model and internal/app. */
import type { UpdateStatus } from './update'
export type { UpdateStatus }
export type Verdict = 'safe' | 'look' | 'keep'
export type How = 'delete' | 'recycle' | 'advice'
export type JobKind = 'scan' | 'twins' | 'clean' | 'review'
export type Theme = 'system' | 'light' | 'dark'
export type Palette = 'strizer' | 'nebula' | 'aurora' | 'neptune' | 'pulsar'
export type Language = 'system' | 'en' | 'ar'

export interface Volume {
  id: string
  name: string
  total: number
  free: number
  removable: boolean
  scannedAt: number
  revision: number
  safe: number
  look: number
  compared: boolean
  opinions: number
}

/** A disk, a stick or a card, with its partitions in their order. */
export interface Device {
  id: string
  name: string
  kind: 'nvme' | 'ssd' | 'hdd' | 'usb' | 'card' | 'virtual' | 'other'
  size: number
  /** One without a drive has a name that says what it is for. */
  parts: { volume: string; name: string; size: number }[]
}

export interface Job {
  kind: JobKind
  volume: string
  files: number
  bytes: number
  total: number
  place: string
}

export interface Alert {
  id: string
  volume: string
  kind: 'full' | 'clean'
  title: string
  detail: string
  usedPct: number
  free: number
  safe: number
  at: number
}

export interface Settings {
  theme: Theme
  palette: Palette
  language: Language
  /** True once the person has finished or skipped the first-time onboarding guide. */
  onboarded: boolean
  unusedDays: number
  twinSize: number
  agents: boolean
  /** The id of the one that does the analysis. Empty until the person chooses. */
  agent: string
  /** Gently tracks storage in the background while Strizer runs (never runs AI). */
  monitor: boolean
  /** Minutes between gentle background scans. */
  watchMinutes: number
  /** Alert when a drive reaches this percentage full (0 = off). */
  alertFullPercent: number
  /** Alert when safe-to-delete reaches this many GB (0 = off). */
  alertCleanGB: number
  /** Show system desktop notifications when a threshold is crossed. */
  notifyDesktop: boolean
  /** Check twice a day and install verified updates when Strizer quits. */
  autoUpdate: boolean
}

export interface AppState {
  volumes: Volume[]
  devices: Device[]
  jobs: Job[]
  alerts: Alert[]
  settings: Settings
  version: string
}

export interface Usage {
  kind: string
  name: string
  size: number
  files: number
  safe: number
  look: number
}

export interface Growth {
  id: number
  path: string
  size: number
  by: number
}

export interface Overview {
  usage: Usage[]
  hidden: number
  files: number
  seconds: number
  grown: Growth[]
  since: number
}

export interface Place {
  path: string
  size: number
  files: number
  changed: number
  /** The same file somewhere else, which Strizer leaves. Only duplicates have it. */
  stays?: { id: number; path: string; size: number }
}

export interface Finding {
  id: string
  title: string
  group: string
  verdict: Verdict
  how: How
  what: string
  effect: string
  size: number
  files: number
  places: Place[]
  command?: string
  admin?: boolean
  open?: string[]
}

export interface FileItem {
  id: number
  name: string
  path: string
  size: number
  files: number
  changed: number
  kind: string
  folder: boolean
  verdict: Verdict
  reason: string
  go: number
  fixed?: boolean
  children?: FileItem[]
}

export interface Folder {
  way: { id: number; name: string }[]
  self: FileItem
  list: FileItem[]
  rest: number
  count: number
}

/** What an agent says about some files or folders that belong together. */
export interface Opinion {
  id: string
  agent: string
  at: number
  title: string
  paths: string[]
  verdict: Verdict
  why: string
  /** What is missing without it, and how to get it again. */
  lost: string
  back: string
  certain: boolean
  size: number
  files: FileItem[]
}

export interface Filter {
  kind: string
  days: number
  text: string
  least: number
  limit: number
  /** The folder to search in. 0 is the whole drive. */
  under: number
}

export interface Choice {
  volume: string
  revision: number
  findings: { finding: string; places: number[] }[]
  files: number[]
  forGood: boolean
}

export interface Plan {
  forGood: number
  recycled: number
  files: number
  items: number
  open: string[]
  refused: string[]
  /** How much of that needs an administrator. Windows asks the person for it. */
  admin: number
  last: string[]
}

export interface Result {
  freed: number
  recycled: number
  files: number
  left: number
  why: string[]
}

export interface Past {
  at: number
  title: string
  size: number
  files: number
  how: How
  volume?: string
  group?: string
}

export interface TrendPoint {
  at: number
  used: number
  total: number
  free: number
}

export interface VolumeTrend {
  volume: string
  name: string
  total: number
  used: number
  free: number
  safe: number
  look: number
  points: TrendPoint[]
  dailyRate: number
  rateSource: 'snapshots' | 'recent' | 'none'
  weekChange: number
  since: number
  daysToWarn: number
  daysToFull: number
  projected30: number
  projected90: number
  runwayGainDays: number
  grown: Growth[]
  recentFiles: FileItem[]
}

export interface Act {
  at: number
  agent: string
  do: 'read' | 'look' | 'search' | 'check' | 'compare' | 'recommend'
  text: string
  path: string
}

/** One look of an agent at a drive. */
export interface Review {
  by: string
  agent: string
  drive: string
  note: string
  since: number
  until: number
  state: 'working' | 'done' | 'stopped' | 'failed'
  thought: string
  /** How much of the drive it has looked at, from 0 to 1. */
  covered: number
  /** The newest one is first. */
  steps: Act[]
  words: string
  problem: string
  spent: Spent
}

/** What a look has taken from the account of the person. */
export interface Spent {
  model: string
  /** Read for the first time, or written. */
  tokens: number
  /** Read again, which costs far less. */
  reused: number
}

export interface AgentsState {
  apps: { id: string; name: string; setUp: boolean; seen: number }[]
  reviewers: { id: string; name: string }[]
  /** What agents did in their own apps, the newest first. */
  steps: Act[]
  program: string
  arguments: string[]
}

export interface Backend {
  state(): Promise<AppState>
  onState(listener: (state: AppState) => void): () => void
  scan(volume: string): Promise<void>
  /** Reads the drives of all devices. Those that were read already are only read again on request. */
  scanAll(again: boolean): Promise<void>
  compare(volume: string): Promise<void>
  stop(kind: JobKind, volume: string): Promise<void>
  overview(volume: string): Promise<Overview>
  findings(volume: string): Promise<Finding[]>
  folder(volume: string, id: number): Promise<Folder>
  large(volume: string, filter: Filter): Promise<FileItem[]>
  opinions(volume: string): Promise<Opinion[]>
  dismiss(volume: string, id: string): Promise<void>
  plan(choice: Choice): Promise<Plan>
  clean(choice: Choice): Promise<Result>
  history(): Promise<Past[]>
  forgetHistory(): Promise<void>
  trends(): Promise<VolumeTrend[]>
  saveSettings(settings: Settings): Promise<void>
  show(volume: string, id: number): Promise<void>
  showPlace(volume: string, path: string): Promise<void>
  agents(): Promise<AgentsState>
  /** The last analysis of each drive. */
  reviews(): Promise<Review[]>
  connect(app: string): Promise<void>
  disconnect(app: string): Promise<void>
  /** Lets the agent of the settings look at some drives, one after the other. It only begins once for each time. */
  review(volumes: string[], note: string, at: number): Promise<void>
  dismissAlert(id: string): Promise<void>
  updateStatus(): Promise<UpdateStatus>
  onUpdate(listener: (status: UpdateStatus) => void): () => void
  checkForUpdate(): Promise<UpdateStatus>
  applyUpdate(): Promise<void>
}
