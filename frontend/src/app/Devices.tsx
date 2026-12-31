import type { AppState } from '../backend/types'
import { DeviceIcon, DEVICES, nameOf } from '../icons/DeviceIcon'
import { formatBytes } from '../lib/format'
import { t } from '../lib/lang'
import { drivesOf, totalsOf } from '../lib/storage'
import { Gauge } from '../ui/Gauge'

interface Props {
  state: AppState
  /** The chosen device. Without one, everything is about all storage. */
  chosen?: string
  onChoose: (id: string) => void
}

/** The disks and sticks of this computer. A second click on one lets go of it. */
export function Devices({ state: { devices, volumes }, chosen, onChoose }: Props) {
  return (
    <section className="devices" aria-labelledby="devices">
      <header>
        <h2 id="devices">{t('Storage')}</h2>
        {chosen && (
          <button className="text-button" onClick={() => onChoose('')}>
            {t('Show all')}
          </button>
        )}
      </header>
      {devices.map((device) => {
        const drives = drivesOf(device, volumes)
        const { free, used, total } = totalsOf(drives)
        const name = nameOf(device, volumes)
        return (
          <button key={device.id} className="view device" aria-pressed={device.id === chosen} title={t('{0}, {1}, {2}', name, DEVICES[device.kind], formatBytes(device.size))} onClick={() => onChoose(device.id === chosen ? '' : device.id)}>
            <DeviceIcon kind={device.kind} size={16} />
            <span className="view-name">{name}</span>
            {total > 0 && (
              <>
                <Gauge parts={[{ look: 'used', size: used }, { look: 'free', size: free }]} />
                <span className="device-free">{t('{0} free of {1}', formatBytes(free), formatBytes(total))}</span>
              </>
            )}
          </button>
        )
      })}
    </section>
  )
}
