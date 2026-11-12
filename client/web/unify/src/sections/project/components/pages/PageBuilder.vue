<template>
  <div class="flex flex-col min-h-full" data-test-id="pgb">
    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.page')"
      :conflict="saving.conflict.value"
      :busy="saveStatus === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
    <PanelHeader
      :title="loading ? '' : draft.title || page.handle || $t(`${BASE}.untitled`)"
      :subtitle="loading ? '' : draft.description.trim() || note"
      :icon="draft.icon"
      :tint="draft.hue || 'gray'"
      :back-label="$t(`${BASE}.allPages`)"
      back-test-id="pgb-back"
      :editable="canEdit"
      savable
      :can-save="!!draft.title.trim()"
      :dirty="dirty"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="$emit('back')"
      @save="saving.save"
    >
      <template v-if="!draft.icon && imageIcon" #tile>
        <span
          class="w-10 h-10 rounded-lg grid place-items-center shrink-0 bg-emphasis"
          data-test-id="pgb-icon-image"
        >
          <img :src="imageIcon" class="h-6 w-6 object-contain" alt="" />
        </span>
      </template>
    </PanelHeader>

    <CLoadingState v-if="loading" />

    <CEmptyState v-else-if="failed" data-test-id="pgb-failed">
      {{ $t('project.console.pages.loadFailed') }}
    </CEmptyState>

    <CEmptyState v-else-if="!entry" data-test-id="pgb-missing">
      {{ $t(`${BASE}.missing`) }}
    </CEmptyState>

    <div
      v-else
      class="flex-1 flex min-h-0 bg-surface border border-surface rounded-xl overflow-hidden shadow-sm"
    >
      <aside
        class="w-1/3 min-w-72 shrink-0 p-4 flex flex-col gap-2 border-r border-surface bg-emphasis"
        data-test-id="pgb-aside"
      >
        <div class="flex items-baseline gap-2">
          <span class="text-xs font-bold uppercase tracking-wider text-muted-color">
            {{ $t(`${BASE}.palette`) }}
          </span>
          <span class="text-xs text-muted-color">
            {{ $t(`${BASE}.paletteCount`, { count: BLOCKS.length }) }}
          </span>
        </div>
        <p class="text-xs text-muted-color" data-test-id="pgb-palette-note">
          {{ $t(`${BASE}.${blocksOffered ? 'paletteNoteCompanion' : 'paletteNote'}`) }}
        </p>
        <div class="grid grid-cols-3 gap-2" data-test-id="pgb-palette">
          <template v-for="b in BLOCKS" :key="b.kind">
            <button
              v-if="actionable(b.kind)"
              v-tooltip.bottom="
                $t(`${BASE}.addWithCompanion`, { kind: kindName(b.kind), page: page.title })
              "
              type="button"
              class="relative flex flex-col items-center gap-2 px-2 py-3 rounded-lg border border-surface bg-surface hover:bg-emphasis transition-colors"
              :aria-label="
                $t(`${BASE}.addWithCompanion`, { kind: kindName(b.kind), page: page.title })
              "
              :data-test-id="`pgb-block-${b.kind}`"
              data-actionable="true"
              @click="$emit('block', b.kind, page)"
            >
              <span
                class="absolute top-1 right-1 w-5 h-5 rounded grid place-items-center"
                :class="COMPANION_TILE"
              >
                <i class="pi pi-sparkles text-xs" />
              </span>
              <i :class="[b.icon, hue(b.hue).text]" class="text-lg" />
              <span
                class="text-xs font-semibold text-color text-center whitespace-normal break-words"
              >
                {{ kindName(b.kind) }}
              </span>
            </button>
            <div
              v-else
              class="flex flex-col items-center gap-2 px-2 py-3 rounded-lg border border-surface bg-surface"
              :data-test-id="`pgb-block-${b.kind}`"
            >
              <i :class="[b.icon, hue(b.hue).text]" class="text-lg" />
              <span
                class="text-xs font-semibold text-color text-center whitespace-normal break-words"
              >
                {{ kindName(b.kind) }}
              </span>
            </div>
          </template>
        </div>
      </aside>

      <section class="flex-1 min-w-0 flex flex-col">
        <header class="flex items-center gap-3 flex-wrap px-5 pt-4 pb-3">
          <span class="flex-1 min-w-64 text-xs text-muted-color" data-test-id="pgb-note">
            {{ note }}
          </span>
          <button
            v-if="pageCompanion"
            type="button"
            class="inline-flex items-center gap-2 h-9 px-3 rounded-lg ring-1 ring-inset text-sm font-semibold whitespace-nowrap"
            :class="COMPANION_BUTTON"
            data-test-id="pgb-companion"
            @click="$emit('design', page)"
          >
            <i class="pi pi-objects-column text-xs" />
            {{ $t(`${BASE}.pageCompanion`) }}
          </button>
          <Button
            v-if="viewHref"
            as="a"
            :href="viewHref"
            target="_blank"
            rel="noopener"
            :label="$t(`${BASE}.viewPage`)"
            icon="pi pi-eye"
            size="small"
            data-test-id="pgb-view"
          />
          <span
            v-else-if="isRecord"
            class="inline-flex items-center gap-1.5 text-xs text-muted-color"
            data-test-id="pgb-view-note"
          >
            <i class="pi pi-info-circle" />
            {{ $t(`${BASE}.viewNeedsRecord`) }}
          </span>
          <Button
            v-if="composeHref"
            as="a"
            :href="composeHref"
            target="_blank"
            rel="noopener"
            :label="$t(`${BASE}.openBuilder`)"
            icon="pi pi-external-link"
            icon-pos="right"
            size="small"
            severity="secondary"
            variant="outlined"
            data-test-id="pgb-open"
          />
        </header>

        <CPanel class="mx-5 mb-4" data-test-id="pgb-details">
          <div class="grid gap-4 md:grid-cols-2">
            <CFormGroup input-id="pgb-page-title" :label="$t(`${BASE}.pageTitle`)">
              <InputText
                id="pgb-page-title"
                v-model="draft.title"
                :disabled="!canEdit"
                :invalid="!draft.title.trim()"
                data-test-id="pgb-page-title"
              />
            </CFormGroup>
            <CFormGroup
              input-id="pgb-page-description"
              :label="$t(`${BASE}.pageDescription`)"
              class="md:col-span-2"
            >
              <MarkdownTextarea
                id="pgb-page-description"
                :html="false"
                v-model="draft.description"
                :rows="2"
                :disabled="!canEdit"
                :placeholder="$t(`${BASE}.pageDescriptionPlaceholder`)"
                data-test-id="pgb-page-description"
              />
            </CFormGroup>
            <CFormGroup
              :label="$t('general.resourceLabels.field.label')"
              :description="$t('general.resourceLabels.field.help')"
              class="md:col-span-2"
              data-test-id="pgb-page-labels"
            >
              <CInputLabel
                v-model="draft.labels"
                :projectID="project.projectID"
                :disabled="!canEdit"
              />
            </CFormGroup>
            <ItemTileInput
              v-model:icon="draft.icon"
              v-model:color="draft.hue"
              color-needs-icon
              :disabled="!canEdit"
              test-id="pgb-page"
            />
          </div>
        </CPanel>

        <div class="flex-1 min-h-0 px-5 pb-5 flex flex-col gap-2">
          <CompanionBanner v-if="bannerFlow" class="mb-2" :flow="bannerFlow" :project="project" />
          <div class="flex items-center gap-2.5">
            <span class="text-xs font-bold uppercase tracking-wider text-muted-color">
              {{ $t(`${BASE}.toScale`) }}
            </span>
            <span class="flex-1 border-t border-surface" />
            <span class="text-xs text-muted-color" data-test-id="pgb-rows">
              {{ $t(`${BASE}.rowsDeep`, { count: rows }, rows) }}
            </span>
          </div>

          <ScreenPreview :placed="entry.placed" />

          <CEmptyState v-if="!entry.placed.length" class="mt-2" data-test-id="pgb-empty">
            {{ $t(`${BASE}.emptyPage`) }}
          </CEmptyState>

          <div
            class="mt-3 flex items-start gap-2.5 p-3 rounded-lg ring-1 ring-inset"
            :class="NOTE"
            data-test-id="pgb-fixed-note"
          >
            <i class="pi pi-sparkles text-sm mt-0.5" :class="ACCENT" />
            <span class="flex-1 min-w-0 text-xs text-color">{{ $t(`${BASE}.fixedNote`) }}</span>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import ItemTileInput from '@/components/ItemTileInput.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { components, hue, pageIconImage, pagePreset } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { BLOCKS, isRecordPage, rowsDeep } from '../../config/pages'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import { BLOCK_FLOWS, blockFlowFor } from '../../companion/flows/blocks'
