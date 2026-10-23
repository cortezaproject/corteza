<template>
  <Select
    :model-value="projectID"
    :options="projectOptions"
    option-label="label"
    option-value="value"
    size="small"
    disabled
    :aria-label="$t(`${D}.project`)"
    data-test-id="desk-project"
  />
  <Select
    :model-value="version"
    :options="versionChoices"
    option-label="label"
    option-value="value"
    size="small"
    :aria-label="$t(`${D}.version`)"
    data-test-id="desk-version"
    @update:model-value="store.setDeskVersion(project, $event)"
  />
</template>
<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { versionOptions } from '../../config/desk'
import { currentVersion, useConsoleStore } from '../../stores/console'

// The desk's project and version filters: the project locked to the one in
// the console, the version the console shows until another is picked.
const props = defineProps({
  project: { type: Object, required: true },
})

const D = 'project.console.desk'
const { t } = useI18n()
const store = useConsoleStore()

const projectID = computed(() => String(props.project?.projectID || ''))
const projectOptions = computed(() => [
  { value: projectID.value, label: props.project?.name || props.project?.handle || '' },
])
const versions = computed(() => store.versionsFor(props.project))
const version = computed(() => store.deskVersion(props.project))
const versionChoices = computed(() =>
  versionOptions(versions.value, currentVersion(versions.value)).map(o => ({
    value: o.value,
    label: t(`${D}.versions.${o.kind}`, { version: o.version }),
  })),
)
</script>
