import { resourceKind } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { typeSection } from '../../project/config/requests'
import { stageByKey } from '../../project/config/stages'
import { useRoleText } from '../../project/composables/useRoleText'

const MANAGE = stageByKey('manage').sections

// A Today item's kind as Home draws it, in the Now card, the After list and on
// the day line: the icon and hue of a request's Service Desk section, of a
// project for an approval, or of reminders; and the kind's name.
export function useItemTile() {
  const { t } = useI18n()
  const { stageName } = useRoleText()

  return item => {
    if (item.kind === 'request') {
      const type = item.row.request.type
      const cat = MANAGE.find(s => s.key === typeSection(type))
      return {
        icon: cat?.icon || resourceKind('system:project-request')?.icon,
        hue: cat?.hue || 'gray',
        label: t(`project.console.requests.kinds.${type}`),
      }
    }
    if (item.kind === 'approval')
      return {
        icon: resourceKind('system:project')?.icon,
        hue: 'violet',
        label: stageName(item.approval.gate),
      }
    return {
      icon: resourceKind('system:reminder')?.icon || 'pi pi-clock',
      hue: 'amber',
      label: t('home.today.reminder'),
    }
  }
}
