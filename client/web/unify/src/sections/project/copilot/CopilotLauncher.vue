<template>
  <button
    v-if="offered"
    type="button"
    class="inline-flex items-center gap-2 h-9 px-3 rounded-lg ring-1 ring-inset text-sm font-semibold whitespace-nowrap"
    :class="CLASSES"
    :disabled="opening"
    data-test-id="copilot-open"
    @click="open"
  >
    <i class="pi text-xs" :class="opening ? 'pi-spin pi-spinner' : 'pi-sparkles'" />
    {{ $t('project.console.copilot.title') }}
  </button>
</template>

<script setup>
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { hue } from '@planetcrust/human-vue'
import { useConsoleStore } from '../stores/console'
import { useCopilotStore } from '../stores/copilot'
import { flowByKey } from './flows'

// A section's Co-pilot button: shown when the section's flow is offered
// here, and opens it.
const props = defineProps({
  flow: { type: String, required: true },
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})

const CLASSES = [hue('purple').bg, hue('purple').text, hue('purple').ring].join(' ')

const { t } = useI18n()
const $toast = inject('$toast', null)
const $ComposeAPI = inject('$ComposeAPI', null)
const $SystemAPI = inject('$SystemAPI', null)
const $AutomationAPI = inject('$AutomationAPI', null)
const copilot = useCopilotStore()
const consoleStore = useConsoleStore()

const opening = ref(false)

const offered = computed(
  () => !!flowByKey(props.flow)?.available({ project: props.project, editable: props.editable }),
)

const open = async () => {
  opening.value = true
  try {
    await copilot.open(props.flow, consoleStore.rootOf(props.project), {
      project: props.project,
      consoleStore,
      composeAPI: $ComposeAPI,
      systemAPI: $SystemAPI,
      automationAPI: $AutomationAPI,
    })
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.copilot.openFailed'))(err)
  } finally {
    opening.value = false
  }
}
</script>
