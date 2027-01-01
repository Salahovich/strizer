import type { FileItem, Finding, Verdict } from './types'

/** A made-up drive for work on the interface, and for pictures of it. */
export const GB = 1024 ** 3
const DAY = 86_400_000
const now = Date.now()
const HOME = 'C:\\Users\\Nora'

type Twig = [name: string, gb: number, kind: string, inside?: Twig[], days?: number, go?: number]

const system: Twig[] = [
  ['Users', 0, 'other', [['Nora', 0, 'other', [
    ['Videos', 0, 'videos', [
      ['Iceland raw footage', 0, 'videos', [['DJI_0412.mov', 7.8, 'videos', , 410], ['DJI_0413.mov', 6.1, 'videos', , 410], ['DJI_0419.mov', 4.4, 'videos', , 410]]],
      ['Iceland final 4K.mp4', 3.9, 'videos', , 380], ['Wedding of Omar.mkv', 5.2, 'videos', , 120], ['Screen recordings', 2.6, 'videos', , 45],
    ]],
    ['Downloads', 0, 'archives', [
      ['ubuntu-26.04-desktop-amd64.iso', 6.1, 'archives', , 190, 6.1], ['ubuntu-26.04-desktop-amd64 (1).iso', 6.1, 'archives', , 188, 6.1],
      ['DavinciResolve-Setup.exe', 2.9, 'archives', , 95, 2.9], ['Iceland final 4K (1).mp4', 3.9, 'videos', , 300], ['dataset-2024.zip', 1.7, 'archives', , 260],
    ]],
    ['AppData', 0, 'appdata', [
      ['Local', 0, 'appdata', [
        ['Google', 5.4, 'appdata', , 0, 3.1], ['go-build', 7.9, 'developer', , 1, 7.9], ['npm-cache', 3.2, 'developer', , 2, 3.2], ['Temp', 4.6, 'appdata', , 0, 3.8],
        ['Docker', 0, 'appdata', [['docker_data.vhdx', 31.2, 'machines', , 0]]], ['Packages', 4.4, 'appdata', , 0], ['JetBrains', 2.8, 'appdata', , 3, 2.2],
      ]],
      ['Roaming', 0, 'appdata', [['discord', 1.4, 'appdata', , 0, 0.9], ['Notion', 1.2, 'appdata', , 0, 0.4], ['Spotify', 1.9, 'appdata', , 0, 1.6]]],
    ]],
    ['Projects', 0, 'developer', [
      ['atlas', 3.8, 'developer', , 210, 2.9], ['portfolio', 1.6, 'developer', , 140, 1.4], ['weather-app', 2.1, 'developer', , 320, 1.9], ['shop', 2.7, 'developer', , 2],
    ]],
    ['Pictures', 38.4, 'pictures', , 6], ['Music', 7.3, 'music', , 200], ['Documents', 4.9, 'documents', , 1],
    ['.lmstudio', 0, 'models', [['Qwen3-14B-Q4_K_M.gguf', 9.1, 'models', , 90, 9.1], ['gemma-3-12b.gguf', 7.4, 'models', , 40, 7.4]]],
  ]]]],
  ['Windows', 24.8, 'system', , 0, 1.2], ['Program Files', 38.5, 'programs', , 4], ['Program Files (x86)', 0, 'programs', [['Steam', 138.6, 'games', , 9, 2.3], ['Adobe', 6.8, 'programs', , 60]]],
  ['Printer setup', 2.6, 'programs', , 700], ['ProgramData', 7.7, 'appdata', , 0], ['hiberfil.sys', 6.3, 'system', , 0], ['pagefile.sys', 9.5, 'system', , 0], ['$Recycle.Bin', 5.8, 'bin', , 12, 5.8],
]

