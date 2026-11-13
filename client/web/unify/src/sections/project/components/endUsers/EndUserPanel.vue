<template>
  <div class="flex flex-col" data-test-id="eu-panel">
    <PanelHeader
      :title="editing ? user.name : $t(`${BASE}.addTitle`)"
      :subtitle="editing ? user.email : ''"
      icon="pi pi-user"
      tint="emerald"
      :back-label="$t('project.console.endUsers.back')"
      back-test-id="eu-back"
      :delete-label="$t('project.console.endUsers.remove')"
      editable
      :deletable="editing && removable"
      savable
      :save-label="$t(`${BASE}.${editing ? 'save' : 'add'}`)"
      save-test-id="eu-panel-submit"
      :can-save="ready"
      :status="saving.status.value"
      :saved-at="saving.savedAt.value"
      :error="saving.error.value"
      :dirty="dirty"
      @back="$emit('back')"
      @save="submit"
      @delete="$emit('remove', user)"
    />

    <PanelBody class="flex flex-col gap-4">
      <CPanel>
        <template v-if="!editing">
          <CSegmented
            option-value="key"
            v-model="form.tab"
            :options="tabs"
            test-id="eu-panel-tab"
          />

          <CFormGroup v-if="form.tab === 'existing'" :label="required($t(`${BASE}.user`))">
            <div v-if="form.user" class="flex items-center gap-2" data-test-id="eu-panel-picked">
              <HolderPill
                :userID="form.user.id"
                :name="form.user.name"
                removable
                :remove-label="$t(`${BASE}.clearUser`, { name: form.user.name })"
                test-id="eu-panel-picked-clear"
                @remove="form.user = null"
              />
              <span class="text-caption">
                {{ form.user.email }}
              </span>
            </div>
            <div v-else data-test-id="eu-panel-search">
              <CInputUser
                :placeholder="$t(`${BASE}.searchUsers`)"
                clear-on-select
                :exclude-users="exclude"
                size="small"
                @select="u => (form.user = pickedPerson(u))"
              />
            </div>
          </CFormGroup>

          <template v-else>
            <p
              v-if="!canCreateUsers"
              class="text-sm text-muted-color"
              data-test-id="eu-panel-no-create"
            >
              {{ $t(`${BASE}.cannotCreate`) }}
            </p>
            <template v-else>
              <CFormGroup input-id="eu-name" :label="required($t(`${BASE}.fullName`))">
                <InputText
                  id="eu-name"
                  v-model="form.name"
                  :placeholder="$t(`${BASE}.fullNamePlaceholder`)"
                  data-test-id="eu-panel-name"
                />
              </CFormGroup>
              <CFormGroup
                input-id="eu-email"
                :label="required($t(`${BASE}.email`))"
                :description="form.email.trim() && !emailOk ? $t(`${BASE}.emailInvalid`) : ''"
              >
                <InputText
                  id="eu-email"
                  v-model="form.email"
                  type="email"
                  :placeholder="$t(`${BASE}.emailPlaceholder`)"
                  :invalid="!!form.email.trim() && !emailOk"
                  data-test-id="eu-panel-email"
                />
              </CFormGroup>
            </template>
          </template>
        </template>

        <CFormGroup v-if="editing" :label="$t(`${BASE}.roles`)" data-test-id="eu-panel-roles">
          <div
            v-if="heldRoles.length"
            class="flex flex-col gap-1.5 rounded-lg border border-surface px-3 py-2.5"
          >
            <div
              v-for="r in heldRoles"
              :key="r.roleID"
              class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1"
              :data-test-id="`eu-panel-role-${r.roleID}`"
            >
              <CPill
                :tone="r.group ? 'purple' : 'plain'"
                variant="outline"
                icon="pi pi-id-card"
                class="whitespace-normal break-words"
              >
                {{ r.name }}
              </CPill>
              <span
                class="text-caption whitespace-normal break-words"
                data-test-id="eu-panel-role-source"
              >
                {{
                  r.group ? $t(`${BASE}.roleFrom`, { group: r.group }) : $t(`${BASE}.roleDirect`)
                }}
              </span>
            </div>
          </div>
          <p class="text-caption" data-test-id="eu-panel-roles-hint">
            {{
              $t(
                `${BASE}.${heldRoles.length ? (hasDirect ? 'rolesDirectHint' : 'rolesHint') : 'rolesNone'}`,
              )
            }}
          </p>
        </CFormGroup>

        <CFormGroup
          v-if="editing && groups.length"
          input-id="eu-group"
          :label="$t(`${BASE}.group`)"
          :description="$t(`${BASE}.groupHint`)"
        >
          <CInputSelect
            :model-value="user.group?.userGroupID || null"
            input-id="eu-group"
            :options="groupOptions"
            option-label="name"
            option-value="userGroupID"
            show-clear
            :placeholder="$t(`${BASE}.groupNone`)"
            data-test-id="eu-panel-group"
            @update:model-value="$emit('group', $event || '')"
          />
        </CFormGroup>

        <div
          class="flex flex-col gap-3 rounded-lg border border-surface px-3 py-2.5"
          data-test-id="eu-panel-privacy-box"
        >
          <div class="block text-xs font-bold tracking-wide uppercase text-muted-color">
            {{ $t(`${BASE}.privacy`) }}
          </div>

          <p v-if="!notice" class="text-sm text-muted-color" data-test-id="eu-panel-privacy-none">
            {{ $t(`${BASE}.privacyNoNotice`) }}
          </p>

          <div v-else-if="acceptedCurrent" class="flex flex-col gap-0.5">
            <p
              class="text-sm flex items-center gap-1.5"
              :class="GREEN"
              data-test-id="eu-panel-privacy-accepted"
            >
              <i class="pi pi-check-circle text-xs" />
              {{ describeAcceptance(user) }}
            </p>
            <p v-if="detail" class="text-caption" data-test-id="eu-panel-privacy-detail">
              {{ detail }}
            </p>
          </div>

          <template v-else>
            <p v-if="detail" class="text-sm text-muted-color" data-test-id="eu-panel-privacy-last">
              {{ detail }}
            </p>
            <CInputToggleCard
              v-model="form.privacy"
              :label="$t(`${BASE}.recordOnBehalf`)"
              :description="$t(`${BASE}.recordOnBehalfHint`, { number: notice.number })"
              data-test-id="eu-panel-privacy"
            />
            <CFormGroup
              v-if="form.privacy"
              input-id="eu-privacy-note"
              :label="$t(`${BASE}.recordNote`)"
            >
              <InputText
                id="eu-privacy-note"
                v-model="form.note"
                :placeholder="$t(`${BASE}.recordNotePlaceholder`)"
                data-test-id="eu-panel-privacy-note"
              />
            </CFormGroup>
          </template>
        </div>
      </CPanel>
    </PanelBody>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { addFormReady, isEmail } from '../../config/endUsers'
