<template>
  <CDialog
    :visible="!!connector"
    :title="$t(`${BASE}.confirmTitle`, { name })"
    size="md"
    @update:visible="v => v || $emit('cancel')"
  >
    <div class="flex flex-col gap-4" data-test-id="connector-update-message">
      <p class="m-0 whitespace-normal break-words">{{ $t(`${BASE}.confirm`, { name }) }}</p>
      <section
        v-for="group in groups"
        :key="group.change"
        class="flex flex-col gap-1.5"
        :data-test-id="`connector-update-${group.change}`"
      >
        <span class="flex items-center gap-2">
          <CPill :tone="TONES[group.change]">{{ $t(`${BASE}.changes.${group.change}`) }}</CPill>
          <span class="text-sm text-muted-color">{{ group.items.length }}</span>
        </span>
        <ul class="m-0 ps-5 list-disc text-sm columns-1 sm:columns-2 gap-6">
          <li v-for="(item, i) in group.items" :key="i" class="break-inside-avoid break-words">
            {{ item }}
          </li>
        </ul>
      </section>
    </div>
    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.label.cancel')"
          severity="secondary"
          text
          size="small"
          data-test-id="connector-update-cancel"
          @click="$emit('cancel')"
        />
        <Button
          :label="$t('system.connections.list.update')"
          icon="pi pi-refresh"
          size="small"
          :loading="busy"
          data-test-id="connector-update-accept"
          @click="$emit('accept')"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

// The Update dialog of a library connector: what an update does, then what
// its newer definition adds, changes and removes, one section each with the
// operations, triggers, resources and connection parts it touches.
const props = defineProps({
  connector: { type: Object, default: null },
  busy: { type: Boolean, default: false },
})
defineEmits(['accept', 'cancel'])

const { CDialog, CPill } = components
const { t, te } = useI18n()

const BASE = 'system.connections.update'
const TONES = { added: 'positive', changed: 'attention', removed: 'negative' }
const KINDS = ['added', 'changed', 'removed']
const NAMED = ['operations', 'triggers', 'resources']

const name = computed(() => props.connector?.meta?.short || props.connector?.handle || '')

const partLabel = part => (te(`${BASE}.parts.${part}`) ? t(`${BASE}.parts.${part}`) : part)

// Named parts first (operations, triggers, resources), each by its names, then
// the connection's other parts by their label.
const rank = part => (NAMED.includes(part) ? NAMED.indexOf(part) : NAMED.length)

const groups = computed(() =>
  KINDS.map(change => ({
    change,
    items: (props.connector?.updateChanges || [])
      .filter(c => c.change === change)
      .sort((a, b) => rank(a.part) - rank(b.part))
      .flatMap(c => (c.names?.length ? c.names : [partLabel(c.part)])),
  })).filter(g => g.items.length),
)
</script>
