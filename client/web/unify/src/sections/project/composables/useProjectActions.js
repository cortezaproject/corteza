import { useConfirmDelete, usePermissions, useRBACStore } from '@planetcrust/human-vue'
import { saveAs } from 'file-saver'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { projectName } from '../config/projects'
import { toVersion, useConsoleStore, versionLabel } from '../stores/console'

// What a project version's More options menu does, wherever it is opened (the
// shell's top bar, a landing card): export its bundle, open its permissions,
// delete it once confirmed.
export function useProjectActions() {
  const { t } = useI18n()
  const store = useConsoleStore()
  const $SystemAPI = inject('$SystemAPI')
  const $toast = inject('$toast', null)
  const { confirmDelete } = useConfirmDelete()
  const { open: openPermissions } = usePermissions()
  const rbac = useRBACStore()

  const canGrant = computed(() => rbac.can('system/', 'grant'))

  // What a version's Delete takes, for whoever may delete the project: the
  // project when the version is its chain's only one, else a draft (the
  // chain's first version is never one once there are more). Nothing until
  // the chain's versions are listed.
  const deletesOf = p => {
    if (!p?.canDeleteProject || !store.hasVersions(store.rootOf(p))) return ''
    if (store.versionsFor(p).length <= 1) return 'project'
    return toVersion(p).state === 'draft' ? 'version' : ''
  }

  // The version saved as a bundle (.zip) named by handle and version: the
  // project package and the files it reads. A failed export comes back as JSON.
  const exportVersion = async p => {
    if (!p) return
    try {
      const res = await $SystemAPI.api().request({
        method: 'get',
        responseType: 'blob',
        url: $SystemAPI.projectExportPackageBundleEndpoint({ projectID: String(p.projectID) }),
      })
      const blob = res.data
      if ((blob.type || '').includes('json')) {
        const body = JSON.parse(await blob.text())
        throw new Error(body?.error?.message || t('project.console.version.exportFailed'))
      }
      const base = `${p.handle || 'project'}-v${(Number(p.revision) || 0) + 1}`
      saveAs(blob, `${base.replace(/[/\\?%*:|"<>]/g, '')}.zip`)
    } catch (err) {
      $toast?.toastErrorHandler(t('project.console.version.exportFailed'))(err)
    }
  }

  const permissionsOf = p => {
    const name = projectName(p, t)
    return openPermissions({
      resource: `corteza::system:project/${p.projectID}`,
      title: name,
      target: name,
    })
  }

  // Deletes the draft, or the project when it is its only version, once
  // confirmed. `onDeleted` gets the version that opens next, or null when the
  // project went. `deletes` is what the delete takes, when known otherwise
  // than from the chain's listed versions.
  const deleteVersion = (p, onDeleted = () => {}, deletes = deletesOf(p)) => {
    if (!p || !deletes) return
    const whole = deletes === 'project'
    const label = versionLabel(p)
    const name = projectName(p, t)
    const parent = store.projectById(p.parentRevisionID)
    confirmDelete({
      header: whole
        ? t('project.console.version.deleteProject')
        : t('project.console.version.deleteHeader', { version: label }),
      message: whole
        ? t('project.console.version.deleteProjectConfirm', { version: label, name })
        : t('project.console.version.deleteConfirm', {
            version: label,
            name,
            next: parent ? versionLabel(parent) : t('project.console.version.current'),
          }),
      onConfirm: async () => {
        try {
          const next = await store.deleteVersion(p)
          $toast?.toastSuccess?.(
            next
              ? t('project.console.version.deleted', { version: label })
              : t('project.console.version.projectDeleted', { name }),
          )
          await onDeleted(next)
        } catch (err) {
          $toast?.toastErrorHandler(t('project.console.version.deleteFailed'))(err)
        }
      },
    })
  }

  return { canGrant, deletesOf, exportVersion, permissionsOf, deleteVersion }
}
