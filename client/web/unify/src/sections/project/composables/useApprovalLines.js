import { hue } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { roleLines } from '../config/approvals'
import { useConsoleStore } from '../stores/console'
import { formatDate } from '../utils/time'

const INBOX = 'project.console.approvals'

const HUE = { signed: 'green', sentBack: 'red', awaiting: 'amber', nobody: 'red' }

// Where each named role stands on a gate request, worded for the viewer: the
// lines of config/approvals.js `roleLines` with their text, text tone and dot.
// A role several people hold is decided by whichever of them signs first.
// `holders` maps a role, and the item it is named on, to the IDs of the users
// holding it.
export function useApprovalLines(holders) {
  const { t, locale } = useI18n()
  const store = useConsoleStore()

  const userName = id => store.userById(id)?.name || t(`${INBOX}.anotherMember`)
  const name = id => (String(id) === String(store.currentUserID) ? t(`${INBOX}.you`) : userName(id))

  const text = (item, line) => {
    if (line.state === 'signed')
      return t(`${INBOX}.role.signed`, {
        name: userName(line.signature.by),
        when: formatDate(line.signature.at, locale.value),
      })
    if (line.state === 'sentBack')
      return t(`${INBOX}.role.sentBack`, { name: userName(item.sentBackBy) })
    if (line.state === 'awaiting')
      return t(`${INBOX}.role.awaiting`, { names: line.ids.map(name).join(t(`${INBOX}.or`)) })
    return t(`${INBOX}.role.${line.state}`)
  }

  const linesOf = item =>
    roleLines(item, role => holders(role, item)).map(line => ({
      ...line,
      text: text(item, line),
      tone: HUE[line.state] ? hue(HUE[line.state]).text : 'text-muted-color',
      dot: hue(HUE[line.state] || 'gray').solid,
      shared: line.state === 'awaiting' && line.ids.length > 1 ? t(`${INBOX}.role.shared`) : '',
    }))

  return { linesOf }
}
