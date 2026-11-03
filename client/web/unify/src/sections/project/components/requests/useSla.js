import { onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { durationParts } from '../../config/sla'

const S = 'project.console.requests.serviceLevel'

// The time now, read again every minute while the component is mounted.
export const useMinuteNow = () => {
  const now = ref(Date.now())
  const tick = setInterval(() => (now.value = Date.now()), 60 * 1000)
  onBeforeUnmount(() => clearInterval(tick))
  return now
}

// A clock's words: its name, long or short, its target and where it stands.
export const useSlaText = () => {
  const { t } = useI18n()
  const isDue = r => r?.sla?.policy === 'due_date'
  const duration = mins =>
    durationParts(mins)
      .map(p => t(`${S}.units.${p.unit}`, { n: p.n }))
      .join(' ')
  const clockName = (r, c, short = false) =>
    t(`${S}.${short ? 'short' : 'clocks'}.${isDue(r) ? 'due' : c.which}`)
  const stateText = (r, c) =>
    t(`${S}.${isDue(r) ? 'dueStates' : 'states'}.${c.state}`, { time: duration(c.minutes) })
  return { duration, clockName, stateText }
}
