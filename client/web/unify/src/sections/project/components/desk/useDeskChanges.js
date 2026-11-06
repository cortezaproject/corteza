import { useI18n } from 'vue-i18n'
import { monthLabel } from '../../config/desk'
import { PRIORITY_BY_NUMBER } from '../../config/sla'
import { queuesOf, stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import { useSlaText } from '../requests/useSla'

const S = 'project.console.desk.settings'
const T = 'project.console.requests'

// A change to the desk's settings, as the server logs it, in words: "High
// resolution: 8h → 6h", "First line owner: none → Eva Kranjc".
export const useDeskChanges = () => {
  const { t, locale } = useI18n()
  const store = useConsoleStore()
  const { duration } = useSlaText()

  const queueNames = Object.fromEntries(
    stageByKey('manage')
      .sections.filter(s => s.group === 'categories')
      .flatMap(c => queuesOf(c.key).map(q => [q.value, t(q.labelKey)])),
  )
  const none = t(`${S}.changes.none`)
  const onOff = v => t(`${S}.changes.${v === 'true' ? 'on' : 'off'}`)
  const person = id => (id ? store.userById(id)?.name || id : none)
  const month = v => (v ? monthLabel(v, locale.value) : none)

  const changeText = ({ field, old, new: next }) => {
    const [part, key, ...rest] = field.split('.')
    if (part === 'sla' && key === 'targets') {
      const [priority, clock] = rest
      return t(`${S}.changes.target`, {
        priority: t(`${T}.priorities.${priority}`),
        clock: t(`${S}.sla.${clock}`),
        from: duration(Number(old)),
        to: duration(Number(next)),
      })
    }
    if (part === 'sla' && key === 'matrix') {
      const [impact, urgency] = rest
      const name = n => t(`${T}.priorities.${PRIORITY_BY_NUMBER[Number(n) - 1]}`)
      return t(`${S}.changes.matrix`, {
        impact: t(`${T}.levels.${impact}`),
        urgency: t(`${T}.levels.${urgency}`),
        from: name(old),
        to: name(next),
      })
    }
    if (part === 'sla' && key === 'escalateTo')
      return t(`${S}.changes.escalateTo`, { from: person(old), to: person(next) })
    if (part === 'sla' && key === 'warnPct')
      return t(`${S}.changes.warnPct`, { from: old, to: next })
    if (part === 'sla') return t(`${S}.changes.${key}`, { from: onOff(old), to: onOff(next) })
    const queue = queueNames[key] || key
    return rest[0] === 'ownerID'
      ? t(`${S}.changes.owner`, { queue, from: person(old), to: person(next) })
      : t(`${S}.changes.review`, { queue, from: month(old), to: month(next) })
  }
  return { changeText }
}
