<template>
  <div v-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="policy-register">
    <div class="flex items-center gap-3 flex-wrap">
      <SearchField
        v-model="query"
        :placeholder="$t('project.console.policies.search')"
        test-id="policy-search"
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
        data-test-id="policy-status-filter"
      />
      <FilterChips v-model="kind" :options="kindOptions" test-id="policy-kind" />
      <span class="flex-1" />
      <span class="text-xs text-muted-color">
        {{ $t('project.console.register.shown', { shown: shown.length, total: items.length }) }}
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
    </div>

    <FilterChips v-model="category" :options="categoryOptions" test-id="policy-category" />

    <div v-if="loading" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <div v-for="n in 3" :key="n" class="h-40 rounded-xl bg-emphasis animate-pulse" />
    </div>

    <CEmptyState v-else-if="!shown.length" data-test-id="policy-empty">
      {{
        items.length ? $t('project.console.register.none') : $t('project.console.policies.empty')
      }}
    </CEmptyState>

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
          <span class="w-9 h-9 rounded-lg grid place-items-center shrink-0" :class="tile(p)">
            <i :class="p.kind === 'pdf' ? 'pi pi-file-pdf' : 'pi pi-file'" />
          </span>
          <div class="flex-1 min-w-0">
            <div class="text-base font-semibold leading-tight text-color truncate">
              {{ p.title || $t('project.console.policies.untitled') }}
            </div>
            <div class="text-xs text-muted-color mt-0.5">
              {{ $t(`project.console.policies.categories.${p.category}`) }}
              <template v-if="p.version">
                · {{ $t('project.console.policies.rev', { version: p.version }) }}
              </template>
            </div>
          </div>
          <StatusPill :tone="STATUS_TONE[p.status]">
            {{ $t(`project.console.policies.statuses.${p.status}`) }}
          </StatusPill>
        </div>
        <p class="text-sm text-muted-color leading-relaxed line-clamp-3">
          {{ excerpt(p) }}
        </p>
        <div class="flex items-center gap-2 flex-wrap">
          <StatusPill :tone="p.kind === 'pdf' ? 'high' : 'draft'" :icon="kindIcon(p)">
            {{ $t(`project.console.policies.kinds.${p.kind}`) }}
          </StatusPill>
          <StatusPill v-if="p.appVersion">{{ p.appVersion }}</StatusPill>
        </div>
        <div class="flex items-center gap-2 pt-3 mt-auto border-t border-surface text-xs">
          <span class="flex-1 min-w-0 truncate text-muted-color">
            {{ ownerName(p.ownerID) || $t('project.console.record.noOwner') }}
          </span>
          <span class="text-muted-color whitespace-nowrap">
            {{ relativeTime(p.updatedAt || p.createdAt, locale) }}
          </span>
        </div>
      </button>
    </div>
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="policy-record">
    <RecordHeader
      :title="draft.title || $t('project.console.policies.untitled')"
      :subtitle="$t(`project.console.policies.categories.${draft.category}`)"
      :back-label="$t('project.console.policies.back')"
      :delete-label="$t('project.console.policies.delete')"
      :editable="editable"
      :deletable="!!draft.id"
      :dirty="dirty"
      :valid="!!draft.title.trim()"
      :saving="saving"
      @back="close"
      @save="save"
      @delete="remove"
    >
      <template #tags>
        <StatusPill :tone="draft.kind === 'pdf' ? 'high' : 'draft'" :icon="kindIcon(draft)">
          {{ $t(`project.console.policies.kinds.${draft.kind}`) }}
        </StatusPill>
        <StatusPill :tone="STATUS_TONE[draft.status]">
          {{ $t(`project.console.policies.statuses.${draft.status}`) }}
        </StatusPill>
      </template>
    </RecordHeader>

    <div class="grid gap-4 p-5 lg:grid-cols-3">
      <div class="lg:col-span-2 flex flex-col gap-4">
        <section class="bg-surface border border-surface rounded-xl p-4 grid gap-4 md:grid-cols-2">
          <FormField
            id="policy-title"
            :label="$t('project.console.policies.fields.title')"
            class="md:col-span-2"
          >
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
            />
          </FormField>
          <FormField id="policy-owner" :label="$t('project.console.policies.fields.owner')">
            <OwnerSelect
              v-model="draft.ownerID"
              input-id="policy-owner"
              :members="members"
              :disabled="!editable"
              test-id="policy-owner"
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
              class="font-mono text-sm"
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

      <aside class="flex flex-col gap-4">
        <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-1">
          <div class="text-base font-semibold text-color mb-1">
            {{ $t('project.console.policies.record') }}
          </div>
          <div v-if="draft.createdAt" class="text-sm text-muted-color">
            {{ $t('project.console.register.created', { when: when(draft.createdAt) }) }}
          </div>
          <div v-if="draft.updatedAt" class="text-sm text-muted-color">
            {{
              $t('project.console.register.updated', {
                when: when(draft.updatedAt),
                who: userName(draft.updatedBy),
              })
            }}
          </div>
          <div v-if="!draft.id" class="text-sm text-muted-color">
            {{ $t('project.console.register.unsaved') }}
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
                :class="i === 0 ? 'bg-primary' : 'bg-emphasis'"
              />
              <div class="min-w-0">
                <div class="flex items-center gap-2">
                  <span class="text-sm font-semibold text-color">
                    {{ $t('project.console.policies.rev', { version: h.version }) }}
                  </span>
                  <StatusPill v-if="h.appVersion">{{ h.appVersion }}</StatusPill>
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
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOpenRecord } from '../../composables/useOpenRecord'
import { useRecords } from '../../composables/useRecords'
import { hue } from '../../config/palette'
import {
  blankPolicy,
  clausesOf,
  nextPolicy,
  POLICY_CATEGORIES,
  POLICY_KINDS,
  POLICY_STATUSES,
  policyChanges,
  policyFromApi,
  policyPayload,
} from '../../config/policies'
import { toVersion, useConsoleStore } from '../../stores/console'
import { formatDate, relativeTime } from '../../utils/time'
import FilterChips from '../shared/FilterChips.vue'
import FormField from '../shared/FormField.vue'
import OwnerSelect from '../shared/OwnerSelect.vue'
import RecordHeader from '../shared/RecordHeader.vue'
import SearchField from '../shared/SearchField.vue'
import StatusPill from '../StatusPill.vue'

