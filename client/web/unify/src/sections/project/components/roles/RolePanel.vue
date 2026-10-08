<template>
  <div v-if="role" class="flex flex-col" data-test-id="role-panel">
    <RecordHeader
      :title="roleName(role.role)"
      :subtitle="
        role.implicit
          ? $t('project.console.roles.implicitTag')
          : $t('project.console.roles.standard')
      "
      :icon="look.icon"
      :tint="look.hue"
      :back-label="$t('project.console.roles.panel.back')"
      back-test-id="role-panel-close"
      :editable="canEditMembers || canEditMatrix"
      :status="savedAt && !dirty ? 'saved' : 'idle'"
      :saved-at="savedAt"
      :dirty="dirty"
      @back="$emit('close')"
    >
      <template #tags>
        <StatusPill v-if="role.customised" tone="governance" icon="pi pi-sliders-h">
          {{ $t('project.console.roles.customised') }}
        </StatusPill>
      </template>
      <template #actions>
        <Button
          :label="$t('project.console.roles.panel.save')"
          size="small"
          :disabled="!dirty"
          :loading="saving"
          data-test-id="role-panel-save"
          @click="save"
        />
      </template>
    </RecordHeader>

    <div class="p-5 flex flex-col gap-5 max-w-6xl">
      <p class="text-sm text-muted-color">
        {{ $t(roleBlurbKey(role.role)) }}
        <template v-if="role.implicit">{{ $t('project.console.roles.implicit') }}</template>
      </p>

      <section
        class="border border-surface rounded-lg bg-surface p-3 flex flex-col gap-2"
        data-test-id="role-panel-members"
      >
        <span class="text-sm font-semibold text-color">
          {{ $t('project.console.roles.memberCount', { count: holders.length }, holders.length) }}
        </span>
        <div class="flex flex-wrap items-center gap-1.5">
          <HolderPill
            v-for="id in holders"
            :key="id"
            :name="userName(id)"
            :removable="canEditMembers"
            :remove-label="removeLabel(id)"
            :busy="saving"
            :test-id="`role-panel-remove-${id}`"
            @remove="remove(id)"
          />
          <span v-if="!holders.length" class="text-xs text-muted-color">
            {{ nobodyText }}
          </span>
        </div>
        <div v-if="canEditMembers" data-test-id="role-panel-add">
          <CInputUser
            :placeholder="$t('project.console.roles.people.search', { role: roleName(role.role) })"
            clear-on-select
            :exclude-users="holders"
            size="small"
            :disabled="saving"
            @select="add"
          />
        </div>
      </section>

      <section class="flex flex-col gap-2" data-test-id="role-panel-matrix">
        <span class="text-sm font-semibold text-color">
          {{ $t('project.console.roles.panel.matrix') }}
        </span>
        <PermMatrixKind
          :tabs="[]"
          :caps="CAPS"
          :rows="rows"
          :note="note"
          :readonly="!canEditMatrix || saving"
          @expand="expand"
          @toggle="toggle"
          @reset="reset"
        />
      </section>

      <p v-if="role.updatedAt" class="text-xs text-muted-color" data-test-id="role-panel-updated">
        {{ $t('project.console.card.updated', { when: relativeTime(role.updatedAt, locale) }) }}
      </p>
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../../composables/useRoleText'
import {
  CAPS,
  resetSection,
  roleBlurbKey,
  roleLook,
  sameCapabilities,
  toggleCap,
} from '../../config/projectRoles'
import { flowByKey } from '../../companion/flows'
import { isRequiredRole, permNote, permRows } from '../../companion/flows/roles'
import PermMatrixKind from '../../companion/kinds/PermMatrixKind.vue'
import { useConsoleStore } from '../../stores/console'
import { relativeTime } from '../../utils/time'
import RecordHeader from '../shared/RecordHeader.vue'
import StatusPill from '../StatusPill.vue'
import HolderPill from './HolderPill.vue'
import { pickedPerson } from './people'

// One project role open in the Members pane: who holds it, added and removed
// here when the caller may manage members, and its matrix per stage and
// section, changed here where the roles companion would be offered and only
// shown elsewhere. Changes wait for Save; going back asks before dropping them.
const props = defineProps({
  role: { type: Object, default: null },
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})

defineEmits(['close'])

const FLOW = '1.1'

const { CInputUser } = components
const { t, locale } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const words = useRoleText()
const clone = v => JSON.parse(JSON.stringify(v))
const { roleName } = words

const saving = ref(false)
const savedAt = ref(null)
const open = ref([])

// The role as edited here, kept until Save; going back drops it.
const holders = ref([])
const capabilities = ref({})

watch(
  () => props.role?.role,
  () => {
    open.value = []
    savedAt.value = null
    holders.value = [...(props.role?.userIDs || [])]
    capabilities.value = clone(props.role?.capabilities || {})
  },
  { immediate: true },
)

const look = computed(() => roleLook(props.role?.role))

const canEditMembers = computed(
  () => !!props.role && !props.role.implicit && !!props.project?.canManageMembers,
)

const canEditMatrix = computed(
  () =>
    !!props.role &&
    !props.role.implicit &&
    !!flowByKey(FLOW)?.available({ project: props.project, editable: props.editable }),
)

const added = computed(() => holders.value.filter(id => !props.role?.userIDs.includes(id)))
const removed = computed(() =>
  (props.role?.userIDs || []).filter(id => !holders.value.includes(id)),
)
const matrixChanged = computed(
  () => !!props.role && !sameCapabilities(capabilities.value, props.role.capabilities),
)
const dirty = computed(() => !!added.value.length || !!removed.value.length || matrixChanged.value)

const rows = computed(() => permRows(words, t, capabilities.value, open.value))
const note = computed(() => permNote(t, words, props.role?.role, capabilities.value))

const nobodyText = computed(() =>
  props.role.implicit
    ? t('project.console.roles.nobody')
    : isRequiredRole(props.role.role)
      ? t('project.console.roles.nobodyRequired')
      : t('project.console.roles.optionalUnused'),
)

const userName = id => store.userById(id)?.name || id

const removeLabel = id =>
  t('project.console.roles.people.remove', { name: userName(id), role: roleName(props.role.role) })

const add = user => {
  const person = pickedPerson(user)
  if (!person) return
  store.rememberUsers([person])
  if (!holders.value.includes(person.id)) holders.value = [...holders.value, person.id]
}

const remove = id => (holders.value = holders.value.filter(h => h !== id))

const expand = area =>
  (open.value = open.value.includes(area)
    ? open.value.filter(a => a !== area)
    : [...open.value, area])

const toggle = (area, cap) => (capabilities.value = toggleCap(capabilities.value, area, cap))
const reset = area => (capabilities.value = resetSection(capabilities.value, area))

const save = async () => {
  saving.value = true
  const { role } = props.role
  try {
    for (const id of added.value) await store.addMember(props.project, id, role)
    for (const id of removed.value) await store.removeMember(props.project, id, role)
    if (matrixChanged.value) await store.updateRole(props.project, role, capabilities.value)
    savedAt.value = new Date()
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.roles.panel.saveFailed'))(err)
  } finally {
    saving.value = false
  }
}
</script>
