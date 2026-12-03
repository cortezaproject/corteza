<template>
  <div class="flex flex-col" data-test-id="pwa-panel">
    <PanelHeader
      :title="pwa ? pwa.name : $t(`${F}.newTitle`)"
      :subtitle="pwa?.url || ''"
      :icon="KIND.icon"
      :tint="KIND.hue"
      :back-label="$t(`${BASE}.back`)"
      back-test-id="pwa-back"
      :delete-label="$t(`${BASE}.delete`)"
      :editable="editable"
      :deletable="!!pwa && deletable"
      :savable="editable"
      :save-label="$t(`${F}.${pwa ? 'save' : 'create'}`)"
      save-test-id="pwa-panel-submit"
      :can-save="ready"
      :status="saving.status.value"
      :saved-at="saving.savedAt.value"
      :error="saving.error.value"
      :dirty="dirty"
      @back="$emit('back')"
      @save="submit"
      @delete="$emit('delete', pwa)"
    />

    <PanelBody class="flex flex-col gap-4">
      <ExternalGates :gates="gates" test-id="pwa" />

      <CPanel>
        <PartHeading :title="$t(`${F}.about`)" />
        <CFormGroup input-id="pwa-name" :label="`${$t(`${F}.name`)} *`">
          <InputText
            id="pwa-name"
            v-model="form.name"
            :disabled="!editable"
            :placeholder="ph(`${F}.namePlaceholder`)"
            data-test-id="pwa-name"
          />
        </CFormGroup>
        <CFormGroup
          input-id="pwa-url"
          :label="$t(`${F}.url`)"
          :description="problems.includes('url') ? $t(`${F}.urlInvalid`) : ''"
        >
          <InputText
            id="pwa-url"
            v-model="form.url"
            :disabled="!editable"
            :invalid="problems.includes('url')"
            :placeholder="editable ? 'https://app.example.com/' : ''"
            data-test-id="pwa-url"
          />
        </CFormGroup>
        <CFormGroup input-id="pwa-description" :label="$t(`${F}.description`)">
          <Textarea
            id="pwa-description"
            v-model="form.description"
            auto-resize
            rows="2"
            :disabled="!editable"
            :placeholder="ph(`${F}.descriptionPlaceholder`)"
            data-test-id="pwa-description"
          />
        </CFormGroup>
      </CPanel>

      <CPanel data-test-id="pwa-stores">
        <PartHeading
          :title="$t(`${F}.stores`)"
          :text="$t(`${F}.storesHint`)"
          :count="form.stores.length"
        />
        <div
          v-for="(s, i) in form.stores"
          :key="i"
          class="grid gap-2 sm:grid-cols-[minmax(0,0.8fr)_14rem_minmax(0,2fr)_auto] items-start"
          :data-test-id="`pwa-store-${i}`"
        >
          <InputText
            v-model="s.name"
            :aria-label="$t(`${F}.storeName`)"
            :disabled="!editable"
            :invalid="!s.name.trim()"
            :placeholder="ph(`${F}.storeNamePlaceholder`)"
            :data-test-id="`pwa-store-${i}-name`"
          />
          <CInputSelect
            v-model="s.kind"
            :input-id="`pwa-store-${i}-kind`"
            :aria-label="$t(`${F}.storeKind`)"
            :options="kindOptions"
            option-label="label"
            option-value="value"
            :disabled="!editable"
            :data-test-id="`pwa-store-${i}-kind`"
          />
          <div class="flex items-center gap-2 min-w-0">
            <CInputSelect
              v-model="s.encryption"
              class="flex-1 min-w-0"
              :input-id="`pwa-store-${i}-encryption`"
              :aria-label="$t(`${F}.storeEncryption`)"
              :options="encryptionOptions"
              option-label="label"
              option-value="value"
              :disabled="!editable"
              :data-test-id="`pwa-store-${i}-encryption`"
            >
              <template #option="{ option }">
                <span
                  class="w-full min-w-0 whitespace-normal break-words"
                  :data-test-id="`pwa-encryption-${option.value}`"
                >
                  {{ option.label }}
                </span>
              </template>
            </CInputSelect>
            <div class="w-28 shrink-0">
              <CPill
                :tone="isPlain(s) ? 'negative' : 'positive'"
                :data-test-id="`pwa-store-${i}-${isPlain(s) ? 'plain' : 'encrypted'}`"
              >
                {{ $t(`${F}.${isPlain(s) ? 'storePlain' : 'storeEncrypted'}`) }}
              </CPill>
            </div>
          </div>
          <Button
            v-if="editable"
            icon="pi pi-times"
            text
            rounded
            severity="secondary"
            :aria-label="$t(`${F}.storeRemove`)"
            :data-test-id="`pwa-store-${i}-remove`"
            @click="form.stores.splice(i, 1)"
          />
        </div>
        <span v-if="problems.includes('stores')" :class="['text-caption', MISSING]">
          {{ $t(`${F}.storeNameMissing`) }}
        </span>
        <CNotice v-if="!form.stores.length" tone="attention" data-test-id="pwa-no-stores">
          {{ $t(`${F}.noStores`) }}
        </CNotice>
        <div v-if="editable">
          <Button
            :label="$t(`${F}.storeAdd`)"
            icon="pi pi-plus"
            size="small"
            severity="secondary"
            outlined
            data-test-id="pwa-store-add"
            @click="form.stores.push(blankStore())"
          />
        </div>
      </CPanel>

      <CPanel>
        <PartHeading :title="$t(`${F}.access`)" :text="$t(`${F}.accessHint`)" />
        <div class="grid gap-2 sm:grid-cols-2">
          <CChoiceCard
            v-for="a in ACCESS"
            :key="a"
            v-model="form.access"
            type="radio"
            name="pwa-access"
            :value="a"
            :input-id="`pwa-access-${a}`"
            :label="$t(`${BASE}.access.${a}`)"
            :hint="$t(`${F}.accessNotes.${a}`)"
            :disabled="!editable"
            :data-test-id="`pwa-access-${a}`"
          />
        </div>

        <PartHeading :title="$t(`${F}.controls`)" :text="$t(`${F}.controlsHint`)" />
        <div class="flex flex-col gap-2">
          <CChoiceCard
            v-for="c in controls"
            :key="c.key"
            v-model="form.controls"
            :value="c.key"
            :input-id="`pwa-control-${c.key}`"
            :label="$t(`${BASE}.controls.${c.key}.label`)"
            :hint="$t(`${BASE}.controls.${c.key}.note`)"
            :disabled="!editable"
            :data-test-id="`pwa-control-${c.key}`"
          >
            <template #end>
              <CPill tone="neutral">{{ $t(`project.console.external.when.${c.when}`) }}</CPill>
            </template>
          </CChoiceCard>
        </div>
      </CPanel>

      <CPanel>
        <PartHeading :title="$t(`${F}.client`)" :text="$t(`${F}.clientHint`)" />
        <CFormGroup input-id="pwa-client" :label="$t(`${F}.clientPick`)">
          <CInputSelect
            v-model="form.clientID"
            input-id="pwa-client"
            :options="clientOptions"
            option-label="name"
            option-value="id"
            show-clear
            :disabled="!editable"
            :placeholder="ph(`${F}.clientPlaceholder`)"
            data-test-id="pwa-client"
          >
            <template #option="{ option }">
              <span
                class="w-full min-w-0 whitespace-normal break-words"
                :data-test-id="`pwa-client-${option.id}`"
              >
                {{ option.name }}
              </span>
            </template>
          </CInputSelect>
        </CFormGroup>
        <CNotice v-if="!form.clientID" tone="attention" data-test-id="pwa-no-client">
          {{ $t(`${F}.noClient`) }}
        </CNotice>
      </CPanel>

      <ExternalMaintainer
        v-model="form.maintainer"
        :members="members"
        :editable="editable"
        test-id="pwa"
      />

      <ExternalSource
        v-model="form.source"
        :editable="editable"
        repo-placeholder="https://git.example.com/apps/field-inspections"
        test-id="pwa"
      />
    </PanelBody>

    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectPwa')"
      :conflict="saving.conflict.value"
      :busy="saving.status.value === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
  </div>
