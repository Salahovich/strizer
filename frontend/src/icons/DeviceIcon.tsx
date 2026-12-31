import { CircuitBoard, Database, HardDrive, type LucideIcon, MemoryStick, Usb } from 'lucide-react'
import type { Device, Volume } from '../backend/types'
import { t } from '../lib/lang'
import { drivesOf } from '../lib/storage'

export const DEVICES: Record<Device['kind'], string> = {
  nvme: t('NVMe SSD'), ssd: t('SSD'), hdd: t('Hard disk'), usb: t('USB drive'), card: t('Memory card'), virtual: t('Virtual disk'), other: t('Drive'),
}
const ICONS: Record<Device['kind'], LucideIcon> = {
  nvme: CircuitBoard, ssd: CircuitBoard, hdd: HardDrive, usb: Usb, card: MemoryStick, virtual: Database, other: HardDrive,
}

export function DeviceIcon({ kind, size = 18 }: { kind: Device['kind']; size?: number }) {
  const Icon = ICONS[kind]
  return <Icon size={size} aria-hidden />
}

/** A device that the system says nothing about has the name of its first drive. */
export const nameOf = (device: Device, volumes: Volume[]): string => device.name || drivesOf(device, volumes)[0]?.name || DEVICES[device.kind]