import { useConsoleStore } from '../../stores/console'
import { useCompanionStore } from '../../stores/companion'
import { usePanelSave } from '../../composables/usePanelSave'
import PanelHeader from '../shared/PanelHeader.vue'
import ScreenPreview from './ScreenPreview.vue'

// Build › Pages, one page: what it is, drawn to scale from its primary
// layout, with the blocks a screen can hold. On a draft, a kind with a
// companion opens it for this page, and the Page companion designs the page
// with several of them; the rest are put on it in Compose's page builder.
// View page opens it in the namespace, for a page that is not a record page.
const props = defineProps({
  project: { type: Object, required: true },
  // builderEntry() of the page shown; null when it is not in the namespace
  entry: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  failed: { type: Boolean, default: false },
  // Whether the block companions are offered here.
  blocksOffered: { type: Boolean, default: false },
  // Whether the page companion (flow 6.2) is offered here.
  pageCompanion: { type: Boolean, default: false },
  // The page in the namespace; empty when it cannot be viewed on its own.
  viewHref: { type: String, default: '' },
  // The page in Compose's page builder; empty when it may not be changed.
  composeHref: { type: String, default: '' },
  // Whether the page's title and description can be changed here.
  editable: { type: Boolean, default: false },
  // Stores `{ title, description, icon, hue, labels }` for the page shown; resolves
  // to the page.
  saveDetails: { type: Function, default: null },
  // Reads the pages again: the conflict dialog's Reload.
  reloadPages: { type: Function, default: null },
})

