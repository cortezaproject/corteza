<template>
  <Dialog
    :visible="visible"
    modal
    :header="$t(`${BASE}.${editing ? 'editTitle' : 'addTitle'}`)"
    :style="{ width: '32rem' }"
    data-test-id="eu-dialog"
    @update:visible="$emit('update:visible', $event)"
  >
    <div class="flex flex-col gap-4">
      <p class="text-sm text-muted-color">
        {{ $t(`${BASE}.${editing ? 'editSubtitle' : 'addSubtitle'}`) }}
      </p>

      <div
        v-if="editing"
        class="flex flex-col rounded-lg border border-surface px-3 py-2"
        data-test-id="eu-dialog-user"
      >
        <span class="text-sm font-semibold text-color whitespace-normal break-words">
          {{ user.name }}
        </span>
        <span class="text-xs text-muted-color whitespace-normal break-words">
          {{ user.email }}
        </span>
      </div>

      <template v-else>
        <ScopeSegment v-model="form.tab" :options="tabs" test-id="eu-dialog-tab" />

        <FormField v-if="form.tab === 'existing'" :label="required($t(`${BASE}.user`))">
          <div v-if="form.user" class="flex items-center gap-2" data-test-id="eu-dialog-picked">
            <HolderPill
              :name="form.user.name"
              removable
              :remove-label="$t(`${BASE}.clearUser`, { name: form.user.name })"
              test-id="eu-dialog-picked-clear"
              @remove="form.user = null"
            />
            <span class="text-xs text-muted-color whitespace-normal break-words">
              {{ form.user.email }}
            </span>
          </div>
          <div v-else data-test-id="eu-dialog-search">
            <CInputUser
              :placeholder="$t(`${BASE}.searchUsers`)"
              clear-on-select
              :exclude-users="exclude"
              size="small"
              @select="u => (form.user = pickedPerson(u))"
            />
          </div>
        </FormField>

        <template v-else>
          <p
            v-if="!canCreateUsers"
            class="text-sm text-muted-color"
            data-test-id="eu-dialog-no-create"
          >
            {{ $t(`${BASE}.cannotCreate`) }}
          </p>
          <template v-else>
            <FormField id="eu-name" :label="required($t(`${BASE}.fullName`))">
              <InputText
                id="eu-name"
                v-model="form.name"
                :placeholder="$t(`${BASE}.fullNamePlaceholder`)"
                data-test-id="eu-dialog-name"
              />
            </FormField>
            <FormField
              id="eu-email"
              :label="required($t(`${BASE}.email`))"
              :hint="form.email.trim() && !emailOk ? $t(`${BASE}.emailInvalid`) : ''"
            >
              <InputText
                id="eu-email"
                v-model="form.email"
                type="email"
                :placeholder="$t(`${BASE}.emailPlaceholder`)"
                :invalid="!!form.email.trim() && !emailOk"
                data-test-id="eu-dialog-email"
              />
            </FormField>
          </template>
        </template>
      </template>

      <FormField id="eu-roles" :label="required($t(`${BASE}.roles`))">
        <MultiSelect
          v-model="form.roleIDs"
          input-id="eu-roles"
          :options="roleOptions"
          option-label="name"
          option-value="roleID"
          display="chip"
          :placeholder="$t(`${BASE}.rolesPlaceholder`)"
          :pt="{ overlay: { class: 'max-w-lg' } }"
          data-test-id="eu-dialog-roles"
        >
          <template #option="{ option }">
            <span
              class="w-full min-w-0 whitespace-normal break-words"
              :data-test-id="`eu-dialog-role-${option.roleID}`"
            >
              {{ option.name }}
            </span>
          </template>
        </MultiSelect>
      </FormField>

      <div
        class="flex flex-col gap-3 rounded-lg border border-surface px-3 py-2.5"
        data-test-id="eu-dialog-privacy-box"
      >
        <div class="block text-xs font-bold tracking-wide uppercase text-muted-color">
          {{ $t(`${BASE}.privacy`) }}
        </div>

        <p v-if="!notice" class="text-sm text-muted-color" data-test-id="eu-dialog-privacy-none">
          {{ $t(`${BASE}.privacyNoNotice`) }}
        </p>

        <p
          v-else-if="acceptedCurrent"
          class="text-sm flex items-center gap-1.5"
          :class="GREEN"
          data-test-id="eu-dialog-privacy-accepted"
        >
          <i class="pi pi-check-circle text-xs" />
          {{ describeAcceptance(user) }}
        </p>

        <template v-else>
          <div class="flex items-center gap-3">
            <div class="flex-1 min-w-0">
              <label for="eu-privacy" class="block text-sm font-semibold text-color">
                {{ $t(`${BASE}.recordOnBehalf`) }}
              </label>
              <div class="text-xs text-muted-color mt-0.5" data-test-id="eu-dialog-privacy-hint">
                {{ $t(`${BASE}.recordOnBehalfHint`, { number: notice.number }) }}
              </div>
            </div>
            <ToggleSwitch
              v-model="form.privacy"
              input-id="eu-privacy"
              data-test-id="eu-dialog-privacy"
            />
          </div>
          <FormField v-if="form.privacy" id="eu-privacy-note" :label="$t(`${BASE}.recordNote`)">
            <InputText
              id="eu-privacy-note"
              v-model="form.note"
              :placeholder="$t(`${BASE}.recordNotePlaceholder`)"
              data-test-id="eu-dialog-privacy-note"
            />
          </FormField>
        </template>
      </div>
    </div>

    <template #footer>
      <Button
        v-if="editing && removable"
        :label="$t(`${BASE}.remove`)"
        icon="pi pi-user-minus"
        severity="danger"
        variant="text"
        class="mr-auto"
        data-test-id="eu-dialog-remove"
        @click="$emit('remove', user)"
      />
      <Button
        :label="$t(`${BASE}.cancel`)"
        severity="secondary"
        variant="text"
        data-test-id="eu-dialog-cancel"
        @click="$emit('update:visible', false)"
      />
      <Button
        :label="$t(`${BASE}.${editing ? 'save' : 'add'}`)"
        :disabled="!ready"
        :loading="saving"
        data-test-id="eu-dialog-submit"
        @click="submit"
      />
    </template>
  </Dialog>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { addFormReady, isEmail, roleChanges } from '../../config/endUsers'
