import { useConfirmDelete, usePermissions, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, unref } from 'vue'
import { useI18n } from 'vue-i18n'

// Every register item's ⋮ menu: the register's own actions, then Permissions
// on the item's own RBAC resource for whoever may grant, then Delete, asked
// first. The card (CCard `items`) and its list row share the list.
//
// `registerMenu` builds a register's `menuOf(item)` from what it knows: its
// resource type, how to name and delete an item, whether the version can be
// edited, whether the person may delete an item (its own canDelete unless
// told otherwise) and its own actions; a register whose delete already asks first
// passes it as `onDelete` instead of `remove`. `recordsMenu` does the same for a register
// loaded through useRecords, whose `destroy` deletes. `tail` is the closing
// Permissions and Delete alone, for a register that builds its own list.
export function useItemMenu() {
  const { t } = useI18n()
  const { open } = usePermissions()
  const { confirmDelete } = useConfirmDelete()
  const rbac = useRBACStore()
  const $toast = inject('$toast', null)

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

  // Deletes once confirmed; `remove` does the work, `after` runs once it is
  // done. Without a `message` the confirmation names the item.
  const confirmRemove = ({ name, header = '', message = '', remove, after = () => {} }) =>
    confirmDelete({
      header,
      message: message || t('project.console.register.deleteConfirm', { name }),
      onConfirm: async () => {
        try {
          await remove()
          after()
        } catch (err) {
          $toast?.toastErrorHandler(t('project.console.panel.deleteFailed'))(err)
        }
      },
    })

  const registerMenu =
    ({
      type,
      idOf = item => item.id,
      nameOf,
      editable,
      canGrant = null,
      canDelete = item => !!item?.canDelete,
      remove = null,
      onDelete = null,
      header = () => '',
      message = () => '',
      actions = () => [],
    }) =>
    item => {
      const name = nameOf(item)
      const deletes = unref(editable) && canDelete(item) && !!(remove || onDelete)
      return [
        ...actions(item),
        ...tail({
          resource: `${type}/${idOf(item)}`,
          name,
          canGrant: canGrant ? canGrant(item) : mayGrant.value,
          onDelete: !deletes
            ? null
            : onDelete
              ? () => onDelete(item)
              : () =>
                  confirmRemove({
                    name,
                    header: header(name),
                    message: message(name),
                    remove: () => remove(item),
                  }),
        }),
      ]
    }

  const recordsMenu = (records, opts) =>
    registerMenu({ remove: item => records.destroy(item.id), ...opts })

  const label = name => t('project.console.register.itemActions', { name })

  return { tail, label, mayGrant, confirmRemove, registerMenu, recordsMenu }
}
