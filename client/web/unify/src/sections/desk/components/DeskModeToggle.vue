<template>
  <CSegmented
    :model-value="mode"
    :options="options"
    fluid
    test-id="desk-mode"
    @update:model-value="go"
  />
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { rememberDeskMode } from '../../project/config/compliance'

const { CSegmented } = components

// The Service Desk's two modes over the same projects: the service desk's
// requests, or what the project owes its regulators. The one picked is
// remembered, so the desk reopens on it; the project picked stays.
const props = defineProps({
  mode: { type: String, required: true },
})

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const options = computed(() => [
  {
    value: 'service',
    label: t('project.console.compliance.modes.service'),
  },
  {
    value: 'compliance',
    label: t('project.console.compliance.modes.compliance'),
  },
])

const go = mode => {
  if (mode === props.mode) return
  rememberDeskMode(mode)
  const project = route.query.project
  router.push({
    name: mode === 'compliance' ? 'desk.compliance' : 'desk',
    query: project ? { project } : {},
  })
}
</script>
