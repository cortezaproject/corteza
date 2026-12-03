<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="policy-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="policy-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-model:query="query"
      :search-placeholder="$t('project.console.policies.search')"
      test-id="policy"
    >
      <template #actions>
        <Button
          v-if="editable"
          :label="$t('project.console.policies.new')"
          icon="pi pi-plus"
          size="small"
          data-test-id="policy-new"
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
        data-test-id="policy-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t('project.console.policies.columns.policy')">
          <template #body="{ data: p }">
            <CEntityLabel
              lift
              size="sm"
              :icon="policyTile(p).icon"
              :hue="policyTile(p).hue"
              :title="p.title || $t('project.console.policies.untitled')"
              :subtitle="categoryLine(p)"
              :data-test-id="`policy-row-${p.id}`"
            />
          </template>
        </Column>
        <Column :header="$t('project.console.policies.columns.updated')">
          <template #body="{ data: p }">
            <span class="text-xs text-muted-color">{{ updatedLine(p) }}</span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: p }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(p)"
                :label="menuLabel(p)"
                :test-id="`policy-row-menu-${p.id}`"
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
      v-else-if="pending"
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      loading
    />

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="policy-grid"
    >
      <CCard
        v-for="p in paged"
        :key="p.id"
        :items="menuOf(p)"
        :menu-label="menuLabel(p)"
        :menu-test-id="`policy-menu-${p.id}`"
        :title="p.title || $t('project.console.policies.untitled')"
        :subtitle="categoryLine(p)"
        :icon="policyTile(p).icon"
        :hue="policyTile(p).hue"
        :meta="updatedLine(p)"
        clickable
        :data-test-id="`policy-card-${p.id}`"
        @click="open(p.id)"
      >
        <MarkdownText
          v-if="p.kind !== 'pdf' && p.body"
          excerpt
          :source="p.body"
          :data-test-id="`policy-excerpt-${p.id}`"
        />
        <template v-else>{{ excerpt(p) }}</template>
        <template v-if="p.kind === 'pdf'" #chips>
          <CTypeChip
            :icon="PDF_ICON"
            :label="$t('project.console.policies.formats.pdf')"
            :data-test-id="`policy-format-${p.id}`"
          />
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="policy" />
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="policy-panel">
    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectPolicy')"
      :conflict="saving.conflict.value"
      :busy="saveStatus === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
    <PanelHeader
      :title="draft.title || $t('project.console.policies.untitled')"
      :subtitle="categoryLine(draft)"
      :icon="policyTile(draft).icon"
      :tint="policyTile(draft).hue"
      :back-label="$t('project.console.policies.back')"
      :delete-label="$t('project.console.policies.delete')"
      :deletable="!!draft.id && itemDeletable"
      :editable="itemEditable"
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
          :disabled="!draft.title.trim()"
          data-test-id="policy-save-version"
          @click="openVersion"
        />
      </template>
    </PanelHeader>

    <ReadOnlyNotice
      v-if="editable && draft.id && !itemEditable"
      class="mt-3"
      data-test-id="item-read-only"
    >
      {{ $t(`project.console.panel.readOnlyItem.policy${itemDeletable ? '' : 'NoDelete'}`) }}
    </ReadOnlyNotice>

    <PanelBody>
      <div class="flex flex-col gap-4">
        <CPanel>
          <div class="grid gap-4 md:grid-cols-2">
            <CFormGroup
              input-id="policy-title"
              :label="$t('project.console.policies.fields.title')"
            >
              <InputText
                id="policy-title"
                v-model="draft.title"
                :placeholder="$t('project.console.policies.titlePlaceholder')"
                :disabled="!itemEditable"
                data-test-id="policy-title"
              />
            </CFormGroup>
            <ItemTileInput
              :icon="draft.icon"
              :color="draft.color"
              :disabled="!itemEditable"
              test-id="policy"
              @update:icon="draft.icon = $event || ''"
              @update:color="draft.color = $event || ''"
            />
            <CFormGroup
              input-id="policy-category"
              :label="$t('project.console.policies.fields.category')"
            >
              <CInputSelect
                v-model="draft.category"
                input-id="policy-category"
                :options="categoryChoices"
                option-label="label"
                option-value="value"
                :disabled="!itemEditable"
                data-test-id="policy-category-select"
              />
            </CFormGroup>
            <CFormGroup
              input-id="policy-owner"
              :label="$t('project.console.policies.fields.owner')"
            >
              <CInputUser
                :placeholder="$t('project.console.panel.noOwner')"
                v-model="draft.ownerID"
                input-id="policy-owner"
                :users="members.map(m => m.id)"
                :disabled="!itemEditable"
                data-test-id="policy-owner"
              />
            </CFormGroup>
          </div>
        </CPanel>

        <CPanel :title="$t('project.console.policies.fields.body')">
          <template v-if="draft.kind === 'pdf'">
            <div
              class="flex items-center gap-3 p-3 rounded-lg bg-emphasis"
              data-test-id="policy-file"
            >
              <i :class="PDF_ICON" class="text-xl text-red-600 dark:text-red-400" />
              <div class="min-w-0">
                <div class="text-body font-medium">
                  {{ draft.fileName || '—' }}
                </div>
                <div class="text-xs text-muted-color">{{ draft.fileSize }}</div>
              </div>
            </div>
            <p class="text-xs text-muted-color">{{ $t('project.console.policies.pdfNote') }}</p>
          </template>
          <template v-else>
            <MarkdownTextarea
              v-model="draft.body"
              rows="14"
              auto-resize
              class="text-sm leading-relaxed"
              :placeholder="$t('project.console.policies.bodyPlaceholder')"
              :disabled="!itemEditable"
              data-test-id="policy-body"
            />
          </template>
        </CPanel>
      </div>

      <template #aside>
        <aside class="flex flex-col gap-4">
          <CPanel :title="$t('project.console.policies.history')">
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
                  <div class="text-xs text-muted-color">
                    {{ userName(h.by) }} · {{ when(h.at) }}
                  </div>
                </div>
              </li>
            </ol>
          </CPanel>
        </aside>
      </template>
    </PanelBody>
  </div>

  <PanelMissing
    v-else-if="!loading"
    :back-label="$t('project.console.policies.back')"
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
import { computed, inject, nextTick, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { usePanelSave } from '../../composables/usePanelSave'
import { useItemMenu } from '../../composables/useItemMenu'
import { useRecords } from '../../composables/useRecords'
import {
  blankPolicy,
  bumpVersion,
  PDF_ICON,
  POLICY_CATEGORIES,
  policyContent,
  policyFromApi,
  policyMatches,
  policyPayload,
  policySnapshot,
  policyVersion,
  wordExcerpt,
} from '../../config/policies'
import { toVersion, useConsoleStore } from '../../stores/console'
import { formatDate, relativeTime } from '../../utils/time'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'

// Policies and Risk › Policies: the project's written policies as cards or
// a list, searched by title and text; one opens
// in a panel with its fields, body and revision history. Edits save as they
// are made; a revision entry is written on creation and by Save version.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

// Writable on a draft by a role whose matrix allows edit here.
const mayEdit = useAreaCapability(() => props.project, 'context.policies', 'edit')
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
  CInputSelect,
  CInputUser,
  CPanel,
  CSaveConflictDialog,
  CTableSkeleton,
  CTypeChip,
} = components
const { t, locale } = useI18n()
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const store = useConsoleStore()
const { openId, open, replace, close } = useOpenPanel()

