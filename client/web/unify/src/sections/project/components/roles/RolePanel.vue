<template>
  <div v-if="role" class="flex flex-col" data-test-id="role-panel">
    <PanelHeader
      :title="roleName(role.role)"
      :subtitle="$t(roleBlurbKey(role.role))"
      :icon="look.icon"
      :tint="look.hue"
      :back-label="$t('project.console.roles.panel.back')"
      back-test-id="role-panel-close"
      :editable="canEditMembers || canEditMatrix"
      savable
      :save-label="$t('project.console.roles.panel.save')"
      save-test-id="role-panel-save"
      :status="saving ? 'saving' : savedAt && !dirty ? 'saved' : 'idle'"
      :saved-at="savedAt"
      :dirty="dirty"
      @back="$emit('close')"
      @save="save"
    >
      <template #tags>
        <StatusPill
          v-if="role.implicit"
          v-tooltip.bottom="$t('project.console.roles.implicit')"
          tone="neutral"
          data-test-id="role-panel-kind"
        >
          {{ $t('project.console.roles.implicitTag') }}
        </StatusPill>
        <StatusPill v-else tone="neutral" data-test-id="role-panel-kind">
          {{ $t('project.console.roles.standard') }}
        </StatusPill>
        <StatusPill v-if="role.customised" tone="governance" icon="pi pi-sliders-h">
          {{ $t('project.console.roles.customised') }}
        </StatusPill>
        <span
          v-if="role.updatedAt && !savedAt"
          class="text-xs text-muted-color whitespace-nowrap"
          data-test-id="role-panel-updated"
        >
          {{ $t('project.console.card.updated', { when: relativeTime(role.updatedAt, locale) }) }}
        </span>
      </template>
    </PanelHeader>

    <PanelBody class="flex flex-col gap-4">
      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
      >
        <CFormGroup
          :label="$t('project.console.roles.panel.members', { count: holders.length })"
          data-test-id="role-panel-members"
        >
          <div class="flex flex-wrap items-center gap-1.5">
            <HolderPill
              v-for="id in holders"
              :key="id"
              :userID="id"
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
          <div v-if="canEditMembers" class="w-full max-w-md" data-test-id="role-panel-add">
            <CInputUser
              :placeholder="
                $t('project.console.roles.people.search', { role: roleName(role.role) })
              "
              clear-on-select
              :exclude-users="holders"
              :disabled="saving"
              @select="add"
            />
          </div>
        </CFormGroup>
      </section>

      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
      >
        <CFormGroup
          :label="$t('project.console.roles.panel.matrix')"
          data-test-id="role-panel-matrix"
        >
          <div
            class="flex items-center gap-x-4 gap-y-1 flex-wrap text-xs text-muted-color"
            data-test-id="role-panel-legend"
          >
            <span class="inline-flex items-center gap-1.5">
              <CapCell cap="read" on own disabled small aria-hidden="true" tabindex="-1" />
              {{ $t('project.console.roles.matrix.legend.own') }}
            </span>
            <span class="inline-flex items-center gap-1.5">
              <CapCell cap="read" on :own="false" disabled small aria-hidden="true" tabindex="-1" />
              {{ $t('project.console.roles.matrix.legend.inherited') }}
            </span>
            <span class="inline-flex items-center gap-1.5">
              <CapCell cap="read" disabled small aria-hidden="true" tabindex="-1" />
              {{ $t('project.console.roles.matrix.legend.off') }}
            </span>
          </div>
          <PermMatrixKind
            :tabs="[]"
            :caps="CAPS"
            :rows="rows"
            :readonly="!canEditMatrix || saving"
            bulk
            @bulk="bulk"
            @expand="expand"
            @toggle="toggle"
            @reset="reset"
          />
        </CFormGroup>
      </section>
    </PanelBody>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useConfirm } from 'primevue/useconfirm'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../../composables/useRoleText'
import { useUnsavedGuard } from '../../composables/useUnsavedGuard'
import {
  CAP_ICON,
  CAPS,
  resetSection,
  roleBlurbKey,
  roleLook,
  sameCapabilities,
  capEverywhere,
  setCapEverywhere,
  toggleCap,
} from '../../config/projectRoles'
import { flowByKey } from '../../companion/flows'
import { isRequiredRole, permRows } from '../../companion/flows/roles'
import PermMatrixKind from '../../companion/kinds/PermMatrixKind.vue'
import { useConsoleStore } from '../../stores/console'
import { relativeTime } from '../../utils/time'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import StatusPill from '../StatusPill.vue'
import CapCell from './CapCell.vue'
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
const { roleName, capName } = words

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

useUnsavedGuard(dirty)

const rows = computed(() => permRows(words, t, capabilities.value, open.value))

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
// A column header gives its capability to every area, or takes it from all
// of them when every area already has it, once confirmed.
const confirm = useConfirm()
const bulk = cap => {
  const on = !capEverywhere(capabilities.value, cap)
  const names = { cap: capName(cap), role: roleName(props.role.role) }
  const key = on ? 'grant' : 'revoke'
  confirm.require({
    header: t(`project.console.roles.matrix.bulkConfirm.${key}.header`, names),
    message: t(`project.console.roles.matrix.bulkConfirm.${key}.message`, names),
    icon: CAP_ICON[cap],
    rejectProps: {
      label: t('project.console.roles.matrix.bulkConfirm.cancel'),
      severity: 'secondary',
      variant: 'text',
      size: 'small',
    },
    acceptProps: {
      label: t(`project.console.roles.matrix.bulkConfirm.${key}.accept`, names),
      size: 'small',
      'data-test-id': 'role-bulk-confirm',
    },
    accept: () => (capabilities.value = setCapEverywhere(capabilities.value, cap, on)),
  })
}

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
