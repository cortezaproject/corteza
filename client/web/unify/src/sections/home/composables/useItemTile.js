import { resourceKind } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { typeSection } from '../../project/config/requests'
import { stageByKey } from '../../project/config/stages'
import { useRoleText } from '../../project/composables/useRoleText'

const MANAGE = stageByKey('manage').sections

// A Today item's kind as Home draws it, in the Now card, the After list and on
// the day line: the icon and hue of a request's Service Desk section (else
// the request kind's), of the project kind for an approval, or of the
// reminder kind; and the kind's name.
export function useItemTile() {
  const { t } = useI18n()
  const { stageName } = useRoleText()

  return item => {
    if (item.kind === 'request') {
      const type = item.row.request.type
      const { icon, hue } =
        MANAGE.find(s => s.key === typeSection(type)) || resourceKind('system:project-request')
      return {
        icon,
        hue,
        label: t(`project.console.requests.kinds.${type}`),
      }
    }
    if (item.kind === 'approval')
      return {
        icon: resourceKind('system:project').icon,
        hue: resourceKind('system:project').hue,
        label: stageName(item.approval.gate),
      }
    return {
      icon: resourceKind('system:reminder').icon,
      hue: resourceKind('system:reminder').hue,
      label: t('home.today.reminder'),
    }
  }
}