defineEmits(['back', 'block', 'design'])

const BASE = 'project.console.pages.builder'

const NOTE = [hue('purple').bg, hue('purple').ring].join(' ')
const ACCENT = hue('purple').text
const COMPANION_TILE = [hue('purple').bg, hue('purple').text].join(' ')
const COMPANION_BUTTON = [hue('purple').bg, hue('purple').text, hue('purple').ring].join(' ')

// The companions whose banner shows on a page: the page companion and the
// block companions.
const PAGE_FLOWS = ['6.2', ...BLOCK_FLOWS.map(f => f.key)]

const { CEmptyState, CInputLabel, CLoadingState, CPanel, CSaveConflictDialog } = components
const { t, te } = useI18n()
const $toast = inject('$toast', null)
const $ComposeAPI = inject('$ComposeAPI', null)

// A block kind as people call it; the kind itself when it has no name.
const kindName = kind => {
  const key = `project.console.blockKinds.${kind}`
  return te(key) ? t(key) : kind
}

const page = computed(() => props.entry?.page || {})

// The page's title, description, labels and icon preset as edited, kept until
// Save.
const detailsOf = p => ({
  id: String(p.pageID || ''),
  updatedAt: p.updatedAt || p.createdAt || null,
  title: p.title || '',
  description: p.description || '',
  labels: { ...(p.labels || {}) },
  ...(pagePreset(p) || { icon: '', hue: '' }),
})

// The labels with their keys in order, for comparing.
const sortedLabels = labels => Object.entries(labels || {}).sort()
const draft = ref(detailsOf(page.value))

const canEdit = computed(() => props.editable && !!page.value.canUpdatePage && !!props.saveDetails)

// The page's image icon, shown on the header tile while no preset is picked.
const imageIcon = computed(() => pageIconImage(page.value, $ComposeAPI?.baseURL || ''))

const saving = usePanelSave({
  draft,
  editable: canEdit,
  snapshot: d =>
    JSON.stringify([d.title, d.description, d.icon, d.icon ? d.hue : '', sortedLabels(d.labels)]),
  write: (d, opts) => props.saveDetails(d, opts),
  onError: err => $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err),
  reload: async () => {
    await props.reloadPages?.()
    draft.value = detailsOf(page.value)
    saving.reset()
  },
})
const { status: saveStatus, savedAt, error: saveError, dirty } = saving

watch(
  () => [page.value.pageID, props.loading],
  () => {
    draft.value = detailsOf(page.value)
    saving.reset()
  },
  { immediate: true },
)
const isRecord = computed(() => isRecordPage(page.value))

const actionable = kind => props.blocksOffered && !!blockFlowFor(kind)

const companion = useCompanionStore()
const consoleStore = useConsoleStore()

// The page or block companion whose banner is up for this project, if any.
const bannerFlow = computed(() => {
  const b = companion.banner
  return b &&
    PAGE_FLOWS.includes(b.key) &&
    companion.bannerFor(consoleStore.rootOf(props.project), b.key)
    ? b.key
    : ''
})

const rows = computed(() => rowsDeep(props.entry?.placed || []))

// "Opens from Students · about Student · 1 part on it": what the page is, the
// module it is about and how many blocks its layout places.
const note = computed(() => {
  const e = props.entry
  if (!e) return ''
  const n = e.placed.length
  const kind =
    e.kind === 'record'
      ? e.parent
        ? t(`${BASE}.notes.opensFrom`, { parent: e.parent })
        : t(`${BASE}.notes.opensFromRow`)
      : t(`${BASE}.notes.${e.kind}`)
  return [
    kind,
    e.module ? t(`${BASE}.notes.about`, { module: e.module }) : '',
    t(`${BASE}.notes.partsOn`, { count: n }, n),
  ]
    .filter(Boolean)
    .join(' · ')
})
</script>
