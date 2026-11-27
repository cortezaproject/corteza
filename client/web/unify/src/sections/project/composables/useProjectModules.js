import { computed, inject, ref, unref } from 'vue'
import { userFields } from '../config/dataLayer'
import { listAll } from '@/utils/listAll'

// The modules of a project's namespace with their own fields, as the module
// and field chips show them: id, name, handle, meta (for the module's icon and
// hue) and each field's name, label, kind and whether it is required.
export function useProjectModules(project) {
  const $ComposeAPI = inject('$ComposeAPI')
  const modules = ref([])
  const namespaceID = computed(() => unref(project)?.config?.namespaceID || '')

  async function load() {
    if (!namespaceID.value) return
    const { set = [] } = await listAll($ComposeAPI, 'moduleList', {
      namespaceID: namespaceID.value,
      limit: 1000,
    })
    modules.value = (set || [])
      .map(m => ({
        id: String(m.moduleID),
        name: m.name || m.handle,
        handle: m.handle,
        meta: m.meta,
        fields: userFields(m).map(f => ({
          name: f.name,
          label: f.label || '',
          kind: f.kind,
          isRequired: !!f.isRequired,
        })),
      }))
      .sort((a, b) => a.name.localeCompare(b.name))
  }

  // A module by id; one the project no longer holds shows by its id.
  const moduleOf = id => modules.value.find(m => m.id === id) || { id, name: id, fields: [] }

  return { modules, load, moduleOf }
}
