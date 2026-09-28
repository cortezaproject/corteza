<template>
  <div v-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="sdr-register">
    <div class="grid gap-3 md:grid-cols-3">
      <div
        v-for="(part, i) in PARTS"
        :key="part"
        class="rounded-xl bg-emphasis p-3 flex flex-col gap-1"
      >
        <div class="flex items-center gap-2 text-sm font-semibold text-color">
          <span
            class="w-5 h-5 rounded-full grid place-items-center text-xs bg-surface text-muted-color"
          >
            {{ i + 1 }}
          </span>
          {{ $t(`project.console.sensitiveData.parts.${part}.title`) }}
        </div>
        <div class="text-xs text-muted-color">
          {{ $t(`project.console.sensitiveData.parts.${part}.text`) }}
        </div>
      </div>
    </div>

    <div class="flex items-center gap-3 flex-wrap">
      <SearchField
        v-model="query"
        :placeholder="$t('project.console.sensitiveData.search')"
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
      <span class="flex-1" />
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
      <FilterChips v-model="levels" :options="levelOptions" multiple test-id="sdr-level" />
      <Button
        v-if="hasFilters"
        :label="$t('project.console.register.clear')"
        size="small"
        severity="secondary"
        variant="text"
        data-test-id="sdr-clear"
        @click="clearFilters"
      />
      <span class="flex-1" />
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
          <div class="flex-1 min-w-0">
            <div class="text-base font-semibold leading-tight text-color truncate">
              {{ e.name || $t('project.console.sensitiveData.untitled') }}
            </div>
            <div class="text-xs text-muted-color mt-0.5">{{ label('categories', e.category) }}</div>
          </div>
          <StatusPill v-if="e.level" :tone="LEVEL_TONE[e.level]" data-test-id="sdr-card-level">
            {{ label('levels', e.level) }}
          </StatusPill>
        </div>
        <p class="text-sm text-muted-color leading-relaxed line-clamp-2">
          {{ e.description || $t('project.console.sensitiveData.noDescription') }}
        </p>
        <div class="flex items-center gap-x-4 gap-y-1 flex-wrap text-xs text-muted-color">
          <span v-if="e.subject" class="inline-flex items-center gap-1">
            <i class="pi pi-user text-xs" />
            {{ e.subject }}
          </span>
          <span class="inline-flex items-center gap-1" data-test-id="sdr-card-locations">
            <i class="pi pi-map-marker text-xs" />
            {{
              $t(
                'project.console.sensitiveData.locationCount',
                { count: e.locations.length },
                e.locations.length,
              )
            }}
          </span>
          <span class="inline-flex items-center gap-1">
            <i class="pi pi-clock text-xs" />
            {{ e.retention || $t('project.console.sensitiveData.noRetention') }}
          </span>
        </div>
        <div class="flex items-center gap-2 pt-3 mt-auto border-t border-surface text-xs">
          <span class="flex-1 min-w-0 truncate text-muted-color">
            {{ ownerName(e.ownerID) || $t('project.console.record.noOwner') }}
            <template v-if="e.reviewedAt">
              · {{ $t('project.console.sensitiveData.reviewedOn', { when: day(e.reviewedAt) }) }}
            </template>
          </span>
          <StatusPill :tone="STATUS_TONE[e.status]">{{ label('statuses', e.status) }}</StatusPill>
        </div>
      </button>
    </div>
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="sdr-record">
    <RecordHeader
      :title="draft.name || $t('project.console.sensitiveData.untitled')"
      :subtitle="label('categories', draft.category)"
      :back-label="$t('project.console.sensitiveData.back')"
      :delete-label="$t('project.console.sensitiveData.delete')"
      :editable="editable"
      :deletable="!!draft.id"
      :dirty="dirty"
      :valid="!!draft.name.trim()"
      :saving="saving"
      @back="close"
      @save="save"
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

    <div class="flex flex-col gap-4 p-5 max-w-5xl">
      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4">
        <PartHeading
          :n="1"
          :title="$t('project.console.sensitiveData.parts.entry.title')"
          :text="$t('project.console.sensitiveData.parts.entry.text')"
        />
        <div class="grid gap-4 md:grid-cols-2">
          <FormField
            id="sdr-name"
            :label="$t('project.console.sensitiveData.fields.name')"
            class="md:col-span-2"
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
            class="md:col-span-2"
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
            class="md:col-span-2"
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
            />
          </FormField>
          <FormField id="sdr-owner" :label="$t('project.console.sensitiveData.fields.owner')">
            <OwnerSelect
              v-model="draft.ownerID"
              input-id="sdr-owner"
              :members="members"
              :disabled="!editable"
              test-id="sdr-owner"
            />
          </FormField>
          <FormField :label="$t('project.console.sensitiveData.fields.reviewed')">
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
                @click="draft.reviewedAt = new Date().toISOString()"
              />
            </div>
          </FormField>
        </div>
      </section>

      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4">
        <PartHeading
          :n="2"
          :title="$t('project.console.sensitiveData.parts.locations.title')"
          :text="$t('project.console.sensitiveData.parts.locations.text')"
          :count="draft.locations.length"
        />
        <div
          v-for="(loc, i) in draft.locations"
          :key="loc.id"
          class="rounded-lg border border-surface p-3 flex flex-col gap-3"
          :data-test-id="`sdr-location-${i}`"
        >
          <div class="flex items-center gap-2">
            <i :class="kindIcon(loc.kind)" class="text-muted-color" />
            <span class="flex-1 min-w-0 text-sm font-semibold text-color truncate">
              {{ label('locationKinds', loc.kind) }}
              <template v-if="loc.place">· {{ loc.place }}</template>
            </span>
            <Button
              v-if="editable"
              v-tooltip.bottom="$t('project.console.sensitiveData.removeLocation')"
              icon="pi pi-times"
              size="small"
              severity="secondary"
              variant="text"
              rounded
              :data-test-id="`sdr-location-${i}-remove`"
              @click="draft.locations.splice(i, 1)"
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
              />
            </FormField>
          </div>
        </div>
        <div v-if="!draft.locations.length" class="text-sm text-muted-color">
          {{ $t('project.console.sensitiveData.noLocations') }}
        </div>
        <div v-if="editable">
          <Button
            :label="$t('project.console.sensitiveData.addLocation')"
            icon="pi pi-plus"
            size="small"
            severity="secondary"
            variant="outlined"
            data-test-id="sdr-add-location"
            @click="draft.locations.push(blankLocation())"
          />
        </div>
      </section>

      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4">
        <PartHeading
          :n="3"
          :title="$t('project.console.sensitiveData.parts.handling.title')"
          :text="$t('project.console.sensitiveData.parts.handling.text')"
        />
        <div class="grid gap-4 md:grid-cols-2">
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
import { useRecords } from '../../composables/useRecords'
import {
  blankEntry,
  blankLocation,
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
import FilterChips from '../shared/FilterChips.vue'
import FormField from '../shared/FormField.vue'
import OwnerSelect from '../shared/OwnerSelect.vue'
import PartHeading from '../shared/PartHeading.vue'
import RecordHeader from '../shared/RecordHeader.vue'
import SearchField from '../shared/SearchField.vue'
import TagInput from '../shared/TagInput.vue'
import StatusPill from '../StatusPill.vue'

// Policies and Risk › Sensitive Data Register: one entry per kind of
// sensitive data the project touches. The list filters by category, status
// and level; an entry opens in three parts — the entry itself, every place
// it appears, and how it is handled.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
})

