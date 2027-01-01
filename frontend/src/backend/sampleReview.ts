import { files } from './sampleDrive'
import type { Act, FileItem, Opinion, Review } from './types'

const find = (name: string): FileItem => [...files.values()].find((file) => file.name === name)!

type Advice = Pick<Opinion, 'title' | 'verdict' | 'why' | 'lost' | 'back'> & { names: string[] }

const advice: Advice[] = [
  {
    title: 'Raw footage of the Iceland film', verdict: 'look', names: ['Iceland raw footage'],
    why: 'Drone clips from last year. The finished film is there, but no other copy of the clips.',
    lost: 'The original recordings.', back: 'You cannot get it back.',
  },
  {
    title: 'Setup files of an old printer', verdict: 'safe', names: ['Printer setup'],
    why: 'Unpacked two years ago, and the printer is no longer installed.', lost: 'Nothing.', back: 'Download the driver again.',
  },
  {
    title: 'Screen recordings', verdict: 'look', names: ['Screen recordings'],
    why: 'Forty short clips from one week in November, probably for a presentation.',
    lost: 'The recordings.', back: 'You cannot get them back.',
  },
  {
    title: 'Data for the shop', verdict: 'keep', names: ['dataset-2024.zip'],
    why: 'The only copy of the data that the shop was built with.', lost: 'You could not build the shop again.', back: 'You cannot get it back.',
  },
  {
    title: 'Working files of the Atlas launch', verdict: 'look', names: ['Atlas launch'],
    why: 'Previews of a finished film. Its master is in “Client masters”.',
    lost: 'Previews and older exports.', back: 'The editor makes them again.',
  },
]

export const opinionOf = (index: number, agent: string): Opinion => {
  const { names, ...rest } = advice[index]!
  const list = names.map(find)
  return { ...rest, id: `${agent}${index}`, agent, at: Date.now(), certain: true, paths: list.map(({ path }) => path), files: list, size: list.reduce((sum, { size }) => sum + size, 0) }
}

type Scene = { do: Act['do']; text: string; covered: number; thought?: string; opinion?: number }

/** What the agent does in the sample: how far it is after each step, and what it says. */
const onSystem: Scene[] = [
  { do: 'read', text: 'Getting an overview of your drives', covered: 0.02, thought: 'I am starting with what fills this drive and what Strizer already knows.' },
  { do: 'search', text: 'Searching for old versions, copies and leftovers', covered: 0.02 },
  { do: 'look', text: 'Looking into Program Files (x86)', covered: 0.38 },
  { do: 'look', text: 'Looking into Videos', covered: 0.45, thought: 'There is raw footage next to a finished film. I am checking whether there is another copy of it.' },
  { do: 'check', text: 'Checking Iceland raw footage and 3 more', covered: 0.45 },
  { do: 'recommend', text: 'Raw footage of the Iceland film', covered: 0.45, opinion: 0 },
  { do: 'look', text: 'Looking into Downloads', covered: 0.52 },
  { do: 'recommend', text: 'Setup files of an old printer', covered: 0.52, opinion: 1 },
  { do: 'check', text: 'Checking which programs are installed', covered: 0.6, thought: 'Now I compare the data of programs with the programs that are installed.' },
  { do: 'look', text: 'Looking into AppData', covered: 0.84 },
  { do: 'recommend', text: 'Screen recordings', covered: 0.93, opinion: 2 },
  { do: 'recommend', text: 'Data for the shop', covered: 0.93, opinion: 3 },
]
const onWork: Scene[] = [
  { do: 'read', text: 'Getting an overview of your drives', covered: 0.05 },
  { do: 'look', text: 'Looking into Films', covered: 0.52 },
  { do: 'recommend', text: 'Working files of the Atlas launch', covered: 0.52, opinion: 4 },
  { do: 'compare', text: 'Looking for duplicates', covered: 0.88 },
]
const onArchive: Scene[] = [
  { do: 'search', text: 'Searching for old versions, copies and leftovers', covered: 0.3 },
  { do: 'look', text: 'Looking into Backup of old laptop', covered: 0.9 },
]
export const scenesOf = (drive: string): Scene[] => ({ 'C:\\': onSystem, 'D:\\': onWork })[drive] ?? onArchive

const MODELS: Record<string, string> = {
  'claude-code': 'claude-haiku-5-5',
  codex: 'gpt-6-luna',
  gemini: 'flash-lite',
  opencode: 'opencode/big-pickle',
}

export const beginReview = (by: string, agent: string, drive: string, note: string): Review => ({
  by, agent, drive, note, since: Date.now(), until: 0, state: 'working', thought: '', covered: 0, steps: [], words: '', problem: '',
  spent: { model: MODELS[by] ?? 'claude-haiku-5-5', tokens: 0, reused: 0 },
})

export const wordsOf = (drive: string): string =>
  drive === 'C:\\'
    ? 'Copy the Iceland footage somewhere safe before you delete it.'
    : drive === 'D:\\'
      ? 'Check that the master of the Atlas launch opens first.'
      : 'This drive is tidy.'
