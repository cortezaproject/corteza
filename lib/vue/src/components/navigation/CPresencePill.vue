<template>
  <CAvatarStack
    v-if="shown.length"
    :people="shown"
    :max="3"
    size="md"
    data-test-id="presence-pill"
  />
</template>

<script setup lang="ts">
import { computed, inject, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CAvatarStack from '../avatar/CAvatarStack.vue'
import { usePresenceStore, type PresencePerson } from '../../stores/usePresenceStore'
import { useUserResolver } from '../../composables/useUserResolver'
import { resourceSubjectKey } from '../../utils/resourceSubject'
import { userAvatarPerson, type AvatarPerson } from '../../utils/avatars'

// Who else is on this page, in the topbar: the people the presence store
// reports, as avatars the height of the other topbar controls, each with a
// primary border and a delayed tooltip saying they are here or editing what
// the page has open. Three, then "+N" naming the rest; nothing when the user
// is alone. The shell mounts it once.
const { t, te } = useI18n()
const store = usePresenceStore()
const { resolveUsers, findCached } = useUserResolver()
const $SystemAPI = inject<any>('$SystemAPI', null)

watch(
  () => store.people.map(p => p.id),
  ids => void (ids.length && resolveUsers(ids)),
  { immediate: true },
)

// What the page has open, by the kind of its first resource.
const subject = computed(() => {
  const key = store.resources.length ? resourceSubjectKey(store.resources[0]) : ''
  return key && te(key) ? t(key) : t('general.liveChange.resource')
})

function tooltip(p: PresencePerson, name: string): string {
  return p.activity === 'editing'
    ? t('general.presence.editingHere', { name, subject: subject.value })
    : t('general.presence.alsoHere', { name })
}

const shown = computed<AvatarPerson[]>(() =>
  store.people.map(p => {
    const u = findCached(p.id)
    const base: AvatarPerson = u
      ? userAvatarPerson($SystemAPI?.baseURL || '', u)
      : { id: p.id, name: p.name || store.nameOf(p.id) || p.id }
    return { ...base, tooltip: tooltip(p, base.name), highlight: true }
  }),
)
</script>
