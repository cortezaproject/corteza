<template>
  <div class="flex flex-col gap-4 min-w-0" data-test-id="dependency-detail">
    <template v-if="node">
      <div class="flex items-center gap-3">
        <CIconTile :icon="`pi ${node.icon}`" :hue="node.hue" size="md" />
        <div class="flex-1 min-w-0">
          <div class="font-semibold text-color whitespace-normal break-words">{{ node.name }}</div>
          <div class="text-xs text-muted-color">{{ t(`${G}.kind.${node.kind}`) }}</div>
        </div>
        <Button
          icon="pi pi-times"
          :aria-label="t('general.label.close')"
          class="self-start shrink-0"
          severity="secondary"
          text
          rounded
          size="small"
          data-test-id="dependency-detail-close"
          @click="$emit('close')"
        />
      </div>
      <Button
        v-if="target && node.id !== open"
        :label="
          target.section
            ? t(`${G}.openIn`, { section: sectionLabel(target.section) })
            : t(`${G}.openEditor`)
        "
        :icon="target.newTab ? 'pi pi-external-link' : 'pi pi-arrow-right'"
        icon-pos="right"
        size="small"
        class="self-start"
        data-test-id="dependency-detail-open"
        @click="$emit('open', node)"
      />

      <ul
        v-if="node.problems.length"
        class="flex flex-col gap-1.5"
        data-test-id="dependency-detail-problems"
      >
        <li
          v-for="(p, i) in node.problems"
          :key="i"
          class="flex gap-2 rounded-md px-2 py-1.5 text-xs bg-red-50 text-red-800 dark:bg-red-950/60 dark:text-red-200"
        >
          <i class="pi pi-exclamation-circle mt-0.5" />
          <span class="whitespace-normal break-words">{{ problemText(p) }}</span>
        </li>
      </ul>

      <section
        v-for="list in lists"
        :key="list.key"
        class="flex flex-col gap-0.5"
        :data-test-id="`dependency-detail-${list.key}`"
      >
        <h4 class="m-0 mb-1 text-[0.7rem] font-semibold uppercase tracking-wider text-muted-color">
          {{ t(`${G}.${list.key}`, { count: list.items.length }) }}
        </h4>
        <p v-if="!list.items.length" class="m-0 text-xs text-muted-color">
          {{ t(`${G}.none.${list.key}`) }}
        </p>
        <button
          v-for="item in list.items"
          :key="item.node.id"
          type="button"
          class="flex items-start gap-2 rounded-md px-1.5 py-1 text-start text-[0.8rem] text-color hover:bg-emphasis"
          :data-test-id="`dependency-detail-${list.key}-row`"
          @click="$emit('select', item.node.id)"
        >
          <CIconTile :icon="`pi ${item.node.icon}`" :hue="item.node.hue" size="xs" class="mt-px" />
          <span class="flex-1 min-w-0 flex flex-col gap-0.5">
            <span class="whitespace-normal break-words leading-snug">{{ item.node.name }}</span>
            <span
              v-if="reasonText(item)"
              class="text-[0.7rem] leading-snug text-muted-color whitespace-normal break-words"
              data-test-id="dependency-detail-reason"
            >
              {{ reasonText(item) }}
            </span>
          </span>
        </button>
      </section>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { neighbours, openTarget } from '../../config/resourceGraph'

// Over the map: the selected resource, where it is edited, its broken
// links, what it uses and what uses it, each with the reason for the link
// under its name, and a button that closes it.
const props = defineProps({
  graph: { type: Object, required: true },
  selected: { type: String, default: null },
  projectId: { type: String, required: true },
  // The resource already open beside the map, which needs no Open button.
  open: { type: String, default: null },
})

defineEmits(['select', 'open', 'close'])

const { CIconTile } = components
const { t, te } = useI18n()
const G = 'project.console.graph'

const node = computed(() => props.graph.nodes.find(n => n.id === props.selected) || null)
const target = computed(() => (node.value ? openTarget(node.value, props.projectId) : null))

const lists = computed(() => {
  const { uses, usedBy } = neighbours(props.graph, props.selected)
  return [
    { key: 'uses', items: uses },
    { key: 'usedBy', items: usedBy },
  ]
})

const sectionLabel = section => t(`${G}.sections.${section}`)

const reasonLabel = r => (te(`${G}.reasons.${r}`) ? t(`${G}.reasons.${r}`) : r)

// A wildcard link says it comes from a grant on a whole kind; a namespace
// grant's reason says so itself.
const reasonText = item =>
  [
    ...item.reasons.map(reasonLabel),
    ...(item.wildcard && !item.reasons.includes('agent-namespace') ? [t(`${G}.wholeKind`)] : []),
  ].join(' · ')

// The resource kind a problem names, from its resource type.
const kindWord = type => {
  const kind = {
    module: 'module',
    page: 'page',
    chart: 'chart',
    'ng-automation': 'automation',
    workflow: 'workflow',
    agent: 'agent',
    chatbot: 'chatbot',
    'configured-connection': 'connection',
    role: 'role',
  }[String(type).split(':').pop()]
  return kind ? t(`${G}.kind.${kind}`) : t(`${G}.problems.resource`)
}

const problemText = p =>
  p.type === 'missing'
    ? t(`${G}.problems.missing`, {
        kind: kindWord(p.kind),
        target: p.target || '?',
        reason: reasonLabel(p.reason),
      })
    : t(`${G}.problems.runtime`, { kind: kindWord(p.kind), reason: reasonLabel(p.reason) })
</script>
