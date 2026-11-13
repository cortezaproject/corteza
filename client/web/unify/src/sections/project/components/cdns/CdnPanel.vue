<template>
  <div class="flex flex-col" data-test-id="cdn-panel">
    <PanelHeader
      :title="cdn ? cdn.name : $t(`${F}.newTitle`)"
      :subtitle="cdn ? cdn.hosts.join(' · ') : ''"
      :icon="form.ai ? 'pi pi-microchip-ai' : 'pi pi-globe'"
      :tint="form.ai ? 'purple' : 'teal'"
      :back-label="$t(`${BASE}.back`)"
      back-test-id="cdn-back"
      :delete-label="$t(`${BASE}.delete`)"
      :editable="editable"
      :deletable="!!cdn && deletable"
      :savable="editable"
      :save-label="$t(`${F}.${cdn ? 'save' : 'create'}`)"
      save-test-id="cdn-panel-submit"
      :can-save="ready"
      :status="saving.status.value"
      :saved-at="saving.savedAt.value"
      :error="saving.error.value"
      :dirty="dirty"
      @back="$emit('back')"
      @save="submit"
      @delete="$emit('delete', cdn)"
    >
      <template v-if="cdn" #tags>
        <CPill :tone="TONES[cdn.status]" :data-test-id="`cdn-panel-status-${cdn.status}`">
          {{ $t(`${BASE}.status.${cdn.status}`) }}
        </CPill>
      </template>
    </PanelHeader>

    <PanelBody class="flex flex-col gap-4">
      <CPanel>
        <PartHeading :title="$t(`${F}.about`)" />
        <div class="grid gap-3 sm:grid-cols-2">
          <CFormGroup input-id="cdn-name" :label="`${$t(`${F}.name`)} *`">
            <InputText
              id="cdn-name"
              v-model="form.name"
              :disabled="!editable"
              :placeholder="ph(`${F}.namePlaceholder`)"
              data-test-id="cdn-name"
            />
          </CFormGroup>
          <CFormGroup input-id="cdn-operator" :label="$t(`${F}.operator`)">
            <InputText
              id="cdn-operator"
              v-model="form.operator"
              :disabled="!editable"
              :placeholder="ph(`${F}.operatorPlaceholder`)"
              data-test-id="cdn-operator"
            />
          </CFormGroup>
        </div>
        <CFormGroup
          v-for="k in ['description', 'purpose', 'nature']"
          :key="k"
          :input-id="`cdn-${k}`"
          :label="$t(`${F}.${k}`)"
        >
          <Textarea
            :id="`cdn-${k}`"
            v-model="form[k]"
            auto-resize
            rows="2"
            :disabled="!editable"
            :placeholder="ph(`${F}.${k}Placeholder`)"
            :data-test-id="`cdn-${k}`"
          />
        </CFormGroup>
      </CPanel>

      <CPanel data-test-id="cdn-hosts">
        <PartHeading
          :title="`${$t(`${F}.hosts`)} *`"
          :text="$t(`${F}.hostsHint`)"
          :count="hostCount"
        />
        <div
          v-for="(_, i) in form.hosts"
          :key="i"
          class="flex items-center gap-2"
          :data-test-id="`cdn-host-${i}`"
        >
          <InputText
            v-model="form.hosts[i]"
            class="flex-1 min-w-0"
            :aria-label="$t(`${F}.hosts`)"
            :disabled="!editable"
            :invalid="hostInvalid(form.hosts[i])"
            :placeholder="ph(`${F}.hostPlaceholder`)"
            :data-test-id="`cdn-host-${i}-input`"
          />
          <Button
            v-if="editable && form.hosts.length > 1"
            icon="pi pi-times"
            text
            rounded
            severity="secondary"
            :aria-label="$t(`${F}.hostRemove`)"
            :data-test-id="`cdn-host-${i}-remove`"
            @click="form.hosts.splice(i, 1)"
          />
        </div>
        <span v-if="problems.includes('hosts')" :class="['text-caption', MISSING]">
          {{ $t(`${F}.hostsInvalid`) }}
        </span>
        <CNotice v-if="problems.includes('cdnjs')" tone="attention" data-test-id="cdn-hosts-cdnjs">
          {{ $t(`${F}.hostsCdnjs`) }}
        </CNotice>
        <div v-if="editable">
          <Button
            :label="$t(`${F}.hostAdd`)"
            icon="pi pi-plus"
            size="small"
            severity="secondary"
            outlined
            data-test-id="cdn-host-add"
            @click="form.hosts.push('')"
          />
        </div>
      </CPanel>

      <CPanel>
        <PartHeading :title="$t(`${F}.ai`)" :text="$t(`${F}.aiHint`)" />
        <div class="grid gap-2 sm:grid-cols-2">
          <CChoiceCard
            v-for="a in [true, false]"
            :key="String(a)"
            v-model="form.ai"
            type="radio"
            name="cdn-ai"
            :value="a"
            :input-id="`cdn-ai-${a ? 'yes' : 'no'}`"
            :label="$t(`${F}.${a ? 'aiYes' : 'aiNo'}`)"
            :hint="$t(`${F}.${a ? 'aiYesHint' : 'aiNoHint'}`)"
            :disabled="!editable"
            :data-test-id="`cdn-ai-${a ? 'yes' : 'no'}`"
          />
        </div>
        <CFormGroup input-id="cdn-ai-why" :label="$t(`${F}.aiWhy`)">
          <Textarea
            id="cdn-ai-why"
            v-model="form.aiWhy"
            auto-resize
            rows="2"
            :disabled="!editable"
            :placeholder="ph(`${F}.aiWhyPlaceholder`)"
            data-test-id="cdn-ai-why"
          />
        </CFormGroup>
        <CFormGroup v-if="form.ai" input-id="cdn-ai-system" :label="$t(`${F}.aiSystem`)">
          <CInputSelect
            v-model="form.aiSystemID"
            input-id="cdn-ai-system"
            :options="aiSystemOptions"
            option-label="name"
            option-value="id"
            show-clear
            :disabled="!editable"
            :placeholder="ph(`${F}.aiSystemPlaceholder`)"
            data-test-id="cdn-ai-system"
          >
            <template #option="{ option }">
              <span
                class="w-full min-w-0 whitespace-normal break-words"
                :data-test-id="`cdn-ai-system-${option.id}`"
              >
                {{ option.name }}
              </span>
            </template>
          </CInputSelect>
        </CFormGroup>
      </CPanel>

      <CPanel data-test-id="cdn-assets">
        <PartHeading
          :title="$t(`${F}.assets`)"
          :text="$t(`${F}.assetsHint`)"
          :count="form.assets.length"
        />
        <div
          v-for="(a, i) in form.assets"
          :key="i"
          class="grid gap-2 sm:grid-cols-[minmax(0,1.4fr)_minmax(0,0.8fr)_minmax(0,0.8fr)_minmax(0,1.4fr)_auto] items-center"
          :data-test-id="`cdn-asset-${i}`"
        >
          <InputText
            v-model="a.name"
            :aria-label="$t(`${F}.assetName`)"
            :placeholder="ph(`${F}.assetName`)"
            :disabled="!editable"
            :invalid="!a.name.trim()"
            :data-test-id="`cdn-asset-${i}-name`"
          />
          <InputText
            v-model="a.version"
            :aria-label="$t(`${F}.assetVersion`)"
            :placeholder="ph(`${F}.assetVersion`)"
            :disabled="!editable"
            :data-test-id="`cdn-asset-${i}-version`"
          />
          <InputText
            v-model="a.kind"
            :aria-label="$t(`${F}.assetKind`)"
            :placeholder="ph(`${F}.assetKind`)"
            :disabled="!editable"
            :data-test-id="`cdn-asset-${i}-kind`"
          />
          <div class="flex items-center gap-2 min-w-0">
            <InputText
              v-model="a.pin"
              class="flex-1 min-w-0"
              :aria-label="$t(`${F}.assetPin`)"
              :placeholder="ph(`${F}.assetPin`)"
              :disabled="!editable"
              :data-test-id="`cdn-asset-${i}-pin`"
            />
            <CPill
              :tone="isPinned(a) ? 'positive' : 'attention'"
              :data-test-id="`cdn-asset-${i}-${isPinned(a) ? 'pinned' : 'unpinned'}`"
            >
              {{ $t(`${F}.${isPinned(a) ? 'pinned' : 'unpinned'}`) }}
            </CPill>
          </div>
          <Button
            v-if="editable"
            icon="pi pi-times"
            text
            rounded
            severity="secondary"
            :aria-label="$t(`${F}.assetRemove`)"
            :data-test-id="`cdn-asset-${i}-remove`"
            @click="form.assets.splice(i, 1)"
          />
        </div>
        <span v-if="problems.includes('assets')" :class="['text-caption', MISSING]">
          {{ $t(`${F}.assetsMissing`) }}
        </span>
        <div v-if="editable">
          <Button
            :label="$t(`${F}.assetAdd`)"
            icon="pi pi-plus"
            size="small"
            severity="secondary"
            outlined
            data-test-id="cdn-asset-add"
            @click="form.assets.push(blankAsset())"
          />
        </div>
      </CPanel>

      <CPanel>
        <PartHeading :title="$t(`${F}.facts`)" />
        <div class="grid gap-3 sm:grid-cols-2">
          <CFormGroup input-id="cdn-data-leaves" :label="$t(`${F}.dataLeaves`)">
            <InputText
              id="cdn-data-leaves"
              v-model="form.dataLeaves"
              :disabled="!editable"
              :placeholder="ph(`${F}.dataLeavesPlaceholder`)"
              data-test-id="cdn-data-leaves"
            />
          </CFormGroup>
          <CFormGroup input-id="cdn-region" :label="$t(`${F}.region`)">
            <InputText
              id="cdn-region"
              v-model="form.region"
              :disabled="!editable"
              :placeholder="ph(`${F}.regionPlaceholder`)"
              data-test-id="cdn-region"
            />
          </CFormGroup>
        </div>
      </CPanel>

      <CPanel data-test-id="cdn-approval">
        <PartHeading :title="$t(`${F}.approval`)" :text="$t(`${F}.approvalHint`)" />
        <div class="grid gap-2 sm:grid-cols-3">
          <CChoiceCard
            v-for="s in STATUSES"
            :key="s"
            v-model="form.status"
            type="radio"
            name="cdn-status"
            :value="s"
            :input-id="`cdn-status-${s}`"
            :label="$t(`${BASE}.status.${s}`)"
            :disabled="!editable"
            :data-test-id="`cdn-status-${s}`"
          />
        </div>
        <template v-if="form.status !== 'awaiting'">
          <CFormGroup
            input-id="cdn-approver"
            :label="`${$t(`${F}.approver`)} *`"
            :description="decidedText"
          >
            <CInputSelect
              v-model="form.approverID"
              input-id="cdn-approver"
              :options="memberOptions"
              option-label="name"
              option-value="id"
              :invalid="problems.includes('approver')"
              :disabled="!editable"
              :placeholder="ph(`${F}.approverPlaceholder`)"
              data-test-id="cdn-approver"
            >
              <template #option="{ option }">
                <span
                  class="w-full min-w-0 whitespace-normal break-words"
                  :data-test-id="`cdn-approver-${option.id}`"
                >
                  {{ option.name }}
                </span>
              </template>
            </CInputSelect>
          </CFormGroup>
          <span v-if="problems.includes('approver')" :class="['text-caption', MISSING]">
            {{ $t(`${F}.approverMissing`) }}
          </span>
        </template>
        <template v-if="form.status === 'declined'">
          <CFormGroup input-id="cdn-decline-reason" :label="`${$t(`${F}.declineReason`)} *`">
            <Textarea
              id="cdn-decline-reason"
              v-model="form.declineReason"
              auto-resize
              rows="2"
              :invalid="problems.includes('declineReason')"
              :disabled="!editable"
              :placeholder="ph(`${F}.declineReasonPlaceholder`)"
              data-test-id="cdn-decline-reason"
            />
          </CFormGroup>
          <span v-if="problems.includes('declineReason')" :class="['text-caption', MISSING]">
            {{ $t(`${F}.declineReasonMissing`) }}
          </span>
        </template>
      </CPanel>

      <CPanel v-if="cdn" data-test-id="cdn-used-by">
        <PartHeading
          :title="$t(`${F}.usedBy`)"
          :text="$t(`${F}.usedByHint`)"
          :count="cdn.usedBy.length"
        />
        <div v-if="cdn.usedBy.length" class="flex items-center gap-2 flex-wrap">
          <CTypeChip
            v-for="u in cdn.usedBy"
            :key="`${u.kind}-${u.id}`"
            :icon="USE_ICONS[u.kind] || 'pi pi-code'"
            :label="$t(`${BASE}.uses.${u.kind}`, { name: u.name })"
            :data-test-id="`cdn-used-by-${u.kind}-${u.id}`"
          />
        </div>
        <span v-else class="text-caption" data-test-id="cdn-used-by-none">
          {{ $t(`${F}.notInUse`) }}
        </span>
      </CPanel>
    </PanelBody>

    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectCdn')"
      :conflict="saving.conflict.value"
      :busy="saving.status.value === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  blankAsset,
  cdnSnapshot,
  formProblems,
  isOrigin,
  isPinned,
  STATUSES,
  toForm,
} from '../../config/cdns'
import { usePaneForm } from '../../composables/usePaneForm'
import { formatDay } from '../../utils/time'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PartHeading from '../shared/PartHeading.vue'