import HolderPill from '../roles/HolderPill.vue'
import { pickedPerson } from '../roles/people'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import { usePaneForm } from '../../composables/usePaneForm'

// One end-user open in the End-users pane, or a person being added: an
// existing platform user or a new one, added with no access. An end-user's
// roles show read-only, each with where it comes from: their user group,
// picked here and changed on the spot, or held directly. An acceptance of the
// current privacy notice version given outside the app can be recorded on
// their behalf, with a note on how it was given; it waits for Save, and going
// back asks before dropping it.
const { CInputSelect, CInputUser, CPanel, CPill, CSegmented } = components

const props = defineProps({
  // Whether the end-user being edited may be removed from the project.
  removable: { type: Boolean, default: false },
  // The end-user being edited; none when adding.
  user: { type: Object, default: null },
  // The project's user groups; the person's group changes on the spot.
  groups: { type: Array, default: () => [] },
  // IDs of the project's end-users, left out of the search.
  exclude: { type: Array, default: () => [] },
  canCreateUsers: { type: Boolean, default: false },
  // Stores what the pane holds, `write(entry)`, resolving to the person: who
  // is added, and an acceptance recorded on their behalf.
  write: { type: Function, required: true },
  // The current privacy notice version; none while nothing is published.
  notice: { type: Object, default: null },
  // How the person's acceptance of the current version reads.
  describeAcceptance: { type: Function, default: () => '' },
  // How it was given, or for someone yet to accept the current version, what
  // they accepted last.
  describeDetail: { type: Function, default: () => '' },
})

const emit = defineEmits(['back', 'created', 'remove', 'group'])

const BASE = 'project.console.endUsers.form'
const GREEN = hue('green').text

const { t } = useI18n()
const $toast = inject('$toast', null)

const editing = computed(() => !!props.user)

const acceptedCurrent = computed(() => props.user?.privacy?.state === 'accepted')
const detail = computed(() => (props.user ? props.describeDetail(props.user) : ''))

// What the pane holds: for someone being added, who they are (picked, or a
// new person); and an acceptance to record for them.
const { form, saving, save, dirty } = usePaneForm({
  item: () => props.user,
  toForm: () => ({
    tab: 'existing',
    user: null,
    name: '',
    email: '',
    privacy: false,
    note: '',
  }),
  snapshot: f =>
    JSON.stringify([
      f.user?.id || null,
      f.name.trim(),
      f.email.trim(),
      f.privacy,
      f.privacy ? f.note.trim() : '',
    ]),
  // A notice published while the pane was open refuses the record; the tick
  // clears so it is given again for the version now shown.
  write: async f => {
    try {
      return await props.write(entryOf(f))
    } catch (err) {
      if (err?.type === 'privacyNoticeNotCurrent') f.privacy = false
      throw err
    }
  },
  editable: true,
  onCreated: stored => emit('created', stored),
  refillCreated: true,
  onError: err =>
    $toast?.toastErrorHandler(
      t(`project.console.endUsers.${editing.value ? 'saveFailed' : 'addFailed'}`),
    )(err),
})

const tabs = computed(() => [
  { key: 'existing', label: t(`${BASE}.existing`) },
  { key: 'new', label: t(`${BASE}.new`) },
])

// Every role the person holds: their own first, then those their group gives.
const heldRoles = computed(() => [
  ...(props.user?.roles || []).map(r => ({ ...r, group: '' })),
  ...(props.user?.groupRoles || []).map(r => ({ ...r, group: props.user.group?.name || '' })),
])

const hasDirect = computed(() => heldRoles.value.some(r => !r.group))

const groupOptions = computed(() =>
  props.groups
    .filter(g => g.canManageMembers)
    .map(g => ({ userGroupID: g.userGroupID, name: g.name })),
)

const emailOk = computed(() => isEmail(form.email))

const required = label => `${label} *`

const ready = computed(() => {
  if (editing.value) return dirty.value
  if (form.tab === 'new' && !props.canCreateUsers) return false
  return addFormReady(form)
})

// What a save stores, from what the pane holds.
const entryOf = f => ({
  tab: editing.value ? 'existing' : f.tab,
  user: editing.value ? props.user : f.user,
  name: f.name.trim(),
  email: f.email.trim(),
  privacyAccepted: !!props.notice && !acceptedCurrent.value && f.privacy,
  privacyNote: f.privacy ? f.note.trim() : '',
  privacyVersionID: props.notice?.id || '',
})

const submit = () => ready.value && save()
</script>
