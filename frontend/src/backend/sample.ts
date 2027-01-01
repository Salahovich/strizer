import { files, findings, GB, parents, tops } from './sampleDrive'
import { beginReview, opinionOf, scenesOf, wordsOf } from './sampleReview'
import { samplePast, sampleTrends } from './sampleTrends'
import type { AgentsState, AppState, Backend, Choice, FileItem, Finding, Opinion, Past, Plan, Review, UpdateStatus, Usage, Volume } from './types'

const NAMES: Record<string, string> = {
  system: 'System', programs: 'Programs', games: 'Games', appdata: 'App data', developer: 'Developer files', machines: 'Virtual machines',
  models: 'AI models', videos: 'Videos', pictures: 'Pictures', music: 'Music', documents: 'Documents', archives: 'Archives and installers', other: 'Other files', bin: 'Recycle bin',
}
const wait = (time: number): Promise<void> => new Promise((resolve) => setTimeout(resolve, time))
const copy = <Value>(value: Value): Value => structuredClone(value)
const find = (name: string): FileItem => [...files.values()].find((file) => file.name === name)!

/** With ?first in the address, nothing was read yet, and no agent was chosen. With ?welcome, onboarding opens. */
const fresh = location.search.includes('first')
const welcome = location.search.includes('welcome') || fresh

const storedLang = (): AppState['settings']['language'] => {
  try {
    const v = localStorage.getItem('strizer.lang')
    if (v === 'en' || v === 'ar' || v === 'system') return v
  } catch {
    // ignore
  }
  return 'system'
}

