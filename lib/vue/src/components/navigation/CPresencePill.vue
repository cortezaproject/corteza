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

// Who else is near, in the topbar: the people the presence store reports,
// closest first, as avatars the height of the other topbar controls. Someone
// on the same resource shows fully with a primary border, someone elsewhere
// in the same namespace or project fainter, someone in the same section
// fainter still and only when the server says what they have open; each
// avatar's delayed tooltip says where they are and what they are doing, as
// far as this user may know. Three, then "+N" naming the rest; nothing when
// the user is alone. The shell mounts it once.
const props = withDefaults(defineProps<{ section?: string }>(), { section: '' })

const OPACITY: Record<PresencePerson['level'], number> = {
  resource: 1,
  container: 0.6,
  section: 0.35,
}

const { t, te } = useI18n()
const store = usePresenceStore()
const { resolveUsers, findCached } = useUserResolver()
const $SystemAPI = inject<any>('$SystemAPI', null)

watch(
  () => store.people.map(p => p.id),
  ids => void (ids.length && resolveUsers(ids)),
  { immediate: true },
)

const subjectOf = (resource: string) => {
  const key = resourceSubjectKey(resource)
  return te(key) ? t(key) : ''
}

function tooltip(p: PresencePerson, name: string): string {
  const editing = p.activity === 'editing'
  if (p.level === 'resource') {
    if (!editing) return t('general.presence.alsoHere', { name })
    const subject = (p.resource && subjectOf(p.resource)) || t('general.liveChange.resource')
    return t('general.presence.editingHere', { name, subject })
  }
  if (p.label) {
    const subject = p.resource ? subjectOf(p.resource) : ''
    const verb = editing ? 'editing' : 'viewing'
    return subject
      ? t(`general.presence.${verb}`, { name, subject, label: p.label })
      : t(`general.presence.${verb}Untyped`, { name, label: p.label })
  }
  if (p.level === 'container') {
    const container = subjectOf(store.place.container || '')
    if (container) return t('general.presence.inContainer', { name, container })
  }
  return props.section
    ? t('general.presence.inSection', { name, section: props.section })
    : t('general.presence.inConsole', { name })
}

const shown = computed<AvatarPerson[]>(() =>
  store.people
    .filter(p => p.level !== 'section' || p.label)
    .map(p => {
      const u = findCached(p.id)
      const base: AvatarPerson = u
        ? userAvatarPerson($SystemAPI?.baseURL || '', u)
        : { id: p.id, name: p.name || store.nameOf(p.id) || p.id }
      return {
        ...base,
        tooltip: tooltip(p, base.name),
        opacity: OPACITY[p.level],
        highlight: p.level === 'resource',
      }
    }),
)
</script>
