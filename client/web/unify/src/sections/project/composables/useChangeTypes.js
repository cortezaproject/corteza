import { useI18n } from 'vue-i18n'
import { useSlaText } from '../components/requests/useSla'
import { approvalTargets } from '../config/sla'
import { useConsoleStore } from '../stores/console'

const A = 'project.console.approvals'

// A gate request's change type and decision clock in words: the desk's
// current target for a type ("3 days", "4 hours"), a request's own target
// from the minutes it was given, and where its clock stands.
export const useChangeTypes = () => {
  const { t } = useI18n()
  const store = useConsoleStore()
  const { duration } = useSlaText()

  const days = n => t(`${A}.target.days`, { n }, n)
  const hours = n => t(`${A}.target.hours`, { n }, n)

  const targetOf = type => {
    const a = approvalTargets(store.deskApprovalTargets)
    return type === 'emergency' ? hours(a.emergencyHours) : days(a.normalDays)
  }

  const targetText = minutes =>
    minutes % 1440 === 0
      ? days(minutes / 1440)
      : minutes % 60 === 0
        ? hours(minutes / 60)
        : duration(minutes)

  const clockText = c => t(`${A}.clock.${c.state}`, { time: duration(c.minutes) })

  return { days, hours, targetOf, targetText, clockText }
}
