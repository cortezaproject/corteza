<template>
  <div class="flex flex-col" data-test-id="ac-panel">
    <PanelHeader
      :title="client ? client.name : $t(`${F}.newTitle`)"
      :subtitle="client?.handle || ''"
      :icon="form.icon || 'pi pi-key'"
      :tint="isHue(form.color) ? form.color : 'indigo'"
      :back-label="$t(`${BASE}.back`)"
      back-test-id="ac-back"
      :delete-label="$t(`${BASE}.delete`)"
      :editable="editable"
      :deletable="!!client && deletable"
      :savable="editable"
      :save-label="$t(`${F}.${client ? 'save' : 'create'}`)"
      save-test-id="ac-panel-submit"
      :can-save="ready"
      :status="saving.status.value"
      :saved-at="saving.savedAt.value"
      :error="saving.error.value"
      :dirty="dirty"
      @back="$emit('back')"
      @save="submit"
      @delete="$emit('delete', client)"
    >
      <template v-if="client && editable" #actions>
        <Button
          :label="$t(`${BASE}.regenerate`)"
          icon="pi pi-refresh"
          severity="secondary"
          size="small"
          data-test-id="ac-regenerate"
          @click="$emit('regenerate', client)"
        />
      </template>
    </PanelHeader>

    <PanelBody class="flex flex-col gap-4">
      <AuthClientSecret
        v-if="secret"
        :name="client?.name || ''"
        :secret="secret"
        @dismiss="$emit('dismiss-secret')"
      />
      <CPanel>
        <CFormGroup input-id="ac-name" :label="`${$t(`${F}.name`)} *`">
          <InputText
            id="ac-name"
            v-model="form.name"
            :disabled="!editable"
            :placeholder="$t(`${F}.namePlaceholder`)"
            data-test-id="ac-name"
          />
        </CFormGroup>
        <ItemTileInput
          :icon="form.icon"
          :color="form.color"
          :disabled="!editable"
          test-id="ac"
          @update:icon="form.icon = $event || ''"
          @update:color="form.color = $event || ''"
        />
        <CFormGroup
          input-id="ac-handle"
          :label="$t(`${F}.handle`)"
          :description="$t(`${F}.handleHint`)"
        >
          <InputText
            id="ac-handle"
            v-model="form.handle"
            :disabled="!editable"
            data-test-id="ac-handle"
          />
        </CFormGroup>
        <CFormGroup input-id="ac-description" :label="$t(`${F}.description`)">
          <Textarea
            id="ac-description"
            v-model="form.description"
            auto-resize
            rows="2"
            :disabled="!editable"
            data-test-id="ac-description"
          />
        </CFormGroup>
        <CFormGroup
          :label="$t('general.resourceLabels.field.label')"
          :description="$t('general.resourceLabels.field.help')"
        >
          <CInputLabel
            v-model="form.labels"
            :projectID="projectID"
            :disabled="!editable"
            data-test-id="ac-labels"
          />
        </CFormGroup>
      </CPanel>

      <CPanel>
        <CFormGroup :label="$t(`${F}.grant`)">
          <CSegmented
            v-model="form.grant"
            option-value="key"
            :options="grants"
            :disabled="!editable"
            test-id="ac-grant"
          />
        </CFormGroup>
        <p class="text-description whitespace-normal break-words" data-test-id="ac-grant-hint">
          {{ $t(`${F}.grantHints.${form.grant}`) }}
        </p>

        <CFormGroup
          v-if="form.grant === 'authorization_code'"
          input-id="ac-redirect"
          :label="`${$t(`${F}.redirectURIs`)} *`"
          :description="$t(`${F}.redirectURIsHint`)"
        >
          <Textarea
            id="ac-redirect"
            v-model="form.redirectURIs"
            auto-resize
            rows="2"
            :disabled="!editable"
            placeholder="https://forms.example.com/callback"
            data-test-id="ac-redirect"
          />
        </CFormGroup>

        <CFormGroup
          v-else
          input-id="ac-acts-as"
          :label="`${$t(`${F}.actsAs`)} *`"
          :description="$t(`${F}.actsAsHint`)"
        >
          <CInputSelect
            v-model="form.impersonateUser"
            input-id="ac-acts-as"
            :options="userOptions"
            option-label="name"
            option-value="id"
            :disabled="!editable"
            :placeholder="$t(`${F}.actsAsPlaceholder`)"
            data-test-id="ac-acts-as"
          >
            <template #option="{ option }">
              <span
                class="w-full min-w-0 whitespace-normal break-words"
                :data-test-id="`ac-user-${option.id}`"
              >
                {{ option.name }}
                <span v-if="option.email" class="text-caption">· {{ option.email }}</span>
              </span>
            </template>
          </CInputSelect>
        </CFormGroup>

        <CFormGroup
          input-id="ac-scope"
          :label="$t(`${F}.scope`)"
          :description="$t(`${F}.scopeHint`)"
        >
          <InputText
            id="ac-scope"
            v-model="form.scope"
            :disabled="!editable"
            data-test-id="ac-scope"
          />
        </CFormGroup>

        <div class="grid gap-3 sm:grid-cols-2">
          <CFormGroup input-id="ac-valid-from" :label="$t(`${F}.validFrom`)">
            <CInputDateTime
              v-model="form.validFrom"
              value-type="date"
              input-id="ac-valid-from"
              :disabled="!editable"
              data-test-id="ac-valid-from"
            />
          </CFormGroup>
          <CFormGroup
            input-id="ac-expires-at"
            :label="$t(`${F}.expiresAt`)"
            :description="problems.includes('expiresAt') ? $t(`${F}.expiresAtInvalid`) : ''"
          >
            <CInputDateTime
              v-model="form.expiresAt"
              value-type="date"
              input-id="ac-expires-at"
              :invalid="problems.includes('expiresAt')"
              :disabled="!editable"
              data-test-id="ac-expires-at"
            />
          </CFormGroup>
        </div>

        <CInputToggleCard
          v-model="form.enabled"
          :label="$t(`${F}.enabled`)"
          :description="$t(`${F}.enabledHint`)"
          :disabled="!editable"
          data-test-id="ac-enabled"
        />
        <CInputToggleCard
          v-model="form.trusted"
          :label="$t(`${F}.trusted`)"
          :description="$t(`${F}.trustedHint`)"
          :disabled="!editable"
          data-test-id="ac-trusted"
        />
      </CPanel>

      <CPanel>
        <PartHeading :title="$t(`${F}.who`)" :text="$t(`${F}.whoHint`)" />
        <CFormGroup
          v-for="key in ROLE_FIELDS"
          :key="key"
          :input-id="`ac-${key}`"
          :label="$t(`${F}.${key}`)"
          :description="$t(`${F}.${key}Hint`)"
        >
          <CInputSelect
            v-model="form[key]"
            multiple
            :input-id="`ac-${key}`"
            :options="roleOptions"
            option-label="name"
            option-value="roleID"
            :disabled="!editable"
            :placeholder="$t(`${F}.rolesPlaceholder`)"
            :pt="{ overlay: { class: 'max-w-lg' } }"
            :data-test-id="`ac-${key}`"
          >
            <template #option="{ option }">
              <span
                class="w-full min-w-0 whitespace-normal break-words"
                :data-test-id="`ac-role-${option.roleID}`"
              >
                {{ option.name }}
              </span>
            </template>
          </CInputSelect>
        </CFormGroup>
        <CFormGroup
          input-id="ac-group"
          :label="$t(`${F}.userGroup`)"
          :description="$t(`${F}.userGroupHint`)"
        >
          <CInputSelect
            v-model="form.userGroup"
            input-id="ac-group"
            :options="groupOptions"
            option-label="name"
            option-value="id"
            :disabled="!editable"
            data-test-id="ac-group"
          />
        </CFormGroup>
      </CPanel>
    </PanelBody>

    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.authClient')"
      :conflict="saving.conflict.value"
      :busy="saving.status.value === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
  </div>
