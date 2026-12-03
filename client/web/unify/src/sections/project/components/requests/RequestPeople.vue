<template>
  <div class="flex flex-col gap-4 pt-3 border-t border-surface" data-test-id="request-people">
    <p v-if="failed" class="text-sm text-muted-color" data-test-id="request-people-failed">
      {{ $t(`${P}.failed`) }}
    </p>
    <div
      v-for="g in groups"
      v-else
      :key="g.kind"
      class="flex flex-col gap-2"
      :data-test-id="`request-${g.kind}s`"
    >
      <div class="flex items-center gap-2">
        <span class="flex-1 min-w-0 flex flex-col gap-0.5">
          <span class="text-item-title">{{ $t(`${P}.${g.kind}s`) }}</span>
          <span class="text-caption whitespace-normal break-words">
            {{ $t(`${P}.${g.kind}sHint`) }}
          </span>
        </span>
        <Button
          v-if="g.kind === WATCHER && canWatchSelf"
          :label="$t(watching ? `${P}.stopWatching` : `${P}.watch`)"
          :icon="watching ? 'pi pi-eye-slash' : 'pi pi-eye'"
          severity="secondary"
          outlined
          size="small"
          :loading="busy === me"
          data-test-id="request-watch"
          @click="toggleWatch"
        />
      </div>
      <p v-if="!g.people.length" class="text-sm text-muted-color">{{ $t(`${P}.none`) }}</p>
      <div v-else class="flex flex-wrap gap-1.5">
        <HolderPill
          v-for="p in g.people"
          :key="p.userID"
          :name="nameOf(p.userID)"
          :hidden="isHidden(p.userID, personOf)"
          :userID="p.userID"
          :removable="mayRemove(p)"
          :remove-label="$t(`${P}.remove.${g.kind}`, { name: nameOf(p.userID) })"
          :busy="busy === p.userID"
          :test-id="`request-person-remove-${p.userID}`"
          :data-test-id="`request-person-${p.userID}`"
          @remove="remove(p)"
        />
      </div>
      <CInputSelect
        v-if="mayManage && g.options.length"
        :model-value="null"
        :options="g.options"
        option-label="name"
        option-value="id"
        :placeholder="$t(`${P}.add.${g.kind}`)"
        filter
        size="small"
        :disabled="!!busy"
        :data-test-id="`request-add-${g.kind}`"
        @update:model-value="add($event, g.kind)"
      />
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { isHidden, personName } from '../../config/people'
import { useConsoleStore } from '../../stores/console'
import HolderPill from '../roles/HolderPill.vue'

// The people on a request besides its assignee: its collaborators, who work
// it with the assignee, and its watchers, who are told when it changes
// status, is reassigned or is resolved. Whoever reads the request may watch
// it and stop; whoever may change it adds and removes either, from the
// members who read its section.
const props = defineProps({
  project: { type: Object, required: true },
  request: { type: Object, required: true },
  members: { type: Array, default: () => [] },
  // Whether the viewer may change the request.
  editable: { type: Boolean, default: false },
})

const emit = defineEmits(['changed'])

const { CInputSelect } = components
const P = 'project.console.requests.people'
const COLLABORATOR = 'collaborator'
const WATCHER = 'watcher'

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const store = useConsoleStore()
const me = computed(() => String(store.currentUserID || ''))

const people = ref([])
const eligible = ref([])
// Names the server gives, which a viewer who may not look users up reads
// in place of a masked user.
const names = ref({})
const failed = ref(false)
const busy = ref('')

const ids = () => ({ projectID: String(props.project.projectID), requestID: props.request.id })

const absorb = res => {
  people.value = (res?.people || []).map(p => ({ userID: String(p.userID), kind: p.kind }))
  eligible.value = (res?.eligible || []).map(String)
  names.value = res?.names || {}
  store.ensureUsers([...eligible.value, ...people.value.map(p => p.userID)])
}

const load = async () => {
  failed.value = false
  try {
    absorb(await $SystemAPI.projectRequestPeople(ids()))
  } catch {
    failed.value = true
  }
}
// Read again on each save: taking a request takes its new assignee off it.
watch(
  () => props.request.id && `${props.request.id}:${props.request.updatedAt}`,
  key => key && load(),
  { immediate: true },
)

const personOf = id =>
  (names.value[id] && { name: names.value[id] }) ||
  store.userById(id) ||
  props.members.find(m => m.id === id)
const nameOf = id => personName(id, personOf) || t(`${P}.someone`)

const live = computed(() => !props.request.archived)
const mayManage = computed(() => props.editable && live.value)
const assigneeID = computed(() => String(props.request.assigneeID || ''))
const kindOf = id => people.value.find(p => p.userID === id)?.kind || ''
const watching = computed(() => kindOf(me.value) === WATCHER)

// Watching is for who reads it without working it.
const canWatchSelf = computed(
  () =>
    live.value &&
    eligible.value.includes(me.value) &&
    me.value !== assigneeID.value &&
    kindOf(me.value) !== COLLABORATOR,
)

const mayRemove = p => live.value && (mayManage.value || p.userID === me.value)

const byName = (a, b) => a.name.localeCompare(b.name)

const groups = computed(() =>
  [COLLABORATOR, WATCHER].map(kind => ({
    kind,
    people: people.value
      .filter(p => p.kind === kind)
      .sort((a, b) => nameOf(a.userID).localeCompare(nameOf(b.userID))),
    options: eligible.value
      .filter(id => id !== assigneeID.value && !kindOf(id))
      .map(id => ({ id, name: nameOf(id) }))
      .sort(byName),
  })),
)

const change = async (userID, call) => {
  busy.value = userID
  try {
    absorb(await call())
    emit('changed')
  } catch (err) {
    $toast?.toastErrorHandler(t(`${P}.saveFailed`))(err)
  } finally {
    busy.value = ''
  }
}

const add = (userID, kind) =>
  userID && change(userID, () => $SystemAPI.projectRequestAddPerson({ ...ids(), userID, kind }))

const remove = p =>
  change(p.userID, () => $SystemAPI.projectRequestRemovePerson({ ...ids(), userID: p.userID }))

const toggleWatch = () => (watching.value ? remove({ userID: me.value }) : add(me.value, WATCHER))
</script>
