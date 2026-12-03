import { useI18n } from 'vue-i18n'
import { isProjectAction, memberOf, nameOf, typeOf } from '../config/changelog'
import { listedName } from '../config/people'
import { areaParts, described, phraseOf, slaWords } from '../config/eventLog'
import { stageByKey } from '../config/stages'
import { useConsoleStore } from '../stores/console'
import { useRoleText } from './useRoleText'

const E = 'project.console.eventLog'
const C = 'project.console.changeLog'

const capital = text => text.charAt(0).toUpperCase() + text.slice(1)

// How a log entry of a project version reads, in the event log and the change
// log alike: who did it, where the console shows it, what happened (the thing
// first, then what was done to it) and the names of the keys it changed.
export const useEventWords = () => {
  const { t, te } = useI18n()
  const store = useConsoleStore()
  const { stageName, sectionName, roleName } = useRoleText()

  const userName = id =>
    Number(id)
      ? listedName(id, store.userById, t('project.console.people.hidden'))
      : t(`${E}.system`)
  const who = e => userName(e.actorID)

  const areaLabel = e => {
    const [stage, section] = areaParts(e)
    if (!stage) return t(`${E}.noArea`)
    return section ? `${stageName(stage)} › ${sectionName(section)}` : stageName(stage)
  }

  const areaIcon = e => {
    const [stage, section] = areaParts(e)
    const s = stageByKey(stage)
    return s?.sections.find(x => x.key === section)?.icon || s?.icon || 'pi pi-circle'
  }

  const kindOf = e => {
    const type = typeOf(e.resource).replace(':', '.')
    for (const key of [`${E}.types.${type}`, `${C}.types.${type}`]) if (te(key)) return t(key)
    return ''
  }

  // A membership change names the person and the roles; the project's own
  // actions read by name; a known action as the kind and name of what it was
  // on and what was done to it; anything else as the log wrote it.
  const words = e => {
    const member = memberOf(e)
    if (member?.roleName) {
      const name = userName(member.userID)
      return { object: t(`${C}.roleMember.${e.action}`, { name, role: member.roleName }), done: '' }
    }
    if (isProjectAction(e) && member) {
      const roles = member.roles.map(roleName).join(', ')
      return {
        object: t(`${C}.member.${e.action}`, { name: userName(member.userID), roles }),
        done: '',
      }
    }
    if (isProjectAction(e)) {
      const key = `${C}.project.${e.action}`
      return { object: te(key) ? t(key) : capital(described(e) || e.action), done: '' }
    }
    const phrase = phraseOf(e)
    if (phrase) return { object: t(`${E}.${phrase}`), done: '' }
    const sla = slaWords(e)
    if (sla) {
      const names = sla.userIDs.map(userName).join(', ')
      return {
        object: capital(sla.request || kindOf(e)),
        done: t(`${E}.sla.${sla.key}`, { clock: t(`${E}.sla.clocks.${sla.clock}`), names }),
      }
    }
    const doneKey = `${E}.done.${e.action}`
    const kind = kindOf(e)
    if (!te(doneKey) || !kind) return { object: capital(described(e) || e.action), done: '' }
    const name = nameOf(e)
    return {
      object: capital(name ? t(`${E}.object`, { kind, name }) : kind),
      done: t(doneKey),
    }
  }

  // A changed key in words when the console names it, as recorded otherwise.
  const keyLabel = key => {
    const k = `${C}.keys.${key.replace(/\./g, '_')}`
    return te(k) ? t(k) : key
  }

  return { userName, who, areaLabel, areaIcon, words, keyLabel }
}