// One CDN open in the Content Delivery Networks pane, or one being added: what
// it is and why the project needs it, the hosts it is reached on, whether it
// serves an AI system, the files it serves and how each is pinned, what data
// leaves and where it is served from, and who approved or declined it. What of
// the version loads from it is computed and shown read-only. Changes wait for
// Save; going back asks before dropping them.
const { CChoiceCard, CInputSelect, CNotice, CPanel, CPill, CSaveConflictDialog, CTypeChip } =
  components

const props = defineProps({
  // The CDN being edited; none while adding one.
  cdn: { type: Object, default: null },
  editable: { type: Boolean, default: false },
  deletable: { type: Boolean, default: false },
  // The project's members: { id, name, email }.
  members: { type: Array, default: () => [] },
  // This version's AI systems: { id, name }.
  aiSystems: { type: Array, default: () => [] },
  // Stores the form, `write(form, { overwrite })`, resolving to the stored CDN.
  write: { type: Function, required: true },
  // Reads the stored CDN again.
  reload: { type: Function, default: null },
})

const emit = defineEmits(['back', 'created', 'delete'])

const BASE = 'project.console.cdns'
const F = `${BASE}.form`
const MISSING = hue('red').text
const TONES = { approved: 'positive', awaiting: 'attention', declined: 'negative' }
const USE_ICONS = { application: 'pi pi-th-large', page: 'pi pi-file', template: 'pi pi-file-edit' }

