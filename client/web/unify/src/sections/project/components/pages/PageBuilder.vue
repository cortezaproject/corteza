<template>
  <div class="flex min-h-full" data-test-id="pgb">
    <aside
      class="w-1/3 min-w-72 shrink-0 p-4 flex flex-col gap-2 border-r border-surface bg-emphasis"
      data-test-id="pgb-pages"
    >
      <span class="text-xs font-bold uppercase tracking-wider text-muted-color">
        {{ $t(`${BASE}.page`) }}
      </span>

      <div v-if="loading" class="flex justify-center py-6"><ProgressSpinner /></div>

      <p v-else-if="failed" class="text-sm text-muted-color" data-test-id="pgb-failed">
        {{ $t('project.console.pages.loadFailed') }}
      </p>

      <div
        v-else-if="!entries.length"
        class="flex flex-col gap-3 p-3 rounded-lg border border-surface bg-surface"
        data-test-id="pgb-no-pages-lead"
      >
        <span class="text-sm text-muted-color">{{ $t(`${BASE}.noPagesLead`) }}</span>
        <button
          v-if="editable && offered"
          type="button"
          class="self-start inline-flex items-center gap-2 h-9 px-3 rounded-lg ring-1 ring-inset text-sm font-semibold"
          :class="COPILOT"
          data-test-id="pgb-start"
          @click="$emit('start')"
        >
          <i class="pi pi-sparkles text-xs" />
          {{ $t(`${BASE}.start`) }}
        </button>
      </div>

      <button
        v-for="e in entries"
        :key="e.page.pageID"
        type="button"
        class="w-full flex flex-col gap-0.5 px-3 py-2 rounded-lg ring-1 ring-inset text-left transition-colors"
        :class="isSelected(e) ? SELECTED : 'bg-surface ring-surface hover:bg-emphasis'"
        :aria-current="isSelected(e) ? 'true' : undefined"
        :data-test-id="`pgb-page-${e.page.pageID}`"
        @click="selectedID = String(e.page.pageID)"
      >
        <span
          class="text-sm text-color truncate"
          :class="isSelected(e) ? 'font-semibold' : 'font-medium'"
          data-test-id="pgb-page-name"
        >
          {{ e.page.title }}
        </span>
        <span class="text-xs text-muted-color" data-test-id="pgb-page-note">
          {{ noteOf(e, 'parts') }}
        </span>
      </button>

      <div class="flex items-baseline gap-2 mt-4">
        <span class="text-xs font-bold uppercase tracking-wider text-muted-color">
          {{ $t(`${BASE}.palette`) }}
        </span>
        <span class="text-xs text-muted-color">
          {{ $t(`${BASE}.paletteCount`, { count: BLOCKS.length }) }}
        </span>
      </div>
      <p class="text-xs text-muted-color" data-test-id="pgb-palette-note">
        {{ $t(`${BASE}.${blocksOffered && selected ? 'paletteNoteCopilot' : 'paletteNote'}`) }}
      </p>
      <div class="grid grid-cols-3 gap-2" data-test-id="pgb-palette">
        <template v-for="b in BLOCKS" :key="b.kind">
          <button
            v-if="actionable(b.kind)"
            v-tooltip.bottom="
              $t(`${BASE}.addWithCopilot`, { kind: b.kind, page: selected.page.title })
            "
            type="button"
            class="relative flex flex-col items-center gap-2 px-2 py-3 rounded-lg border border-surface bg-surface hover:bg-emphasis transition-colors"
            :aria-label="$t(`${BASE}.addWithCopilot`, { kind: b.kind, page: selected.page.title })"
            :data-test-id="`pgb-block-${b.kind}`"
            data-actionable="true"
            @click="$emit('block', b.kind, selected.page)"
          >
            <span
              class="absolute top-1 right-1 w-5 h-5 rounded grid place-items-center"
              :class="COPILOT_TILE"
            >
              <i class="pi pi-sparkles text-xs" />
            </span>
            <i :class="[b.icon, hue(b.hue).text]" class="text-lg" />
            <span class="text-xs font-semibold text-color text-center break-all">{{ b.kind }}</span>
          </button>
          <div
            v-else
            class="flex flex-col items-center gap-2 px-2 py-3 rounded-lg border border-surface bg-surface"
            :data-test-id="`pgb-block-${b.kind}`"
          >
            <i :class="[b.icon, hue(b.hue).text]" class="text-lg" />
            <span class="text-xs font-semibold text-color text-center break-all">{{ b.kind }}</span>
          </div>
        </template>
      </div>
    </aside>

    <section class="flex-1 min-w-0 flex flex-col">
      <template v-if="selected">
        <header class="flex items-center gap-3 flex-wrap px-5 pt-4 pb-3">
          <span class="flex-1 min-w-0 flex flex-col gap-0.5">
            <span class="text-lg font-semibold text-color truncate" data-test-id="pgb-title">
              {{ selected.page.title }}
            </span>
            <span class="text-xs text-muted-color" data-test-id="pgb-note">
              {{ noteOf(selected, 'partsOn') }}
            </span>
          </span>
          <Button
            :label="$t(`${BASE}.openBuilder`)"
            icon="pi pi-external-link"
            icon-pos="right"
            size="small"
            severity="secondary"
            variant="outlined"
            data-test-id="pgb-open"
            @click="$emit('open', selected.page)"
          />
        </header>

        <div class="flex-1 min-h-0 px-5 pb-5 flex flex-col gap-2">
          <CopilotBanner v-if="bannerFlow" class="mb-2" :flow="bannerFlow" :project="project" />
          <div class="flex items-center gap-2.5">
            <span class="text-xs font-bold uppercase tracking-wider text-muted-color">
              {{ $t(`${BASE}.toScale`) }}
            </span>
            <span class="flex-1 border-t border-surface" />
            <span class="text-xs text-muted-color" data-test-id="pgb-rows">
              {{ $t(`${BASE}.rowsDeep`, { count: rows }, rows) }}
            </span>
          </div>

          <ScreenPreview :placed="selected.placed" />

          <p
            v-if="!selected.placed.length"
            class="mt-2 p-5 rounded-lg border border-surface bg-emphasis text-center text-sm text-muted-color"
            data-test-id="pgb-empty"
          >
            {{ $t(`${BASE}.emptyPage`) }}
          </p>

          <div
            class="mt-3 flex items-start gap-2.5 p-3 rounded-lg ring-1 ring-inset"
            :class="NOTE"
            data-test-id="pgb-fixed-note"
          >
            <i class="pi pi-sparkles text-sm mt-0.5" :class="ACCENT" />
            <span class="flex-1 min-w-0 text-xs text-color">{{ $t(`${BASE}.fixedNote`) }}</span>
          </div>
        </div>
      </template>

      <div
        v-else-if="!loading && !failed"
        class="flex-1 grid place-items-center p-8"
        data-test-id="pgb-no-pages"
      >
        <div class="max-w-md flex flex-col items-center gap-3 text-center">
          <span class="w-11 h-11 rounded-xl grid place-items-center" :class="COPILOT_TILE">
            <i class="pi pi-objects-column" />
          </span>
          <span class="text-base font-semibold text-color">{{ $t(`${BASE}.noPages`) }}</span>
          <span class="text-sm text-muted-color">{{ $t(`${BASE}.noPagesLead`) }}</span>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { BLOCKS, builderEntries, rowsDeep } from '../../config/pages'
