import { Call, Events } from '@wailsio/runtime'
import type { AppState, Backend, UpdateStatus } from './types'

const SERVICE = 'github.com/Salahovich/strizer/internal/app.Service'

const call = async <Result = void>(method: string, ...values: unknown[]): Promise<Result> => {
  try {
    return await Call.ByName(`${SERVICE}.${method}`, ...values)
  } catch (reason) {
    // The runtime wraps the sentence of the engine in JSON.
    const text = (reason as Error).message
    let message = text
    try {
      message = (JSON.parse(text) as { message?: string }).message ?? text
    } catch {
      // Then it is the sentence itself.
    }
    throw new Error(message)
  }
}

/** Talks to the Go engine in internal/app/service.go. */
export const engine: Backend = {
  state: () => call('State'),
  onState: (listener) => Events.On('state', ({ data }: { data: AppState }) => listener(data)),
  scan: (volume) => call('Scan', volume),
  scanAll: (again) => call('ScanAll', again),
  compare: (volume) => call('Compare', volume),
  stop: (kind, volume) => call('Stop', kind, volume),
  overview: (volume) => call('Overview', volume),
  findings: (volume) => call('Findings', volume),
  folder: (volume, id) => call('Folder', volume, id),
  large: (volume, filter) => call('Large', volume, filter),
  opinions: (volume) => call('Opinions', volume),
  dismiss: (volume, id) => call('Dismiss', volume, id),
  plan: (choice) => call('Plan', choice),
  clean: (choice) => call('Clean', choice),
  history: () => call('History'),
  forgetHistory: () => call('ForgetHistory'),
  trends: () => call('Trends'),
  saveSettings: (settings) => call('SaveSettings', settings),
  show: (volume, id) => call('Show', volume, id),
  showPlace: (volume, path) => call('ShowPlace', volume, path),
  agents: () => call('Agents'),
  reviews: () => call('Reviews'),
  connect: (app) => call('Connect', app),
  disconnect: (app) => call('Disconnect', app),
  review: (volumes, note, at) => call('Review', volumes, note, at),
  dismissAlert: (id) => call('DismissAlert', id),
  updateStatus: () => call('UpdateStatus'),
  onUpdate: (listener) => Events.On('update', ({ data }: { data: UpdateStatus }) => listener(data)),
  checkForUpdate: () => call('CheckForUpdate'),
  applyUpdate: () => call('ApplyUpdate'),
}
