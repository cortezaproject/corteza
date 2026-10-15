<template>
  <div v-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="kr-register">
    <SectionLead :text="lead" />

    <section
      class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 max-w-5xl shadow-sm"
      data-test-id="kr-gate"
    >
      <div class="flex items-center gap-2.5">
        <span
          class="w-7 h-7 shrink-0 grid place-items-center rounded-md ring-1"
          :class="[tile.bg, tile.text, tile.ring]"
        >
          <i class="pi pi-book text-sm" />
        </span>
        <div class="flex-1 min-w-0">
          <div class="text-base font-semibold text-color">{{ $t(`${G}.title`) }}</div>
          <p class="text-sm text-muted-color">{{ $t(`${G}.text`) }}</p>
        </div>
        <StatusPill v-if="!editable" :tone="answer ? 'live' : 'draft'" data-test-id="kr-answer">
          {{ $t(`${G}.answers.${answer || 'unanswered'}`) }}
        </StatusPill>
      </div>
      <CFormGroup :label="$t(`${G}.question`)">
        <div class="flex gap-2" role="group" :aria-label="$t(`${G}.question`)">
          <button
            v-for="o in KR_ANSWERS"
            :key="o"
            type="button"
            :disabled="!editable || answering"
            :aria-pressed="answer === o"
            class="inline-flex items-center min-h-9 px-4 py-1.5 rounded-lg border text-sm font-semibold transition-colors disabled:cursor-default"
            :class="
              answer === o
                ? 'bg-surface-900 border-surface-900 text-surface-0 dark:bg-surface-0 dark:border-surface-0 dark:text-surface-900'
                : 'bg-surface border-surface text-color enabled:hover:bg-emphasis'
            "
            :data-test-id="`kr-answer-${o}`"
            @click="$emit('answer', o)"
          >
            {{ $t(`${G}.answers.${o}`) }}
          </button>
        </div>
      </CFormGroup>
    </section>

    <template v-if="answer === 'yes'">
      <RegisterToolbar
        v-model:filter="filter"
        v-model:query="query"
        :filters="filters"
        :search-placeholder="$t(`${T}.search`)"
        :shown="$t('project.console.register.shown', { shown: shown.length, total: items.length })"
        test-id="kr"
      >
        <template #actions>
          <Button
            v-if="editable"
            :label="$t(`${T}.new`)"
            icon="pi pi-plus"
            size="small"
            data-test-id="kr-new"
            @click="open('new')"
          />
        </template>
      </RegisterToolbar>

      <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS" v-if="loading" loading />

      <CEmptyState v-else-if="!shown.length" data-test-id="kr-empty">
        {{
          items.length
            ? $t('project.console.register.none')
            : $t(`${T}.${editable ? 'empty' : 'emptyReadOnly'}`)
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
          data-test-id="kr-table"
          @row-click="open($event.data.id)"
        >
          <Column :header="$t(`${T}.columns.entry`)">
            <template #body="{ data: e }">
              <div class="flex items-center gap-3 min-w-0" :data-test-id="`kr-row-${e.id}`">
                <span class="w-8 h-8 rounded-lg grid place-items-center shrink-0" :class="rowTile">
                  <i class="pi pi-book" />
                </span>
                <div class="min-w-0">
                  <div class="text-sm font-semibold text-color whitespace-normal break-words">
                    {{ e.name || $t(`${T}.untitled`) }}
                  </div>
                  <div class="text-xs text-muted-color">{{ label('uses', e.intendedUse) }}</div>
                </div>
              </div>
            </template>
          </Column>
          <Column :header="$t(`${T}.columns.modules`)">
            <template #body="{ data: e }">
              <span class="text-sm text-color whitespace-normal break-words">
                {{ moduleNames(e).join(', ') || '—' }}
              </span>
            </template>
          </Column>
          <Column :header="$t(`${T}.fields.owner`)">
            <template #body="{ data: e }">
              <span class="text-sm text-color">{{ ownerName(e.ownerID) || '—' }}</span>
            </template>
          </Column>
          <Column :header="$t(`${T}.columns.reviews`)">
            <template #body="{ data: e }">
              <span class="text-sm text-color whitespace-nowrap">{{ reviewCount(e) }}</span>
            </template>
          </Column>
          <Column :header="$t(`${T}.fields.status`)">
            <template #body="{ data: e }">
              <StatusPill :tone="STATUS_TONE[e.status]">
                {{ label('statuses', e.status) }}
              </StatusPill>
            </template>
          </Column>
        </DataTable>
      </div>

      <CCardGrid
        :min-width="CARD_MIN_WIDTH"
        :max-columns="CARD_COLUMNS"
        v-else
        data-test-id="kr-grid"
      >
        <CCard
          v-for="e in shown"
          :key="e.id"
          :title="e.name || $t(`${T}.untitled`)"
          :subtitle="label('uses', e.intendedUse)"
          icon="pi pi-book"
          hue="violet"
          :meta="footLine(e)"
          clickable
          :data-test-id="`kr-card-${e.id}`"
          @click="open(e.id)"
        >
          <template #aside>
            <StatusPill :tone="STATUS_TONE[e.status]" :data-test-id="`kr-card-status-${e.id}`">
              {{ label('statuses', e.status) }}
            </StatusPill>
          </template>
          {{ e.docTypes || $t(`${T}.noDocTypes`) }}
          <template #chips>
            <CPill variant="outline" tone="indigo" icon="pi pi-database">
              {{ moduleNames(e).join(', ') || $t(`${T}.noModules`) }}
            </CPill>
            <CPill v-if="e.thirdParty === 'yes'" variant="outline" tone="amber" icon="pi pi-link">
              {{ $t(`${T}.thirdPartyChip`) }}
            </CPill>
            <CPill variant="outline" tone="plain" icon="pi pi-calendar">{{ reviewCount(e) }}</CPill>
          </template>
        </CCard>
      </CCardGrid>
    </template>

    <p v-else-if="answer === 'no'" class="text-sm text-muted-color" data-test-id="kr-none">
      {{ $t(`${T}.answeredNo`) }}
    </p>
    <p v-else class="text-sm text-muted-color" data-test-id="kr-unanswered">
      {{ $t(`${T}.answerFirst`) }}
    </p>
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="kr-panel">
    <PanelHeader
      :title="draft.name || $t(`${T}.untitled`)"
      :subtitle="recordSubtitle"
      icon="pi pi-book"
      tint="violet"
      :back-label="$t(`${T}.back`)"
      :delete-label="$t(`${T}.delete`)"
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
        <StatusPill :tone="STATUS_TONE[draft.status]" data-test-id="kr-status">
          {{ label('statuses', draft.status) }}
        </StatusPill>
      </template>
    </PanelHeader>

    <div class="flex flex-col gap-4 p-5 max-w-6xl">
      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
        data-test-id="kr-source"
      >
        <PartHeading :title="$t(`${T}.cards.source.title`)" :text="$t(`${T}.cards.source.text`)" />
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <CFormGroup input-id="kr-name" :label="$t(`${T}.fields.name`)" class="md:col-span-2">
            <InputText
              id="kr-name"
              v-model="draft.name"
              :placeholder="$t(`${T}.placeholders.name`)"
              :disabled="!editable"
              data-test-id="kr-name"
            />
          </CFormGroup>
          <CFormGroup input-id="kr-status" :label="$t(`${T}.fields.status`)">
            <Select
              v-model="draft.status"
              input-id="kr-status"
              :options="choices('statuses', KR_STATUSES, draft.status)"
              option-label="label"
              option-value="value"
              :disabled="!editable"
              data-test-id="kr-status-select"
            />
          </CFormGroup>
          <CFormGroup
            input-id="kr-knowledge-base"
            :label="$t(`${T}.fields.knowledgeBase`)"
            :description="$t(`${T}.fields.knowledgeBaseHint`)"
          >
            <Select
              v-model="draft.knowledgeBaseID"
              input-id="kr-knowledge-base"
              :options="knowledgeBaseOptions"
              option-label="label"
              option-value="value"
              show-clear
              :placeholder="$t(`${T}.placeholders.knowledgeBase`)"
              :disabled="!editable"
              data-test-id="kr-knowledge-base"
              @update:model-value="bindKnowledgeBase"
            />
          </CFormGroup>
          <CFormGroup
            input-id="kr-modules"
            :label="$t(`${T}.fields.modules`)"
            class="md:col-span-2"
          >
            <MultiSelect
              v-model="draft.moduleIDs"
              input-id="kr-modules"
              :options="moduleOptions"
              option-label="label"
              option-value="value"
              display="chip"
              filter
              :placeholder="$t(`${T}.placeholders.modules`)"
              :disabled="!editable"
              data-test-id="kr-modules"
            />
          </CFormGroup>
          <CFormGroup input-id="kr-doc-types" :label="$t(`${T}.fields.docTypes`)">
            <InputText
              id="kr-doc-types"
              v-model="draft.docTypes"
              :placeholder="$t(`${T}.placeholders.docTypes`)"
              :disabled="!editable"
              data-test-id="kr-doc-types"
            />
          </CFormGroup>
          <CFormGroup
            input-id="kr-provenance"
            :label="$t(`${T}.fields.provenance`)"
            class="md:col-span-2"
          >
            <InputText
              id="kr-provenance"
              v-model="draft.provenance"
              :placeholder="$t(`${T}.placeholders.provenance`)"
              :disabled="!editable"
              data-test-id="kr-provenance"
            />
          </CFormGroup>
        </div>
      </section>

      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
        data-test-id="kr-use"
      >
        <PartHeading :title="$t(`${T}.cards.use.title`)" :text="$t(`${T}.cards.use.text`)" />
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <CFormGroup input-id="kr-use" :label="$t(`${T}.fields.intendedUse`)">
            <Select
              v-model="draft.intendedUse"
              input-id="kr-use"
              :options="choices('uses', KR_USES, draft.intendedUse)"
              option-label="label"
              option-value="value"
              :disabled="!editable"
              data-test-id="kr-use-select"
            />
          </CFormGroup>
          <CFormGroup :label="$t(`${T}.fields.thirdParty`)">
            <div class="flex gap-2" role="group">
              <button
                v-for="o in KR_ANSWERS"
                :key="o"
                type="button"
                :disabled="!editable"
                :aria-pressed="draft.thirdParty === o"
                class="inline-flex items-center min-h-9 px-4 py-1.5 rounded-lg border text-sm font-semibold transition-colors disabled:cursor-default"
                :class="
                  draft.thirdParty === o
                    ? 'bg-surface-900 border-surface-900 text-surface-0 dark:bg-surface-0 dark:border-surface-0 dark:text-surface-900'
                    : 'bg-surface border-surface text-color enabled:hover:bg-emphasis'
                "
                :data-test-id="`kr-third-party-${o}`"
                @click="draft.thirdParty = o"
              >
                {{ $t(`${G}.answers.${o}`) }}
              </button>
            </div>
          </CFormGroup>
          <CFormGroup
            v-if="draft.thirdParty === 'yes'"
            input-id="kr-category"
            :label="$t(`${T}.fields.thirdPartyCategory`)"
          >
            <Select
              v-model="draft.thirdPartyCategory"
              input-id="kr-category"
              :options="choices('categories', KR_CATEGORIES, draft.thirdPartyCategory)"
              option-label="label"
              option-value="value"
              :placeholder="$t(`${T}.placeholders.thirdPartyCategory`)"
              :disabled="!editable"
              data-test-id="kr-category"
            />
          </CFormGroup>
        </div>
      </section>

      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
        data-test-id="kr-dates"
      >
        <PartHeading :title="$t(`${T}.cards.dates.title`)" :text="$t(`${T}.cards.dates.text`)" />
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <CFormGroup :label="$t(`${T}.fields.createdOn`)">
            <CInputDateTime
              v-model="draft.createdOn"
              show-time
              :disabled="!editable"
              data-test-id="kr-created-on"
            />
          </CFormGroup>
          <CFormGroup :label="$t(`${T}.fields.updatedOn`)">
            <CInputDateTime
              v-model="draft.updatedOn"
              show-time
              :disabled="!editable"
              data-test-id="kr-updated-on"
            />
          </CFormGroup>
          <CFormGroup :label="$t(`${T}.fields.importDates`)">
            <div class="flex flex-col gap-2">
              <div
                v-for="(_, i) in draft.importDates"
                :key="i"
                class="flex items-center gap-2"
                :data-test-id="`kr-import-${i}`"
              >
                <CInputDateTime
                  v-model="draft.importDates[i]"
                  show-time
                  class="flex-1 min-w-0"
                  :disabled="!editable"
                />
                <Button
                  v-if="editable"
                  v-tooltip.bottom="$t(`${T}.removeImport`)"
                  icon="pi pi-times"
                  size="small"
                  severity="secondary"
                  variant="text"
                  rounded
                  :data-test-id="`kr-import-${i}-remove`"
                  @click="draft.importDates.splice(i, 1)"
                />
              </div>
              <button
                v-if="editable"
                type="button"
                class="flex items-center gap-2 h-9 px-3 rounded-lg border border-dashed border-surface text-sm font-semibold text-muted-color hover:text-color hover:bg-emphasis transition-colors"
                data-test-id="kr-add-import"
                @click="draft.importDates.push('')"
              >
                <i class="pi pi-plus text-xs" />
                {{ $t(`${T}.addImport`) }}
              </button>
              <span v-else-if="!draft.importDates.length" class="text-sm text-muted-color">—</span>
            </div>
          </CFormGroup>
        </div>
      </section>

      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
        data-test-id="kr-ownership"
      >
        <PartHeading
          :title="$t(`${T}.cards.ownership.title`)"
          :text="$t(`${T}.cards.ownership.text`)"
        />
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <CFormGroup input-id="kr-country" :label="$t(`${T}.fields.country`)">
            <Select
              v-model="draft.country"
              input-id="kr-country"
              :options="withValue(KR_COUNTRIES, draft.country)"
              editable
              show-clear
              :placeholder="$t(`${T}.placeholders.country`)"
              :disabled="!editable"
              data-test-id="kr-country"
            />
          </CFormGroup>
          <CFormGroup input-id="kr-unit" :label="$t(`${T}.fields.businessUnit`)">
            <InputText
              id="kr-unit"
              v-model="draft.businessUnit"
              :placeholder="$t(`${T}.placeholders.businessUnit`)"
              :disabled="!editable"
              data-test-id="kr-unit"
            />
          </CFormGroup>
          <CFormGroup input-id="kr-owner" :label="$t(`${T}.fields.owner`)">
            <OwnerSelect
              v-model="draft.ownerID"
              input-id="kr-owner"
              :members="members"
              :disabled="!editable"
              test-id="kr-owner"
            />
          </CFormGroup>
          <CFormGroup input-id="kr-legal" :label="$t(`${T}.fields.legalDomain`)">
            <InputText
              id="kr-legal"
              v-model="draft.legalDomain"
              :placeholder="$t(`${T}.placeholders.legalDomain`)"
              :disabled="!editable"
              data-test-id="kr-legal"
            />
          </CFormGroup>
          <CFormGroup input-id="kr-languages" :label="$t(`${T}.fields.languages`)">
            <MultiSelect
              v-model="draft.languages"
              input-id="kr-languages"
              :options="languageOptions"
              display="chip"
              :placeholder="$t(`${T}.placeholders.languages`)"
              :disabled="!editable"
              data-test-id="kr-languages"
            />
          </CFormGroup>
          <CFormGroup
            input-id="kr-notes"
            :label="$t(`${T}.fields.notes`)"
            class="md:col-span-2 xl:col-span-3"
          >
            <Textarea
              id="kr-notes"
              v-model="draft.notes"
              rows="2"
              auto-resize
              :placeholder="$t(`${T}.placeholders.notes`)"
              :disabled="!editable"
              data-test-id="kr-notes"
            />
          </CFormGroup>
        </div>
      </section>

      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
        data-test-id="kr-reviews"
      >
        <div class="flex items-start gap-3">
          <PartHeading
            class="flex-1"
            :title="$t(`${T}.cards.reviews.title`)"
            :text="$t(`${T}.cards.reviews.text`)"
          />
          <CPill variant="outline" tone="blue">{{ reviewCount(draft) }}</CPill>
        </div>
        <ul v-if="draft.reviews.length" class="flex flex-col gap-2">
          <li
            v-for="(r, i) in draft.reviews"
            :key="r.id"
            class="flex items-center gap-3 rounded-lg border border-surface px-3 py-2.5 transition-colors hover:bg-emphasis"
            :data-test-id="`kr-review-${i}`"
          >
            <div class="flex-1 min-w-0">
              <div class="text-sm font-semibold text-color whitespace-normal break-words">
                {{ r.title }}
              </div>
              <div class="text-xs text-muted-color">{{ reviewMeta(r) }}</div>
            </div>
            <StatusPill :tone="REVIEW_STATUS_TONE[r.status] || 'draft'">
              {{ reviewLabel('statuses', r.status) }}
            </StatusPill>
            <template v-if="editable">
              <Button
                v-tooltip.bottom="$t(`${T}.review.edit`)"
                icon="pi pi-pencil"
                size="small"
                severity="secondary"
                variant="text"
                rounded
                :data-test-id="`kr-review-${i}-edit`"
                @click="editReview(i)"
              />
              <Button
                v-tooltip.bottom="$t(`${T}.review.remove`)"
                icon="pi pi-times"
                size="small"
                severity="secondary"
                variant="text"
                rounded
                :data-test-id="`kr-review-${i}-remove`"
                @click="draft.reviews.splice(i, 1)"
              />
            </template>
          </li>
        </ul>
        <div v-else class="text-sm text-muted-color">{{ $t(`${T}.noReviews`) }}</div>
        <button
          v-if="editable"
          type="button"
          class="flex items-center gap-2 h-9 px-3 rounded-lg border border-dashed border-surface text-sm font-semibold text-muted-color hover:text-color hover:bg-emphasis transition-colors self-start"
          data-test-id="kr-new-review"
          @click="newReview"
        >
          <i class="pi pi-plus text-xs" />
          {{ $t(`${T}.review.new`) }}
        </button>
      </section>
    </div>

    <ReviewDialog
      :review="reviewDraft"
      :is-new="reviewIndex === null"
      :members="members"
      @save="saveReview"
      @close="reviewDraft = null"
    />
  </div>

  <PanelMissing v-else-if="!loading" :back-label="$t(`${T}.back`)" @back="close" />
</template>

<script setup>
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { components, hue, useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { usePanelSave } from '../../composables/usePanelSave'
import { useRecords } from '../../composables/useRecords'
import {
  blankEntry,
  blankReview,
  KR_ANSWERS,
  KR_CATEGORIES,
  KR_COUNTRIES,
  KR_LANGUAGES,
  KR_STATUSES,
  KR_USES,
  knowledgeRegisterFromApi,
  knowledgeRegisterMatches,
  knowledgeRegisterPayload,
  REVIEW_STATUS_TONE,
  STATUS_TONE,
  withValue,
} from '../../config/knowledgeRegister'
import { knowledgeBaseFromApi } from '../../config/aiSystems'
import { formatDay } from '../../utils/time'
import OwnerSelect from '../shared/OwnerSelect.vue'
import PartHeading from '../shared/PartHeading.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import ReviewDialog from './ReviewDialog.vue'

// Govern › Data Governance › Knowledge bases: whether the version retrieves
// from knowledge bases and, when it does, the governance record of each, as
// cards or a list; an entry opens in parts — its source, use and risk, dates,
// ownership and reviews. The answer is the section's to save; the entries
// are this register's.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
  answer: { type: String, default: '' },
  answering: { type: Boolean, default: false },
})

defineEmits(['answer'])

// Writable on a draft by a role whose matrix allows edit here.
const mayEdit = useAreaCapability(() => props.project, 'govern.dataGovernance', 'edit')
const editable = computed(() => props.editable && mayEdit.value)

const { CCard, CCardGrid, CEmptyState, CInputDateTime, CPill } = components
const { t, te, locale } = useI18n()
const $toast = inject('$toast', null)
const $SystemAPI = inject('$SystemAPI')
const $ComposeAPI = inject('$ComposeAPI')
const { confirmDelete } = useConfirmDelete()
const { openId, open, replace, close } = useOpenPanel()

const G = 'project.console.dataGovernance.knowledgeBases'
const T = 'project.console.knowledgeRegister'

const tile = hue('violet')
const rowTile = tile.solid

const records = useRecords(toRef(props, 'project'), {
  list: 'projectKnowledgeRegisterList',
  create: 'projectKnowledgeRegisterCreate',
  update: 'projectKnowledgeRegisterUpdate',
  remove: 'projectKnowledgeRegisterDelete',
  idKey: 'projectKnowledgeRegisterID',
  fromApi: knowledgeRegisterFromApi,
  toPayload: knowledgeRegisterPayload,
})
const { items, loading } = records

// The project's modules and Build knowledge bases, for the pickers and the
// names the list shows.
const modules = ref([])
const knowledgeBases = ref([])

const loadModules = async () => {
  const namespaceID = props.project?.config?.namespaceID
  if (!namespaceID) return
  const { set = [] } = await $ComposeAPI.moduleList({ namespaceID, limit: 1000 })
  modules.value = (set || []).map(m => ({ id: String(m.moduleID), name: m.name || m.handle }))
}

const loadKnowledgeBases = async () => {
  const { set = [] } = await $SystemAPI.knowledgeBaseList({
    projectID: props.project.projectID,
    limit: 500,
  })
  knowledgeBases.value = (set || []).map(knowledgeBaseFromApi)
}

onMounted(() =>
  Promise.all([records.load(), loadModules(), loadKnowledgeBases()]).catch(err =>
    $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err),
  ),
)

