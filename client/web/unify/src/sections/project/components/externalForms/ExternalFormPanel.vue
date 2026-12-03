<template>
  <div class="flex flex-col" data-test-id="ef-panel">
    <PanelHeader
      :title="externalForm ? externalForm.name : $t(`${F}.newTitle`)"
      :subtitle="externalForm?.url || ''"
      :icon="KIND.icon"
      :tint="KIND.hue"
      :back-label="$t(`${BASE}.back`)"
      back-test-id="ef-back"
      :delete-label="$t(`${BASE}.delete`)"
      :editable="editable"
      :deletable="!!externalForm && deletable"
      :savable="editable"
      :save-label="$t(`${F}.${externalForm ? 'save' : 'create'}`)"
      save-test-id="ef-panel-submit"
      :can-save="ready"
      :status="saving.status.value"
      :saved-at="saving.savedAt.value"
      :error="saving.error.value"
      :dirty="dirty"
      @back="$emit('back')"
      @save="submit"
      @delete="$emit('delete', externalForm)"
    />

    <PanelBody class="flex flex-col gap-4">
      <ExternalGates :gates="gates" test-id="ef" />

      <CPanel>
        <PartHeading :title="$t(`${F}.about`)" />
        <CFormGroup input-id="ef-name" :label="`${$t(`${F}.name`)} *`">
          <InputText
            id="ef-name"
            v-model="form.name"
            :disabled="!editable"
            :placeholder="ph(`${F}.namePlaceholder`)"
            data-test-id="ef-name"
          />
        </CFormGroup>
        <CFormGroup
          input-id="ef-url"
          :label="$t(`${F}.url`)"
          :description="problems.includes('url') ? $t(`${F}.urlInvalid`) : ''"
        >
          <InputText
            id="ef-url"
            v-model="form.url"
            :disabled="!editable"
            :invalid="problems.includes('url')"
            :placeholder="editable ? 'https://forms.example.com/…' : ''"
            data-test-id="ef-url"
          />
        </CFormGroup>
        <CFormGroup input-id="ef-description" :label="$t(`${F}.description`)">
          <Textarea
            id="ef-description"
            v-model="form.description"
            auto-resize
            rows="2"
            :disabled="!editable"
            :placeholder="ph(`${F}.descriptionPlaceholder`)"
            data-test-id="ef-description"
          />
        </CFormGroup>
      </CPanel>

      <CPanel>
        <PartHeading :title="$t(`${F}.access`)" :text="$t(`${F}.accessHint`)" />
        <div class="grid gap-2 sm:grid-cols-2">
          <CChoiceCard
            v-for="a in ACCESS"
            :key="a"
            v-model="form.access"
            type="radio"
            name="ef-access"
            :value="a"
            :input-id="`ef-access-${a}`"
            :label="$t(`${BASE}.access.${a}`)"
            :hint="$t(`${F}.accessNotes.${a}`)"
            :disabled="!editable"
            :data-test-id="`ef-access-${a}`"
          />
        </div>

        <PartHeading :title="$t(`${F}.controls`)" :text="$t(`${F}.controlsHint`)" />
        <div class="flex flex-col gap-2">
          <CChoiceCard
            v-for="c in controls"
            :key="c.key"
            v-model="form.controls"
            :value="c.key"
            :input-id="`ef-control-${c.key}`"
            :label="$t(`${BASE}.controls.${c.key}.label`)"
            :hint="$t(`${BASE}.controls.${c.key}.note`)"
            :disabled="!editable"
            :data-test-id="`ef-control-${c.key}`"
          >
            <template #end>
              <CPill tone="neutral">{{ $t(`project.console.external.when.${c.when}`) }}</CPill>
            </template>
          </CChoiceCard>
        </div>
      </CPanel>

      <CPanel>
        <PartHeading :title="$t(`${F}.client`)" :text="$t(`${F}.clientHint`)" />
        <CFormGroup input-id="ef-client" :label="$t(`${F}.clientPick`)">
          <CInputSelect
            v-model="form.clientID"
            input-id="ef-client"
            :options="clientOptions"
            option-label="name"
            option-value="id"
            show-clear
            :disabled="!editable"
            :placeholder="ph(`${F}.clientPlaceholder`)"
            data-test-id="ef-client"
          >
            <template #option="{ option }">
              <span
                class="w-full min-w-0 whitespace-normal break-words"
                :data-test-id="`ef-client-${option.id}`"
              >
                {{ option.name }}
              </span>
            </template>
          </CInputSelect>
        </CFormGroup>
        <CNotice v-if="!form.clientID" tone="attention" data-test-id="ef-no-client">
          {{ $t(`${F}.noClient`) }}
        </CNotice>
      </CPanel>

      <ExternalMaintainer
        v-model="form.maintainer"
        :members="members"
        :editable="editable"
        test-id="ef"
      />

      <ExternalSource
        v-model="form.source"
        :editable="editable"
        repo-placeholder="https://git.example.com/forms/benefit-change"
        test-id="ef"
      />
    </PanelBody>

    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectExternalForm')"
      :conflict="saving.conflict.value"
      :busy="saving.status.value === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
  </div>