const work: Twig[] = [
  ['Films', 0, 'videos', [['Iceland final 4K.mp4', 3.9, 'videos', , 380], ['Atlas launch', 61.2, 'videos', , 35], ['Client masters', 88.4, 'videos', , 240]]],
  ['Projects', 0, 'developer', [['render-farm', 14.6, 'developer', , 190, 11.8], ['atlas-web', 6.2, 'developer', , 1], ['old-shop', 5.1, 'developer', , 400, 4.6]]],
  ['SteamLibrary', 121.5, 'games', , 20], ['Docker', 0, 'machines', [['wsl-data.vhdx', 22.4, 'machines', , 0]]], ['$RECYCLE.BIN', 3.3, 'bin', , 30, 3.3],
]
const archive: Twig[] = [
  ['Backup of old laptop', 0, 'documents', [['Pictures', 212.6, 'pictures', , 900], ['Documents', 48.1, 'documents', , 900], ['Videos', 164.9, 'videos', , 900]]],
  ['Photos', 386.2, 'pictures', , 14], ['Films', 540.8, 'videos', , 60], ['ubuntu-26.04-desktop-amd64.iso', 6.1, 'archives', , 188],
]

export const files = new Map<number, FileItem>()
export const parents = new Map<number, number>()

const FIXED = new Set(['Users', 'Nora', 'Windows', 'Program Files', 'Program Files (x86)', 'ProgramData', 'hiberfil.sys', 'pagefile.sys', '$Recycle.Bin', 'AppData', 'Local', 'Roaming', 'Temp'])

const CHOICES: Record<string, string> = {
  models: 'Belongs to “AI models”. An app that uses it downloads it again.',
  archives: 'Belongs to “Installers in Downloads”. You can download it again.',
}

function judge(name: string, kind: string, days: number, whole: boolean): [Verdict, string] {
  if (whole && kind === 'bin') return ['safe', 'Files you have already deleted into the Recycle Bin.']
  if (whole && CHOICES[kind]) return ['look', CHOICES[kind]]
  if (whole) return ['safe', 'It comes back by itself when a program needs it.']
  if (kind === 'system') return ['keep', 'Windows needs it.']
  if (kind === 'programs') return ['keep', 'Belongs to a program. Uninstall the program instead, if you do not need it.']
  if (kind === 'appdata' || kind === 'games') return ['keep', 'An app keeps its data here.']
  if (kind === 'machines') return ['keep', 'The whole drive of a virtual machine. Deleting it deletes everything in it.']
  if (/\(\d\)/.test(name)) return ['look', 'Its name says that it is a copy. Strizer has found no file with the same content so far.']
  if (days > 60) return ['look', `Last changed ${Math.round(days / 30)} months ago.`]
  return ['keep', 'Changed recently, so it may be in use.']
}

let next = 0
function grow([name, gb, kind, inside, days = 0, go = 0]: Twig, folder: string, parent: number): FileItem {
  const id = next++
  const path = folder ? `${folder.replace(/\\$/, '')}\\${name}` : name
  const children = (inside ?? []).map((twig) => grow(twig, path, id)).sort((a, b) => b.size - a.size)
  const size = children.reduce((sum, child) => sum + child.size, gb * GB)
  const [verdict, reason] = judge(name, kind, days, go >= gb && go > 0)
  const isFile = /\.\w{2,5}$/.test(name) && name !== '.lmstudio'
  const file: FileItem = {
    id, name, path, size, kind, verdict, reason, children,
    files: isFile ? 1 : children.reduce((sum, child) => sum + child.files, inside ? 0 : Math.round(gb * 900)),
    changed: now - days * DAY, folder: !isFile, fixed: FIXED.has(name) || undefined,
    go: children.reduce((sum, child) => sum + child.go, go * GB),
  }
  files.set(id, file)
  parents.set(id, parent)
  return file
}
/** The drives, each with everything in it. The numbers of files are only good for one of them, as in the engine. */
export const tops: Record<string, FileItem> = {
  'C:\\': grow(['C:\\', 0, 'other', system], '', -1),
  'D:\\': grow(['D:\\', 0, 'other', work], '', -1),
  'E:\\': grow(['E:\\', 0, 'other', archive], '', -1),
}
for (const top of Object.values(tops)) top.fixed = true

const place = (path: string, gb: number, days = 0) => ({ path, size: gb * GB, files: Math.round(gb * 700) + 1, changed: now - days * DAY })