const { CEmptyState } = components
const { t, te, locale } = useI18n()
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const { openId, open, replace, close } = useOpenRecord()

const PARTS = ['entry', 'locations', 'handling']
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

const kindIcon = kind => LOCATION_KINDS.find(k => k.key === kind)?.icon || 'pi pi-map-marker'

const ownerName = id => props.members.find(m => m.id === id)?.name || ''
const day = iso => formatDay(iso, locale.value)
const clone = v => JSON.parse(JSON.stringify(v))

// --- list ---------------------------------------------------------------------

const query = ref('')
const category = ref(null)
const status = ref(null)
const levels = ref([])

const hasFilters = computed(
  () => !!(query.value || category.value || status.value || levels.value.length),
)

const clearFilters = () => {
  query.value = ''
  category.value = null
  status.value = null
  levels.value = []
}

const matches = (e, { skipLevel = false } = {}) => {
  if (category.value && e.category !== category.value) return false
  if (status.value && e.status !== status.value) return false
  if (!skipLevel && levels.value.length && !levels.value.includes(e.level)) return false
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
  items.value.filter(e => matches(e)).sort((a, b) => a.name.localeCompare(b.name)),
)

const categoryChoices = computed(() => choices('categories', SD_CATEGORIES))
const statusChoices = computed(() => choices('statuses', SD_STATUSES))

const levelOptions = computed(() => {
  const base = items.value.filter(e => matches(e, { skipLevel: true }))
  return SD_LEVELS.map(key => ({
    key,
    label: label('levels', key),
    count: base.filter(e => e.level === key).length,
  }))
})

// --- record -------------------------------------------------------------------

const draft = ref(null)
const saving = ref(false)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

const snapshot = e => e && JSON.stringify(sensitiveDataPayload(e))

const dirty = computed(
  () => !!draft.value && (!draft.value.id || snapshot(draft.value) !== snapshot(original.value)),
)

watch(
  [openId, () => records.loaded.value],
  () => {
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id) draft.value = blankEntry()
      return
    }
    draft.value = original.value ? clone(original.value) : null
  },
  { immediate: true },
)

const save = async () => {
  if (!draft.value || saving.value) return
  saving.value = true
  try {
    const saved = await records.save(draft.value)
    draft.value = clone(saved)
    if (openId.value === 'new') replace(saved.id)
    $toast?.toastSuccess(t('project.console.record.saved'))
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.record.saveFailed'))(err)
  } finally {
    saving.value = false
  }
}

const remove = () =>
  confirmDelete({
    message: t('project.console.sensitiveData.deleteConfirm', {
      name: draft.value.name || t('project.console.sensitiveData.untitled'),
    }),
    onConfirm: async () => {
      try {
        await records.destroy(draft.value.id)
        close()
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.record.deleteFailed'))(err)
      }
    },
  })
</script>