/** Plays the engine with made-up drives. Nothing on this computer is read or deleted. */
export function sample(): Backend {
  let listeners: ((state: AppState) => void)[] = []
  const left: Record<string, Finding[]> = Object.fromEntries(Object.entries(findings).map(([id, list]) => [id, [...list]]))
  const gone = new Set<number>()
  const past: Past[] = samplePast()
  const sum = (volume: string, verdict: string, copies = true): number => (left[volume] ?? []).filter((one) => one.verdict === verdict && (copies || one.group !== 'Duplicates') && one.how !== 'advice').reduce((all, { size }) => all + size, 0)
  const volume = (id: string, name: string, total: number, free: number): Volume => ({
    id, name, total: total * GB, free: free * GB, removable: false, scannedAt: fresh ? 0 : Date.now(), revision: 1,
    safe: fresh ? 0 : sum(id, 'safe'), look: fresh ? 0 : sum(id, 'look'), compared: !fresh, opinions: 0,
  })
  const part = (volume: string, size: number, name = '') => ({ volume, name, size: size * GB })
  const state: AppState = {
    volumes: [
      volume('C:\\', 'Windows', 475, 21.4), volume('D:\\', 'Work', 455, 118), volume('E:\\', 'Archive', 1863, 491), { ...volume('F:\\', 'NORA', 58, 33.6), removable: true, scannedAt: 0, compared: false },
    ],
    devices: [
      { id: 'disk0', name: 'Samsung SSD 990 PRO 1TB', kind: 'nvme', size: 931.5 * GB, parts: [part('', 0.1, 'Starts the computer'), part('C:\\', 475), part('', 0.8, 'Repairs Windows'), part('D:\\', 455)] },
      { id: 'disk1', name: 'WDC WD20EZBX-00AYRA0', kind: 'hdd', size: 1863 * GB, parts: [part('E:\\', 1863)] },
      { id: 'disk2', name: 'SanDisk Ultra Fit', kind: 'usb', size: 58 * GB, parts: [part('F:\\', 58)] },
    ],
    jobs: [],
    alerts: [],
    settings: {
      theme: 'system', palette: 'strizer', language: storedLang(), onboarded: !welcome, unusedDays: 60, twinSize: 1024 ** 2, agents: true, agent: fresh ? '' : 'claude-code',
      monitor: true, watchMinutes: 60, alertFullPercent: 90, alertCleanGB: 10, notifyDesktop: true, autoUpdate: true,
    },
    version: '0.2.2',
  }
  let updateListeners: ((status: UpdateStatus) => void)[] = []
  const sampleUpdate: UpdateStatus = {
    current: '0.2.2',
    possible: true,
    looking: false,
    notes: [],
    size: 0,
    received: 0,
    ready: false,
  }
  const tellUpdate = (): void => {
    const snap = copy(sampleUpdate)
    updateListeners.forEach((fn) => fn(snap))
  }
  const evaluateAlerts = (): void => {
    if (!state.settings.monitor) {
      state.alerts = []
      return
    }
    state.alerts = state.volumes.flatMap((v) => {
      if (v.removable || v.total <= 0) return []
      const usedPct = Math.round(((v.total - v.free) * 100) / v.total)
      if (state.settings.alertFullPercent > 0 && usedPct >= state.settings.alertFullPercent) {
        return [{
          id: `${v.id}:full`, volume: v.id, kind: 'full' as const,
          title: `${v.id.replace(/\\$/, '')} is ${usedPct}% full`,
          detail: v.safe > 0 ? `${(v.free / GB).toFixed(1)} GB free — ${(v.safe / GB).toFixed(1)} GB is safe to delete` : `Only ${(v.free / GB).toFixed(1)} GB free left`,
          usedPct, free: v.free, safe: v.safe, at: Date.now(),
        }]
      }
      return []
    })
  }
  if (!fresh) evaluateAlerts()
  const tell = (): void => listeners.forEach((listener) => listener(copy(state)))
  const job = async (kind: AppState['jobs'][number]['kind'], volume: string, total: number, time: number): Promise<void> => {
    const one = { kind, volume, files: 0, bytes: 0, total, place: 'C:\\Users\\Nora\\AppData\\Local' }
    state.jobs.push(one)
    for (let step = 1; step <= 20 && state.jobs.includes(one); step++) {
      one.bytes = (total * step) / 20
      one.files = Math.round(40_000 * step)
      tell()
      await wait(time / 20)
    }
    state.jobs = state.jobs.filter((other) => other !== one)
    tell()
  }
  const opinions: Record<string, Opinion[]> = {}
  const reviews: Record<string, Review> = {}
  const plan = (choice: Choice): Plan => {
    const chosen = choice.findings.map(({ finding, places }) => {
      const one = left[choice.volume]!.find(({ id }) => id === finding)!
      return { one, size: places.reduce((all, at) => all + one.places[at]!.size, 0) }
    })
    const picked = choice.files.reduce((all, id) => all + files.get(id)!.size, 0)
    const by = (how: string): number => chosen.filter(({ one }) => one.how === how).reduce((all, { size }) => all + size, 0)
    return {
      forGood: by('delete') + (choice.forGood ? picked : 0), recycled: by('recycle') + (choice.forGood ? 0 : picked),
      files: 32_118, items: chosen.length + choice.files.length, open: chosen.flatMap(({ one }) => one.open ?? []), refused: [], last: [],
      admin: chosen.filter(({ one }) => one.admin).reduce((all, { size }) => all + size, 0),
    }
  }
  const agents: AgentsState = {
    apps: [{ id: 'claude-code', name: 'Claude Code', setUp: true, seen: Date.now() - 3_600_000 }, { id: 'codex', name: 'Codex', setUp: false, seen: 0 }, { id: 'cursor', name: 'Cursor', setUp: false, seen: 0 }],
    reviewers: [{ id: 'claude-code', name: 'Claude Code' }, { id: 'codex', name: 'Codex' }, { id: 'gemini', name: 'Gemini CLI' }],
    steps: [{ at: Date.now() - 3_600_000, agent: 'Claude Code', do: 'read', text: 'Getting an overview of your drives', path: '' }],
    program: 'C:\\Users\\Nora\\AppData\\Local\\Programs\\Strizer\\strizer.exe', arguments: ['--mcp'],
  }
  const volumeOf = (id: string): Volume => state.volumes.find((one) => one.id === id)!
  const compare = async (volume: string): Promise<void> => {
    await job('twins', volume, 60 * GB, 4200)
    Object.assign(volumeOf(volume), { compared: true, safe: sum(volume, 'safe'), look: sum(volume, 'look') })
    tell()
  }
  const backend: Backend = {
    state: async () => copy(state),
    onState: (listener) => {
      listeners.push(listener)
      return () => void (listeners = listeners.filter((other) => other !== listener))
    },
    scan: async (volume) => {
      const one = volumeOf(volume)
      if (state.jobs.some((other) => other.volume === volume)) return
      const used = Math.max(1, one.total - one.free)
      const entry = { kind: 'scan' as AppState['jobs'][number]['kind'], volume, files: 0, bytes: 0, total: used, place: 'C:\\Users\\Nora\\AppData\\Local' }
      state.jobs.push(entry)
      const steps = 16
      const time = volume === 'E:\\' ? 2800 : 1600
      for (let step = 1; step <= steps && state.jobs.includes(entry); step++) {
        entry.bytes = used * 0.8 * (step / steps)
        entry.files = Math.round(40_000 * step)
        tell()
        await wait(time / steps)
      }
      if (state.jobs.includes(entry)) {
        entry.kind = 'twins'
        for (let step = 1; step <= 6 && state.jobs.includes(entry); step++) {
          entry.bytes = used * (0.8 + 0.19 * (step / 6))
          tell()
          await wait(160)
        }
        Object.assign(one, { scannedAt: Date.now(), revision: one.revision + 1, safe: sum(volume, 'safe'), look: sum(volume, 'look'), compared: true })
        evaluateAlerts()
      }
      state.jobs = state.jobs.filter((other) => other !== entry)
      tell()
    },
    scanAll: async (again) => void (await Promise.all(state.volumes.filter(({ removable, scannedAt }) => again || (!removable && !scannedAt)).map(({ id }) => backend.scan(id)))),
    compare,
    stop: async (kind, volume) => {
      state.jobs = state.jobs.filter((one) => !(one.kind === kind && (!volume || one.volume === volume)))
      tell()
    },
    overview: async (volume) => {
      const drive = volumeOf(volume)
      const usage = new Map<string, Usage>()
      const add = (file: FileItem): void => {
        if (gone.has(file.id)) return
        if (file.children?.length) return file.children.forEach(add)
        const one = usage.get(file.kind) ?? { kind: file.kind, name: NAMES[file.kind]!, size: 0, files: 0, safe: 0, look: 0 }
        usage.set(file.kind, Object.assign(one, { size: one.size + file.size, files: one.files + file.files }))
      }
      if (tops[volume]) add(tops[volume])
      const list = Object.keys(NAMES).flatMap((kind) => usage.get(kind) ?? [])
      // The picture only needs the sums, so they do not have to be with the right kind.
      let [safe, look] = [drive.safe, drive.look]
      for (const one of [...list].sort((a, b) => b.size - a.size)) {
        one.safe = Math.min(safe, one.size * 0.35)
        one.look = Math.min(look, one.size * 0.4)
        safe -= one.safe
        look -= one.look
      }
      const used = list.reduce((all, { size }) => all + size, 0)
      const grown = (volume === 'C:\\' ? ['go-build', 'Google'] : []).map(find).map(({ id, path, size }, index) => ({ id, path, size, by: [6.4, 2.1][index]! * GB }))
      return { usage: list, hidden: Math.max(0, drive.total - drive.free - used), files: volume === 'C:\\' ? 812_404 : 96_310, seconds: 3.8, since: Date.now() - 7 * 86_400_000, grown }
    },
    findings: async (volume) => copy((left[volume] ?? []).filter(({ group }) => volumeOf(volume).compared || group !== 'Duplicates')),
    folder: async (volume, id) => {
      const self = (id ? files.get(id) : tops[volume]) ?? { ...tops['E:\\']!, path: volume, name: volume, size: 0, children: [] }
      id = self.id
      const way: { id: number; name: string }[] = []
      for (let at = id; at >= 0; at = parents.get(at) ?? -1) way.unshift({ id: at, name: files.get(at)!.name })
      const list = (self.children ?? []).filter((file) => !gone.has(file.id))
      return copy({ way, self, list, rest: 0, count: list.length })
    },
    large: async (volume, { kind, days, text, under }) =>
      copy([...files.values()]
        .filter((file) => file.path.startsWith(volume) && !file.folder && file.kind !== 'bin' && !gone.has(file.id) && (!kind || file.kind === kind) && Date.now() - file.changed >= days * 86_400_000 && file.path.toLowerCase().includes(text.toLowerCase()) && (!under || file.path.startsWith(files.get(under)!.path + '\\')))
        .sort((a, b) => b.size - a.size)),
    opinions: async (volume) => copy((opinions[volume] ?? []).filter(({ files: list }) => list.some(({ id }) => !gone.has(id)))),
    dismiss: async (volume, id) => {
      opinions[volume] = (opinions[volume] ?? []).filter((one) => id && one.id !== id)
      volumeOf(volume).opinions = opinions[volume].length
      tell()
    },
    plan: async (choice) => plan(choice),
    clean: async (choice) => {
      const { forGood, recycled, files: count } = plan(choice)
      await job('clean', choice.volume, forGood + recycled, 1600)
      choice.files.forEach((id) => gone.add(id))
      const [mine, drive] = [left[choice.volume]!, volumeOf(choice.volume)]
      for (const { finding } of choice.findings) {
        const at = mine.findIndex(({ id }) => id === finding)
        const [one] = mine.splice(at, 1)
        past.unshift({ at: Date.now(), title: one!.title, size: one!.size, files: one!.files, how: one!.how, volume: choice.volume, group: one!.group })
      }
      Object.assign(drive, { free: drive.free + forGood, safe: sum(choice.volume, 'safe'), look: sum(choice.volume, 'look'), revision: drive.revision + 1 })
      tell()
      return { freed: forGood, recycled, files: count, left: 2, why: ['A program is using it. Close the program and try again.'] }
    },
    history: async () => copy(past),
    forgetHistory: async () => void past.splice(0),
    trends: async () => sampleTrends(state.volumes),
    saveSettings: async (settings) => {
      state.settings = settings
      evaluateAlerts()
      tell()
    },
    dismissAlert: async (id) => {
      state.alerts = state.alerts.filter((one) => one.id !== id)
      tell()
    },
    show: async () => {},
    showPlace: async () => {},
    agents: async () => copy(agents),
    reviews: async () => copy(Object.values(reviews)),
    connect: async (id) => void (agents.apps.find((app) => app.id === id)!.setUp = true),
    disconnect: async (id) => void (agents.apps.find((app) => app.id === id)!.setUp = false),
    review: async (volumes, note) => {
      const { id, name: agent } = agents.reviewers.find((one) => one.id === state.settings.agent)!
      const jobs = volumes.map((volume) => ({ kind: 'review' as const, volume, files: 0, bytes: 0, total: 0, place: '' }))
      state.jobs.push(...jobs)
      for (const [index, volume] of volumes.entries()) {
        const running = (): boolean => state.jobs.includes(jobs[index]!)
        if (!running()) continue
        const review = (reviews[volume] = beginReview(id, agent, volume, note))
        const drive = volumeOf(volume)
        const previous = opinions[volume] ?? []
        const fresh: Opinion[] = []
        opinions[volume] = fresh
        for (const step of id === 'codex' ? [] : scenesOf(volume)) {
          drive.opinions = fresh.length
          tell()
          await wait(1100)
          if (!running()) break
          review.steps.unshift({ at: Date.now(), agent, do: step.do, text: step.text, path: '' })
          Object.assign(review, { covered: step.covered, thought: step.thought ?? review.thought })
          Object.assign(review.spent, { tokens: review.spent.tokens + 2400, reused: review.spent.reused + 9000 })
          if (step.opinion !== undefined) fresh.push(opinionOf(step.opinion, agent))
        }
        if (id === 'codex') opinions[volume] = previous
        drive.opinions = opinions[volume]!.length
        tell()
        await wait(700)
        const how: Partial<Review> =
          id === 'codex'
            ? { state: 'failed', problem: 'Codex is not signed in. Open a terminal, run “codex login”, and sign in. Then ask again.' }
            : running() ? { state: 'done', words: wordsOf(volume) } : { state: 'stopped' }
        Object.assign(review, { until: Date.now(), thought: '' }, how)
      }
      state.jobs = state.jobs.filter((one) => !jobs.includes(one as (typeof jobs)[number]))
      tell()
    },
    updateStatus: async () => copy(sampleUpdate),
    onUpdate: (listener) => {
      updateListeners.push(listener)
      return () => {
        updateListeners = updateListeners.filter((fn) => fn !== listener)
      }
    },
    checkForUpdate: async () => {
      if (sampleUpdate.looking || sampleUpdate.ready) return copy(sampleUpdate)
      sampleUpdate.looking = true
      sampleUpdate.problem = undefined
      tellUpdate()
      await wait(700)
      sampleUpdate.checked = Date.now()
      sampleUpdate.version = '0.3.0'
      sampleUpdate.size = Math.round(14.6 * 1024 * 1024)
      sampleUpdate.received = 0
      sampleUpdate.notes = [
        'Signed in-app updates with Ed25519 + SHA-256 verification',
        'Faster incremental drive scans and sharper 5-row Blocks view',
        'Refined Trends runway forecasts and Arabic RTL layout',
      ]
      tellUpdate()
      for (const frac of [0.24, 0.52, 0.81, 1]) {
        await wait(320)
        sampleUpdate.received = Math.round(sampleUpdate.size * frac)
        tellUpdate()
      }
      sampleUpdate.looking = false
      sampleUpdate.ready = true
      tellUpdate()
      return copy(sampleUpdate)
    },
    applyUpdate: async () => {
      sampleUpdate.ready = false
      sampleUpdate.current = sampleUpdate.version ?? sampleUpdate.current
      state.version = sampleUpdate.current
      tellUpdate()
      tell()
    },
  }
  return backend
}
