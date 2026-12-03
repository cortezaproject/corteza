import { userAvatarPerson } from '@planetcrust/human-vue'
import { inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { projectStatus } from '../config/projects'
import { withNames } from '../config/people'
import { versionLabel } from '../stores/console'
import { useRoleText } from './useRoleText'

// How a project shows on the landing, as a card or a list row: its status
// pill's text (a live one names its version) and its members as avatars, each
// titled with the roles they hold; one the reader cannot see is a '?'.
export function useProjectFace() {
  const { t } = useI18n()
  const { roleName } = useRoleText()
  const $SystemAPI = inject('$SystemAPI', null)

  const statusLabel = project => {
    const { key, tone } = projectStatus(project)
    const label = t(`project.console.card.status.${key}`)
    return tone === 'live' ? `${label} ${versionLabel(project)}` : label
  }

  // "Kai Tan · Builder, Project Owner".
  const holderLine = m =>
    m.roles?.length ? `${m.name} · ${m.roles.map(roleName).join(', ')}` : m.name

  const memberPeople = members =>
    withNames(members, t('project.console.people.hidden')).map(m => ({
      ...userAvatarPerson($SystemAPI?.baseURL || '', {
        userID: m.id,
        name: m.name,
        meta: m.meta,
        hidden: m.hidden,
      }),
      tooltip: holderLine(m),
    }))

  return { statusLabel, memberPeople }
}
