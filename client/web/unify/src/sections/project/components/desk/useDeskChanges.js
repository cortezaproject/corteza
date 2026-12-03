import { useI18n } from 'vue-i18n'
import { useChangeTypes } from '../../composables/useChangeTypes'
import { monthLabel } from '../../config/desk'
import { personName } from '../../config/people'
import { intakeChannels, PRIORITY_BY_NUMBER, providerName } from '../../config/sla'
import { queuesOf, stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import { useSlaText } from '../requests/useSla'

const S = 'project.console.desk.settings'
const T = 'project.console.requests'

// A change to the desk's settings, as the server logs it, in words: "High
// resolution: 8h → 6h", "First line owner: none → Eva Kranjc", "Triage
// advisor: off → on".
export const useDeskChanges = () => {
  const { t, locale } = useI18n()
  const store = useConsoleStore()
  const { duration } = useSlaText()
  const { days, hours } = useChangeTypes()

  const queueNames = Object.fromEntries(
    stageByKey('manage')
      .sections.filter(s => s.group === 'categories')
      .flatMap(c => queuesOf(c.key).map(q => [q.value, t(q.labelKey)])),
  )
  const none = t(`${S}.changes.none`)
  const onOff = v => t(`${S}.changes.${v === 'true' ? 'on' : 'off'}`)
  const person = id => (id ? personName(id, store.userById) : none)
  // "{from} → {to}" of two people, leaving out a side the reader cannot see:
  // `key`, `keyTo`, `keyFrom` or `keyChanged`.
  const personChange = (key, values, old, next) => {
    const from = person(old)
    const to = person(next)
    const side = from && to ? '' : to ? 'To' : from ? 'From' : 'Changed'
    return t(`${S}.changes.${key}${side}`, { ...values, from, to })
  }
  const month = v => (v ? monthLabel(v, locale.value) : none)
  const provider = id =>
    id
      ? providerName(store.deskProviders.find(p => String(p.llmProviderID) === id)) || id
      : t(`${S}.intake.default`)

  const channelName = id => intakeChannels(store.deskIntake).find(c => c.id === id)?.name || id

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
    if (part === 'sla' && key === 'escalateTo') return personChange('escalateTo', {}, old, next)
    if (part === 'sla' && key === 'warnPct')
      return t(`${S}.changes.warnPct`, { from: old, to: next })
    if (part === 'sla') return t(`${S}.changes.${key}`, { from: onOff(old), to: onOff(next) })
    if (part === 'approvals')
      return t(`${S}.changes.${key}`, {
        from: key === 'normalDays' ? days(Number(old)) : hours(Number(old)),
        to: key === 'normalDays' ? days(Number(next)) : hours(Number(next)),
      })
    if (part === 'intake') {
      if (!rest.length)
        return t(`${S}.changes.${next ? 'channelAdded' : 'channelRemoved'}`, { name: next || old })
      if (rest[0] === 'name') return t(`${S}.changes.channelName`, { from: old, to: next })
      return t(`${S}.changes.${rest[0] === 'enabled' ? 'channelEnabled' : 'channelLive'}`, {
        name: channelName(key),
        from: t(`${S}.changes.${old}`),
        to: t(`${S}.changes.${next}`),
      })
    }
    if (part === 'advisor' && key === 'on')
      return t(`${S}.changes.advisorOn`, { from: onOff(old), to: onOff(next) })
    if (part === 'advisor' && key === 'privacy')
      return t(`${S}.changes.advisorPrivacy`, { from: onOff(old), to: onOff(next) })
    if (part === 'advisor' && key === 'providerID')
      return t(`${S}.changes.advisorProvider`, { from: provider(old), to: provider(next) })
    if (part === 'advisor')
      return t(`${S}.changes.advisorModel`, {
        from: old || t(`${S}.intake.ownModel`),
        to: next || t(`${S}.intake.ownModel`),
      })
    const queue = queueNames[key] || key
    return rest[0] === 'ownerID'
      ? personChange('owner', { queue }, old, next)
      : t(`${S}.changes.review`, { queue, from: month(old), to: month(next) })
  }
  return { changeText }
}
