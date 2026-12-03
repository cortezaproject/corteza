<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="sdr-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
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

    <CPanel flush v-if="view === 'list'">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="sdr-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t('project.console.sensitiveData.columns.entry')">
          <template #body="{ data: e }">
            <CEntityLabel
              lift
              size="sm"
              :icon="ownOver(e, { icon: categoryIcon(e.category), hue: ROW_HUE }).icon"
              :hue="ownOver(e, { icon: categoryIcon(e.category), hue: ROW_HUE }).hue"
              :title="e.name || $t('project.console.sensitiveData.untitled')"
              :subtitle="label('categories', e.category)"
              :data-test-id="`sdr-row-${e.id}`"
            />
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
                :hidden="ownerHidden(e.ownerID)"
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
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: e }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(e)"
                :label="menuLabel(e)"
                :test-id="`sdr-row-menu-${e.id}`"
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
      data-test-id="sdr-grid"
    >
      <CCard
        v-for="e in paged"
        :key="e.id"
        :items="menuOf(e)"
        :menu-label="menuLabel(e)"
        :menu-test-id="`sdr-menu-${e.id}`"
        :title="e.name || $t('project.console.sensitiveData.untitled')"
        :subtitle="label('categories', e.category)"
        :icon="ownOver(e, { icon: categoryIcon(e.category), hue: 'teal' }).icon"
        :hue="ownOver(e, { icon: categoryIcon(e.category), hue: 'teal' }).hue"
        :meta="footLine(e)"
        clickable
        :data-test-id="`sdr-card-${e.id}`"
        @click="open(e.id)"
      >
        <template #aside>
          <StatusPill :tone="STATUS_TONE[e.status]" data-test-id="sdr-card-status">
            {{ label('statuses', e.status) }}
          </StatusPill>
        </template>
        <MarkdownText v-if="e.description" :source="e.description" />
        <template v-else>{{ $t('project.console.sensitiveData.noDescription') }}</template>
        <template #chips>
          <StatusPill v-if="e.level" :tone="LEVEL_TONE[e.level]" data-test-id="sdr-card-level">
            {{ label('levels', e.level) }}
          </StatusPill>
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
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="sdr" />
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="sdr-panel">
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
      :icon="ownOver(draft, { icon: categoryIcon(draft.category), hue: 'teal' }).icon"
      :tint="ownOver(draft, { icon: categoryIcon(draft.category), hue: 'teal' }).hue"
      :back-label="$t('project.console.sensitiveData.back')"
      :delete-label="$t('project.console.sensitiveData.delete')"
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

    <ReadOnlyNotice
      v-if="editable && draft.id && !itemEditable"
      class="mt-3"
      data-test-id="item-read-only"
    >
      {{ $t(`project.console.panel.readOnlyItem.sensitiveData${itemDeletable ? '' : 'NoDelete'}`) }}
    </ReadOnlyNotice>

    <PanelBody class="flex flex-col gap-4">
      <CPanel
        :title="$t('project.console.sensitiveData.cards.entry.title')"
        :description="$t('project.console.sensitiveData.cards.entry.text')"
      >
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
              :disabled="!itemEditable"
              data-test-id="sdr-name"
            />
          </CFormGroup>
          <ItemTileInput
            :icon="draft.icon"
            :color="draft.color"
            :disabled="!itemEditable"
            test-id="sdr"
            @update:icon="draft.icon = $event || ''"
            @update:color="draft.color = $event || ''"
          />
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
              :disabled="!itemEditable"
              data-test-id="sdr-description"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-category"
            :label="$t('project.console.sensitiveData.fields.category')"
          >
            <CInputSelect
              v-model="draft.category"
              input-id="sdr-category"
              :options="choices('categories', SD_CATEGORIES, draft.category, categoryIcon)"
              option-value="value"
              option-look="tile"
              :option-hue="() => ROW_HUE"
              :show-clear="false"
              :disabled="!itemEditable"
              data-test-id="sdr-category"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-level"
            :label="$t('project.console.sensitiveData.fields.level')"
          >
            <CInputSelect
              v-model="draft.level"
              input-id="sdr-level"
              :options="choices('levels', SD_LEVELS, draft.level)"
              option-label="label"
              option-value="value"
              :disabled="!itemEditable"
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
              :disabled="!itemEditable"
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
              :disabled="!itemEditable"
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
              :disabled="!itemEditable"
              data-test-id="sdr-purpose"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-owner"
            :label="$t('project.console.sensitiveData.fields.owner')"
          >
            <CInputUser
              :placeholder="$t('project.console.panel.noOwner')"
              v-model="draft.ownerID"
              input-id="sdr-owner"
              :users="members.map(m => m.id)"
              :disabled="!itemEditable"
              data-test-id="sdr-owner"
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
                v-if="itemEditable"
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
      </CPanel>

      <CPanel
        :title="$t('project.console.sensitiveData.cards.locations.title')"
        :description="$t('project.console.sensitiveData.cards.locations.text')"
      >
        <template #actions>
          <CPill variant="outline" tone="blue">{{ locationCount(draft) }}</CPill>
        </template>
        <div
          v-for="(loc, i) in draft.locations"
          :key="loc.id"
          class="rounded-lg border border-surface bg-emphasis p-3 flex flex-col gap-3"
          :data-test-id="`sdr-location-${i}`"
        >
          <div class="flex items-center gap-2">
            <CEntityLabel
              size="sm"
              tile="soft"
              :hue="kindLook(loc.kind).hue"
              :icon="kindLook(loc.kind).icon"
              class="flex-1"
            >
              <template #title>
                {{ label('locationKinds', loc.kind) }}
                <template v-if="loc.place">· {{ loc.place }}</template>
              </template>
            </CEntityLabel>
            <span class="font-mono text-xs text-muted-color">{{ loc.id }}</span>
            <Button
              v-if="itemEditable"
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
              <CInputSelect
                v-model="loc.kind"
                :options="choices('locationKinds', LOCATION_KIND_KEYS, loc.kind, kindIcon)"
                option-value="value"
                option-look="tile"
                :option-hue="() => 'blue'"
                :show-clear="false"
                :disabled="!itemEditable"
                :data-test-id="`sdr-location-${i}-kind`"
              />
            </CFormGroup>
            <template v-if="isFieldKind(loc.kind)">
              <CFormGroup :label="$t('project.console.sensitiveData.location.module')">
                <CInputSelect
                  :model-value="loc.moduleID || null"
                  :options="moduleOptions"
                  option-label="label"
                  option-value="value"
                  :hide-search="false"
                  :placeholder="
                    loc.place || $t('project.console.sensitiveData.location.pickModule')
                  "
                  :disabled="!itemEditable"
                  :data-test-id="`sdr-location-${i}-module`"
                  @update:model-value="pickModule(loc, $event)"
                />
              </CFormGroup>
              <CFormGroup :label="$t('project.console.sensitiveData.location.moduleField')">
                <CInputSelect
                  v-model="loc.field"
                  :options="fieldOptions(loc)"
                  option-label="label"
                  option-value="value"
                  :hide-search="false"
                  :placeholder="
                    loc.moduleID
                      ? $t('project.console.sensitiveData.location.pickField')
                      : loc.field
                  "
                  :disabled="!itemEditable || !loc.moduleID"
                  :data-test-id="`sdr-location-${i}-module-field`"
                />
              </CFormGroup>
            </template>
            <CFormGroup v-else :label="$t('project.console.sensitiveData.location.place')">
              <InputText
                v-model="loc.place"
                :placeholder="$t('project.console.sensitiveData.location.placePlaceholder')"
                :disabled="!itemEditable"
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
                :disabled="!itemEditable"
                :data-test-id="`sdr-location-${i}-field`"
              />
            </CFormGroup>
            <CFormGroup :label="$t('project.console.sensitiveData.location.region')">
              <CInputSelect
                v-model="loc.region"
                :options="withValue(REGIONS, loc.region)"
                editable
                :disabled="!itemEditable"
                :data-test-id="`sdr-location-${i}-region`"
              />
            </CFormGroup>
            <CFormGroup :label="$t('project.console.sensitiveData.location.persistence')">
              <CInputSelect
                v-model="loc.persistence"
                :options="choices('persistence', PERSISTENCE, loc.persistence)"
                option-label="label"
                option-value="value"
                :disabled="!itemEditable"
                :data-test-id="`sdr-location-${i}-persistence`"
              />
            </CFormGroup>
          </div>
        </div>
        <div v-if="!draft.locations.length" class="text-sm text-muted-color">
          {{ $t('project.console.sensitiveData.noLocations') }}
        </div>
        <button
          v-if="itemEditable"
          type="button"
          class="flex items-center gap-2 h-9 px-3 rounded-lg border border-dashed border-surface text-sm font-semibold text-muted-color hover:text-color hover:bg-emphasis transition-colors"
          data-test-id="sdr-add-location"
          @click="addLocation"
        >
          <i class="pi pi-plus text-xs" />
          {{ $t('project.console.sensitiveData.addLocation') }}
        </button>
      </CPanel>

      <CPanel
        :title="$t('project.console.sensitiveData.cards.handling.title')"
        :description="$t('project.console.sensitiveData.cards.handling.text')"
      >
        <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          <CFormGroup
            v-for="group in TAG_GROUPS"
            :key="group"
            :label="$t(`project.console.sensitiveData.fields.${group}`)"
          >
            <CInputTags
              v-model="draft[group]"
              :placeholder="$t(`project.console.sensitiveData.placeholders.${group}`)"
              :disabled="!itemEditable"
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
              :disabled="!itemEditable"
              data-test-id="sdr-retention"
            />
          </CFormGroup>
          <CFormGroup
            input-id="sdr-deletion"
            :label="$t('project.console.sensitiveData.fields.deletion')"
          >
            <CInputSelect
              v-model="draft.deletion"
              input-id="sdr-deletion"
              :options="choices('deletion', DELETION, draft.deletion)"
              option-label="label"
              option-value="value"
              :placeholder="$t('project.console.sensitiveData.placeholders.deletion')"
              :disabled="!itemEditable"
              data-test-id="sdr-deletion"
            />
          </CFormGroup>
        </div>
      </CPanel>
    </PanelBody>
  </div>

  <PanelMissing
    v-else-if="!loading"
    :back-label="$t('project.console.sensitiveData.back')"
    @back="close"
  />