import CopilotBanner from '../../copilot/CopilotBanner.vue'
import { BLOCK_FLOWS, blockFlowFor } from '../../copilot/flows/blocks'
import { useConsoleStore } from '../../stores/console'
import { useCopilotStore } from '../../stores/copilot'
import ScreenPreview from './ScreenPreview.vue'

// Build › Pages › Page builder: every page with what it is, and the one
// picked drawn to scale from its primary layout. The blocks a screen can
// hold are listed; on a draft, a kind with a co-pilot opens it for the page
// picked, and the rest are put on a page in Human's page builder, which a
// page opens in a new tab.
const props = defineProps({
  project: { type: Object, required: true },
  pages: { type: Array, required: true },
  layouts: { type: Array, required: true },
  modules: { type: Array, required: true },
  loading: { type: Boolean, default: false },
  failed: { type: Boolean, default: false },
  editable: { type: Boolean, default: false },
  // Whether the page map co-pilot is offered here.
  offered: { type: Boolean, default: false },
  // Whether the block co-pilots are offered here.
  blocksOffered: { type: Boolean, default: false },
})

defineEmits(['start', 'open', 'block'])

const BASE = 'project.console.pages.builder'

const SELECTED = [hue('teal').bg, hue('teal').ring].join(' ')
const NOTE = [hue('purple').bg, hue('purple').ring].join(' ')
const ACCENT = hue('purple').text
const COPILOT = [hue('purple').bg, hue('purple').text, hue('purple').ring].join(' ')
const COPILOT_TILE = [hue('purple').bg, hue('purple').text].join(' ')

const { t } = useI18n()

const selectedID = ref('')

const modulesByID = computed(() =>
  Object.fromEntries(props.modules.map(m => [String(m.moduleID), m.name || m.handle])),
)

const entries = computed(() => builderEntries(props.pages, props.layouts, modulesByID.value))

const selected = computed(
  () => entries.value.find(e => String(e.page.pageID) === selectedID.value) || entries.value[0],
)

const isSelected = e => selected.value === e

const actionable = kind => props.blocksOffered && !!selected.value && !!blockFlowFor(kind)

const copilot = useCopilotStore()
const consoleStore = useConsoleStore()

// The block co-pilot whose banner is up for this project, if any.
const bannerFlow = computed(() => {
  const b = copilot.banner
  return b &&
    BLOCK_FLOWS.some(f => f.key === b.key) &&
    copilot.bannerFor(consoleStore.rootOf(props.project), b.key)
    ? b.key
    : ''
})

const rows = computed(() => rowsDeep(selected.value?.placed || []))

// "Opens from Students · about Student · 1 part": what the page is, the
// module it is about and how many blocks its layout places.
const noteOf = (e, partsKey) => {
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
    t(`${BASE}.notes.${partsKey}`, { count: n }, n),
  ]
    .filter(Boolean)
    .join(' · ')
}
</script>
