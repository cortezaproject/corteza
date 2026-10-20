<template>
  <div
    v-if="change"
    role="status"
    class="flex flex-wrap items-center gap-3 px-5 py-2 border-b border-blue-300 bg-blue-50 text-blue-950 dark:bg-blue-950 dark:border-blue-800 dark:text-blue-100"
    data-test-id="live-change-strip"
  >
    <CAvatar
      v-if="person"
      :name="person.name"
      :src="person.src"
      :color="person.color"
      :bg-color="person.bgColor"
    />
    <div class="flex-1 min-w-0 whitespace-normal break-words" data-test-id="live-change-body">
      <span class="font-semibold">{{ headline }}</span>
      {{ ' ' }}
      <span>{{ t('general.liveChange.body') }}</span>
    </div>
    <Button
      :label="t('general.liveChange.keep')"
      severity="info"
      outlined
      size="small"
      :disabled="busy"
      data-test-id="live-change-keep"
      @click="store.dismiss(change.resource)"
    />
    <Button
      :label="t('general.liveChange.reload')"
      severity="info"
      size="small"
      :loading="busy"
      data-test-id="live-change-reload"
      @click="reload"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Button from 'primevue/button'
import CAvatar from '../avatar/CAvatar.vue'
import { usePresenceStore } from '../../stores/usePresenceStore'
import { useUserResolver } from '../../composables/useUserResolver'
import { userAvatarPerson } from '../../utils/avatars'

// The strip beneath the topbar when somebody else wrote a resource a screen
// here has open: who, what kind of thing, and the choice to take their version
// (the screen's own loader) or keep editing. The shell mounts it once.
const store = usePresenceStore()
const { t, te } = useI18n()
const { resolveUsers, findCached } = useUserResolver()
const $SystemAPI = inject<any>('$SystemAPI', null)

const change = computed(() => store.latestChange)
const busy = ref(false)

watch(
  () => change.value?.actorID,
  id => void (id && resolveUsers([id])),
  { immediate: true },
)

const person = computed(() => {
  const c = change.value
  const u = c?.actorID ? findCached(c.actorID) : null
  if (u) return userAvatarPerson($SystemAPI?.baseURL || '', u)
  const name = c?.actorName || (c?.actorID ? store.nameOf(c.actorID) : '')
  return name ? { id: c!.actorID, name } : null
})

// The resource type names the thing: "corteza::compose:module/1/2" → module.
const subject = computed(() => {
  const type = change.value?.resource.split('/')[0]?.split(':').pop() ?? ''
  const name = type.replace(/-(\w)/g, (_, c) => c.toUpperCase())
  const key = `general.editor.conflict.subject.${name === 'ngAutomation' ? 'taq' : name}`
  return te(key) ? t(key) : t('general.liveChange.resource')
})

const headline = computed(() => {
  const c = change.value
  if (!c) return ''
  const who = person.value?.name || t('general.liveChange.someone')
  const key = c.agentID
    ? 'agent'
    : c.action === 'delete'
      ? 'deleted'
      : c.action === 'undelete'
        ? 'restored'
        : 'saved'
  return t(`general.liveChange.${key}`, { who, subject: subject.value })
})

async function reload() {
  if (!change.value) return
  busy.value = true
  try {
    await store.reload(change.value.resource)
  } finally {
    busy.value = false
  }
}
</script>
