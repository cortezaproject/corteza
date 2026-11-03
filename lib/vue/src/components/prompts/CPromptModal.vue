<template>
  <CDialog
    v-model:visible="opened"
    :title="currentTitle"
    :closable="!blocking"
    :close-on-escape="!blocking"
    :dismissable-mask="false"
  >
    <component
      :is="shown.component"
      v-if="shown"
      :key="shown.prompt.stateID"
      :payload="shown.prompt.payload"
      :loading="store.isLoading"
      @submit="handleSubmit"
    />

    <div v-else class="flex flex-col gap-2">
      <Button
        v-for="entry in list"
        :key="entry.prompt.stateID"
        severity="secondary"
        variant="text"
        class="!justify-start"
        @click="store.activate(entry.prompt)"
      >
        <span class="flex items-baseline gap-2 min-w-0">
          <span class="truncate">{{ entry.title }}</span>
          <time
            v-if="entry.age"
            class="text-muted-color text-sm shrink-0"
            :datetime="entry.prompt.createdAt"
          >
            {{ entry.age }}
          </time>
        </span>
      </Button>
    </div>

    <template v-if="current && !blocking" #footer>
      <Button
        size="small"
        severity="secondary"
        variant="text"
        :label="tF('general.label.back', 'Back to list')"
        @click="store.activate(true)"
      />
    </template>
  </CDialog>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWorkflowPromptsStore } from '../../stores/useWorkflowPromptsStore'
import definitions from './kinds'
import { isBlocking, pVal } from './utils'

const store = useWorkflowPromptsStore()
const { t, te } = useI18n()
const tF = (key, fallback) => (te(key) ? t(key) : fallback)

// A blocking prompt opens by itself and holds the dialog until it is answered:
// no close button, Esc and the backdrop do nothing. The oldest goes first.
const opened = computed({
  get: () => !!blocking.value || store.isActive,
  set: value => {
    if (blocking.value) return
    if (!value) {
      store.deactivate()
    } else {
      store.activate()
    }
  },
})

const list = computed(() => {
  return store.prompts
    .filter(({ ref }) => !!definitions[ref]?.component && !definitions[ref]?.passive)
    .map(prompt => ({
      ...definitions[prompt.ref],
      prompt,
      title: pVal(prompt.payload, 'title', tF('prompt.title.single', 'Workflow prompt')),
      age: relativeTime(prompt.createdAt),
    }))
})

const current = computed(() => {
  if (!store.current) {
    return undefined
  }

  return list.value.find(({ prompt }) => prompt.stateID === store.current?.stateID)
})

const blocking = computed(() =>
  list.value
    .filter(({ prompt }) => isBlocking(prompt))
    .sort((a, b) =>
      String(a.prompt.createdAt || '').localeCompare(String(b.prompt.createdAt || '')),
    )
    .at(0),
)

const shown = computed(() => blocking.value || current.value)

const currentTitle = computed(
  () => shown.value?.title || tF('prompt.title.list', 'Workflow prompts'),
)

async function handleSubmit(input) {
  if (!shown.value) {
    return
  }

  await store.resume(shown.value.prompt, input)
}

function relativeTime(value) {
  if (!value) return ''
  const then = new Date(value).getTime()
  if (Number.isNaN(then)) return ''
  const diffSec = Math.round((then - Date.now()) / 1000)
  const abs = Math.abs(diffSec)
  const rtf = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' })
  if (abs < 60) return rtf.format(diffSec, 'second')
  if (abs < 3600) return rtf.format(Math.round(diffSec / 60), 'minute')
  if (abs < 86400) return rtf.format(Math.round(diffSec / 3600), 'hour')
  return rtf.format(Math.round(diffSec / 86400), 'day')
}
</script>
