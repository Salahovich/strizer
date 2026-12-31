import {
  AppWindow, Archive, Boxes, Brain, Clapperboard, Code, Copy, Database, File, FileText, Folder, Gamepad2, Globe, HardDrive, Image, type LucideIcon,
  Music, Settings2, Trash2,
} from 'lucide-react'

const ICONS: Record<string, LucideIcon> = {
  system: Settings2, programs: AppWindow, games: Gamepad2, appdata: Database, developer: Code, machines: Boxes, models: Brain,
  videos: Clapperboard, pictures: Image, music: Music, documents: FileText, archives: Archive, bin: Trash2, other: File, drive: HardDrive,
  browsers: Globe, copies: Copy,
}

/** What a file is. A folder looks like one, whatever is in it. */
export function KindIcon({ kind, folder, size = 16 }: { kind: string; folder?: boolean; size?: number }) {
  const Icon = folder ? Folder : (ICONS[kind] ?? File)
  return <Icon size={size} aria-hidden />
}