</template>

<script setup>
import { components, hue, resourceKind } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { sharedGateText } from '../../config/external'
import { personName } from '../../config/people'
import {
  ACCESS,
  blankStore,
  CONTROLS,
  ENCRYPTIONS,
  pwaSnapshot,
  formProblems,
  isPlain,
  requirementsOf,
  STORE_KINDS,
  toForm,
} from '../../config/pwa'
import { usePaneForm } from '../../composables/usePaneForm'
import ExternalGates from '../external/ExternalGates.vue'
import ExternalMaintainer from '../external/ExternalMaintainer.vue'
import ExternalSource from '../external/ExternalSource.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PartHeading from '../shared/PartHeading.vue'

// One PWA open in the Progressive web apps pane, or one being made: what and
// where it is, the stores it keeps on the device and how each is encrypted,
// who may open it and the controls that access needs, the auth client people
// sign in through, who maintains it and the source of this version. The four
// go-live requirements on top follow the PWA as it is edited. Changes wait for
// Save; going back asks before dropping them.
const { CChoiceCard, CInputSelect, CNotice, CPanel, CPill, CSaveConflictDialog } = components

const props = defineProps({
  // The PWA being edited; none while making one.
  pwa: { type: Object, default: null },
  editable: { type: Boolean, default: false },
  deletable: { type: Boolean, default: false },
  // The project's auth clients: { id, name, grant }.
  clients: { type: Array, default: () => [] },
  // The project's members: { id, name, email }.
  members: { type: Array, default: () => [] },
  // Stores the form, `write(form, { overwrite })`, resolving to the stored PWA.
  write: { type: Function, required: true },
  // Reads the stored PWA again.
  reload: { type: Function, default: null },
})