</template>

<script setup>
import ItemTileInput from '@/components/ItemTileInput.vue'
import { ownOver } from '@/utils/itemNav'
import { listedName, personName } from '../../config/people'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import {
  components,
  resourceKind,
  useConfirmDelete,
  usePresence,
  useHeldLoading,
  useClientPages,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { usePanelSave } from '../../composables/usePanelSave'
import { useProjectModules } from '../../composables/useProjectModules'
import { useRecords } from '../../composables/useRecords'
import { useItemMenu } from '../../composables/useItemMenu'
import {
  blankEntry,
  blankLocation,
  categoryIcon,
  DELETION,
  LEVEL_TONE,
  LOCATION_KINDS,
  locationKindLook,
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
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import ExplainerSteps from '../shared/ExplainerSteps.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import SectionLead from '../shared/SectionLead.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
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
  CInputSelect,
  CInputTags,
  CInputUser,
  CPanel,
  CPill,
  CSaveConflictDialog,
  CTableSkeleton,
  CUserAvatar,
} = components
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

const ROW_HUE = resourceKind('system:project-sensitive-data').hue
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
const { items, loading, failed } = records
const pending = useHeldLoading(loading)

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

const kindLook = kind => locationKindLook(kind, k => label('locationKinds', k))
const kindIcon = kind => kindLook(kind).icon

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

const ownerOf = id => props.members.find(m => m.id === id)
// The owner as listed: a member's name, "Someone you cannot see" for one the
// reader cannot read, empty for anyone else.
const ownerName = id =>
  ownerOf(id) ? listedName(id, ownerOf, t('project.console.people.hidden')) : ''
const ownerHidden = id => !!ownerOf(id) && !personName(id, ownerOf)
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

const pages = useClientPages(shown, { resetOn: () => [query.value, filter.value] })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (failed.value) return { id: 'sdr-failed', text: t('project.console.panel.loadFailed') }
  if (!shown.value.length)
    return {
      id: 'sdr-empty',
      text: items.value.length
        ? t('project.console.register.none')
        : t(`project.console.sensitiveData.${editable.value ? 'empty' : 'emptyReadOnly'}`),
    }
  return null
})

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
    quick: key === 'status',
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
usePresence(
  () => (draft.value?.id ? [`corteza::system:project-sensitive-data/${draft.value.id}`] : []),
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

// A sensitive data entry's ⋮: Permissions, then Delete on an editable version.
const itemMenu = useItemMenu()
const nameOf = e => e.name || t('project.console.sensitiveData.untitled')
const menuLabel = e => itemMenu.label(nameOf(e))
const menuOf = itemMenu.recordsMenu(records, {
  type: 'corteza::system:project-sensitive-data',
  nameOf,
  editable,
  message: name => t('project.console.sensitiveData.deleteConfirm', { name }),
})
</script>
