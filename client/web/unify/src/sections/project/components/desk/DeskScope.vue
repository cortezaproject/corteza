<template>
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

// The desk's version filter inside a project: the version the console shows
// until another is picked.
const props = defineProps({
  project: { type: Object, required: true },
})

const D = 'project.console.desk'
const { t } = useI18n()
const store = useConsoleStore()

const versions = computed(() => store.versionsFor(props.project))
const version = computed(() => store.deskVersion(props.project))
const versionChoices = computed(() =>
  versionOptions(versions.value, currentVersion(versions.value)).map(o => ({
    value: o.value,
    label: t(`${D}.versions.${o.kind}`, { version: o.version }),
  })),
)
</script>