const { t, locale } = useI18n()
const $toast = inject('$toast', null)

const { form, saving, save, dirty } = usePaneForm({
  item: () => props.cdn,
  toForm,
  snapshot: cdnSnapshot,
  write: (f, opts) =>
    props.write({ ...f, hosts: [...f.hosts], assets: f.assets.map(a => ({ ...a })) }, opts),
  reload: () => props.reload?.(),
  editable: computed(() => props.editable),
  onCreated: c => emit('created', c),
  onError: err =>
    $toast?.toastErrorHandler(t(`${BASE}.${props.cdn ? 'saveFailed' : 'createFailed'}`))(err),
})

// A field's placeholder, shown only while the form can be edited.
const ph = key => (props.editable ? t(key) : '')

const hostCount = computed(() => form.hosts.filter(h => h.trim()).length)
const hostInvalid = h => !!h.trim() && !isOrigin(h)

// An option named in the form that is no longer on offer still shows, by its
// ID, so it can be changed.
const withMissing = (options, id, key) =>
  id && !options.some(o => o.id === id) ? [...options, { id, name: t(key, { id }) }] : options

const memberOptions = computed(() =>
  withMissing(
    props.members.map(m => ({ id: m.id, name: m.name || m.email || m.id })),
    form.approverID,
    `${F}.missingMember`,
  ),
)

const aiSystemOptions = computed(() =>
  withMissing(props.aiSystems, form.aiSystemID, `${F}.missingAiSystem`),
)

// When the saved decision was made, while the form still shows it.
const decidedText = computed(() =>
  props.cdn?.decidedAt && form.status === props.cdn.status
    ? t(`${F}.decidedAt`, { date: formatDay(props.cdn.decidedAt, locale.value) })
    : '',
)

const problems = computed(() => formProblems(form))

const ready = computed(
  () => props.editable && !problems.value.length && (!props.cdn || dirty.value),
)

const submit = () => ready.value && save()
</script>
