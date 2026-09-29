<template>
  <div v-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="sdr-register">
    <ExplainerSteps :parts="explainer" test-id="sdr-explainer" />

    <div class="flex items-center gap-3 flex-wrap">
      <SearchField
        v-model="query"
        :placeholder="$t('project.console.sensitiveData.search')"
        wide
        test-id="sdr-search"
      />
      <Select
        v-model="category"
        :options="categoryChoices"
        option-label="label"
        option-value="value"
        :placeholder="$t('project.console.sensitiveData.allCategories')"
        show-clear
        size="small"
        class="w-52"
        data-test-id="sdr-category-filter"
      />
      <Select
        v-model="status"
        :options="statusChoices"
        option-label="label"
        option-value="value"
        :placeholder="$t('project.console.register.allStatuses')"
        show-clear
        size="small"
        class="w-44"
        data-test-id="sdr-status-filter"
      />
      <Button
        v-if="editable"
        :label="$t('project.console.sensitiveData.new')"
        icon="pi pi-plus"
        size="small"
        severity="contrast"
        data-test-id="sdr-new"
        @click="open('new')"
      />
    </div>

    <div class="flex items-center gap-3 flex-wrap">
      <FilterChips v-model="level" :options="levelOptions" test-id="sdr-level" />
      <span class="flex-1" />
      <Button
        v-if="hasFilters"
        :label="$t('project.console.register.clear')"
        size="small"
        severity="secondary"
        variant="text"
        data-test-id="sdr-clear"
        @click="clearFilters"
      />
      <span class="text-xs text-muted-color">
        {{ $t('project.console.register.shown', { shown: shown.length, total: items.length }) }}
      </span>
    </div>

    <div v-if="loading" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <div v-for="n in 3" :key="n" class="h-44 rounded-xl bg-emphasis animate-pulse" />
    </div>

    <CEmptyState v-else-if="!shown.length" data-test-id="sdr-empty">
      {{
        items.length
          ? $t('project.console.register.none')
          : $t('project.console.sensitiveData.empty')
      }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable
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
              <span
                class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                :class="categoryTile"
              >
                <i :class="categoryIcon(e.category)" />
              </span>
              <div class="min-w-0">
                <div class="text-sm font-semibold text-color truncate">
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
            <span class="text-xs text-muted-color">{{ footLine(e) }}</span>
          </template>
        </Column>
        <Column :header="$t('project.console.sensitiveData.fields.status')">
          <template #body="{ data: e }">
            <StatusPill :tone="STATUS_TONE[e.status]">{{ label('statuses', e.status) }}</StatusPill>
          </template>
        </Column>
      </DataTable>
    </div>

    <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3" data-test-id="sdr-grid">
      <button
        v-for="e in shown"
        :key="e.id"
        type="button"
        class="text-left bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 transition-shadow hover:shadow-md"
        :data-test-id="`sdr-card-${e.id}`"
        @click="open(e.id)"
      >
        <div class="flex items-start gap-3">
          <span
            class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg"
            :class="categoryTile"
          >
            <i :class="categoryIcon(e.category)" />
          </span>
          <div class="flex-1 min-w-0">
            <div class="text-base font-semibold leading-tight text-color line-clamp-2">
              {{ e.name || $t('project.console.sensitiveData.untitled') }}
            </div>
            <div class="text-xs text-muted-color mt-0.5">{{ label('categories', e.category) }}</div>
          </div>
          <StatusPill v-if="e.level" :tone="LEVEL_TONE[e.level]" data-test-id="sdr-card-level">
            {{ label('levels', e.level) }}
          </StatusPill>
        </div>
        <p class="flex-1 text-sm text-muted-color leading-relaxed line-clamp-3">
          {{ e.description || $t('project.console.sensitiveData.noDescription') }}
        </p>
        <div class="flex items-center gap-2 flex-wrap">
          <InfoPill icon="pi pi-users">
            {{ e.subject || $t('project.console.sensitiveData.noSubject') }}
          </InfoPill>
          <InfoPill tone="blue" icon="pi pi-map-marker" data-test-id="sdr-card-locations">
            {{ locationCount(e) }}
          </InfoPill>
          <InfoPill tone="plain" icon="pi pi-clock">
            {{ e.retention || $t('project.console.sensitiveData.noRetention') }}
          </InfoPill>
        </div>
        <div class="flex items-center gap-2 pt-3 border-t border-surface text-xs">
          <span class="flex-1 min-w-0 truncate text-muted-color">{{ footLine(e) }}</span>
          <StatusPill :tone="STATUS_TONE[e.status]">{{ label('statuses', e.status) }}</StatusPill>
          <i class="pi pi-chevron-right text-xs text-muted-color" />
        </div>
      </button>
    </div>
  </div>

  <div
    v-else-if="draft"
    class="flex flex-col"
    data-test-id="sdr-record"
    @focusout="autosave.commit"
  >
    <RecordHeader
      :title="draft.name || $t('project.console.sensitiveData.untitled')"
      :subtitle="recordSubtitle"
      :icon="categoryIcon(draft.category)"
      tint="teal"
      :back-label="$t('project.console.sensitiveData.back')"
      compact-back
      :delete-label="$t('project.console.sensitiveData.delete')"
      :editable="editable"
      :deletable="!!draft.id"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="close"
      @retry="autosave.retry"
      @delete="remove"
    >
      <template #tags>
        <StatusPill v-if="draft.level" :tone="LEVEL_TONE[draft.level]">
          {{ label('levels', draft.level) }}
        </StatusPill>
        <StatusPill :tone="STATUS_TONE[draft.status]">
          {{ label('statuses', draft.status) }}
        </StatusPill>
      </template>
    </RecordHeader>

    <div class="flex flex-col gap-4 p-5 max-w-6xl">
      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4">
        <PartHeading
          :title="$t('project.console.sensitiveData.cards.entry.title')"
          :text="$t('project.console.sensitiveData.cards.entry.text')"
        />
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          <FormField
            id="sdr-name"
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
          </FormField>
          <FormField
            id="sdr-description"
            :label="$t('project.console.sensitiveData.fields.description')"
            class="md:col-span-2 xl:col-span-4"
          >
            <Textarea
              id="sdr-description"
              v-model="draft.description"
              rows="2"
              auto-resize
              :placeholder="$t('project.console.sensitiveData.placeholders.description')"
              :disabled="!editable"
              data-test-id="sdr-description"
            />
          </FormField>
          <FormField id="sdr-category" :label="$t('project.console.sensitiveData.fields.category')">
            <Select
              v-model="draft.category"
              input-id="sdr-category"
              :options="choices('categories', SD_CATEGORIES, draft.category)"
              option-label="label"
              option-value="value"
              :disabled="!editable"
              data-test-id="sdr-category"
              @update:model-value="autosave.commit"
            />
          </FormField>
          <FormField id="sdr-level" :label="$t('project.console.sensitiveData.fields.level')">
            <Select
              v-model="draft.level"
              input-id="sdr-level"
              :options="choices('levels', SD_LEVELS, draft.level)"
              option-label="label"
              option-value="value"
              :disabled="!editable"
              data-test-id="sdr-level"
              @update:model-value="autosave.commit"
            />
          </FormField>
          <FormField id="sdr-subject" :label="$t('project.console.sensitiveData.fields.subject')">
            <InputText
              id="sdr-subject"
              v-model="draft.subject"
              :placeholder="$t('project.console.sensitiveData.placeholders.subject')"
              :disabled="!editable"
              data-test-id="sdr-subject"
            />
          </FormField>
          <FormField id="sdr-source" :label="$t('project.console.sensitiveData.fields.source')">
            <InputText
              id="sdr-source"
              v-model="draft.source"
              :placeholder="$t('project.console.sensitiveData.placeholders.source')"
              :disabled="!editable"
              data-test-id="sdr-source"
            />
          </FormField>
          <FormField
            id="sdr-purpose"
            :label="$t('project.console.sensitiveData.fields.purpose')"
            class="md:col-span-2 xl:col-span-4"
          >
            <Textarea
              id="sdr-purpose"
              v-model="draft.purpose"
              rows="2"
              auto-resize
              :placeholder="$t('project.console.sensitiveData.placeholders.purpose')"
              :disabled="!editable"
              data-test-id="sdr-purpose"
            />
          </FormField>
          <FormField id="sdr-status" :label="$t('project.console.sensitiveData.fields.status')">
            <Select
              v-model="draft.status"
              input-id="sdr-status"
              :options="choices('statuses', SD_STATUSES, draft.status)"
              option-label="label"
              option-value="value"
              :disabled="!editable"
              data-test-id="sdr-status"
              @update:model-value="autosave.commit"
            />
          </FormField>
          <FormField id="sdr-owner" :label="$t('project.console.sensitiveData.fields.owner')">
            <OwnerSelect
              v-model="draft.ownerID"
              input-id="sdr-owner"
              :members="members"
              :disabled="!editable"
              test-id="sdr-owner"
              @update:model-value="autosave.commit"
            />
          </FormField>
          <FormField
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
          </FormField>
        </div>
      </section>

      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4">
        <div class="flex items-start gap-3">
          <PartHeading
            class="flex-1"
            :title="$t('project.console.sensitiveData.cards.locations.title')"
            :text="$t('project.console.sensitiveData.cards.locations.text')"
          />
          <InfoPill tone="blue">{{ locationCount(draft) }}</InfoPill>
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
            <span class="flex-1 min-w-0 text-sm font-semibold text-color truncate">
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
          <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-5">
            <FormField :label="$t('project.console.sensitiveData.location.kind')">
              <Select
                v-model="loc.kind"
                :options="choices('locationKinds', LOCATION_KIND_KEYS, loc.kind)"
                option-label="label"
                option-value="value"
                :disabled="!editable"
                :data-test-id="`sdr-location-${i}-kind`"
                @update:model-value="autosave.commit"
              />
            </FormField>
            <FormField :label="$t('project.console.sensitiveData.location.place')">
              <InputText
                v-model="loc.place"
                :placeholder="$t('project.console.sensitiveData.location.placePlaceholder')"
                :disabled="!editable"
                :data-test-id="`sdr-location-${i}-place`"
              />
            </FormField>
            <FormField :label="$t('project.console.sensitiveData.location.field')">
              <InputText
                v-model="loc.field"
                :placeholder="$t('project.console.sensitiveData.location.fieldPlaceholder')"
                :disabled="!editable"
                :data-test-id="`sdr-location-${i}-field`"
              />
            </FormField>
            <FormField :label="$t('project.console.sensitiveData.location.region')">
              <Select
                v-model="loc.region"
                :options="withValue(REGIONS, loc.region)"
                editable
                :disabled="!editable"
                :data-test-id="`sdr-location-${i}-region`"
              />
            </FormField>
            <FormField :label="$t('project.console.sensitiveData.location.persistence')">
              <Select
                v-model="loc.persistence"
                :options="choices('persistence', PERSISTENCE, loc.persistence)"
                option-label="label"
                option-value="value"
                :disabled="!editable"
                :data-test-id="`sdr-location-${i}-persistence`"
                @update:model-value="autosave.commit"
              />
            </FormField>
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

      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4">
        <PartHeading
          :title="$t('project.console.sensitiveData.cards.handling.title')"
          :text="$t('project.console.sensitiveData.cards.handling.text')"
        />
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          <FormField
            v-for="group in TAG_GROUPS"
            :key="group"
            :label="$t(`project.console.sensitiveData.fields.${group}`)"
          >
            <TagInput
              v-model="draft[group]"
              :placeholder="$t(`project.console.sensitiveData.placeholders.${group}`)"
              :disabled="!editable"
              :test-id="`sdr-${group}`"
              @update:model-value="autosave.commit"
            />
          </FormField>
          <FormField
            id="sdr-retention"
            :label="$t('project.console.sensitiveData.fields.retention')"
          >
            <InputText
              id="sdr-retention"
              v-model="draft.retention"
              :placeholder="$t('project.console.sensitiveData.placeholders.retention')"
              :disabled="!editable"
              data-test-id="sdr-retention"
            />
          </FormField>
          <FormField id="sdr-deletion" :label="$t('project.console.sensitiveData.fields.deletion')">
            <Select
              v-model="draft.deletion"
              input-id="sdr-deletion"
              :options="choices('deletion', DELETION, draft.deletion)"
              option-label="label"
              option-value="value"
              :placeholder="$t('project.console.sensitiveData.placeholders.deletion')"
              :disabled="!editable"
              data-test-id="sdr-deletion"
              @update:model-value="autosave.commit"
            />
          </FormField>
        </div>
      </section>
    </div>
  </div>

  <CEmptyState v-else-if="!loading" data-test-id="record-missing">
    {{ $t('project.console.record.notFound') }}
  </CEmptyState>
</template>

<script setup>
import { components, useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOpenRecord } from '../../composables/useOpenRecord'
import { useRecordAutosave } from '../../composables/useRecordAutosave'
import { useRecords } from '../../composables/useRecords'
import { hue } from '../../config/palette'
import {
  blankEntry,
  blankLocation,
  categoryIcon,
  DELETION,
  LEVEL_TONE,
  LOCATION_KINDS,
  PERSISTENCE,
  REGIONS,
  SD_CATEGORIES,
  SD_LEVELS,
  SD_STATUSES,
  sensitiveDataFromApi,
  sensitiveDataPayload,
  STATUS_TONE,
  withValue,
} from '../../config/sensitiveData'
import { formatDay } from '../../utils/time'
import ExplainerSteps from '../shared/ExplainerSteps.vue'
import FilterChips from '../shared/FilterChips.vue'
import FormField from '../shared/FormField.vue'
import InfoPill from '../shared/InfoPill.vue'
import OwnerSelect from '../shared/OwnerSelect.vue'
import PartHeading from '../shared/PartHeading.vue'
import RecordHeader from '../shared/RecordHeader.vue'
import SearchField from '../shared/SearchField.vue'
import TagInput from '../shared/TagInput.vue'
import StatusPill from '../StatusPill.vue'

// Policies and Risk › Sensitive Data Register: one entry per kind of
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

const { CEmptyState } = components
const { t, te, locale } = useI18n()
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const { openId, open, replace, close } = useOpenRecord()

const PARTS = ['entry', 'locations', 'handling']

const explainer = computed(() =>
  PARTS.map(part => ({
    title: t(`project.console.sensitiveData.parts.${part}.title`),
    text: t(`project.console.sensitiveData.parts.${part}.text`),
  })),
)

const categoryTile = `${hue('teal').bg} ${hue('teal').text}`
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
  records
    .load()
    .catch(err => $toast?.toastErrorHandler(t('project.console.record.loadFailed'))(err)),
)