const moduleOptions = computed(() => modules.value.map(m => ({ value: m.id, label: m.name })))
const knowledgeBaseOptions = computed(() =>
  knowledgeBases.value.map(kb => ({ value: kb.id, label: kb.name })),
)
const languageOptions = computed(() => withValue(KR_LANGUAGES, ...(draft.value?.languages || [])))

// A key's label, or the stored value itself when it is not one of ours.
const label = (group, key) => {
  const path = `${T}.${group}.${key}`
  return key && te(path) ? t(path) : key || '—'
}
const reviewLabel = (group, key) => {
  const path = `${T}.review.${group}.${key}`
  return key && te(path) ? t(path) : key || '—'
}

const choices = (group, keys, value) =>
  withValue(keys, value).map(k => ({ value: k, label: label(group, k) }))

const ownerName = id => props.members.find(m => m.id === id)?.name || ''
const day = iso => formatDay(iso, locale.value)

const moduleNames = e => e.moduleIDs.map(id => modules.value.find(m => m.id === id)?.name || id)

const reviewCount = e => t(`${T}.reviewCount`, { count: e.reviews.length }, e.reviews.length)

// "owner · N modules" under a card.
const footLine = e =>
  [
    ownerName(e.ownerID) || t('project.console.panel.noOwner'),
    t(`${T}.moduleCount`, { count: e.moduleIDs.length }, e.moduleIDs.length),
  ].join(' · ')

