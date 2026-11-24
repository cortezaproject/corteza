<template>
  <CPanel
    flush
    :title="$t(`${copy}.title`)"
    :description="$t(`${copy}.hint.${mode}`)"
    :data-test-id="testId"
  >
    <template #actions>
      <CSegmented
        v-model="mode"
        :options="modes"
        :test-id="`${testId}-mode`"
        :data-test-id="`${testId}-mode`"
      />
    </template>

    <div
      class="flex flex-wrap items-center gap-3 px-4 py-2.5 border-b border-surface bg-emphasis/40"
    >
      <CSegmented
        v-model="show"
        :options="shows"
        :test-id="`${testId}-show`"
        :data-test-id="`${testId}-show`"
      />
      <IconField v-if="mode === 'diagram'" class="min-w-0 w-full sm:w-64">
        <InputIcon class="pi pi-search" />
        <InputText
          v-model="query"
          :placeholder="$t('project.console.graph.search')"
          :aria-label="$t('project.console.graph.search')"
          size="small"
          class="w-full"
          :data-test-id="`${testId}-search`"
        />
      </IconField>
      <span class="flex-1" />
      <span class="text-xs text-muted-color whitespace-nowrap" :data-test-id="`${testId}-count`">
        {{
          $t(
            'project.console.aiSystems.picker.selected',
            { selected: selectedCount, total: nodes.length },
            nodes.length,
          )
        }}
      </span>
    </div>

    <CEmptyState v-if="!nodes.length && !anyRestricted" bare>
      {{ $t('project.console.aiSystems.picker.noResources') }}
    </CEmptyState>

    <div
      v-else-if="mode === 'checklist'"
      class="grid gap-3 p-4 grid-cols-[repeat(auto-fill,minmax(20rem,1fr))] items-start"
      :data-test-id="`${testId}-checklist`"
    >
      <div
        v-for="g in groups"
        :key="g.kind"
        class="border border-surface rounded-lg p-3 flex flex-col gap-1.5 min-w-0"
        :data-test-id="`${testId}-group-${g.kind}`"
      >
        <div class="flex items-center justify-between gap-2 pb-1">
          <span
            class="flex items-center gap-2 text-xs font-semibold uppercase tracking-wider text-muted-color"
          >
            <span class="w-2.5 h-2.5 rounded-sm" :class="hue(g.hue).solid" />
            {{ $t(`project.console.graph.kinds.${g.kind}`) }}
          </span>
          <span v-if="!g.restricted" class="text-xs text-muted-color">
            {{ g.picked }} / {{ g.total }}
          </span>
        </div>
        <CValueUnset
          v-if="g.restricted"
          class="flex items-center gap-1.5 text-xs"
          :data-test-id="`${testId}-group-${g.kind}-restricted`"
        >
          <i class="pi pi-lock text-[0.65rem]" aria-hidden="true" />
          {{ $t('project.console.restricted.inline') }}
        </CValueUnset>
        <CEmptyState v-else-if="!g.items.length" bare size="sm">
          {{
            $t(
              show === 'selected'
                ? 'project.console.aiSystems.picker.groupNoneSelected'
                : 'project.console.aiSystems.picker.groupEmpty',
            )
          }}
        </CEmptyState>
        <button
          v-for="n in g.items"
          :key="n.id"
          type="button"
          role="checkbox"
          :aria-checked="selected.has(nodeKey(n))"
          :disabled="!editable"
          class="flex items-start gap-2.5 w-full rounded-lg border px-2.5 py-2 text-start transition-colors disabled:cursor-default"
          :class="
            selected.has(nodeKey(n))
              ? 'border-primary bg-emphasis'
              : 'border-surface enabled:hover:bg-emphasis'
          "
          :data-test-id="`${testId}-item-${n.kind}-${n.id}`"
          @click="toggle(n)"
        >
          <span
            class="mt-0.5 w-4 h-4 rounded grid place-items-center border shrink-0 transition-colors"
            :class="
              selected.has(nodeKey(n))
                ? 'bg-primary border-primary text-primary-contrast'
                : 'border-surface bg-surface'
            "
            aria-hidden="true"
          >
            <i v-if="selected.has(nodeKey(n))" class="pi pi-check text-[0.6rem] font-bold" />
          </span>
          <span class="text-body" :class="selected.has(nodeKey(n)) ? 'font-semibold' : ''">
            {{ n.name || n.id }}
          </span>
        </button>
      </div>
    </div>

    <div v-else class="h-[32rem] p-3">
      <DependencyMap
        :nodes="mapNodes"
        :edges="edges"
        :picked="picked"
        :shown="show === 'selected' ? picked : null"
        :query="query"
        quiet
        :test-id="`${testId}-graph`"
        @pick="id => toggle(nodes.find(n => n.id === id))"
      />
    </div>
  </CPanel>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ENTRY_KINDS,
  ENTRY_REGISTERS,
  entryKeys,
  entryRef,
  nodeKey,
  parseEntry,
} from '../../config/aiSystems'
import { REGISTER_SECTIONS } from '../../config/projectRoles'
import { useSectionReader } from '../../composables/useAreaCapability'
import { tierOf } from '../../config/resourceGraph'
import DependencyMap from '../graph/DependencyMap.vue'

