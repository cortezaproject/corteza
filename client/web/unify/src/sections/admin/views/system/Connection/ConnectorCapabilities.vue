<template>
  <div
    v-if="groups.length"
    class="flex flex-col divide-y divide-surface border-t border-surface"
    data-test-id="connector-capabilities"
  >
    <section
      v-for="group in groups"
      :key="group.key"
      class="flex flex-col lg:flex-row gap-3 lg:gap-6 py-5 last:pb-1"
      :data-test-id="`connector-capabilities-${group.key}`"
    >
      <div class="flex items-start gap-3 lg:w-64 shrink-0">
        <span
          class="w-9 h-9 rounded-lg grid place-items-center shrink-0"
          :class="[hue(group.hue).bg, hue(group.hue).text]"
        >
          <i :class="group.icon" />
        </span>
        <div class="flex flex-col gap-1 min-w-0">
          <h4 class="flex items-baseline gap-2 text-sm font-semibold text-color">
            {{ $t(`system.connections.capabilities.${group.key}`) }}
            <span class="text-xs font-medium text-muted-color">{{ group.items.length }}</span>
          </h4>
          <p class="text-xs text-muted-color whitespace-normal break-words">
            {{ $t(`system.connections.capabilities.hints.${group.key}`) }}
          </p>
        </div>
      </div>

      <ul class="flex-1 min-w-0 grid gap-2 grid-cols-1 md:grid-cols-2 2xl:grid-cols-3">
        <li
          v-for="item in group.items"
          :key="item.key"
          class="flex flex-col gap-1.5 rounded-lg border border-surface px-3 py-2.5 min-w-0"
          data-test-id="connector-capability"
        >
          <span class="text-sm font-medium text-color whitespace-normal break-words">
            {{ item.label }}
          </span>
          <span
            v-if="item.description"
            class="text-xs text-muted-color leading-relaxed whitespace-normal break-words"
          >
            {{ item.description }}
          </span>
          <span v-if="item.calls?.length" class="flex items-center gap-1.5 flex-wrap">
            <CTypeChip v-for="call in item.calls" :key="call" :label="callLabel(call)" />
          </span>
        </li>
      </ul>
    </section>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

// What a connector brings: the functions automations can call, the events
// that can trigger them, and the resources it reads and writes with the calls
// each one allows. A group with nothing in it is left out.
const props = defineProps({
  connection: { type: Object, required: true },
})

const { CTypeChip } = components
const { t, te } = useI18n()

const words = s =>
  String(s || '')
    .replace(/([a-z])([A-Z])/g, '$1 $2')
    .replace(/[-_.]+/g, ' ')
    .trim()
    .replace(/^./, c => c.toUpperCase())

const callLabel = call =>
  te(`system.connections.capabilities.calls.${call}`)
    ? t(`system.connections.capabilities.calls.${call}`)
    : words(call)

const groups = computed(() => {
  const resources = props.connection?.resources || []

  const functions = (props.connection?.operations || []).map(o => ({
    key: o.handle,
    label: o.meta?.short || words(o.handle),
    description: o.meta?.description || '',
  }))

  const triggers = resources.flatMap(r =>
    (r.webhooks || []).map(w => ({
      key: `${r.handle}:${w.event}`,
      label: w.meta?.short || words(w.event),
      description: w.meta?.description || '',
    })),
  )

  const data = resources
    .filter(r => Object.keys(r.operations || {}).length)
    .map(r => ({
      key: r.handle,
      label: r.meta?.short || words(r.handle),
      description: r.meta?.description || '',
      calls: Object.keys(r.operations),
    }))

  return [
    { key: 'functions', icon: 'pi pi-bolt', hue: 'amber', items: functions },
    { key: 'triggers', icon: 'pi pi-bell', hue: 'violet', items: triggers },
    { key: 'resources', icon: 'pi pi-database', hue: 'blue', items: data },
  ].filter(g => g.items.length)
})
</script>