import ScopeSegment from '../ScopeSegment.vue'
import HolderPill from '../roles/HolderPill.vue'
import { pickedPerson } from '../roles/people'
import FormField from '../shared/FormField.vue'

// Adds a person to a version's end-user roles, an existing platform user or
// a new one, or edits the roles of one who holds some, or removes them. An acceptance of the
// current privacy notice version given outside the app can be recorded on
// their behalf, with a note on how it was given.
const { CInputUser } = components

const props = defineProps({
  visible: { type: Boolean, default: false },
  // Whether the end-user being edited may be removed from the project.
  removable: { type: Boolean, default: false },
  // The end-user being edited; none when adding.
  user: { type: Object, default: null },
  roles: { type: Array, default: () => [] },
  // IDs of people who already hold a role, left out of the search.
  exclude: { type: Array, default: () => [] },
  canCreateUsers: { type: Boolean, default: false },
  saving: { type: Boolean, default: false },
  // The current privacy notice version; none while nothing is published.
  notice: { type: Object, default: null },
  // How the person's acceptance of the current version reads.
  describeAcceptance: { type: Function, default: () => '' },
})

const emit = defineEmits(['update:visible', 'submit', 'remove'])

const BASE = 'project.console.endUsers.dialog'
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

watch(
  () => props.visible,
  open => {
    if (!open) return
    Object.assign(form, { tab: 'existing', user: null, name: '', email: '', ...saved() })
  },
  { immediate: true },
)

const tabs = computed(() => [
  { key: 'existing', label: t(`${BASE}.existing`) },
  { key: 'new', label: t(`${BASE}.new`) },
])

const roleOptions = computed(() => props.roles.map(r => ({ roleID: r.roleID, name: r.name })))

const emailOk = computed(() => isEmail(form.email))

const required = label => `${label} *`

const changed = computed(() => {
  const was = saved()
  const { add, remove } = roleChanges(was.roleIDs, form.roleIDs)
  return add.length + remove.length > 0 || was.privacy !== form.privacy
})

const ready = computed(() => {
  if (editing.value) return form.roleIDs.length > 0 && changed.value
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
