<template>
  <div class="flex flex-col" data-test-id="ef-panel">
    <PanelHeader
      :title="externalForm ? externalForm.name : $t(`${F}.newTitle`)"
      :subtitle="externalForm?.url || ''"
      icon="pi pi-list"
      tint="orange"
      :back-label="$t(`${BASE}.back`)"
      back-test-id="ef-back"
      :delete-label="$t(`${BASE}.delete`)"
      :editable="editable"
      :deletable="!!externalForm && deletable"
      :savable="editable"
      :save-label="$t(`${F}.${externalForm ? 'save' : 'create'}`)"
      save-test-id="ef-panel-submit"
      :can-save="ready"
      :status="saving ? 'saving' : savedAt && !dirty ? 'saved' : 'idle'"
      :saved-at="savedAt"
      :dirty="dirty"
      @back="$emit('back')"
      @save="submit"
      @delete="$emit('delete', externalForm)"
    />

    <PanelBody class="flex flex-col gap-4">
      <CPanel data-test-id="ef-gates">
        <div class="flex items-center gap-2 flex-wrap">
          <span class="text-item-title flex-1 min-w-0">{{ $t(`${F}.goLive`) }}</span>
          <CPill
            :tone="open ? 'negative' : 'positive'"
            :data-test-id="`ef-gates-${open ? 'open' : 'ready'}`"
          >
            {{ open ? $t(`${BASE}.open`, { count: open }, open) : $t(`${F}.allMet`) }}
          </CPill>
        </div>
        <div class="grid gap-2 sm:grid-cols-2">
          <div
            v-for="g in gates"
            :key="g.key"
            class="flex items-start gap-2.5 rounded-lg border border-surface px-3 py-2.5"
            :data-test-id="`ef-gate-${g.key}-${g.met ? 'met' : 'open'}`"
          >
            <i
              class="pi mt-0.5 text-sm"
              :class="g.met ? `pi-check-circle ${MET}` : `pi-times-circle ${OPEN}`"
              aria-hidden="true"
            />
            <div class="min-w-0">
              <div class="text-item-title">{{ $t(`${BASE}.rules.${g.key}.label`) }}</div>
              <div class="text-caption whitespace-normal break-words">{{ g.text }}</div>
            </div>
          </div>
        </div>
      </CPanel>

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
              <CPill tone="neutral">{{ $t(`${F}.when.${c.when}`) }}</CPill>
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

      <CPanel>
        <PartHeading :title="$t(`${F}.maintainer`)" :text="$t(`${F}.maintainerHint`)" />
        <CSegmented
          v-model="form.maintainer.type"
          option-value="key"
          :options="maintainerTypes"
          :disabled="!editable"
          test-id="ef-maintainer-type"
        />
        <CFormGroup
          v-if="form.maintainer.type === 'person'"
          input-id="ef-maintainer-user"
          :label="$t(`${F}.maintainerUser`)"
        >
          <CInputSelect
            v-model="form.maintainer.userID"
            input-id="ef-maintainer-user"
            :options="memberOptions"
            option-label="name"
            option-value="id"
            :disabled="!editable"
            :placeholder="ph(`${F}.maintainerUserPlaceholder`)"
            data-test-id="ef-maintainer-user"
          />
        </CFormGroup>
        <CFormGroup
          v-else-if="form.maintainer.type"
          input-id="ef-maintainer-name"
          :label="$t(`${F}.maintainerName.${form.maintainer.type}`)"
        >
          <InputText
            id="ef-maintainer-name"
            v-model="form.maintainer.name"
            :disabled="!editable"
            :placeholder="ph(`${F}.maintainerNamePlaceholder.${form.maintainer.type}`)"
            data-test-id="ef-maintainer-name"
          />
        </CFormGroup>
        <CFormGroup
          v-if="form.maintainer.type"
          input-id="ef-maintainer-contact"
          :label="$t(`${F}.maintainerContact`)"
        >
          <InputText
            id="ef-maintainer-contact"
            v-model="form.maintainer.contact"
            :disabled="!editable"
            :placeholder="ph(`${F}.maintainerContactPlaceholder`)"
            data-test-id="ef-maintainer-contact"
          />
        </CFormGroup>
      </CPanel>

      <CPanel>
        <PartHeading :title="$t(`${F}.source`)" :text="$t(`${F}.sourceHint`)" />
        <div class="grid gap-3 sm:grid-cols-2">
          <CFormGroup input-id="ef-source-version" :label="$t(`${F}.sourceVersion`)">
            <InputText
              id="ef-source-version"
              v-model="form.source.version"
              :disabled="!editable"
              :placeholder="editable ? 'v1.0.0' : ''"
              data-test-id="ef-source-version"
            />
          </CFormGroup>
          <CFormGroup
            input-id="ef-source-ref"
            :label="$t(`${F}.sourceRef`)"
            :description="$t(`${F}.sourceRefHint`)"
          >
            <InputText
              id="ef-source-ref"
              v-model="form.source.ref"
              :disabled="!editable"
              :placeholder="editable ? 'v1.0.0 or 3f2a9c1' : ''"
              data-test-id="ef-source-ref"
            />
          </CFormGroup>
        </div>
        <CFormGroup input-id="ef-source-repo" :label="$t(`${F}.sourceRepo`)">
          <InputText
            id="ef-source-repo"
            v-model="form.source.repo"
            :disabled="!editable"
            :placeholder="editable ? 'https://git.example.com/forms/benefit-change' : ''"
            data-test-id="ef-source-repo"
          />
        </CFormGroup>
        <CFormGroup input-id="ef-source-note" :label="$t(`${F}.sourceNote`)">
          <Textarea
            id="ef-source-note"
            v-model="form.source.note"
            auto-resize
            rows="2"
            :disabled="!editable"
            :placeholder="ph(`${F}.sourceNotePlaceholder`)"
            data-test-id="ef-source-note"
          />
        </CFormGroup>
      </CPanel>
    </PanelBody>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ACCESS,
  CONTROLS,
  formChanged,
  formProblems,
  MAINTAINERS,
  openRequirements,
  requirementsOf,
  toForm,
} from '../../config/externalForms'
import { useUnsavedGuard } from '../../composables/useUnsavedGuard'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PartHeading from '../shared/PartHeading.vue'

