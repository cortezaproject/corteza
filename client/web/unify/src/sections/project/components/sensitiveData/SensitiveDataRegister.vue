<template>
  <div v-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="sdr-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="sdr-counts"
      >
        {{ $t('project.console.sensitiveData.count', { count: items.length }, items.length) }}
      </span>
    </SectionLead>
    <ExplainerSteps :parts="explainer" test-id="sdr-explainer" />

    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t('project.console.sensitiveData.search')"
      :shown="$t('project.console.register.shown', { shown: shown.length, total: items.length })"
      test-id="sdr"
    >
      <template #actions>
        <Button
          v-if="editable"
          :label="$t('project.console.sensitiveData.new')"
          icon="pi pi-plus"
          size="small"
          data-test-id="sdr-new"
          @click="open('new')"
        />
      </template>
    </RegisterToolbar>

    <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS" v-if="loading" loading />

    <CEmptyState v-else-if="!shown.length" data-test-id="sdr-empty">
      {{
        items.length
          ? $t('project.console.register.none')
          : $t(`project.console.sensitiveData.${editable ? 'empty' : 'emptyReadOnly'}`)
      }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden shadow-sm"
    >
      <DataTable
        :pt="LIST_PT"
        :value="shown"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="sdr-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t('project.console.sensitiveData.columns.entry')">
          <template #body="{ data: e }">
            <div class="flex items-center gap-3 min-w-0" :data-test-id="`sdr-row-${e.id}`">
              <span class="w-8 h-8 rounded-lg grid place-items-center shrink-0" :class="rowTile">
                <i :class="categoryIcon(e.category)" />
              </span>
              <div class="min-w-0">
                <div class="text-sm font-semibold text-color whitespace-normal break-words">
                  {{ e.name || $t('project.console.sensitiveData.untitled') }}
                </div>
                <div class="text-xs text-muted-color">{{ label('categories', e.category) }}</div>
              </div>
            </div>
          </template>
        </Column>
        <Column :header="$t('project.console.sensitiveData.fields.level')">
          <template #body="{ data: e }">
            <StatusPill v-if="e.level" :tone="LEVEL_TONE[e.level]">
              {{ label('levels', e.level) }}
            </StatusPill>
          </template>
        </Column>
        <Column :header="$t('project.console.sensitiveData.fields.subject')">
          <template #body="{ data: e }">
            <span class="text-sm text-color">{{ e.subject || '—' }}</span>
          </template>
        </Column>
        <Column :header="$t('project.console.sensitiveData.columns.locations')">
          <template #body="{ data: e }">
            <span class="text-sm text-color whitespace-nowrap">{{ locationCount(e) }}</span>
          </template>
        </Column>
        <Column :header="$t('project.console.sensitiveData.fields.retention')">
          <template #body="{ data: e }">
            <span class="text-sm text-color">{{ e.retention || '—' }}</span>
          </template>
        </Column>
        <Column :header="$t('project.console.sensitiveData.fields.owner')">
          <template #body="{ data: e }">
            <div class="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-color">
              <CUserAvatar
                v-if="ownerName(e.ownerID)"
                :userID="e.ownerID"
                :name="ownerName(e.ownerID)"
                with-name
              />
              <span v-else>{{ $t('project.console.panel.noOwner') }}</span>
              <span v-if="e.reviewedAt">
                · {{ $t('project.console.sensitiveData.reviewedOn', { when: day(e.reviewedAt) }) }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t('project.console.sensitiveData.fields.status')">
          <template #body="{ data: e }">
            <StatusPill :tone="STATUS_TONE[e.status]">{{ label('statuses', e.status) }}</StatusPill>
          </template>
        </Column>
      </DataTable>
    </div>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="sdr-grid"
    >
      <CCard
        v-for="e in shown"
        :key="e.id"
        :title="e.name || $t('project.console.sensitiveData.untitled')"
        :subtitle="label('categories', e.category)"
        :icon="categoryIcon(e.category)"
        hue="teal"
        :meta="footLine(e)"
        clickable
        :data-test-id="`sdr-card-${e.id}`"
        @click="open(e.id)"
      >
        <template #aside>
          <StatusPill v-if="e.level" :tone="LEVEL_TONE[e.level]" data-test-id="sdr-card-level">
            {{ label('levels', e.level) }}
          </StatusPill>
        </template>
        <MarkdownText v-if="e.description" :source="e.description" />
        <template v-else>{{ $t('project.console.sensitiveData.noDescription') }}</template>
        <template #chips>
          <CPill variant="outline" icon="pi pi-users">
            {{ e.subject || $t('project.console.sensitiveData.noSubject') }}
          </CPill>
          <CPill
            variant="outline"
            tone="blue"
            icon="pi pi-map-marker"
            data-test-id="sdr-card-locations"
          >
            {{ locationCount(e) }}
          </CPill>
          <CPill variant="outline" tone="plain" icon="pi pi-clock">
            {{ e.retention || $t('project.console.sensitiveData.noRetention') }}
          </CPill>
        </template>
        <template #footer-end>
          <StatusPill :tone="STATUS_TONE[e.status]">{{ label('statuses', e.status) }}</StatusPill>
        </template>
      </CCard>
    </CCardGrid>
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="sdr-panel">
    <Teleport to="#topbar-tools" defer>
      <CPresencePill v-if="draft.id" :people="othersHere" />
    </Teleport>
    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectSensitiveData')"
      :conflict="saving.conflict.value"
      :busy="saveStatus === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
    <PanelHeader
      :title="draft.name || $t('project.console.sensitiveData.untitled')"
      :subtitle="recordSubtitle"
      :icon="categoryIcon(draft.category)"
      tint="teal"
      :back-label="$t('project.console.sensitiveData.back')"
      :delete-label="$t('project.console.sensitiveData.delete')"
      :editable="editable"
      :deletable="!!draft.id"
      savable
      :save-label="draft.id ? '' : $t('project.console.panel.create')"
      :dirty="dirty"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="close"
      @save="saving.save"
      @delete="remove"
    >
      <template #tags>
        <StatusPill v-if="draft.level" :tone="LEVEL_TONE[draft.level]">
          {{ label('levels', draft.level) }}
        </StatusPill>
        <StatusPill :tone="STATUS_TONE[draft.status]" data-test-id="sdr-status">
          {{ label('statuses', draft.status) }}
        </StatusPill>
      </template>
      <template v-if="draft.id" #actions>
        <Button
          v-for="step in sdTransitions(draft.status)"
          :key="step.to"
          :label="$t(`project.console.sensitiveData.statusActions.${step.action}`)"
          size="small"
          :severity="step.primary ? undefined : 'secondary'"
          :variant="step.primary ? undefined : 'text'"
          :data-test-id="`sdr-status-${step.to}`"
          @click="setStatus(step.to)"
        />
      </template>
    </PanelHeader>

    <PanelBody class="flex flex-col gap-4">
      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
      >
        <PartHeading
          :title="$t('project.console.sensitiveData.cards.entry.title')"
          :text="$t('project.console.sensitiveData.cards.entry.text')"
        />
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          <CFormGroup
            input-id="sdr-name"
            :label="$t('project.console.sensitiveData.fields.name')"
            class="md:col-span-2 xl:col-span-4"
          >
            <InputText
              id="sdr-name"
              v-model="draft.name"
              :placeholder="$t('project.console.sensitiveData.placeholders.name')"
              :disabled="!editable"
              data-test-id="sdr-name"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-description"
            :label="$t('project.console.sensitiveData.fields.description')"
            class="md:col-span-2 xl:col-span-4"
          >
            <MarkdownTextarea
              id="sdr-description"
              v-model="draft.description"
              rows="2"
              auto-resize
              :placeholder="$t('project.console.sensitiveData.placeholders.description')"
              :disabled="!editable"
              data-test-id="sdr-description"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-category"
            :label="$t('project.console.sensitiveData.fields.category')"
          >
            <IconSelect
              v-model="draft.category"
              input-id="sdr-category"
              :options="choices('categories', SD_CATEGORIES, draft.category, categoryIcon)"
              :disabled="!editable"
              data-test-id="sdr-category"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-level"
            :label="$t('project.console.sensitiveData.fields.level')"
          >
            <Select
              v-model="draft.level"
              input-id="sdr-level"
              :options="choices('levels', SD_LEVELS, draft.level)"
              option-label="label"
              option-value="value"
              :disabled="!editable"
              data-test-id="sdr-level"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-subject"
            :label="$t('project.console.sensitiveData.fields.subject')"
          >
            <InputText
              id="sdr-subject"
              v-model="draft.subject"
              :placeholder="$t('project.console.sensitiveData.placeholders.subject')"
              :disabled="!editable"
              data-test-id="sdr-subject"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-source"
            :label="$t('project.console.sensitiveData.fields.source')"
          >
            <InputText
              id="sdr-source"
              v-model="draft.source"
              :placeholder="$t('project.console.sensitiveData.placeholders.source')"
              :disabled="!editable"
              data-test-id="sdr-source"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-purpose"
            :label="$t('project.console.sensitiveData.fields.purpose')"
            class="md:col-span-2 xl:col-span-4"
          >
            <MarkdownTextarea
              id="sdr-purpose"
              v-model="draft.purpose"
              rows="2"
              auto-resize
              :placeholder="$t('project.console.sensitiveData.placeholders.purpose')"
              :disabled="!editable"
              data-test-id="sdr-purpose"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-owner"
            :label="$t('project.console.sensitiveData.fields.owner')"
          >
            <OwnerSelect
              v-model="draft.ownerID"
              input-id="sdr-owner"
              :members="members"
              :disabled="!editable"
              test-id="sdr-owner"
            />
          </CFormGroup>
          <CFormGroup
            :label="$t('project.console.sensitiveData.fields.reviewed')"
            class="xl:col-span-2"
          >
            <div class="flex items-center gap-3 min-h-10">
              <span class="text-sm text-color" data-test-id="sdr-reviewed">
                {{
                  draft.reviewedAt
                    ? day(draft.reviewedAt)
                    : $t('project.console.sensitiveData.neverReviewed')
                }}
              </span>
              <Button
                v-if="editable"
                :label="$t('project.console.sensitiveData.markReviewed')"
                icon="pi pi-check-circle"
                size="small"
                severity="secondary"
                variant="outlined"
                data-test-id="sdr-mark-reviewed"
                @click="markReviewed"
              />
            </div>
          </CFormGroup>
        </div>
      </section>

      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
      >
        <div class="flex items-start gap-3">
          <PartHeading
            class="flex-1"
            :title="$t('project.console.sensitiveData.cards.locations.title')"
            :text="$t('project.console.sensitiveData.cards.locations.text')"
          />
          <CPill variant="outline" tone="blue">{{ locationCount(draft) }}</CPill>
        </div>
        <div
          v-for="(loc, i) in draft.locations"
          :key="loc.id"
          class="rounded-lg border border-surface bg-emphasis p-3 flex flex-col gap-3"
          :data-test-id="`sdr-location-${i}`"
        >
          <div class="flex items-center gap-2">
            <span
              class="w-7 h-7 rounded-lg grid place-items-center shrink-0 text-sm"
              :class="locationTile"
            >
              <i :class="kindIcon(loc.kind)" />
            </span>
            <span
              class="flex-1 min-w-0 text-sm font-semibold text-color whitespace-normal break-words"
            >
              {{ label('locationKinds', loc.kind) }}
              <template v-if="loc.place">· {{ loc.place }}</template>
            </span>
            <span class="font-mono text-xs text-muted-color">{{ loc.id }}</span>
            <Button
              v-if="editable"
              v-tooltip.bottom="$t('project.console.sensitiveData.removeLocation')"
              icon="pi pi-times"
              size="small"
              severity="secondary"
              variant="text"
              rounded
              :data-test-id="`sdr-location-${i}-remove`"
              @click="removeLocation(i)"
            />
          </div>
          <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-6">
            <CFormGroup
              :label="$t('project.console.sensitiveData.location.kind')"
              class="xl:col-span-2"
            >
              <IconSelect
                v-model="loc.kind"
                :options="choices('locationKinds', LOCATION_KIND_KEYS, loc.kind, kindIcon)"
                :disabled="!editable"
                :data-test-id="`sdr-location-${i}-kind`"
              />
            </CFormGroup>
            <template v-if="isFieldKind(loc.kind)">
              <CFormGroup :label="$t('project.console.sensitiveData.location.module')">
                <Select
                  :model-value="loc.moduleID || null"
                  :options="moduleOptions"
                  option-label="label"
                  option-value="value"
                  filter
                  :placeholder="
                    loc.place || $t('project.console.sensitiveData.location.pickModule')
                  "
                  :disabled="!editable"
                  :data-test-id="`sdr-location-${i}-module`"
                  @update:model-value="pickModule(loc, $event)"
                />
              </CFormGroup>
              <CFormGroup :label="$t('project.console.sensitiveData.location.moduleField')">
                <Select
                  v-model="loc.field"
                  :options="fieldOptions(loc)"
                  option-label="label"
                  option-value="value"
                  filter
                  :placeholder="
                    loc.moduleID
                      ? $t('project.console.sensitiveData.location.pickField')
                      : loc.field
                  "
                  :disabled="!editable || !loc.moduleID"
                  :data-test-id="`sdr-location-${i}-module-field`"
                />
              </CFormGroup>
            </template>
            <CFormGroup v-else :label="$t('project.console.sensitiveData.location.place')">
              <InputText
                v-model="loc.place"
                :placeholder="$t('project.console.sensitiveData.location.placePlaceholder')"
                :disabled="!editable"
                :data-test-id="`sdr-location-${i}-place`"
              />
            </CFormGroup>
            <CFormGroup
              v-if="!isFieldKind(loc.kind)"
              :label="$t('project.console.sensitiveData.location.field')"
            >
              <InputText
                v-model="loc.field"
                :placeholder="$t('project.console.sensitiveData.location.fieldPlaceholder')"
                :disabled="!editable"
                :data-test-id="`sdr-location-${i}-field`"
              />
            </CFormGroup>
            <CFormGroup :label="$t('project.console.sensitiveData.location.region')">
              <Select
                v-model="loc.region"
                :options="withValue(REGIONS, loc.region)"
                editable
                :disabled="!editable"
                :data-test-id="`sdr-location-${i}-region`"
              />
            </CFormGroup>
            <CFormGroup :label="$t('project.console.sensitiveData.location.persistence')">
              <Select
                v-model="loc.persistence"
                :options="choices('persistence', PERSISTENCE, loc.persistence)"
                option-label="label"
                option-value="value"
                :disabled="!editable"
                :data-test-id="`sdr-location-${i}-persistence`"
              />
            </CFormGroup>
          </div>
        </div>
        <div v-if="!draft.locations.length" class="text-sm text-muted-color">
          {{ $t('project.console.sensitiveData.noLocations') }}
        </div>
        <button
          v-if="editable"
          type="button"
          class="flex items-center gap-2 h-9 px-3 rounded-lg border border-dashed border-surface text-sm font-semibold text-muted-color hover:text-color hover:bg-emphasis transition-colors"
          data-test-id="sdr-add-location"
          @click="addLocation"
        >
          <i class="pi pi-plus text-xs" />
          {{ $t('project.console.sensitiveData.addLocation') }}
        </button>
      </section>

      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
      >
        <PartHeading
          :title="$t('project.console.sensitiveData.cards.handling.title')"
          :text="$t('project.console.sensitiveData.cards.handling.text')"
        />
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          <CFormGroup
            v-for="group in TAG_GROUPS"
            :key="group"
            :label="$t(`project.console.sensitiveData.fields.${group}`)"
          >
            <TagInput
              v-model="draft[group]"
              :placeholder="$t(`project.console.sensitiveData.placeholders.${group}`)"
              :disabled="!editable"
              :test-id="`sdr-${group}`"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-retention"
            :label="$t('project.console.sensitiveData.fields.retention')"
          >
            <InputText
              id="sdr-retention"
              v-model="draft.retention"
              :placeholder="$t('project.console.sensitiveData.placeholders.retention')"
              :disabled="!editable"
              data-test-id="sdr-retention"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-deletion"
            :label="$t('project.console.sensitiveData.fields.deletion')"
          >
            <Select
              v-model="draft.deletion"
              input-id="sdr-deletion"
              :options="choices('deletion', DELETION, draft.deletion)"
              option-label="label"
              option-value="value"
              :placeholder="$t('project.console.sensitiveData.placeholders.deletion')"
              :disabled="!editable"
              data-test-id="sdr-deletion"
            />
          </CFormGroup>
        </div>
      </section>
    </PanelBody>
  </div>

  <PanelMissing
    v-else-if="!loading"
    :back-label="$t('project.console.sensitiveData.back')"
    @back="close"
  />
</template>

<script setup>
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { components, hue, useConfirmDelete, usePresence } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { usePanelSave } from '../../composables/usePanelSave'
import { useProjectModules } from '../../composables/useProjectModules'
import { useRecords } from '../../composables/useRecords'
import {
  blankEntry,
  blankLocation,
  categoryIcon,
  DELETION,
  LEVEL_TONE,
  LOCATION_KINDS,
  locationKindIcon,
  PERSISTENCE,
  REGIONS,
  SD_CATEGORIES,
  SD_LEVELS,
  SD_STATUSES,
  sdTransitions,
  sensitiveDataFromApi,
  sensitiveDataMatches,
  sensitiveDataPayload,
  STATUS_TONE,
  withValue,
} from '../../config/sensitiveData'
import { formatDay } from '../../utils/time'
import ExplainerSteps from '../shared/ExplainerSteps.vue'
import IconSelect from '../shared/IconSelect.vue'
import OwnerSelect from '../shared/OwnerSelect.vue'
import PartHeading from '../shared/PartHeading.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import SectionLead from '../shared/SectionLead.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import TagInput from '../shared/TagInput.vue'
import StatusPill from '../StatusPill.vue'

// Policies and Risk › Sensitive Data Registry, shown under Govern too: one entry per kind of
// sensitive data the project touches, as cards or a list, filtered by
// category, status and level; an entry opens in three parts — the entry itself, every place
// it appears, and how it is handled. The explainer above the list stands in
// for the section's lead.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

// Writable on a draft by a role whose matrix allows edit on either section the
// register is shown in.
const mayEditContext = useAreaCapability(() => props.project, 'context.sensitiveData', 'edit')
const mayEditGovern = useAreaCapability(() => props.project, 'govern.sensitiveData', 'edit')
const editable = computed(() => props.editable && (mayEditContext.value || mayEditGovern.value))

const { CUserAvatar, CCard, CCardGrid, CEmptyState, CPill, CSaveConflictDialog, CPresencePill } =
  components
const { t, te, locale } = useI18n()
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const { openId, open, replace, close } = useOpenPanel()

const PARTS = ['entry', 'locations', 'handling']

const explainer = computed(() =>
  PARTS.map(part => ({
    title: t(`project.console.sensitiveData.parts.${part}.title`),
    text: t(`project.console.sensitiveData.parts.${part}.text`),
  })),
)

const rowTile = hue('teal').solid
const locationTile = `${hue('blue').bg} ${hue('blue').text}`
const TAG_GROUPS = ['roles', 'controls', 'recipients', 'countries']
const LOCATION_KIND_KEYS = LOCATION_KINDS.map(k => k.key)

const records = useRecords(toRef(props, 'project'), {
  list: 'projectSensitiveDataList',
  create: 'projectSensitiveDataCreate',
  update: 'projectSensitiveDataUpdate',
  remove: 'projectSensitiveDataDelete',
  idKey: 'projectSensitiveDataID',
  fromApi: sensitiveDataFromApi,
  toPayload: sensitiveDataPayload,
})
const { items, loading } = records

onMounted(() =>
  Promise.all([records.load(), loadModules()]).catch(err =>
    $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err),
  ),
)

// A key's label, or the stored value itself when it is not one of ours.
const label = (group, key) => {
  const path = `project.console.sensitiveData.${group}.${key}`
  return key && te(path) ? t(path) : key || '—'
}

// Select options of a vocabulary, with `value` kept when it is not one of
// ours; `iconOf` gives each its icon.
const choices = (group, keys, value, iconOf) =>
  withValue(keys, value).map(k => ({ value: k, label: label(group, k), icon: iconOf?.(k) }))

const kindIcon = kind => locationKindIcon(kind, k => label('locationKinds', k))

// A database-field location picks its module and field from the project's
// own; the component keeps the module's name for display. One written as
// text shows its text until a module is picked.
const { modules, load: loadModules, moduleOf } = useProjectModules(toRef(props, 'project'))
const isFieldKind = kind => kind === 'database-field'
const moduleOptions = computed(() => modules.value.map(m => ({ value: m.id, label: m.name })))
const fieldOptions = loc =>
  moduleOf(loc.moduleID).fields.map(f => ({ value: f.name, label: f.label || f.name }))
const pickModule = (loc, id) => {
  loc.moduleID = id || ''
  loc.place = id ? moduleOf(id).name : ''
  loc.field = ''
}

const ownerName = id => props.members.find(m => m.id === id)?.name || ''
const day = iso => formatDay(iso, locale.value)

const locationCount = e =>
  t(
    'project.console.sensitiveData.locationCount',
    { count: e.locations.length },
    e.locations.length,
  )

// "owner · reviewed <date>" under a card.
const footLine = e =>
  [
    ownerName(e.ownerID) || t('project.console.panel.noOwner'),
    e.reviewedAt && t('project.console.sensitiveData.reviewedOn', { when: day(e.reviewedAt) }),
  ]
    .filter(Boolean)
    .join(' · ')
const clone = v => JSON.parse(JSON.stringify(v))

// --- list ---------------------------------------------------------------------

const query = ref('')
const filter = ref({ category: '', status: '', level: '' })

const shown = computed(() =>
  items.value
    .filter(e => sensitiveDataMatches(e, filter.value, query.value))
    .sort((a, b) => a.name.localeCompare(b.name)),
)

// Category, status and level, each option with its count over the whole
// register; categories with their icon.
const filters = computed(() =>
  [
    ['category', 'categories', SD_CATEGORIES, 'sensitiveData.allCategories'],
    ['status', 'statuses', SD_STATUSES, 'register.allStatuses'],
    ['level', 'levels', SD_LEVELS, 'sensitiveData.allLevels'],
  ].map(([key, group, keys, all]) => ({
    key,
    label: t(`project.console.sensitiveData.fields.${key}`),
    all: t(`project.console.${all}`),
    options: keys.map(value => ({
      value,
      label: label(group, value),
      icon: key === 'category' ? categoryIcon(value) : undefined,
      count: items.value.filter(e => e[key] === value).length,
    })),
  })),
)

// --- panel -------------------------------------------------------------------

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

const recordSubtitle = computed(() =>
  [label('categories', draft.value.category), draft.value.subject].filter(Boolean).join(' · '),
)

// What an entry's Save compares: every written field but the stale-data
// guard, and nothing while it has no name.
const snapshot = e => {
  if (!e.name.trim()) return null
  const { updatedAt: _u, ...fields } = sensitiveDataPayload(e)
  return JSON.stringify(fields)
}

// The stored item again: for the conflict dialog's Reload and the shell's
// live-change strip.
async function reloadOpen() {
  await records.load()
  draft.value = original.value ? clone(original.value) : null
  saving.reset()
}

// Who else has the open item open, for the topbar pill.
const { others: othersHere } = usePresence(
  () => (draft.value?.id ? [`corteza::system:project-sensitive-data/${draft.value.id}`] : []),
  { reload: reloadOpen },
)

const saving = usePanelSave({
  draft,
  editable: editable,
  snapshot,
  write: records.save,
  meta: ['id', 'createdAt', 'updatedAt', 'updatedBy'],
  onCreated: saved => replace(saved.id),
  onError: err => $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err),
  reload: reloadOpen,
})
const { status: saveStatus, savedAt, error: saveError, dirty } = saving

watch(
  [openId, () => records.loaded.value],
  () => {
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id) {
        draft.value = blankEntry()
        saving.reset()
      }
      return
    }
    if (draft.value && draft.value.id === openId.value) return
    draft.value = original.value ? clone(original.value) : null
    saving.reset()
  },
  { immediate: true },
)

// Moves the entry's status one step, saved straight away with any other edit.
const setStatus = to => {
  draft.value.status = to
  saving.save()
}

const markReviewed = () => {
  draft.value.reviewedAt = new Date().toISOString()
  saving.save()
}

const addLocation = () => {
  draft.value.locations.push(blankLocation())
}

const removeLocation = i => {
  draft.value.locations.splice(i, 1)
}

const remove = () =>
  confirmDelete({
    message: t('project.console.sensitiveData.deleteConfirm', {
      name: draft.value.name || t('project.console.sensitiveData.untitled'),
    }),
    onConfirm: async () => {
      try {
        await records.destroy(draft.value.id)
        saving.reset()
        close()
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.panel.deleteFailed'))(err)
      }
    },
  })
</script>