const records = useRecords(toRef(props, 'project'), {
  list: 'projectPolicyList',
  create: 'projectPolicyCreate',
  update: 'projectPolicyUpdate',
  remove: 'projectPolicyDelete',
  idKey: 'projectPolicyID',
  fromApi: policyFromApi,
  toPayload: policyPayload,
})
const { items, loading, failed } = records
const pending = useHeldLoading(loading)

onMounted(() =>
  records
    .load()
    .catch(err => $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err)),
)

// --- list ---------------------------------------------------------------------

const query = ref('')

const versions = computed(() => store.versionsFor(props.project))

const shown = computed(() =>
  items.value
    .filter(p => policyMatches(p, query.value))
    .sort((a, b) => new Date(b.updatedAt || b.createdAt) - new Date(a.updatedAt || a.createdAt)),
)

const pages = useClientPages(shown, { resetOn: () => query.value })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (failed.value) return { id: 'policy-failed', text: t('project.console.panel.loadFailed') }
  if (!shown.value.length)
    return {
      id: 'policy-empty',
      text: items.value.length
        ? t('project.console.register.none')
        : t(`project.console.policies.${editable.value ? 'empty' : 'emptyReadOnly'}`),
    }
  return null
})

const countsLabel = computed(() => {
  const total = items.value.length
  return t('project.console.policies.count', { count: total }, total)
})