// A key's label, or the stored value itself when it is not one of ours.
const label = (group, key) => {
  const path = `project.console.sensitiveData.${group}.${key}`
  return key && te(path) ? t(path) : key || '—'
}

const choices = (group, keys, value) =>
  withValue(keys, value).map(k => ({ value: k, label: label(group, k) }))

// A location kind's icon, matched by key or by its label as written.
const kindIcon = kind =>
  LOCATION_KINDS.find(k => k.key === kind || label('locationKinds', k.key) === kind)?.icon ||
  'pi pi-map-marker'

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
    ownerName(e.ownerID) || t('project.console.record.noOwner'),
    e.reviewedAt && t('project.console.sensitiveData.reviewedOn', { when: day(e.reviewedAt) }),
  ]
    .filter(Boolean)
    .join(' · ')
const clone = v => JSON.parse(JSON.stringify(v))

// --- list ---------------------------------------------------------------------

const query = ref('')
const category = ref(null)
const status = ref(null)
const level = ref('')

const hasFilters = computed(() => !!(query.value || category.value || status.value || level.value))

const clearFilters = () => {
  query.value = ''
  category.value = null
  status.value = null
  level.value = ''
}

const matches = e => {
  if (category.value && e.category !== category.value) return false
  if (status.value && e.status !== status.value) return false
  if (level.value && e.level !== level.value) return false
  const q = query.value.trim().toLowerCase()
  return (
    !q ||
    [e.name, e.description, e.subject, e.purpose, ...e.locations.map(l => `${l.place} ${l.field}`)]
      .join(' ')
      .toLowerCase()
      .includes(q)
  )
}