</template>

<script setup>
import { components, isHue } from '@planetcrust/human-vue'
import ItemTileInput from '@/components/ItemTileInput.vue'
import { computed, inject, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  authClientSnapshot,
  formProblems,
  GRANTS,
  iconOnGrantChange,
  toForm,
} from '../../config/authClients'
import { usePaneForm } from '../../composables/usePaneForm'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PartHeading from '../shared/PartHeading.vue'
import AuthClientSecret from './AuthClientSecret.vue'

// One auth client open in the Auth clients pane, or one being made: its name,
// how it signs in (people, sent back to a redirect URI, or an outside system
// acting as one of the project's people), its scope and validity, and who may
// sign in through it by the version's end-user roles. Changes wait for Save;
// going back asks before dropping them. A new client's secret, or one
// Regenerate made, shows on top this once.
const { CInputDateTime, CInputLabel, CInputSelect, CPanel, CSaveConflictDialog, CSegmented } =
  components

const props = defineProps({
  // The client being edited; none while making one.
  client: { type: Object, default: null },
  // The version shown, whose own labels the picker offers next to the global ones.
  projectID: { type: String, default: null },
  editable: { type: Boolean, default: false },
  deletable: { type: Boolean, default: false },
  // The end-user roles a client may name: { roleID, name }.
  roles: { type: Array, default: () => [] },
  // The project's own user groups: { id, name }.
  groups: { type: Array, default: () => [] },
  // The people a server-to-server client may act as: { id, name, email }.
  users: { type: Array, default: () => [] },
  // Stores the form, `write(form, { overwrite })`, resolving to the stored client.
  write: { type: Function, required: true },
  // Reads the stored client again.
  reload: { type: Function, default: null },
  // The client's secret, while it is shown its one time.
  secret: { type: String, default: '' },
})