const { CEmptyState, CPanel, CSegmented, CValueUnset } = components

// The components an AI system is built from, picked from the project's own:
// checkable rows grouped by kind, or the project's dependency map, over one
// selection. `copy` is the key prefix of its title and hints, which name what
// the components make up.
const props = defineProps({
  modelValue: { type: Array, required: true },
  nodes: { type: Array, required: true },
  edges: { type: Array, default: () => [] },
  editable: { type: Boolean, default: false },
  testId: { type: String, default: 'ais-picker' },
  copy: { type: String, default: 'project.console.aiSystems.picker' },
  // The project the components belong to; a kind its viewer's roles hide shows
  // as restricted.
  project: { type: Object, default: null },
})

const emit = defineEmits(['update:modelValue'])

const { t } = useI18n()

const mode = ref('checklist')
const show = ref('all')
const query = ref('')

const modes = computed(() => [
  {
    value: 'checklist',
    icon: 'pi pi-list',
    label: t('project.console.aiSystems.picker.checklist'),
  },
  { value: 'diagram', icon: 'pi pi-sitemap', label: t('project.console.aiSystems.picker.diagram') },
])
const shows = computed(() => [
  { value: 'all', icon: 'pi pi-circle', label: t('project.console.aiSystems.picker.all') },
  {
    value: 'selected',
    icon: 'pi pi-check-circle',
    label: t('project.console.aiSystems.picker.selectedOnly'),
  },
])

const reads = useSectionReader(() => props.project)
const restricted = kind =>
  !!props.project &&
  !!ENTRY_REGISTERS[kind] &&
  !reads.value(REGISTER_SECTIONS[ENTRY_REGISTERS[kind]])

const selected = computed(() => entryKeys(props.modelValue))
// The project's components on the dependency map, and the ids of the picked.
const mapNodes = computed(() =>
  props.nodes.map(n => ({ ...n, tier: tierOf(n.kind), problems: [] })),
)
const picked = computed(
  () => new Set(props.nodes.filter(n => selected.value.has(nodeKey(n))).map(n => n.id)),
)
const selectedCount = computed(() => props.nodes.filter(n => selected.value.has(nodeKey(n))).length)

const visible = n => show.value === 'all' || selected.value.has(nodeKey(n))

// Every kind a system is picked from, empty ones included, as the design
// lists them.
const groups = computed(() =>
  ENTRY_KINDS.filter(k => !k.listed).map(k => {
    const all = props.nodes.filter(n => n.kind === k.kind)
    return {
      kind: k.kind,
      hue: k.hue,
      restricted: restricted(k.kind),
      total: all.length,
      picked: all.filter(n => selected.value.has(nodeKey(n))).length,
      items: all.filter(visible).sort((a, b) => a.name.localeCompare(b.name)),
    }
  }),
)

const anyRestricted = computed(() => groups.value.some(g => g.restricted))

// Includes a node, or removes every entry naming it (an older spelling too).
const toggle = n => {
  if (!props.editable) return
  const key = nodeKey(n)
  if (selected.value.has(key)) {
    emit(
      'update:modelValue',
      props.modelValue.filter(r => {
        const e = parseEntry(r)
        return !e || nodeKey(e) !== key
      }),
    )
  } else {
    emit('update:modelValue', [...props.modelValue, entryRef(n)])
  }
}
</script>