</template>

<script setup>
import { components, resourceKind } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { sharedGateText } from '../../config/external'
import { personName } from '../../config/people'
import {
  ACCESS,
  CONTROLS,
  externalFormSnapshot,
  formProblems,
  requirementsOf,
  toForm,
} from '../../config/externalForms'
import { usePaneForm } from '../../composables/usePaneForm'
import ExternalGates from '../external/ExternalGates.vue'
import ExternalMaintainer from '../external/ExternalMaintainer.vue'
import ExternalSource from '../external/ExternalSource.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PartHeading from '../shared/PartHeading.vue'

// One external form open in the External Forms pane, or one being made: what
// and where it is, who may open it and the controls that access needs, the
// auth client it reaches @Human through, who maintains it and the source of
// this version. The four go-live requirements on top follow the form as it is
// edited. Changes wait for Save; going back asks before dropping them.
const { CChoiceCard, CInputSelect, CNotice, CPanel, CPill, CSaveConflictDialog } = components

const props = defineProps({
  // The form being edited; none while making one.
  externalForm: { type: Object, default: null },
  editable: { type: Boolean, default: false },
  deletable: { type: Boolean, default: false },
  // The project's auth clients: { id, name, grant }.
  clients: { type: Array, default: () => [] },
  // The project's members: { id, name, email }.
  members: { type: Array, default: () => [] },
  // Stores the form, `write(form, { overwrite })`, resolving to the stored external form.
  write: { type: Function, required: true },
  // Reads the stored external form again.
  reload: { type: Function, default: null },
})

const emit = defineEmits(['back', 'created', 'delete'])

const BASE = 'project.console.externalForms'
const KIND = resourceKind('system:project-external-form')
const F = `${BASE}.form`

const { t } = useI18n()
const $toast = inject('$toast', null)

const { form, saving, save, dirty } = usePaneForm({
  item: () => props.externalForm,
  toForm,
  snapshot: externalFormSnapshot,
  write: (f, opts) =>
    props.write(
      {
        ...f,
        controls: [...f.controls],
        maintainer: { ...f.maintainer },
        source: { ...f.source },
      },
      opts,
    ),
  reload: () => props.reload?.(),
  editable: computed(() => props.editable),
  onCreated: stored => emit('created', stored),
  onError: err =>
    $toast?.toastErrorHandler(t(`${BASE}.${props.externalForm ? 'saveFailed' : 'createFailed'}`))(
      err,
    ),
})

const controls = computed(() => CONTROLS.filter(c => c.when === 'all' || c.when === form.access))

// A client or member the form names that is no longer on offer still shows,
// by its ID, so it can be changed.
const withMissing = (options, id, label) =>
  id && !options.some(o => o.id === id) ? [...options, { id, name: t(label, { id }) }] : options

const clientOptions = computed(() =>
  withMissing(
    props.clients.map(c => ({
      id: c.id,
      name: `${c.name} · ${t(`project.console.authClients.grants.${c.grant || 'none'}`)}`,
    })),
    form.clientID,
    `${F}.missingClient`,
  ),
)

// A field's placeholder, shown only while the form can be edited.
const ph = key => (props.editable ? t(key) : '')

const nameOfClient = id => props.clients.find(c => c.id === id)?.name || id
const nameOfMember = id => personName(id, uid => props.members.find(m => m.id === uid))

// Each requirement with the line saying where it stands.
const gates = computed(() =>
  requirementsOf(form, props.clients).map(r => {
    const R = `${BASE}.gate.${r.key}`
    let text = ''
    if (r.key === 'auth') {
      const name = nameOfClient(form.clientID)
      text = r.met
        ? t(`${R}.${form.access}`, { name })
        : r.reason === 'machine'
          ? t(`${R}.machine`, { name })
          : t(`${R}.missing`)
    } else if (r.key === 'sec') {
      const total = controls.value.length
      text = r.met
        ? t(`${R}.met.${form.access}`)
        : t(`${R}.open`, { count: r.missing.length, total }, r.missing.length)
    } else {
      text = sharedGateText(t, r, form, nameOfMember)
    }
    return { ...r, label: t(`${BASE}.rules.${r.key}.label`), text }
  }),
)

const problems = computed(() => formProblems(form))

const ready = computed(
  () => props.editable && !problems.value.length && (!props.externalForm || dirty.value),
)

const submit = () => ready.value && save()
</script>
