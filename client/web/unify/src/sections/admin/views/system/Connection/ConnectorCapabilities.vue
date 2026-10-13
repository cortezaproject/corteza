<template>
  <div v-if="groups.length" class="flex flex-col gap-5" data-test-id="connector-capabilities">
    <section
      v-for="group in groups"
      :key="group.key"
      class="flex flex-col gap-2"
      :data-test-id="`connector-capabilities-${group.key}`"
    >
      <h3 class="flex items-center gap-2 flex-wrap">
        <span
          class="w-6 h-6 rounded-md grid place-items-center shrink-0 text-xs"
          :class="[hue(group.hue).bg, hue(group.hue).text]"
        >
          <i :class="group.icon" />
        </span>
        <span class="text-sm font-semibold text-color">
          {{ $t(`system.connections.capabilities.${group.key}`) }}
        </span>
        <span class="text-xs font-medium text-muted-color">{{ group.items.length }}</span>
      </h3>
      <p class="text-xs text-muted-color whitespace-normal break-words -mt-1">
        {{ $t(`system.connections.capabilities.hints.${group.key}`) }}
      </p>

      <ul class="grid gap-2 items-start grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
        <li
          v-for="item in group.items"
          :key="item.key"
          class="flex flex-col gap-0.5 rounded-lg border border-surface px-3 py-2 min-w-0 transition-colors hover:bg-emphasis hover:border-primary"
          data-test-id="connector-capability"
        >
          <span class="text-sm font-medium text-color whitespace-normal break-words">
            {{ item.label }}
          </span>
          <span
            v-if="item.description"
            class="text-xs text-muted-color whitespace-normal break-words"
            data-test-id="connector-capability-description"
          >
            {{ expanded[item.key] ? item.description : firstSentence(item.description) }}
            <button
              v-if="firstSentence(item.description) !== item.description"
              type="button"
              class="text-primary hover:underline ml-0.5"
              data-test-id="connector-capability-more"
              @click="expanded[item.key] = !expanded[item.key]"
            >
              {{
                expanded[item.key]
                  ? $t('system.connections.capabilities.less')
                  : $t('system.connections.capabilities.more')
              }}
            </button>
          </span>
          <span v-if="item.calls?.length" class="flex items-center gap-1 flex-wrap mt-0.5">
            <CTypeChip v-for="call in item.calls" :key="call" :label="callLabel(call)" />
          </span>
        </li>
      </ul>
    </section>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, reactive } from 'vue'
import { useI18n } from 'vue-i18n'

// What a connector brings: the functions automations can call, the events
// that can trigger them, and the resources it reads and writes with the calls
// each one allows. A group with nothing in it is left out.
const props = defineProps({
  connection: { type: Object, required: true },
})

const { CTypeChip } = components
const { t, te } = useI18n()

// A catalogue description's first sentence; the rest opens on request.
const firstSentence = text => {
  const m = String(text || '').match(/^.*?[.!?](?=\s|$)/)
  return m ? m[0] : String(text || '')
}
const expanded = reactive({})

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