const shown = computed(() =>
  items.value.filter(matches).sort((a, b) => a.name.localeCompare(b.name)),
)

const categoryChoices = computed(() => choices('categories', SD_CATEGORIES))
const statusChoices = computed(() => choices('statuses', SD_STATUSES))

// "All levels · n" then each level with its count over the whole register.
const levelOptions = computed(() =>
  [
    { key: '', label: t('project.console.sensitiveData.allLevels'), count: items.value.length },
    ...SD_LEVELS.map(key => ({
      key,
      label: label('levels', key),
      count: items.value.filter(e => e.level === key).length,
    })),
  ].map(o => ({ key: o.key, label: t('project.console.register.chip', o) })),
)

// --- record -------------------------------------------------------------------

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

const recordSubtitle = computed(() =>
  [label('categories', draft.value.category), draft.value.subject].filter(Boolean).join(' · '),
)

// What an entry's autosave compares: every written field but the stale-data
// guard, and nothing while it has no name.
const snapshot = e => {
  if (!e.name.trim()) return null
  const { updatedAt: _u, ...fields } = sensitiveDataPayload(e)
  return JSON.stringify(fields)
}

const autosave = useRecordAutosave({
  draft,
  editable: toRef(props, 'editable'),
  snapshot,
  write: records.save,
  meta: ['id', 'createdAt', 'updatedAt', 'updatedBy'],
  onCreated: saved => replace(saved.id),
  onError: err => $toast?.toastErrorHandler(t('project.console.record.saveFailed'))(err),
})
const { status: saveStatus, savedAt, error: saveError } = autosave

watch(
  [openId, () => records.loaded.value],
  () => {
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id) {
        draft.value = blankEntry()
        autosave.reset()
      }
      return
    }
    if (draft.value && draft.value.id === openId.value) return
    draft.value = original.value ? clone(original.value) : null
    autosave.reset()
  },
  { immediate: true },
)

const markReviewed = () => {
  draft.value.reviewedAt = new Date().toISOString()
  autosave.commit()
}

const addLocation = () => {
  draft.value.locations.push(blankLocation())
  autosave.commit()
}

const removeLocation = i => {
  draft.value.locations.splice(i, 1)
  autosave.commit()
}

const remove = () =>
  confirmDelete({
    message: t('project.console.sensitiveData.deleteConfirm', {
      name: draft.value.name || t('project.console.sensitiveData.untitled'),
    }),
    onConfirm: async () => {
      try {
        await records.destroy(draft.value.id)
        autosave.reset()
        close()
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.record.deleteFailed'))(err)
      }
    },
  })
</script>