const versionState = state => (state ? t(`project.console.policies.versionStates.${state}`) : '')

// "v1 · Active", or the bare label of a version the chain does not hold.
const versionName = label => {
  const state = versions.value.find(v => v.label === label)?.state
  return state ? `${label} · ${versionState(state)}` : label
}

// A policy's tile: its own icon and colour over the policy kind's.
const POLICY = resourceKind('system:project-policy')
const policyTile = p => ownOver(p, { icon: POLICY.icon, hue: POLICY.hue })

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
    : wordExcerpt(p.body, 180) || t('project.console.policies.noContent')

const clone = v => JSON.parse(JSON.stringify(v))
const when = iso => formatDate(iso, locale.value)

const personOf = id => store.userById(id) || props.members.find(m => m.id === id)
const userName = id =>
  id && id !== '0' ? listedName(id, personOf, t('project.console.people.hidden')) : '—'

const updatedLine = p => {
  const when = relativeTime(p.updatedAt || p.createdAt, locale.value)
  const who = personName(p.updatedBy, personOf)
  return who
    ? t('project.console.register.updated', { when, who })
    : t('project.console.register.updatedNameless', { when })
}

// --- panel -------------------------------------------------------------------

const categoryChoices = computed(() =>
  POLICY_CATEGORIES.map(value => ({
    value,
    label: t(`project.console.policies.categories.${value}`),
  })),
)

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

const entry = note => ({ by: store.currentUserID, at: new Date().toISOString(), note })

// A new policy is created at 0.1 with its first revision entry; after that
// Save writes the content only.
// The stored item again: for the conflict dialog's Reload and the shell's
// live-change strip.
async function reloadOpen() {
  await records.load()
  draft.value = original.value ? clone(original.value) : null
  saving.reset()
}

// Who else has the open item open, for the topbar pill.
usePresence(() => (draft.value?.id ? [`corteza::system:project-policy/${draft.value.id}`] : []), {
  reload: reloadOpen,
})

const saving = usePanelSave({
  draft,
  editable: itemEditable,
  snapshot: policySnapshot,
  write: (p, opts) =>
    records.save(
      p.id
        ? policyContent(p)
        : policyVersion(p, entry(t('project.console.policies.changes.created'))),
      opts,
    ),
  meta: ['id', 'version', 'clauses', 'history', 'createdAt', 'updatedAt', 'createdBy', 'updatedBy'],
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
        draft.value = blankPolicy(toVersion(props.project).label)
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
  const ok = await saving.run(p => records.save(policyVersion(p, entry(note))))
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
        saving.reset()
        close()
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.panel.deleteFailed'))(err)
      }
    },
  })

// A policy's ⋮: Permissions, then Delete on an editable version.
const itemMenu = useItemMenu()
const nameOf = p => p.title || t('project.console.policies.untitled')
const menuLabel = p => itemMenu.label(nameOf(p))
const menuOf = itemMenu.recordsMenu(records, {
  type: 'corteza::system:project-policy',
  nameOf,
  editable,
  message: title => t('project.console.policies.deleteConfirm', { title }),
})
</script>