const clone = v => JSON.parse(JSON.stringify(v))

// --- list ---------------------------------------------------------------------

const query = ref('')
const filter = ref({ status: '', intendedUse: '' })

const shown = computed(() =>
  items.value
    .filter(e => knowledgeRegisterMatches(e, filter.value, query.value))
    .sort((a, b) => a.name.localeCompare(b.name)),
)

const filters = computed(() =>
  [
    ['status', 'statuses', KR_STATUSES, 'register.allStatuses'],
    ['intendedUse', 'uses', KR_USES, 'knowledgeRegister.allUses'],
  ].map(([key, group, keys, all]) => ({
    key,
    label: t(`${T}.fields.${key}`),
    all: t(`project.console.${all}`),
    options: keys.map(value => ({
      value,
      label: label(group, value),
      count: items.value.filter(e => e[key] === value).length,
    })),
  })),
)

// --- panel --------------------------------------------------------------------

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

const recordSubtitle = computed(() =>
  [label('uses', draft.value.intendedUse), moduleNames(draft.value).join(', ')]
    .filter(Boolean)
    .join(' · '),
)

// What an entry's Save compares: every written field but the stale-data
// guard, and nothing while it has no name.
const snapshot = e => {
  if (!e.name.trim()) return null
  const { updatedAt: _u, ...fields } = knowledgeRegisterPayload(e)
  return JSON.stringify(fields)
}

