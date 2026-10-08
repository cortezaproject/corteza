<template>
  <button
    v-if="offered"
    type="button"
    class="inline-flex items-center gap-2 h-9 px-3 rounded-lg ring-1 ring-inset text-sm font-semibold whitespace-nowrap"
    :class="CLASSES"
    :disabled="opening"
    data-test-id="companion-open"
    @click="open"
  >
    <i class="pi text-xs" :class="opening ? 'pi-spin pi-spinner' : 'pi-sparkles'" />
    {{ $t('project.console.companion.title') }}
  </button>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { hue } from '@planetcrust/human-vue'
import { useConsoleStore } from '../stores/console'
import { useCompanionStore } from '../stores/companion'
import { flowByKey } from './flows'

// A section's Companion button: shown when the section's flow is offered
// here, and opens it. With `intro` set (the section is loaded and holds
// nothing yet) it opens the flow by itself, once per flow in this browser;
// with `introScope` too, once per flow and scope (a project), and a flow
// marked seen as a whole stays seen everywhere.
const props = defineProps({
  flow: { type: String, required: true },
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  intro: { type: Boolean, default: false },
  introScope: { type: String, default: '' },
})

const CLASSES = [hue('purple').bg, hue('purple').text, hue('purple').ring].join(' ')

const { t } = useI18n()
const $toast = inject('$toast', null)
const $ComposeAPI = inject('$ComposeAPI', null)
const $SystemAPI = inject('$SystemAPI', null)
const $AutomationAPI = inject('$AutomationAPI', null)
const companion = useCompanionStore()
const consoleStore = useConsoleStore()

const opening = ref(false)

const offered = computed(
  () => !!flowByKey(props.flow)?.available({ project: props.project, editable: props.editable }),
)

const open = async () => {
  opening.value = true
  try {
    await companion.open(props.flow, consoleStore.rootOf(props.project), {
      project: props.project,
      consoleStore,
      composeAPI: $ComposeAPI,
      systemAPI: $SystemAPI,
      automationAPI: $AutomationAPI,
    })
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.companion.openFailed'))(err)
  } finally {
    opening.value = false
  }
}

// The flows whose intro this browser has shown, as { [flow]: true } or
// { ["flow:scope"]: true }.
const INTRO_KEY = 'project.companion.introSeen'

const introEntry = computed(() =>
  props.introScope ? `${props.flow}:${props.introScope}` : props.flow,
)

const introSeen = () => {
  try {
    return JSON.parse(localStorage.getItem(INTRO_KEY) || '{}') || {}
  } catch {
    return {}
  }
}

const markIntroSeen = () => {
  try {
    localStorage.setItem(INTRO_KEY, JSON.stringify({ ...introSeen(), [introEntry.value]: true }))
  } catch {
    // Without storage the intro shows again next time.
  }
}

watch(
  () => offered.value && props.intro,
  due => {
    const seen = introSeen()
    if (!due || seen[props.flow] || seen[introEntry.value]) return
    markIntroSeen()
    open()
  },
  { immediate: true },
)
</script>
