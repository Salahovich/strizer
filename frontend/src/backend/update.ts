/** Live state of Strizer's signed self-updater. The Go side is internal/model/update.go. */
export interface UpdateStatus {
  current: string
  possible: boolean
  looking: boolean
  checked?: number
  version?: string
  notes: string[]
  size: number
  received: number
  ready: boolean
  problem?: string
}