const finding = (id: string, title: string, group: string, verdict: Verdict, what: string, effect: string, places: ReturnType<typeof place>[], more: Partial<Finding> = {}): Finding => ({
  id, title, group, verdict, how: 'delete', what, effect, places,
  size: places.reduce((sum, one) => sum + one.size, 0), files: places.reduce((sum, one) => sum + one.files, 0), ...more,
})

/** A copy, and the file with the same content that stays. */
const copy = (path: string, gb: number, days: number, stays: string) => {
  const other = [...files.values()].find((file) => file.path === stays)!
  return { ...place(path, gb, days), files: 1, stays: { id: other.id, path: stays, size: other.size } }
}
const COPIES = ['Second copies in Downloads, or with a name such as “film (1)”.', 'Strizer has compared the whole content. The same file stays in another place, which you see under each copy.'] as const

const onSystem: Finding[] = [
  finding('gobuild', 'Go build cache', 'Developer tools', 'safe', 'Compiled parts of Go programs.', 'The next build takes longer, once.', [place(`${HOME}\\AppData\\Local\\go-build`, 7.9)]),
  finding('temp', 'Temporary files', 'Windows', 'safe', 'Files that programs wanted for a moment and forgot. Only those that are older than two days.', 'Nothing changes.', [place(`${HOME}\\AppData\\Local\\Temp`, 3.8, 3)]),
  finding('npm', 'npm, pnpm and Yarn caches', 'Developer tools', 'safe', 'Packages that npm, Yarn or Bun has downloaded.', 'The next install downloads what it needs. Your projects keep working.', [place(`${HOME}\\AppData\\Local\\npm-cache\\_cacache`, 2.4), place(`${HOME}\\AppData\\Local\\npm-cache\\_npx`, 0.8)]),
  finding('browsers', 'Browser caches', 'Browsers', 'safe', 'Copies of pages and pictures.', 'Pages load a little slower the first time. You stay signed in, and history and passwords stay.', [place(`${HOME}\\AppData\\Local\\Google\\Chrome\\User Data`, 3.1)], { open: ['Chrome'] }),
  finding('apps', 'Caches of apps', 'Apps', 'safe', 'What apps such as Discord, Slack or VS Code have loaded from the internet or prepared.', 'The apps load it again. Your chats, files and settings stay.', [place(`${HOME}\\AppData\\Roaming\\Spotify`, 1.6), place(`${HOME}\\AppData\\Roaming\\discord`, 0.9), place(`${HOME}\\AppData\\Roaming\\Notion`, 0.4)]),
  finding('jetbrains', 'Caches of JetBrains editors', 'Developer tools', 'safe', 'The index that makes search in your projects fast.', 'The editor indexes a project again when you open it.', [place(`${HOME}\\AppData\\Local\\JetBrains\\GoLand2026.2\\caches`, 2.2)]),
  finding('steamshaders', 'Shaders of Steam games', 'Games', 'safe', 'Small programs that Steam has prepared for your graphics card.', 'Steam makes or downloads them again when you play.', [place('C:\\Program Files (x86)\\Steam\\steamapps\\shadercache', 2.3)]),
  finding('update', 'Windows Update downloads', 'Windows', 'safe', 'Updates that Windows has downloaded and mostly installed.', 'Windows downloads an update again if it still needs it.', [place('C:\\Windows\\SoftwareDistribution\\Download', 1.2)], { admin: true }),
  finding('models', 'AI models', 'AI models', 'look', 'Models that LM Studio, Hugging Face or Whisper has downloaded.', 'An app that uses one downloads it again, which can take a while.', [place(`${HOME}\\.lmstudio\\Qwen3-14B-Q4_K_M.gguf`, 9.1, 90), place(`${HOME}\\.lmstudio\\gemma-3-12b.gguf`, 7.4, 40)]),
  finding('installers', 'Installers in Downloads', 'Downloads', 'look', 'Installers that have been there for a month or longer.', 'Installed programs stay. You would have to download an installer again.', [place(`${HOME}\\Downloads\\ubuntu-26.04-desktop-amd64.iso`, 6.1, 190), place(`${HOME}\\Downloads\\DavinciResolve-Setup.exe`, 2.9, 95)], { how: 'recycle' }),
  finding('modules', 'Packages of projects you left alone', 'Projects', 'look', 'The packages in projects that you have not changed for a while. Your own code is not in there.', 'Before you work on such a project again, install its packages: “npm install”, for example.', [place(`${HOME}\\Projects\\atlas`, 2.9, 210), place(`${HOME}\\Projects\\weather-app`, 1.9, 320), place(`${HOME}\\Projects\\portfolio`, 1.4, 140)]),
  finding('bin', 'Recycle bin', 'Windows', 'safe', 'Files that you have deleted already. They still take their space.', 'Empties the recycle bin permanently.', [place('C:\\$Recycle.Bin', 5.8, 12)]),
  finding('copies', 'Extra copies of files', 'Duplicates', 'safe', ...COPIES, [
    copy(`${HOME}\\Downloads\\ubuntu-26.04-desktop-amd64 (1).iso`, 6.1, 188, `${HOME}\\Downloads\\ubuntu-26.04-desktop-amd64.iso`),
    copy(`${HOME}\\Downloads\\Iceland final 4K (1).mp4`, 3.9, 300, `${HOME}\\Videos\\Iceland final 4K.mp4`),
  ], { how: 'recycle' }),
  finding('logs', 'Old logs and crash reports', 'Windows', 'safe', 'What programs wrote down when something went wrong.', 'Nothing changes.', [place('C:\\ProgramData\\Microsoft\\Windows\\WER', 0.06, 20)]),
  finding('thumbs', 'Previews of pictures', 'Windows', 'safe', 'Small pictures for the folders in Explorer.', 'Windows makes them again when you open a folder.', [place(`${HOME}\\AppData\\Local\\Microsoft\\Windows\\Explorer`, 0.04, 1)]),
  finding('machines', 'Drives of virtual machines', 'Virtual machines', 'keep', 'Each file is the whole drive of a Linux in WSL, of Docker or of another machine.', 'Deleting one deletes everything in it. Clean up inside first, then this command gives the free space of a WSL drive back.', [place(`${HOME}\\AppData\\Local\\Docker\\docker_data.vhdx`, 31.2)], { how: 'advice', command: 'wsl --shutdown; wsl --manage <name> --set-sparse true' }),
  finding('hibernate', 'Hibernation file', 'Windows', 'keep', 'Windows saves the memory in it for hibernation and for a fast start.', 'If you never hibernate, this command removes it. Run it as administrator.', [place('C:\\hiberfil.sys', 6.3)], { how: 'advice', command: 'powercfg /hibernate off' }),
]
const copyOf = (id: string, places: ReturnType<typeof place>[]): Finding => ({
  ...onSystem.find((one) => one.id === id)!, places,
  size: places.reduce((sum, one) => sum + one.size, 0), files: places.reduce((sum, one) => sum + one.files, 0),
})

/** What the rules find on each drive. */
export const findings: Record<string, Finding[]> = {
  'C:\\': onSystem,
  'D:\\': [
    copyOf('modules', [place('D:\\Projects\\render-farm', 11.8, 190), place('D:\\Projects\\old-shop', 4.6, 400)]),
    copyOf('bin', [place('D:\\$RECYCLE.BIN', 3.3, 30)]),
    copyOf('machines', [place('D:\\Docker\\wsl-data.vhdx', 22.4)]),
  ],
  'E:\\': [
    finding('copies-apart', 'The same file in several places', 'Duplicates', 'look', 'The content is exactly the same, but each copy may be where it is on purpose.', 'One copy stays. Something that needs the other one may miss it.', [
      copy('E:\\Backup of old laptop\\Pictures\\2019 Norway.zip', 18.2, 900, 'E:\\Photos'),
      copy('E:\\Backup of old laptop\\Videos\\Graduation.mp4', 9.7, 900, 'E:\\Films'),
    ], { how: 'recycle' }),
  ],
}
