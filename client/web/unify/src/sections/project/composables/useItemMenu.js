import { usePermissions, useRBACStore } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

// The end of every register item's ⋮ menu: Permissions on the item's own RBAC
// resource, for whoever may grant, then Delete, whose `onDelete` asks first.
// A register puts its own actions in front; the card and its list row share
// the list.
export function useItemMenu() {
  const { t } = useI18n()
  const { open } = usePermissions()
  const rbac = useRBACStore()

  const mayGrant = computed(() => rbac.can('system/', 'grant'))

  const tail = ({ resource, name, canGrant = mayGrant.value, onDelete = null }) => [
    ...(canGrant && resource
      ? [
          {
            key: 'permissions',
            label: t('general.label.permissions'),
            icon: 'pi pi-lock',
            command: () => open({ resource, title: name, target: name }),
          },
        ]
      : []),
    ...(onDelete
      ? [
          {
            key: 'delete',
            label: t('general.label.delete'),
            icon: 'pi pi-trash',
            danger: true,
            command: onDelete,
          },
        ]
      : []),
  ]

  const label = name => t('project.console.register.itemActions', { name })

  return { tail, label, mayGrant }
}