const emit = defineEmits(['back', 'created', 'delete', 'regenerate', 'dismiss-secret'])

const BASE = 'project.console.authClients'
const F = `${BASE}.form`
const ROLE_FIELDS = ['permittedRoles', 'prohibitedRoles', 'forcedRoles']

const { t } = useI18n()
const $toast = inject('$toast', null)

const { form, saving, save, dirty } = usePaneForm({
  item: () => props.client,
  toForm,
  snapshot: authClientSnapshot,
  write: (f, opts) => props.write({ ...f }, opts),
  reload: () => props.reload?.(),
  editable: computed(() => props.editable),
  onCreated: stored => emit('created', stored),
  onError: err =>
    $toast?.toastErrorHandler(t(`${BASE}.${props.client ? 'saveFailed' : 'createFailed'}`))(err),
})

const grants = computed(() => GRANTS.map(key => ({ key, label: t(`${BASE}.grants.${key}`) })))

// A new client's icon follows its grant until another one is picked.
watch(
  () => form.grant,
  (to, from) => {
    if (props.client || !from) return
    form.icon = iconOnGrantChange(form.icon, from, to)
  },
)

// A role or person the client names that is no longer on offer still shows,
// by its ID, so it can be taken off.
const withMissing = (options, picked, key, label) => [
  ...options,
  ...picked
    .filter(id => id && !options.some(o => o[key] === id))
    .map(id => ({ [key]: id, name: t(label, { id }) })),
]

const roleOptions = computed(() =>
  withMissing(
    props.roles.map(r => ({ roleID: r.roleID, name: r.name })),
    ROLE_FIELDS.flatMap(k => form[k]),
    'roleID',
    `${F}.missingRole`,
  ),
)

const userOptions = computed(() =>
  withMissing(props.users, [form.impersonateUser], 'id', `${F}.missingUser`),
)

const groupOptions = computed(() =>
  withMissing(
    [{ id: '0', name: t(`${F}.defaultGroup`) }, ...props.groups],
    [form.userGroup],
    'id',
    `${F}.missingGroup`,
  ),
)

const problems = computed(() => formProblems(form))

const ready = computed(
  () => props.editable && !problems.value.length && (!props.client || dirty.value),
)

const submit = () => ready.value && save()
</script>
