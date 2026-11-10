<template>
  <div class="flex flex-col gap-4 min-w-0" data-test-id="dependency-detail">
    <template v-if="node">
      <div class="flex items-center gap-3">
        <CIconTile :icon="`pi ${node.icon}`" :hue="node.hue" size="md" />
        <div class="min-w-0">
          <div class="font-semibold text-color whitespace-normal break-words">{{ node.name }}</div>
          <div class="text-xs text-muted-color">{{ t(`${G}.kind.${node.kind}`) }}</div>
        </div>
      </div>
      <Button
        v-if="target"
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
          class="flex items-center gap-2 rounded-md px-1.5 py-1 text-left text-[0.8rem] text-color hover:bg-emphasis"
          :data-test-id="`dependency-detail-${list.key}-row`"
          @click="$emit('select', item.node.id)"
        >
          <CIconTile :icon="`pi ${item.node.icon}`" :hue="item.node.hue" size="xs" />
          <span class="flex-1 min-w-0 whitespace-normal break-words">{{ item.node.name }}</span>
          <span
            class="shrink-0 max-w-[45%] text-right text-[0.7rem] text-muted-color whitespace-normal"
          >
            {{ reasonText(item) }}
          </span>
        </button>
      </section>
    </template>

    <template v-else>
      <p class="m-0 text-sm text-muted-color">{{ t(`${G}.pick`) }}</p>
      <section class="flex flex-col gap-0.5" data-test-id="dependency-detail-all-problems">
        <h4 class="m-0 mb-1 text-[0.7rem] font-semibold uppercase tracking-wider text-muted-color">
          {{ t(`${G}.problems.title`) }}
        </h4>
        <p v-if="!problemNodes.length" class="m-0 text-xs text-muted-color">
          {{ t(`${G}.problems.none`) }}
        </p>
        <button
          v-for="n in problemNodes"
          :key="n.id"
          type="button"
          class="flex items-center gap-2 rounded-md px-1.5 py-1 text-left text-[0.8rem] text-color hover:bg-emphasis"
          @click="$emit('select', n.id)"
        >
          <CIconTile :icon="`pi ${n.icon}`" :hue="n.hue" size="xs" />
          <span class="flex-1 min-w-0 whitespace-normal break-words">{{ n.name }}</span>
          <span class="shrink-0 text-[0.7rem] font-bold text-red-700 dark:text-red-300">
            {{ t(`${G}.problems.count`, { count: n.problems.length }, n.problems.length) }}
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

// Beside the map: the selected resource, where it is edited, its broken
// links, what it uses and what uses it, each with the reason for the link.
// With nothing selected, every resource with a broken link.
const props = defineProps({
  graph: { type: Object, required: true },
  selected: { type: String, default: null },
  projectId: { type: String, required: true },
})

defineEmits(['select', 'open'])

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

const problemNodes = computed(() => props.graph.nodes.filter(n => n.problems.length))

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