// One external form open in the External Forms pane, or one being made: what
// and where it is, who may open it and the controls that access needs, the
// auth client it reaches @Human through, who maintains it and the source of
// this version. The four go-live requirements on top follow the form as it is
// edited. Changes wait for Save; going back asks before dropping them.
const { CChoiceCard, CInputSelect, CNotice, CPanel, CPill, CSegmented } = components

const props = defineProps({
  // The form being edited; none while making one.
  externalForm: { type: Object, default: null },
  editable: { type: Boolean, default: false },
  deletable: { type: Boolean, default: false },
  // The project's auth clients: { id, name, grant }.
  clients: { type: Array, default: () => [] },
  // The project's members: { id, name, email }.
  members: { type: Array, default: () => [] },
  saving: { type: Boolean, default: false },
  savedAt: { type: Date, default: null },
})

const emit = defineEmits(['back', 'submit', 'delete'])

const BASE = 'project.console.externalForms'
const F = `${BASE}.form`
const MET = hue('green').text
const OPEN = hue('red').text

const { t } = useI18n()

const form = reactive(toForm(null))
const saved = computed(() => toForm(props.externalForm))

watch(
  () => props.externalForm?.id,
  () => Object.assign(form, toForm(props.externalForm)),
  { immediate: true },
)

// A save lands in `externalForm`; the form follows it.
watch(
  () => props.savedAt,
  at => at && Object.assign(form, toForm(props.externalForm)),
)

const controls = computed(() => CONTROLS.filter(c => c.when === 'all' || c.when === form.access))

const maintainerTypes = computed(() =>
  MAINTAINERS.map(key => ({ key, label: t(`${BASE}.maintainers.${key}`) })),
)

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

const memberOptions = computed(() =>
  withMissing(props.members, form.maintainer.userID, `${F}.missingMember`),
)

// A field's placeholder, shown only while the form can be edited.
const ph = key => (props.editable ? t(key) : '')

const nameOfClient = id => props.clients.find(c => c.id === id)?.name || id
const nameOfMember = id => props.members.find(m => m.id === id)?.name || id

const requirements = computed(() => requirementsOf(form, props.clients))
const open = computed(() => openRequirements(requirements.value))

// Each requirement with the line saying where it stands.
const gates = computed(() =>
  requirements.value.map(r => {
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
    } else if (r.key === 'code') {
      text = r.met ? t(`${R}.met`, { version: form.source.version.trim() }) : t(`${R}.open`)
    } else {
      const mt = form.maintainer
      const name = mt.type === 'person' ? nameOfMember(mt.userID) : mt.name.trim()
      text = r.met ? t(`${R}.met.${mt.type}`, { name }) : t(`${R}.open`)
    }
    return { ...r, text }
  }),
)

const problems = computed(() => formProblems(form))

const dirty = computed(() => props.editable && formChanged(form, saved.value))

useUnsavedGuard(dirty)

const ready = computed(
  () => props.editable && !problems.value.length && (!props.externalForm || dirty.value),
)

const submit = () => {
  if (!ready.value || props.saving) return
  emit('submit', {
    ...form,
    controls: [...form.controls],
    maintainer: { ...form.maintainer },
    source: { ...form.source },
  })
}
</script>
