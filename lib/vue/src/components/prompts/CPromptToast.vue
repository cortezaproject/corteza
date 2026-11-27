<!-- The prompts are cards in the app's toast stack (CToastStack); this draws nothing itself. -->
<template><slot /></template>

<script setup lang="ts">
import { computed, getCurrentInstance, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useToastStackStore } from '../../stores/useToastStackStore'
import { useWorkflowPromptsStore } from '../../stores/useWorkflowPromptsStore'
import definitions from './kinds'
import { isBlocking, promptToastKind, pVal } from './utils'

const props = defineProps({
  hideToasts: {
    type: Boolean,
    default: false,
  },
})

const DEFAULT_TIMEOUT_SEC = 7

const store = useWorkflowPromptsStore()
const stack = useToastStackStore()
const instance = getCurrentInstance()
const { t, te } = useI18n()
const tF = (key: string, fallback: string): string => (te(key) ? t(key) : fallback)

const passivePrompts = ref<any[]>([])
const hasFocus = ref(document.hasFocus())
let observer = 0
const passiveTimers = new Map<string, number>()

const withHandlers = computed(() => {
  return (hasFocus.value ? store.prompts : [])
    .filter(({ ref }) => !!definitions[ref]?.handler)
    .map(prompt => ({ ...definitions[prompt.ref], prompt }))
})

const withComponents = computed(() => {
  return (hasFocus.value ? store.prompts : [])
    .filter(({ ref }) => !!definitions[ref]?.component)
    .map(prompt => ({ ...definitions[prompt.ref], prompt }))
})

// A blocking prompt is the dialog's, never a toast's.
const activePrompts = computed(() =>
  withComponents.value.filter(({ passive, prompt }: any) => !passive && !isBlocking(prompt)),
)

const toasts = computed(() => {
  if (props.hideToasts) return []
  const live = store.isActive
    ? passivePrompts.value
    : [...passivePrompts.value, ...activePrompts.value]
  return live
})

watch(withHandlers, async handlers => {
  if (!handlers.length) {
    return
  }

  const { handler, prompt } = handlers[0]
  await store.resume(prompt, {})
  await handler?.call(instance?.proxy, prompt.payload)
})

watch(
  withComponents,
  next => {
    next.forEach(entry => {
      if (
        entry.passive &&
        !passivePrompts.value.some(({ prompt }) => prompt.stateID === entry.prompt.stateID)
      ) {
        passivePrompts.value.push(entry)
        schedulePassiveAutoHide(entry)
      }
    })
  },
  { immediate: true },
)

const stackID = (entry: any) => `prompt:${entry.prompt.stateID}`

// Every toast prompt is a card in the stack, ahead of passive messages while
// it waits for an answer; closing the card hides or cancels it.
watch(
  toasts,
  next => {
    const live = new Set(next.map(stackID))
    stack.items
      .filter(it => it.id.startsWith('prompt:') && !live.has(it.id))
      .forEach(it => stack.remove(it.id, { silent: true }))

    next.forEach(entry => {
      const id = stackID(entry)
      if (stack.items.some(it => it.id === id)) return
      stack.push({
        id,
        kind: promptToastKind(entry.prompt.payload),
        title: getTitle(entry.prompt),
        leads: !entry.passive,
        component: entry.component,
        bind: () => ({ payload: entry.prompt.payload, loading: store.isLoading }),
        on: { submit: (input: any) => resumePrompt(entry.prompt, input) },
        onClose: () => handleHide(entry),
      })
    })
  },
  { immediate: true },
)

function getTitle(prompt: any) {
  return pVal(prompt.payload, 'title', tF('prompt.title.single', 'Workflow prompt')) as string
}

function schedulePassiveAutoHide(entry: any) {
  const stateID = entry.prompt.stateID
  if (passiveTimers.has(stateID)) return
  const timeoutSec = pVal(entry.prompt.payload, 'timeout', DEFAULT_TIMEOUT_SEC) as number
  if (!timeoutSec || timeoutSec <= 0) return
  const handle = window.setTimeout(() => {
    passiveTimers.delete(stateID)
    removePassive(entry.prompt)
  }, timeoutSec * 1000)
  passiveTimers.set(stateID, handle)
}

function clearPassiveTimer(stateID: string) {
  const handle = passiveTimers.get(stateID)
  if (handle) {
    window.clearTimeout(handle)
    passiveTimers.delete(stateID)
  }
}

async function removePassive(prompt: any) {
  passivePrompts.value = passivePrompts.value.filter(
    ({ prompt: p }) => p.stateID !== prompt.stateID,
  )
  await store.clear(prompt)
}

async function resumePrompt(prompt: any, input: any) {
  const keep = !!input?.keep
  const payload = keep ? {} : input
  await store.resume(prompt, payload)
}

async function handleHide(entry: any) {
  clearPassiveTimer(entry.prompt.stateID)
  if (entry.passive) {
    await removePassive(entry.prompt)
    return
  }

  await store.cancel(entry.prompt)
}

onMounted(() => {
  observer = window.setInterval(() => {
    hasFocus.value = document.hasFocus()
  }, 1000)
})

onBeforeUnmount(() => {
  stack.clear(it => it.id.startsWith('prompt:'))
  if (observer) {
    window.clearInterval(observer)
  }
  passiveTimers.forEach(handle => window.clearTimeout(handle))
  passiveTimers.clear()
})
</script>
