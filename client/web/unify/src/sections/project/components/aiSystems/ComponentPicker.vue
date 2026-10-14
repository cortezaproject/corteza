<template>
  <section
    class="bg-surface border border-surface rounded-xl overflow-hidden flex flex-col shadow-sm"
    :data-test-id="testId"
  >
    <div class="flex flex-wrap items-start gap-3 px-4 py-3.5 border-b border-surface">
      <div class="flex-1 min-w-[12rem]">
        <div class="text-base font-semibold text-color">
          {{ $t('project.console.aiSystems.picker.title') }}
        </div>
        <p class="text-sm text-muted-color mt-0.5">
          {{ $t(`project.console.aiSystems.picker.hint.${mode}`) }}
        </p>
      </div>
      <div
        class="flex gap-0.5 rounded-lg bg-emphasis p-1"
        role="group"
        :data-test-id="`${testId}-mode`"
      >
        <button
          v-for="o in modes"
          :key="o.value"
          type="button"
          class="inline-flex items-center gap-2 h-8 px-3.5 rounded-md text-sm font-semibold transition-colors"
          :class="
            mode === o.value
              ? 'bg-surface text-color shadow-sm'
              : 'text-muted-color hover:text-color'
          "
          :aria-pressed="mode === o.value"
          :data-test-id="`${testId}-mode-${o.value}`"
          @click="mode = o.value"
        >
          <i :class="['pi', o.icon, 'text-sm']" />
          {{ o.label }}
        </button>
      </div>
    </div>

    <div
      class="flex flex-wrap items-center gap-3 px-4 py-2.5 border-b border-surface bg-emphasis/40"
    >
      <div
        class="flex gap-0.5 rounded-lg bg-emphasis p-1"
        role="group"
        :data-test-id="`${testId}-show`"
      >
        <button
          v-for="o in shows"
          :key="o.value"
          type="button"
          class="inline-flex items-center gap-2 h-8 px-3.5 rounded-md text-sm transition-colors whitespace-nowrap"
          :class="
            show === o.value
              ? 'bg-surface text-color font-semibold shadow-sm'
              : 'text-muted-color font-medium hover:text-color'
          "
          :aria-pressed="show === o.value"
          :data-test-id="`${testId}-show-${o.value}`"
          @click="show = o.value"
        >
          <i :class="['pi', o.icon, 'text-sm']" />
          {{ o.label }}
        </button>
      </div>
      <span class="flex-1" />
      <span class="text-xs text-muted-color whitespace-nowrap" :data-test-id="`${testId}-count`">
        {{
          $t('project.console.aiSystems.picker.selected', {
            selected: selectedCount,
            total: nodes.length,
          })
        }}
      </span>
    </div>

    <p v-if="!nodes.length" class="p-4 text-sm text-muted-color">
      {{ $t('project.console.aiSystems.picker.noResources') }}
    </p>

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
          <span class="text-xs text-muted-color">{{ g.picked }} / {{ g.total }}</span>
        </div>
        <p v-if="!g.items.length" class="text-xs italic text-muted-color">
          {{
            $t(
              show === 'selected'
                ? 'project.console.aiSystems.picker.groupNoneSelected'
                : 'project.console.aiSystems.picker.groupEmpty',
            )
          }}
        </p>
        <button
          v-for="n in g.items"
          :key="n.id"
          type="button"
          role="checkbox"
          :aria-checked="selected.has(nodeKey(n))"
          :disabled="!editable"
          class="flex items-start gap-2.5 w-full rounded-lg border px-2.5 py-2 text-left transition-colors disabled:cursor-default"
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
          <span
            class="text-sm whitespace-normal break-words text-color"
            :class="selected.has(nodeKey(n)) ? 'font-semibold' : ''"
          >
            {{ n.name || n.id }}
          </span>
        </button>
      </div>
    </div>

    <ResourceGraph
      v-else
      :nodes="nodes"
      :edges="edges"
      :selectable="editable"
      :selected="selected"
      :only-selected="show === 'selected'"
      height="32rem"
      class="p-3"
      :test-id="`${testId}-graph`"
      @toggle="toggle"
    />

    <div
      v-if="orphans.length"
      class="flex flex-col gap-2 border-t border-surface px-4 py-3"
      :data-test-id="`${testId}-orphans`"
    >
      <div class="text-sm font-semibold text-color">
        {{ $t('project.console.aiSystems.picker.orphans') }}
      </div>
      <p class="text-xs text-muted-color">
        {{ $t('project.console.aiSystems.picker.orphansHint') }}
      </p>
      <ul class="flex flex-col gap-1">
        <li v-for="ref in orphans" :key="ref" class="flex items-center justify-between gap-3">
          <span class="text-sm text-color whitespace-normal break-words">
            {{ orphanLabel(ref) }}
          </span>
          <Button
            v-if="editable"
            :label="$t('project.console.aiSystems.picker.remove')"
            size="small"
            severity="secondary"
            variant="text"
            :data-test-id="`${testId}-orphan-remove`"
            @click="removeRef(ref)"
          />
        </li>
      </ul>
    </div>
  </section>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ENTRY_KINDS,
  entryKeys,
  entryRef,
  nodeKey,
  orphanEntries,
  parseEntry,
} from '../../config/aiSystems'
import ResourceGraph from '../shared/ResourceGraph.vue'

// The components an AI system is built from, picked from the project's own:
// checkable rows grouped by kind, or the project's resource diagram, over one
// selection. Entries naming a resource the version no longer holds are listed
// apart so they can be removed.
const props = defineProps({
  modelValue: { type: Array, required: true },
  nodes: { type: Array, required: true },
  edges: { type: Array, default: () => [] },
  editable: { type: Boolean, default: false },
  testId: { type: String, default: 'ais-picker' },
})

const emit = defineEmits(['update:modelValue'])

const { t } = useI18n()

const mode = ref('checklist')
const show = ref('all')

const modes = computed(() => [
  { value: 'checklist', icon: 'pi-list', label: t('project.console.aiSystems.picker.checklist') },
  { value: 'diagram', icon: 'pi-sitemap', label: t('project.console.aiSystems.picker.diagram') },
])
const shows = computed(() => [
  { value: 'all', icon: 'pi-circle', label: t('project.console.aiSystems.picker.all') },
  {
    value: 'selected',
    icon: 'pi-check-circle',
    label: t('project.console.aiSystems.picker.selectedOnly'),
  },
])

const selected = computed(() => entryKeys(props.modelValue))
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
      total: all.length,
      picked: all.filter(n => selected.value.has(nodeKey(n))).length,
      items: all.filter(visible).sort((a, b) => a.name.localeCompare(b.name)),
    }
  }),
)

const orphans = computed(() => orphanEntries(props.modelValue, props.nodes))

const orphanLabel = ref => {
  const e = parseEntry(ref)
  return e
    ? t('project.console.aiSystems.picker.orphan', {
        kind: t(`project.console.graph.kind.${e.kind}`),
        id: e.id,
      })
    : t('project.console.aiSystems.picker.unknown')
}

const removeRef = r =>
  emit(
    'update:modelValue',
    props.modelValue.filter(x => x !== r),
  )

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
