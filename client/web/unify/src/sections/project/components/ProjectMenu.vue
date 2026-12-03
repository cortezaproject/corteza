<template>
  <MoreMenu
    card
    :groups="groups"
    :label="$t('project.console.card.actions', { name: projectName(project, $t) })"
    :test-id="`project-menu-${project.projectID}`"
    @select="onSelect"
  />
</template>

<script setup>
import { computed } from 'vue'
import { useProjectActions } from '../composables/useProjectActions'
import { moreMenuItems } from '../config/moreMenu'
import { projectName } from '../config/projects'
import { toVersion, useConsoleStore } from '../stores/console'
import MoreMenu from './MoreMenu.vue'

// A landing project's ⋮ menu, on its card and its List view row: the top
// bar's More options for the version shown, built from what the list said
// the viewer may do with it (`viewer`). Export, Permissions and Delete run
// here, a deleted version reloading the list; a log is emitted for the
// landing to open.
const props = defineProps({
  project: { type: Object, required: true },
})

const emit = defineEmits(['select'])

const store = useConsoleStore()
const actions = useProjectActions()

const groups = computed(() => {
  const v = props.project.viewer
  return moreMenuItems({
    version: toVersion(props.project).label,
    canExport: !!props.project.canExportProject,
    canGrant: actions.canGrant.value,
    reads: area => !!v && (v.readsAll || v.reads.includes(area)),
    deletes: v?.deletes || '',
  })
})

const onSelect = item => {
  const p = props.project
  if (item.key === 'export') return actions.exportVersion(p)
  if (item.key === 'permissions') return actions.permissionsOf(p)
  if (item.key === 'delete')
    return actions.deleteVersion(p, next => next && store.load(), p.viewer?.deletes)
  emit('select', p, item)
}
</script>
