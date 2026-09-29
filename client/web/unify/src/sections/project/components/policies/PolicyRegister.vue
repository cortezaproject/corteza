<template>
  <div v-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="policy-register">
    <SectionLead :text="lead">
      <span class="text-xs text-muted-color whitespace-nowrap" data-test-id="policy-counts">
        {{ countsLabel }}
      </span>
      <Button
        v-if="editable"
        :label="$t('project.console.policies.new')"
        icon="pi pi-plus"
        size="small"
        severity="contrast"
        data-test-id="policy-new"
        @click="open('new')"
      />
    </SectionLead>

    <div class="flex items-center gap-3 flex-wrap">
      <SearchField
        v-model="query"
        :placeholder="$t('project.console.policies.search')"
        wide
        test-id="policy-search"
      />
      <ScopeSegment v-model="version" :options="versionOptions" test-id="policy-version" />
      <ScopeSegment v-model="kind" :options="kindOptions" test-id="policy-kind" />
      <span class="text-xs text-muted-color whitespace-nowrap">
        {{ $t('project.console.register.shown', { shown: shown.length, total: items.length }) }}
      </span>
    </div>

    <div v-if="loading" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <div v-for="n in 3" :key="n" class="h-40 rounded-xl bg-emphasis animate-pulse" />
    </div>

    <CEmptyState
      v-else-if="!shown.length && (items.length || !editable)"
      data-test-id="policy-empty"
    >
      {{
        items.length ? $t('project.console.register.none') : $t('project.console.policies.empty')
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
        data-test-id="policy-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t('project.console.policies.columns.policy')">
          <template #body="{ data: p }">
            <div class="flex items-center gap-3 min-w-0" :data-test-id="`policy-row-${p.id}`">
              <span
                class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                :class="kindTile(p)"
              >
                <i :class="p.kind === 'pdf' ? 'pi pi-file-pdf' : 'pi pi-file'" />
              </span>
              <div class="min-w-0">
                <div class="text-sm font-semibold text-color truncate">
                  {{ p.title || $t('project.console.policies.untitled') }}
                </div>
                <div class="text-xs text-muted-color">{{ categoryLine(p) }}</div>
              </div>
            </div>
          </template>
        </Column>
        <Column :header="$t('project.console.policies.fields.status')">
          <template #body="{ data: p }">
            <StatusPill :tone="STATUS_TONE[p.status]">
              {{ $t(`project.console.policies.statuses.${p.status}`) }}
            </StatusPill>
          </template>
        </Column>
        <Column :header="$t('project.console.policies.columns.format')">
          <template #body="{ data: p }">
            <StatusPill :tone="kindTone(p)" :icon="kindIcon(p)">
              {{ $t(`project.console.policies.kinds.${p.kind}`) }}
            </StatusPill>
          </template>
        </Column>
        <Column :header="$t('project.console.policies.columns.version')">
          <template #body="{ data: p }">
            <span class="text-sm text-color whitespace-nowrap">
              {{ p.appVersion ? versionName(p.appVersion) : '—' }}
            </span>
          </template>
        </Column>
        <Column :header="$t('project.console.policies.columns.updated')">
          <template #body="{ data: p }">
            <span class="text-xs text-muted-color">{{ updatedLine(p) }}</span>
          </template>
        </Column>
      </DataTable>
    </div>

    <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3" data-test-id="policy-grid">
      <button
        v-for="p in shown"
        :key="p.id"
        type="button"
        class="text-left bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 transition-shadow hover:shadow-md"
        :data-test-id="`policy-card-${p.id}`"
        @click="open(p.id)"
      >
        <div class="flex items-start gap-3">
          <span
            class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg"
            :class="kindTile(p)"
          >
            <i :class="p.kind === 'pdf' ? 'pi pi-file-pdf' : 'pi pi-file'" />
          </span>
          <div class="flex-1 min-w-0">
            <div class="text-base font-semibold leading-tight text-color truncate">
              {{ p.title || $t('project.console.policies.untitled') }}
            </div>
            <div class="text-xs text-muted-color mt-0.5">{{ categoryLine(p) }}</div>
          </div>
          <StatusPill :tone="STATUS_TONE[p.status]">
            {{ $t(`project.console.policies.statuses.${p.status}`) }}
          </StatusPill>
        </div>
        <p class="text-sm text-muted-color leading-relaxed line-clamp-3">
          {{ excerpt(p) }}
        </p>
        <div class="flex items-center gap-2 flex-wrap">
          <StatusPill :tone="kindTone(p)" :icon="kindIcon(p)">
            {{ $t(`project.console.policies.kinds.${p.kind}`) }}
          </StatusPill>
          <StatusPill v-if="p.appVersion">{{ versionName(p.appVersion) }}</StatusPill>
        </div>
        <div
          class="flex items-center gap-2 pt-3 mt-auto border-t border-surface text-xs text-muted-color"
        >
          <span class="flex-1 min-w-0 truncate">{{ updatedLine(p) }}</span>
          <i class="pi pi-chevron-right text-xs" />
        </div>
      </button>

      <button
        v-if="editable"
        type="button"
        class="min-h-40 flex flex-col items-start justify-center gap-2 p-4 rounded-xl border border-dashed border-surface text-left hover:bg-emphasis transition-colors"
        data-test-id="policy-create-card"
        @click="open('new')"
      >
        <span class="w-8 h-8 rounded-lg grid place-items-center bg-emphasis text-color">
          <i class="pi pi-plus" />
        </span>
        <span class="text-base font-semibold text-color">
          {{ $t('project.console.policies.create.title') }}
        </span>
        <span class="text-sm text-muted-color">
          {{ $t('project.console.policies.create.text') }}
        </span>
      </button>
    </div>
  </div>

  <div
    v-else-if="draft"
    class="flex flex-col"
    data-test-id="policy-record"
    @focusout="autosave.commit"
  >
    <RecordHeader
      :title="draft.title || $t('project.console.policies.untitled')"
      :back-label="$t('project.console.policies.back')"
      :editable="editable"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="close"
      @retry="autosave.retry"
    >
      <template #tags>
        <StatusPill :tone="kindTone(draft)" :icon="kindIcon(draft)">
          {{ $t(`project.console.policies.kinds.${draft.kind}`) }}
        </StatusPill>
        <StatusPill :tone="STATUS_TONE[draft.status]">
          {{ $t(`project.console.policies.statuses.${draft.status}`) }}
        </StatusPill>
      </template>
      <template v-if="draft.id" #actions>
        <form
          v-if="versioning"
          class="flex items-center gap-2"
          data-test-id="policy-version-form"
          @submit.prevent="saveVersion"
          @keydown.esc="versioning = false"
        >
          <span class="text-sm font-semibold text-color whitespace-nowrap">
            {{ $t('project.console.policies.saveVersion.title', { version: nextVersion }) }}
          </span>
          <InputText
            ref="noteInput"
            v-model="versionNote"
            size="small"
            class="w-56"
            :aria-label="$t('project.console.policies.saveVersion.note')"
            :placeholder="$t('project.console.policies.saveVersion.defaultNote')"
            data-test-id="policy-version-note"
          />
          <Button
            type="submit"
            :label="$t('project.console.policies.saveVersion.confirm')"
            icon="pi pi-check"
            size="small"
            :loading="saveStatus === 'saving'"
            data-test-id="policy-version-confirm"
          />
          <Button
            v-tooltip.bottom="$t('project.console.policies.saveVersion.cancel')"
            :aria-label="$t('project.console.policies.saveVersion.cancel')"
            icon="pi pi-times"
            size="small"
            severity="secondary"
            variant="text"
            rounded
            data-test-id="policy-version-cancel"
            @click="versioning = false"
          />
        </form>
        <Button
          v-else
          v-tooltip.bottom="
            $t('project.console.policies.saveVersion.text', { version: nextVersion })
          "
          :label="$t('project.console.policies.saveVersion.button')"
          icon="pi pi-bookmark"
          size="small"
          severity="contrast"
          :disabled="!draft.title.trim()"
          data-test-id="policy-save-version"
          @click="openVersion"
        />
      </template>
    </RecordHeader>

    <div class="grid gap-4 p-5 items-start xl:grid-cols-5">
      <div class="xl:col-span-3 flex flex-col gap-4">
        <section class="bg-surface border border-surface rounded-xl p-4 grid gap-4 md:grid-cols-2">
          <FormField id="policy-title" :label="$t('project.console.policies.fields.title')">
            <InputText
              id="policy-title"
              v-model="draft.title"
              :placeholder="$t('project.console.policies.titlePlaceholder')"
              :disabled="!editable"
              data-test-id="policy-title"
            />
          </FormField>
          <FormField id="policy-category" :label="$t('project.console.policies.fields.category')">
            <Select
              v-model="draft.category"
              input-id="policy-category"
              :options="categoryChoices"
              option-label="label"
              option-value="value"
              :disabled="!editable"
              data-test-id="policy-category-select"
              @update:model-value="autosave.commit"
            />
          </FormField>
          <FormField id="policy-status" :label="$t('project.console.policies.fields.status')">
            <Select
              v-model="draft.status"
              input-id="policy-status"
              :options="statusChoices"
              option-label="label"
              option-value="value"
              :disabled="!editable"
              data-test-id="policy-status"
              @update:model-value="autosave.commit"
            />
          </FormField>
          <FormField id="policy-version" :label="$t('project.console.policies.fields.appVersion')">
            <Select
              v-model="draft.appVersion"
              input-id="policy-version"
              :options="versionChoices"
              option-label="label"
              option-value="value"
              :disabled="!editable"
              data-test-id="policy-app-version"
              @update:model-value="autosave.commit"
            />
          </FormField>
          <FormField id="policy-owner" :label="$t('project.console.policies.fields.owner')">
            <OwnerSelect
              v-model="draft.ownerID"
              input-id="policy-owner"
              :members="members"
              :disabled="!editable"
              test-id="policy-owner"
              @update:model-value="autosave.commit"
            />
          </FormField>
        </section>

        <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3">
          <div class="text-base font-semibold text-color">
            {{ $t('project.console.policies.fields.body') }}
          </div>
          <template v-if="draft.kind === 'pdf'">
            <div
              class="flex items-center gap-3 p-3 rounded-lg bg-emphasis"
              data-test-id="policy-file"
            >
              <i class="pi pi-file-pdf text-xl text-red-600 dark:text-red-400" />
              <div class="min-w-0">
                <div class="text-sm font-medium text-color truncate">
                  {{ draft.fileName || '—' }}
                </div>
                <div class="text-xs text-muted-color">{{ draft.fileSize }}</div>
              </div>
            </div>
            <p class="text-xs text-muted-color">{{ $t('project.console.policies.pdfNote') }}</p>
          </template>
          <template v-else>
            <Textarea
              v-model="draft.body"
              rows="14"
              auto-resize
              class="text-sm leading-relaxed"
              :placeholder="$t('project.console.policies.bodyPlaceholder')"
              :disabled="!editable"
              data-test-id="policy-body"
            />
            <div class="text-xs text-muted-color">
              {{ $t('project.console.policies.clauseCount', { count: clauseCount }, clauseCount) }}
            </div>
          </template>
        </section>
      </div>

      <aside class="xl:col-span-2 flex flex-col gap-4">
        <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-1">
          <div class="text-base font-semibold text-color mb-1">
            {{ $t('project.console.policies.record') }}
          </div>
          <div v-if="draft.createdAt" class="text-sm text-muted-color">
            {{
              $t('project.console.register.createdBy', {
                when: when(draft.createdAt),
                who: userName(draft.createdBy),
              })
            }}
          </div>
          <div v-if="draft.updatedAt" class="text-sm text-muted-color">
            {{
              $t('project.console.register.lastUpdated', {
                when: when(draft.updatedAt),
                who: userName(draft.updatedBy),
              })
            }}
          </div>
          <div v-if="!draft.id" class="text-sm text-muted-color">
            {{ $t('project.console.register.unsaved') }}
          </div>
          <div v-if="editable && draft.id" class="pt-3">
            <Button
              :label="$t('project.console.policies.delete')"
              icon="pi pi-trash"
              size="small"
              severity="danger"
              variant="outlined"
              data-test-id="record-delete"
              @click="remove"
            />
          </div>
        </section>

        <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3">
          <div class="text-base font-semibold text-color">
            {{ $t('project.console.policies.history') }}
          </div>
          <div v-if="!draft.history.length" class="text-sm text-muted-color">
            {{ $t('project.console.policies.noHistory') }}
          </div>
          <ol v-else class="flex flex-col gap-3" data-test-id="policy-history">
            <li v-for="(h, i) in draft.history" :key="i" class="flex gap-3">
              <span
                class="w-2 h-2 mt-1.5 rounded-full shrink-0"
                :class="i === 0 ? 'bg-blue-600 dark:bg-blue-400' : 'bg-emphasis'"
              />
              <div class="min-w-0">
                <div class="flex items-center gap-2">
                  <span class="text-sm font-semibold text-color">
                    {{ $t('project.console.policies.rev', { version: h.version }) }}
                  </span>
                  <StatusPill v-if="h.appVersion">{{ versionName(h.appVersion) }}</StatusPill>
                </div>
                <div class="text-sm text-color">{{ h.note }}</div>
                <div class="text-xs text-muted-color">{{ userName(h.by) }} · {{ when(h.at) }}</div>
              </div>
            </li>
          </ol>
        </section>
      </aside>
    </div>
  </div>

  <CEmptyState v-else-if="!loading" data-test-id="record-missing">
    {{ $t('project.console.record.notFound') }}
  </CEmptyState>
</template>

<script setup>
import { components, useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, nextTick, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOpenRecord } from '../../composables/useOpenRecord'
import { useRecordAutosave } from '../../composables/useRecordAutosave'
import { useRecords } from '../../composables/useRecords'
import { hue } from '../../config/palette'
import {
  blankPolicy,
  bumpVersion,
  clausesOf,
  POLICY_CATEGORIES,
  POLICY_KINDS,
  POLICY_STATUSES,
  policyContent,
  policyFromApi,
  policyPayload,
  policySnapshot,
  policyVersion,
  policyVersionOptions,
} from '../../config/policies'
import { toVersion, useConsoleStore } from '../../stores/console'
import { formatDate } from '../../utils/time'
import ScopeSegment from '../ScopeSegment.vue'
import FormField from '../shared/FormField.vue'
import OwnerSelect from '../shared/OwnerSelect.vue'
import RecordHeader from '../shared/RecordHeader.vue'
import SearchField from '../shared/SearchField.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'

// Policies and Risk › Policies: the project's written policies as cards or
// a list, filtered by the project version they apply to and their format; one opens
// as a record with its fields, body and revision history. Edits save as they
// are made; a revision entry is written on creation and by Save version.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const { CEmptyState } = components
const { t, locale } = useI18n()
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const store = useConsoleStore()
const { openId, open, replace, close } = useOpenRecord()

const STATUS_TONE = { draft: 'draft', active: 'live', archived: 'archive' }

const records = useRecords(toRef(props, 'project'), {
  list: 'projectPolicyList',
  create: 'projectPolicyCreate',
  update: 'projectPolicyUpdate',
  remove: 'projectPolicyDelete',
  idKey: 'projectPolicyID',
  fromApi: policyFromApi,
  toPayload: policyPayload,
})
const { items, loading } = records

onMounted(() =>
  records
    .load()
    .catch(err => $toast?.toastErrorHandler(t('project.console.record.loadFailed'))(err)),
)

// --- list ---------------------------------------------------------------------

const query = ref('')
const version = ref('')
const kind = ref('')

const versions = computed(() => store.versionsFor(props.project))

const matches = p => {
  if (version.value && p.appVersion !== version.value) return false
  if (kind.value && p.kind !== kind.value) return false
  const q = query.value.trim().toLowerCase()
  return !q || `${p.title} ${p.body} ${p.fileName}`.toLowerCase().includes(q)
}

const shown = computed(() =>
  items.value
    .filter(matches)
    .sort((a, b) => new Date(b.updatedAt || b.createdAt) - new Date(a.updatedAt || a.createdAt)),
)

const countsLabel = computed(() => {
  const total = items.value.length
  const active = items.value.filter(p => p.status === 'active').length
  return `${t('project.console.policies.count', { count: total }, total)} · ${t('project.console.policies.activeCount', { count: active })}`
})

const versionState = state => (state ? t(`project.console.policies.versionStates.${state}`) : '')

// "v1 · Active", or the bare label of a version the chain does not hold.
const versionName = label => {
  const state = versions.value.find(v => v.label === label)?.state
  return state ? `${label} · ${versionState(state)}` : label
}

const versionOptions = computed(() => [
  { key: '', label: t('project.console.policies.allVersions') },
  ...policyVersionOptions(items.value, versions.value).map(o => ({
    key: o.label,
    label: versionName(o.label),
  })),
])

const kindOptions = computed(() => [
  { key: '', label: t('project.console.policies.allKinds') },
  ...POLICY_KINDS.map(key => ({ key, label: t(`project.console.policies.kinds.${key}`) })),
])

const kindTile = p => hue(p.kind === 'pdf' ? 'red' : 'blue').solid
const kindTone = p => (p.kind === 'pdf' ? 'high' : 'draft')
const kindIcon = p => (p.kind === 'pdf' ? 'pi pi-file-pdf' : 'pi pi-align-left')

const categoryLine = p =>
  [
    t(`project.console.policies.categories.${p.category}`),
    p.version && t('project.console.policies.rev', { version: p.version }),
  ]
    .filter(Boolean)
    .join(' · ')

const excerpt = p =>
  p.kind === 'pdf'
    ? [p.fileName, p.fileSize].filter(Boolean).join(' · ')
    : p.body.replace(/\s+/g, ' ').slice(0, 180) || t('project.console.policies.noContent')

const clone = v => JSON.parse(JSON.stringify(v))
const when = iso => formatDate(iso, locale.value)

const ownerName = id => props.members.find(m => m.id === id)?.name || ''
const userName = id => store.userById(id)?.name || ownerName(id) || '—'

const updatedLine = p =>
  t('project.console.register.updated', {
    when: when(p.updatedAt || p.createdAt),
    who: userName(p.updatedBy),
  })

// --- record -------------------------------------------------------------------

const categoryChoices = computed(() =>
  POLICY_CATEGORIES.map(value => ({
    value,
    label: t(`project.console.policies.categories.${value}`),
  })),
)

const statusChoices = computed(() =>
  POLICY_STATUSES.map(value => ({ value, label: t(`project.console.policies.statuses.${value}`) })),
)

const versionChoices = computed(() => {
  const list = versions.value.map(v => ({ value: v.label, label: versionName(v.label) }))
  if (draft.value?.appVersion && !list.some(v => v.value === draft.value.appVersion)) {
    list.push({ value: draft.value.appVersion, label: draft.value.appVersion })
  }
  return list
})

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

const clauseCount = computed(() => clausesOf(draft.value?.body).length)

const entry = note => ({ by: store.currentUserID, at: new Date().toISOString(), note })

// A new policy is created at 0.1 with its first revision entry; after that
// autosave writes the content only.
const autosave = useRecordAutosave({
  draft,
  editable: toRef(props, 'editable'),
  snapshot: policySnapshot,
  write: p =>
    records.save(
      p.id
        ? policyContent(p)
        : policyVersion(p, entry(t('project.console.policies.changes.created'))),
    ),
  meta: ['id', 'version', 'clauses', 'history', 'createdAt', 'updatedAt', 'createdBy', 'updatedBy'],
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
        draft.value = blankPolicy(toVersion(props.project).label)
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

// --- save version ---------------------------------------------------------------

const versioning = ref(false)
const versionNote = ref('')
const noteInput = ref(null)

const nextVersion = computed(() => bumpVersion(draft.value?.history[0]?.version))

watch(openId, () => (versioning.value = false))

const openVersion = async () => {
  versionNote.value = t('project.console.policies.saveVersion.defaultNote')
  versioning.value = true
  await nextTick()
  noteInput.value?.$el?.select()
}

const saveVersion = async () => {
  const note = versionNote.value.trim() || t('project.console.policies.saveVersion.defaultNote')
  const ok = await autosave.run(p => records.save(policyVersion(p, entry(note))))
  if (ok) versioning.value = false
}

const remove = () =>
  confirmDelete({
    message: t('project.console.policies.deleteConfirm', {
      title: draft.value.title || t('project.console.policies.untitled'),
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