const emit = defineEmits(['back', 'created', 'delete'])

const BASE = 'project.console.pwa'
const KIND = resourceKind('system:project-pwa')
const MISSING = hue('red').text
const F = `${BASE}.form`

const { t } = useI18n()
const $toast = inject('$toast', null)

const { form, saving, save, dirty } = usePaneForm({
  item: () => props.pwa,
  toForm,
  snapshot: pwaSnapshot,
  write: (f, opts) =>
    props.write(
      {
        ...f,
        controls: [...f.controls],
        stores: f.stores.map(s => ({ ...s })),
        maintainer: { ...f.maintainer },
        source: { ...f.source },
      },
      opts,
    ),
  reload: () => props.reload?.(),
  editable: computed(() => props.editable),
  onCreated: stored => emit('created', stored),
  onError: err =>
    $toast?.toastErrorHandler(t(`${BASE}.${props.pwa ? 'saveFailed' : 'createFailed'}`))(err),
})

const controls = computed(() => CONTROLS.filter(c => c.when === 'all' || c.when === form.access))

const kindOptions = computed(() =>
  STORE_KINDS.map(value => ({ value, label: t(`${BASE}.kinds.${value}`) })),
)
const encryptionOptions = computed(() =>
  ENCRYPTIONS.map(value => ({ value, label: t(`${BASE}.encryptions.${value}`) })),
)

// Only clients people sign in through are on offer; one the PWA names that is
// not still shows, by its ID, so it can be changed.
const clientOptions = computed(() => {
  const options = props.clients
    .filter(c => c.grant === 'authorization_code')
    .map(c => ({ id: c.id, name: c.name }))
  const id = form.clientID
  return id && !options.some(o => o.id === id)
    ? [...options, { id, name: t(`${F}.missingClient`, { id }) }]
    : options
})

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
      text = r.met
        ? t(`${R}.met`, { name: nameOfClient(form.clientID) })
        : r.reason === 'machine'
          ? t(`${R}.machine`, { name: nameOfClient(form.clientID) })
          : t(`${R}.missing`)
    } else if (r.key === 'sec') {
      const total = controls.value.length
      const parts = []
      if (r.noStores) parts.push(t(`${R}.noStores`))
      if (r.plain.length) {
        parts.push(
          t(`${R}.plain`, { count: r.plain.length, names: r.plain.join(', ') }, r.plain.length),
        )
      }
      if (r.missing.length) {
        parts.push(t(`${R}.open`, { count: r.missing.length, total }, r.missing.length))
      }
      text = r.met ? t(`${R}.met`) : parts.join(' ')
    } else {
      text = sharedGateText(t, r, form, nameOfMember)
    }
    return { ...r, label: t(`${BASE}.rules.${r.key}.label`), text }
  }),
)

const problems = computed(() => formProblems(form))

const ready = computed(
  () => props.editable && !problems.value.length && (!props.pwa || dirty.value),
)

const submit = () => ready.value && save()
</script>