const saving = usePanelSave({
  draft,
  editable,
  snapshot,
  write: records.save,
  meta: ['id', 'createdAt', 'updatedAt', 'updatedBy'],
  onCreated: saved => replace(saved.id),
  onError: err => $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err),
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

// Binding a Build knowledge base takes its modules as the entry's.
const bindKnowledgeBase = id => {
  const kb = knowledgeBases.value.find(k => k.id === id)
  if (kb) draft.value.moduleIDs = [...kb.moduleIDs]
}

// --- reviews ------------------------------------------------------------------

const reviewDraft = ref(null)
const reviewIndex = ref(null)

const newReview = () => {
  reviewIndex.value = null
  reviewDraft.value = blankReview()
}

const editReview = i => {
  reviewIndex.value = i
  reviewDraft.value = clone(draft.value.reviews[i])
}

const saveReview = r => {
  if (reviewIndex.value === null) draft.value.reviews.push(r)
  else draft.value.reviews.splice(reviewIndex.value, 1, r)
  reviewDraft.value = null
}

// "type · due date or frequency" under a review's title.
const reviewMeta = r =>
  [reviewLabel('types', r.type), r.due ? day(r.due) : reviewLabel('frequencies', r.frequency)]
    .filter(v => v && v !== '—')
    .join(' · ')

const remove = () =>
  confirmDelete({
    message: t(`${T}.deleteConfirm`, { name: draft.value.name || t(`${T}.untitled`) }),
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
