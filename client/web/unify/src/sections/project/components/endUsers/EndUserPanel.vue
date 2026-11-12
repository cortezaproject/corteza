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
      :status="saving ? 'saving' : savedAt && !dirty ? 'saved' : 'idle'"
      :saved-at="savedAt"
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

        <CFormGroup
          input-id="eu-roles"
          :label="user?.group ? $t(`${BASE}.roles`) : required($t(`${BASE}.roles`))"
        >
          <CInputSelect
            v-model="form.roleIDs"
            multiple
            input-id="eu-roles"
            :options="roleOptions"
            option-label="name"
            option-value="roleID"
            :placeholder="$t(`${BASE}.rolesPlaceholder`)"
            :pt="{ overlay: { class: 'max-w-lg' } }"
            data-test-id="eu-panel-roles"
          >
            <template #option="{ option }">
              <span
                class="w-full min-w-0 whitespace-normal break-words"
                :data-test-id="`eu-panel-role-${option.roleID}`"
              >
                {{ option.name }}
              </span>
            </template>
          </CInputSelect>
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
          <div v-if="user.groupRoles.length" class="flex flex-wrap gap-1.5 pt-1">
            <CPill
              v-for="r in user.groupRoles"
              :key="r.roleID"
              tone="purple"
              variant="outline"
              icon="pi pi-id-card"
              :data-test-id="`eu-panel-group-role-${r.roleID}`"
            >
              {{ r.name }}
            </CPill>
          </div>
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
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { addFormReady, isEmail, roleChanges } from '../../config/endUsers'
import HolderPill from '../roles/HolderPill.vue'
import { pickedPerson } from '../roles/people'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import { useUnsavedGuard } from '../../composables/useUnsavedGuard'

// One end-user open in the End-users pane, or a person being added: an
// existing platform user or a new one is given the version's end-user roles,
// or one who holds some has their roles changed or is removed. Changes wait
// for Save; going back asks before dropping them. An acceptance of the
// current privacy notice version given outside the app can be recorded on
// their behalf, with a note on how it was given.
const { CInputSelect, CInputUser, CPanel, CPill, CSegmented } = components

const props = defineProps({
  // Whether the end-user being edited may be removed from the project.
  removable: { type: Boolean, default: false },
  // The end-user being edited; none when adding.
  user: { type: Object, default: null },
  roles: { type: Array, default: () => [] },
  // The project's user groups; the person's group changes on the spot.
  groups: { type: Array, default: () => [] },
  // IDs of people who already hold a role, left out of the search.
  exclude: { type: Array, default: () => [] },
  canCreateUsers: { type: Boolean, default: false },
  saving: { type: Boolean, default: false },
  // When the shown person's changes were last saved; none since opening.
  savedAt: { type: Date, default: null },
  // The current privacy notice version; none while nothing is published.
  notice: { type: Object, default: null },
  // How the person's acceptance of the current version reads.
  describeAcceptance: { type: Function, default: () => '' },
  // How it was given, or for someone yet to accept the current version, what
  // they accepted last.
  describeDetail: { type: Function, default: () => '' },
})

const emit = defineEmits(['back', 'submit', 'remove', 'group'])

const BASE = 'project.console.endUsers.form'
const GREEN = hue('green').text

const { t } = useI18n()

const editing = computed(() => !!props.user)

const form = reactive({
  tab: 'existing',
  user: null,
  name: '',
  email: '',
  roleIDs: [],
  privacy: false,
  note: '',
})

const saved = () => ({
  roleIDs: props.user ? props.user.roles.map(r => r.roleID) : [],
  privacy: false,
  note: '',
})

const acceptedCurrent = computed(() => props.user?.privacy?.state === 'accepted')
const detail = computed(() => (props.user ? props.describeDetail(props.user) : ''))

watch(
  () => props.user?.id,
  () => Object.assign(form, { tab: 'existing', user: null, name: '', email: '', ...saved() }),
  { immediate: true },
)

const tabs = computed(() => [
  { key: 'existing', label: t(`${BASE}.existing`) },
  { key: 'new', label: t(`${BASE}.new`) },
])

const roleOptions = computed(() => props.roles.map(r => ({ roleID: r.roleID, name: r.name })))

const groupOptions = computed(() =>
  props.groups
    .filter(g => g.canManageMembers)
    .map(g => ({ userGroupID: g.userGroupID, name: g.name })),
)

const emailOk = computed(() => isEmail(form.email))

const required = label => `${label} *`

const changed = computed(() => {
  const was = saved()
  const { add, remove } = roleChanges(was.roleIDs, form.roleIDs)
  return add.length + remove.length > 0 || was.privacy !== form.privacy
})

// Whether going back would drop anything entered here.
const dirty = computed(() =>
  editing.value
    ? changed.value
    : !!(form.user || form.name.trim() || form.email.trim() || form.roleIDs.length || form.privacy),
)

useUnsavedGuard(dirty)

// A save lands the person's roles in `user`; what was entered here follows.
watch(
  () => props.savedAt,
  at => at && Object.assign(form, saved()),
)

const ready = computed(() => {
  if (editing.value) return (form.roleIDs.length > 0 || !!props.user.group) && changed.value
  if (form.tab === 'new' && !props.canCreateUsers) return false
  return addFormReady(form)
})

const submit = () => {
  if (!ready.value || props.saving) return
  emit('submit', {
    tab: editing.value ? 'existing' : form.tab,
    user: editing.value ? props.user : form.user,
    name: form.name.trim(),
    email: form.email.trim(),
    roleIDs: [...form.roleIDs],
    privacyAccepted: !!props.notice && !acceptedCurrent.value && form.privacy,
    privacyNote: form.privacy ? form.note.trim() : '',
  })
}
</script>
