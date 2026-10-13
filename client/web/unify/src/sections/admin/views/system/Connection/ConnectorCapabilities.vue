<template>
  <div
    v-if="groups.length"
    class="grid gap-4 grid-cols-1 lg:grid-cols-3 pt-3 border-t border-surface"
    data-test-id="connector-capabilities"
  >
    <section
      v-for="group in groups"
      :key="group.key"
      class="flex flex-col gap-2 min-w-0"
      :data-test-id="`connector-capabilities-${group.key}`"
    >
      <h4
        class="flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-muted-color"
      >
        <i :class="group.icon" />
        {{ $t(`system.connections.capabilities.${group.key}`) }}
        <span class="font-semibold normal-case tracking-normal">{{ group.items.length }}</span>
      </h4>
      <p class="text-xs text-muted-color whitespace-normal break-words">
        {{ $t(`system.connections.capabilities.hints.${group.key}`) }}
      </p>
      <div class="flex items-center gap-2 flex-wrap">
        <CTypeChip
          v-for="item in group.items"
          :key="item.key"
          v-tooltip.bottom="item.description"
          :label="item.label"
        />
      </div>
    </section>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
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
      description: [r.meta?.description, Object.keys(r.operations).map(callLabel).join(', ')]
        .filter(Boolean)
        .join(' — '),
    }))

  return [
    { key: 'functions', icon: 'pi pi-bolt', items: functions },
    { key: 'triggers', icon: 'pi pi-bell', items: triggers },
    { key: 'resources', icon: 'pi pi-database', items: data },
  ].filter(g => g.items.length)
})
</script>