// Policies and Risk › Policies: the project's written policies as cards,
// filtered by category, status and format; one opens as a record with its
// fields, body and revision history. Every save writes a new revision entry.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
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
const status = ref(null)
const kind = ref('')
const category = ref('')

const matches = (p, { skipCategory = false } = {}) => {
  if (!skipCategory && category.value && p.category !== category.value) return false
  if (status.value && p.status !== status.value) return false
  if (kind.value && p.kind !== kind.value) return false
  const q = query.value.trim().toLowerCase()
  return !q || `${p.title} ${p.body} ${p.fileName}`.toLowerCase().includes(q)
}

const shown = computed(() =>
  items.value
    .filter(p => matches(p))
    .sort((a, b) => new Date(b.updatedAt || b.createdAt) - new Date(a.updatedAt || a.createdAt)),
)

const categoryOptions = computed(() => {
  const base = items.value.filter(p => matches(p, { skipCategory: true }))
  return [
    { key: '', label: t('project.console.register.all'), count: base.length },
    ...POLICY_CATEGORIES.map(key => ({
      key,
      label: t(`project.console.policies.categories.${key}`),
      count: base.filter(p => p.category === key).length,
    })),
  ]
})

const kindOptions = computed(() => [
  { key: '', label: t('project.console.policies.allKinds') },
  ...POLICY_KINDS.map(key => ({ key, label: t(`project.console.policies.kinds.${key}`) })),
])

const tile = p => {
  const h = hue(p.kind === 'pdf' ? 'red' : 'blue')
  return `${h.bg} ${h.text}`
}

const kindIcon = p => (p.kind === 'pdf' ? 'pi pi-file-pdf' : 'pi pi-align-left')

const excerpt = p =>
  p.kind === 'pdf'
    ? [p.fileName, p.fileSize].filter(Boolean).join(' · ')
    : p.body.replace(/\s+/g, ' ').slice(0, 180) || t('project.console.policies.noContent')

const clone = v => JSON.parse(JSON.stringify(v))
const when = iso => formatDate(iso, locale.value)

const ownerName = id => props.members.find(m => m.id === id)?.name || ''
const userName = id => store.userById(id)?.name || ownerName(id) || '—'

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
  const list = store.versionsFor(props.project).map(v => ({
    value: v.label,
    label: `${v.label} · ${v.state === 'active' ? t('project.console.version.current') : t(`project.console.version.${v.state}`)}`,
  }))
  if (draft.value?.appVersion && !list.some(v => v.value === draft.value.appVersion)) {
    list.push({ value: draft.value.appVersion, label: draft.value.appVersion })
  }
  return list
})

const draft = ref(null)
const saving = ref(false)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

const snapshot = p =>
  p &&
  JSON.stringify(
    ['title', 'category', 'status', 'appVersion', 'ownerID', 'body'].map(k => p[k] || ''),
  )

const dirty = computed(
  () => !!draft.value && (!draft.value.id || snapshot(draft.value) !== snapshot(original.value)),
)

const clauseCount = computed(() => clausesOf(draft.value?.body).length)

watch(
  [openId, () => records.loaded.value],
  () => {
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id) draft.value = blankPolicy(toVersion(props.project).label)
      return
    }
    const found = original.value
    draft.value = found ? clone(found) : null
  },
  { immediate: true },
)

const save = async () => {
  if (!draft.value || saving.value) return
  saving.value = true
  const prev = original.value
  const note = policyChanges(prev, draft.value)
    .map(k => t(`project.console.policies.changes.${k}`))
    .join(', ')
  try {
    const saved = await records.save(
      nextPolicy(prev, draft.value, {
        by: store.currentUserID,
        at: new Date().toISOString(),
        note,
      }),
    )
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
    message: t('project.console.policies.deleteConfirm', {
      title: draft.value.title || t('project.console.policies.untitled'),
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
