<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="kr-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="kr-counts"
      >
        {{ $t(`${T}.count`, { count: items.length }, items.length) }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${T}.search`)"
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

    <CPanel flush v-if="view === 'list'">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="kr-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t(`${T}.columns.entry`)">
          <template #body="{ data: e }">
            <CEntityLabel
              lift
              size="sm"
              :icon="ownOver(e, KB).icon"
              :hue="ownOver(e, KB).hue"
              :title="e.name || $t(`${T}.untitled`)"
              :subtitle="label('uses', e.intendedUse)"
              :data-test-id="`kr-row-${e.id}`"
            />
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.modules`)">
          <template #body="{ data: e }">
            <span v-if="e.moduleIDs.length" class="flex flex-wrap gap-1.5">
              <ModuleChip v-for="id in e.moduleIDs" :key="id" :module="moduleOf(id)" />
            </span>
            <span v-else class="text-sm text-muted-color">—</span>
          </template>
        </Column>
        <Column :header="$t(`${T}.fields.owner`)">
          <template #body="{ data: e }">
            <CUserAvatar
              v-if="ownerName(e.ownerID)"
              :userID="e.ownerID"
              :name="ownerName(e.ownerID)"
              :hidden="ownerHidden(e.ownerID)"
              class="text-sm text-color"
              with-name
            />
            <span v-else class="text-sm text-color">—</span>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.usedBy`)">
          <template #body="{ data: e }">
            <span class="text-sm text-color whitespace-nowrap">{{ usedByLabel(e) }}</span>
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
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: e }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(e)"
                :label="menuLabel(e)"
                :test-id="`kr-row-menu-${e.id}`"
              />
            </span>
          </template>
        </Column>
        <template #empty>
          <CTableSkeleton v-if="pending" />
          <CEmptyState v-else-if="emptyState" bare :data-test-id="emptyState.id">
            {{ emptyState.text }}
          </CEmptyState>
        </template>
      </DataTable>
    </CPanel>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else-if="pending"
      loading
    />

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="kr-grid"
    >
      <CCard
        v-for="e in paged"
        :key="e.id"
        :items="menuOf(e)"
        :menu-label="menuLabel(e)"
        :menu-test-id="`kr-menu-${e.id}`"
        :title="e.name || $t(`${T}.untitled`)"
        :subtitle="cardSubtitle(e)"
        :icon="ownOver(e, KB).icon"
        :hue="ownOver(e, KB).hue"
        :meta="dateLine(e)"
        clickable
        :data-test-id="`kr-card-${e.id}`"
        @click="open(e.id)"
      >
        <template #aside>
          <StatusPill :tone="STATUS_TONE[e.status]" :data-test-id="`kr-card-status-${e.id}`">
            {{ label('statuses', e.status) }}
          </StatusPill>
        </template>
        {{ holds(e) }}
        <template #chips>
          <CPill variant="outline" tone="plain" icon="pi pi-user">
            {{ ownerName(e.ownerID) || $t('project.console.panel.noOwner') }}
          </CPill>
          <CPill
            variant="outline"
            :tone="systemsOf(e).length ? AI_SYSTEM.hue : 'plain'"
            :icon="AI_SYSTEM.icon"
            :data-test-id="`kr-card-used-${e.id}`"
          >
            {{ usedByLabel(e) }}
          </CPill>
          <CPill
            variant="outline"
            :tone="e.reviews.length ? 'info' : 'attention'"
            icon="pi pi-calendar"
          >
            {{ e.reviews.length ? reviewCount(e) : $t(`${T}.noReviewScheduled`) }}
          </CPill>
          <CPill v-if="e.thirdParty === 'yes'" variant="outline" tone="plain" icon="pi pi-link">
            {{ thirdPartyLabel(e) }}
          </CPill>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="kr" />
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="kr-panel">
    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectKnowledgeRegister')"
      :conflict="saving.conflict.value"
      :busy="saveStatus === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
    <PanelHeader
      :title="draft.name || $t(`${T}.untitled`)"
      :subtitle="recordSubtitle"
      :icon="ownOver(draft, KB).icon"
      :tint="ownOver(draft, KB).hue"
      :back-label="$t(`${T}.back`)"
      :delete-label="$t(`${T}.delete`)"
      :editable="itemEditable"
      :deletable="!!draft.id && itemDeletable"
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

    <ReadOnlyNotice
      v-if="editable && draft.id && !itemEditable"
      class="mt-3"
      data-test-id="item-read-only"
    >
      {{
        $t(`project.console.panel.readOnlyItem.knowledgeEntry${itemDeletable ? '' : 'NoDelete'}`)
      }}
    </ReadOnlyNotice>

    <PanelBody class="flex flex-col gap-4">
      <CPanel
        :title="$t(`${T}.cards.entry.title`)"
        :description="$t(`${T}.cards.entry.text`)"
        data-test-id="kr-entry"
      >
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <CFormGroup input-id="kr-name" :label="$t(`${T}.fields.name`)" class="md:col-span-2">
            <InputText
              id="kr-name"
              v-model="draft.name"
              :placeholder="$t(`${T}.placeholders.name`)"
              :disabled="!itemEditable"
              data-test-id="kr-name"
            />
          </CFormGroup>
          <ItemTileInput
            :icon="draft.icon"
            :color="draft.color"
            :disabled="!itemEditable"
            test-id="kr"
            class="md:col-span-2 xl:col-span-3"
            @update:icon="draft.icon = $event || ''"
            @update:color="draft.color = $event || ''"
          />
          <CFormGroup input-id="kr-status" :label="$t(`${T}.fields.status`)">
            <CInputSelect
              v-model="draft.status"
              input-id="kr-status"
              :options="choices('statuses', KR_STATUSES, draft.status)"
              option-label="label"
              option-value="value"
              :disabled="!itemEditable"
              data-test-id="kr-status-select"
            />
          </CFormGroup>
          <CFormGroup
            input-id="kr-knowledge-base"
            :label="$t(`${T}.fields.knowledgeBase`)"
            :description="$t(`${T}.fields.knowledgeBaseHint`)"
          >
            <CInputSelect
              v-model="draft.knowledgeBaseID"
              input-id="kr-knowledge-base"
              :options="knowledgeBaseOptions"
              option-label="label"
              option-value="value"
              show-clear
              :placeholder="$t(`${T}.placeholders.knowledgeBase`)"
              :disabled="!itemEditable"
              data-test-id="kr-knowledge-base"
              @update:model-value="bindKnowledgeBase"
            />
          </CFormGroup>
          <CFormGroup
            input-id="kr-modules"
            :label="$t(`${T}.fields.modules`)"
            class="md:col-span-2"
          >
            <CInputSelect
              v-model="draft.moduleIDs"
              multiple
              input-id="kr-modules"
              :options="moduleOptions"
              option-label="label"
              option-value="value"
              option-look="chip"
              :hide-search="false"
              :placeholder="$t(`${T}.placeholders.modules`)"
              :disabled="!itemEditable"
              data-test-id="kr-modules"
            />
          </CFormGroup>
        </div>
      </CPanel>

      <CPanel
        :title="$t(`${T}.cards.use.title`)"
        :description="$t(`${T}.cards.use.text`)"
        data-test-id="kr-use"
      >
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <CFormGroup input-id="kr-doc-types" :label="$t(`${T}.fields.docTypes`)">
            <InputText
              id="kr-doc-types"
              v-model="draft.docTypes"
              :placeholder="$t(`${T}.placeholders.docTypes`)"
              :disabled="!itemEditable"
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
              :disabled="!itemEditable"
              data-test-id="kr-provenance"
            />
          </CFormGroup>
          <CFormGroup input-id="kr-use" :label="$t(`${T}.fields.intendedUse`)">
            <CInputSelect
              v-model="draft.intendedUse"
              input-id="kr-use"
              :options="choices('uses', KR_USES, draft.intendedUse)"
              option-label="label"
              option-value="value"
              :disabled="!itemEditable"
              data-test-id="kr-use-select"
            />
          </CFormGroup>
          <CInputChoices
            v-model="draft.thirdParty"
            buttons
            input-id="kr-third-party"
            :label="$t(`${T}.fields.thirdParty`)"
            :options="thirdPartyAnswers"
            :disabled="!itemEditable"
          />
          <CFormGroup
            v-if="draft.thirdParty === 'yes'"
            input-id="kr-category"
            :label="$t(`${T}.fields.thirdPartyCategory`)"
          >
            <CInputSelect
              v-model="draft.thirdPartyCategory"
              input-id="kr-category"
              :options="choices('categories', KR_CATEGORIES, draft.thirdPartyCategory)"
              option-label="label"
              option-value="value"
              :placeholder="$t(`${T}.placeholders.thirdPartyCategory`)"
              :disabled="!itemEditable"
              data-test-id="kr-category"
            />
          </CFormGroup>
        </div>
      </CPanel>

      <CPanel
        :title="$t(`${T}.cards.dates.title`)"
        :description="$t(`${T}.cards.dates.text`)"
        data-test-id="kr-dates"
      >
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <CFormGroup :label="$t(`${T}.fields.createdOn`)">
            <CInputDateTime
              v-model="draft.createdOn"
              show-time
              :disabled="!itemEditable"
              data-test-id="kr-created-on"
            />
          </CFormGroup>
          <CFormGroup :label="$t(`${T}.fields.updatedOn`)">
            <CInputDateTime
              v-model="draft.updatedOn"
              show-time
              :disabled="!itemEditable"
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
                  :disabled="!itemEditable"
                />
                <Button
                  v-if="itemEditable"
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
                v-if="itemEditable"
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
      </CPanel>

      <CPanel
        :title="$t(`${T}.cards.ownership.title`)"
        :description="$t(`${T}.cards.ownership.text`)"
        data-test-id="kr-ownership"
      >
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <CFormGroup input-id="kr-country" :label="$t(`${T}.fields.country`)">
            <CInputSelect
              v-model="draft.country"
              input-id="kr-country"
              :options="withValue(KR_COUNTRIES, draft.country)"
              editable
              show-clear
              :placeholder="$t(`${T}.placeholders.country`)"
              :disabled="!itemEditable"
              data-test-id="kr-country"
            />
          </CFormGroup>
          <CFormGroup input-id="kr-unit" :label="$t(`${T}.fields.businessUnit`)">
            <InputText
              id="kr-unit"
              v-model="draft.businessUnit"
              :placeholder="$t(`${T}.placeholders.businessUnit`)"
              :disabled="!itemEditable"
              data-test-id="kr-unit"
            />
          </CFormGroup>
          <CFormGroup input-id="kr-owner" :label="$t(`${T}.fields.owner`)">
            <CInputUser
              :placeholder="$t('project.console.panel.noOwner')"
              v-model="draft.ownerID"
              input-id="kr-owner"
              :users="members.map(m => m.id)"
              :disabled="!itemEditable"
              data-test-id="kr-owner"
            />
          </CFormGroup>
          <CFormGroup input-id="kr-legal" :label="$t(`${T}.fields.legalDomain`)">
            <InputText
              id="kr-legal"
              v-model="draft.legalDomain"
              :placeholder="$t(`${T}.placeholders.legalDomain`)"
              :disabled="!itemEditable"
              data-test-id="kr-legal"
            />
          </CFormGroup>
          <CFormGroup input-id="kr-languages" :label="$t(`${T}.fields.languages`)">
            <CInputSelect
              v-model="draft.languages"
              multiple
              input-id="kr-languages"
              :options="languageOptions"
              :placeholder="$t(`${T}.placeholders.languages`)"
              :disabled="!itemEditable"
              data-test-id="kr-languages"
            />
          </CFormGroup>
        </div>
      </CPanel>

      <CPanel
        :title="$t(`${T}.cards.usedBy.title`)"
        :description="$t(`${T}.cards.usedBy.text`)"
        data-test-id="kr-used-by"
      >
        <ul v-if="draftSystems.length" class="flex flex-col gap-2">
          <li v-for="sys in draftSystems" :key="sys.id">
            <RouterLink
              :to="systemLink(sys)"
              class="group flex items-center gap-3 rounded-lg border border-surface px-3 py-2.5 text-color no-underline transition-colors hover:bg-emphasis"
              :data-test-id="`kr-used-by-${sys.id}`"
            >
              <CEntityLabel
                lift
                size="sm"
                class="flex-1"
                :icon="AI_SYSTEM.icon"
                :hue="AI_SYSTEM.hue"
                :title="sys.name || $t('project.console.aiSystems.untitled')"
              />
              <i class="pi pi-chevron-right text-xs text-muted-color" />
            </RouterLink>
          </li>
        </ul>
        <p v-else class="m-0 text-sm text-muted-color" data-test-id="kr-used-by-none">
          {{
            readsAiSystems
              ? $t(`${T}.${draft.moduleIDs.length ? 'usedByNone' : 'usedByNoModule'}`)
              : $t('project.console.restricted.inline')
          }}
        </p>
      </CPanel>

      <CPanel
        :title="$t(`${T}.cards.reviews.title`)"
        :description="$t(`${T}.cards.reviews.text`)"
        data-test-id="kr-reviews"
      >
        <template #actions>
          <CPill variant="outline" tone="blue">{{ reviewCount(draft) }}</CPill>
        </template>
        <CFormGroup input-id="kr-notes" :label="$t(`${T}.fields.notes`)">
          <MarkdownTextarea
            id="kr-notes"
            v-model="draft.notes"
            rows="2"
            auto-resize
            :placeholder="$t(`${T}.placeholders.notes`)"
            :disabled="!itemEditable"
            data-test-id="kr-notes"
          />
        </CFormGroup>
        <ul v-if="draft.reviews.length" class="flex flex-col gap-2">
          <li
            v-for="(r, i) in draft.reviews"
            :key="r.id"
            class="flex items-center gap-3 rounded-lg border border-surface px-3 py-2.5 transition-colors hover:bg-emphasis"
            :data-test-id="`kr-review-${i}`"
          >
            <div class="flex-1 min-w-0">
              <div class="text-item-title">
                {{ r.title }}
              </div>
              <div class="text-xs text-muted-color">{{ reviewMeta(r) }}</div>
            </div>
            <StatusPill :tone="REVIEW_STATUS_TONE[r.status] || 'draft'">
              {{ reviewLabel('statuses', r.status) }}
            </StatusPill>
            <template v-if="itemEditable">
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
          v-if="itemEditable"
          type="button"
          class="flex items-center gap-2 h-9 px-3 rounded-lg border border-dashed border-surface text-sm font-semibold text-muted-color hover:text-color hover:bg-emphasis transition-colors self-start"
          data-test-id="kr-new-review"
          @click="newReview"
        >
          <i class="pi pi-plus text-xs" />
          {{ $t(`${T}.review.new`) }}
        </button>
      </CPanel>
    </PanelBody>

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
import ItemTileInput from '@/components/ItemTileInput.vue'
import { ownOver } from '@/utils/itemNav'
import { listedName, personName } from '../../config/people'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import {
  components,
  moduleTile,
  resourceKind,
  useConfirmDelete,
  usePresence,
  useHeldLoading,
  useClientPages,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useAreaCapability, useSectionRead } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { usePanelSave } from '../../composables/usePanelSave'
import { useProjectModules } from '../../composables/useProjectModules'
import { useRecords } from '../../composables/useRecords'
import { useItemMenu } from '../../composables/useItemMenu'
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
import { aiSystemFromApi, knowledgeBaseFromApi, systemsUsingModules } from '../../config/aiSystems'
import { REGISTER_SECTIONS } from '../../config/projectRoles'
import { formatDay } from '../../utils/time'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import StatusPill from '../StatusPill.vue'
import ModuleChip from '../shared/ModuleChip.vue'
import PanelBody from '../shared/PanelBody.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import ReviewDialog from './ReviewDialog.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { listAll } from '@/utils/listAll'

// Govern › Knowledge Bases: the governance record of every knowledge base
// the version retrieves from, as cards or a list, searched and filtered by
// status; an entry opens in parts — the knowledge base, its source and use,
// dates, ownership, the AI systems built on its modules, and notes and
// reviews.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

// Writable on a draft by a role whose matrix allows edit here.
const mayEdit = useAreaCapability(() => props.project, 'govern.knowledgeBases', 'edit')
// The AI systems built on an entry's modules, hidden when the viewer's
// project roles do not read them.
const readsAiSystems = useSectionRead(() => props.project, REGISTER_SECTIONS.aiSystems)
const editable = computed(() => props.editable && mayEdit.value)

// The open item changes, and goes, only as far as the server lets the person:
// its own canUpdate and canDelete; a new one is the register's to create.
const itemEditable = computed(() => editable.value && (!original.value || original.value.canUpdate))
const itemDeletable = computed(() => editable.value && !!original.value?.canDelete)

const {
  CCard,
  CCardGrid,
  CItemMenu,
  CEmptyState,
  CEntityLabel,
  CInputChoices,
  CInputDateTime,
  CInputSelect,
  CInputUser,
  CPanel,
  CPill,
  CSaveConflictDialog,
  CTableSkeleton,
  CUserAvatar,
} = components
const { t, te, locale } = useI18n()
const route = useRoute()
const $toast = inject('$toast', null)
const $SystemAPI = inject('$SystemAPI')
const { confirmDelete } = useConfirmDelete()
const { openId, open, replace, close } = useOpenPanel()

const T = 'project.console.knowledgeRegister'

// The yes/no answers to the third-party connection question.
const thirdPartyAnswers = computed(() =>
  KR_ANSWERS.map(key => ({
    value: key,
    label: t(`project.console.yesNo.${key}`),
    testId: `kr-third-party-${key}`,
  })),
)

const KB = resourceKind('system:knowledge-base')
const AI_SYSTEM = resourceKind('system:project-ai-system')

const project = toRef(props, 'project')
const records = useRecords(project, {
  list: 'projectKnowledgeRegisterList',
  create: 'projectKnowledgeRegisterCreate',
  update: 'projectKnowledgeRegisterUpdate',
  remove: 'projectKnowledgeRegisterDelete',
  idKey: 'projectKnowledgeRegisterID',
  fromApi: knowledgeRegisterFromApi,
  toPayload: knowledgeRegisterPayload,
})
const { items, loading, failed } = records
const pending = useHeldLoading(loading)
const { modules, load: loadModules, moduleOf } = useProjectModules(project)

// The project's Build knowledge bases, for the picker, and its AI systems,
// for the ones each entry's modules reach.
const knowledgeBases = ref([])
const systems = ref([])

const loadKnowledgeBases = async () => {
  const { set = [] } = await listAll($SystemAPI, 'knowledgeBaseList', {
    projectID: props.project.projectID,
    limit: 500,
  })
  knowledgeBases.value = (set || []).map(knowledgeBaseFromApi)
}

const loadSystems = async () => {
  const { set = [] } = await listAll($SystemAPI, 'projectAiSystemList', {
    projectID: props.project.projectID,
    limit: 500,
  })
  systems.value = (set || []).map(aiSystemFromApi)
}

onMounted(() =>
  Promise.all([records.load(), loadModules(), loadKnowledgeBases(), loadSystems()]).catch(err =>
    $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err),
  ),
)

const moduleOptions = computed(() =>
  modules.value.map(m => ({ value: m.id, label: m.name, ...moduleTile(m) })),
)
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

const ownerOf = id => props.members.find(m => m.id === id)
// The owner as listed: a member's name, "Someone you cannot see" for one the
// reader cannot read, empty for anyone else.
const ownerName = id =>
  ownerOf(id) ? listedName(id, ownerOf, t('project.console.people.hidden')) : ''
const ownerHidden = id => !!ownerOf(id) && !personName(id, ownerOf)
const day = iso => formatDay(iso, locale.value)

const moduleNames = e => e.moduleIDs.map(id => moduleOf(id).name)

const reviewCount = e => t(`${T}.reviewCount`, { count: e.reviews.length }, e.reviews.length)

const systemsOf = e => systemsUsingModules(systems.value, e.moduleIDs)
const usedByLabel = e => {
  if (!readsAiSystems.value) return t('project.console.restricted.inline')
  const n = systemsOf(e).length
  return n ? t(`${T}.usedBy`, { count: n }, n) : t(`${T}.notUsed`)
}

// "modules · use" under a card's title.
const cardSubtitle = e =>
  [moduleNames(e).join(', ') || t(`${T}.noModules`), label('uses', e.intendedUse)].join(' · ')

// "Holds <document types>, from <provenance>" on a card.
const holds = e => {
  const parts = [
    e.docTypes.trim() ? t(`${T}.holds`, { types: e.docTypes.trim() }) : '',
    e.provenance.trim() ? t(`${T}.from`, { source: e.provenance.trim() }) : '',
  ].filter(Boolean)
  return parts.length ? parts.join(', ') : t(`${T}.nothingRecorded`)
}

const thirdPartyLabel = e =>
  t(`${T}.thirdPartyChip`, {
    category: e.thirdPartyCategory ? label('categories', e.thirdPartyCategory) : '—',
  })

// "Updated <day>", else "Created <day>", under a card.
const dateLine = e =>
  e.updatedOn
    ? t(`${T}.updatedOn`, { day: day(e.updatedOn) })
    : e.createdOn
      ? t(`${T}.createdOn`, { day: day(e.createdOn) })
      : t(`${T}.noDates`)

const clone = v => JSON.parse(JSON.stringify(v))

// --- list ---------------------------------------------------------------------

const query = ref('')
const filter = ref({ status: '' })

const shown = computed(() =>
  items.value
    .filter(e => knowledgeRegisterMatches(e, filter.value, query.value))
    .sort((a, b) => a.name.localeCompare(b.name)),
)

const pages = useClientPages(shown, { resetOn: () => [query.value, filter.value] })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (failed.value) return { id: 'kr-failed', text: t('project.console.panel.loadFailed') }
  if (!shown.value.length)
    return {
      id: 'kr-empty',
      text: items.value.length
        ? t('project.console.register.none')
        : t(`${T}.${editable.value ? 'empty' : 'emptyReadOnly'}`),
    }
  return null
})

// Status, each option with its count over the whole register.
const filters = computed(() => [
  {
    key: 'status',
    quick: true,
    label: t(`${T}.fields.status`),
    all: t('project.console.register.allStatuses'),
    options: KR_STATUSES.map(value => ({
      value,
      label: label('statuses', value),
      count: items.value.filter(e => e.status === value).length,
    })),
  },
])

// --- panel --------------------------------------------------------------------

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

const draftSystems = computed(() => (draft.value ? systemsOf(draft.value) : []))

const systemLink = sys => ({
  name: 'project.stage',
  params: { ...route.params, stage: 'govern', section: 'aiSystems' },
  query: { panel: sys.id },
})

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

// The stored item again: for the conflict dialog's Reload and the shell's
// live-change strip.
async function reloadOpen() {
  await records.load()
  draft.value = original.value ? clone(original.value) : null
  saving.reset()
}

// Who else has the open item open, for the topbar pill.
usePresence(
  () => (draft.value?.id ? [`corteza::system:project-knowledge-register/${draft.value.id}`] : []),
  { reload: reloadOpen },
)

const saving = usePanelSave({
  draft,
  editable: itemEditable,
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

// A knowledge base's ⋮: Permissions, then Delete on an editable version.
const itemMenu = useItemMenu()
const nameOf = e => e.name || t(`${T}.untitled`)
const menuLabel = e => itemMenu.label(nameOf(e))
const menuOf = itemMenu.recordsMenu(records, {
  type: 'corteza::system:project-knowledge-register',
  nameOf,
  editable,
  message: name => t(`${T}.deleteConfirm`, { name }),
})
</script>
