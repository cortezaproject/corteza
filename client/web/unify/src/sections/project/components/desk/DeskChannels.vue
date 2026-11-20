<template>
  <CPanel flush data-test-id="desk-channels">
    <div class="flex flex-col gap-0.5 px-4 pt-4 pb-3">
      <span class="text-item-title">{{ $t(`${S}.title`) }}</span>
      <span class="text-caption whitespace-normal break-words">{{ $t(`${S}.hint`) }}</span>
    </div>
    <div
      class="hidden md:flex items-center gap-4 px-4 py-2 border-y border-surface text-xs font-bold uppercase tracking-wide text-muted-color"
    >
      <span style="flex: 2 1 12rem">{{ $t(`${S}.channel`) }}</span>
      <span style="flex: 0 0 6rem">{{ $t(`${S}.enabled`) }}</span>
      <span style="flex: 0 0 7rem">{{ $t(`${S}.live`) }}</span>
      <span style="flex: 1 1 8rem">{{ $t(`${S}.usedBy`) }}</span>
      <span v-if="editable" style="flex: 0 0 2.5rem" />
    </div>
    <div class="divide-y divide-surface">
      <div
        v-for="(c, i) in channels"
        :key="c.id || `new-${i}`"
        class="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3"
        :data-test-id="`desk-channel-${c.id || `new-${i}`}`"
      >
        <span class="min-w-0" style="flex: 2 1 12rem">
          <InputText
            v-if="editable"
            :model-value="c.name"
            :placeholder="$t(`${S}.namePlaceholder`)"
            :aria-label="$t(`${S}.channel`)"
            :invalid="!c.name.trim()"
            fluid
            size="small"
            data-test-id="desk-channel-name"
            @update:model-value="set(i, { name: $event })"
          />
          <span v-else class="text-sm text-color whitespace-normal break-words">{{ c.name }}</span>
        </span>
        <span class="flex items-center" style="flex: 0 0 6rem">
          <ToggleSwitch
            :model-value="c.enabled"
            :disabled="!editable || (c.enabled && enabledCount === 1)"
            :aria-label="$t(`${S}.enabledOf`, { name: c.name })"
            data-test-id="desk-channel-enabled"
            @update:model-value="set(i, { enabled: $event })"
          />
        </span>
        <span class="flex items-center" style="flex: 0 0 7rem">
          <ToggleSwitch
            :model-value="c.liveContact"
            :disabled="!editable"
            :aria-label="$t(`${S}.liveOf`, { name: c.name })"
            data-test-id="desk-channel-live"
            @update:model-value="set(i, { liveContact: $event })"
          />
        </span>
        <span
          class="text-sm text-muted-color"
          style="flex: 1 1 8rem"
          data-test-id="desk-channel-used"
        >
          {{ usedText(c) }}
        </span>
        <span v-if="editable" class="flex justify-end" style="flex: 0 0 2.5rem">
          <Button
            v-tooltip.top="removeTip(c)"
            icon="pi pi-trash"
            severity="secondary"
            text
            size="small"
            :aria-label="$t(`${S}.remove`, { name: c.name })"
            :disabled="!removable(c)"
            data-test-id="desk-channel-remove"
            @click="remove(i)"
          />
        </span>
      </div>
    </div>
    <div v-if="editable" class="px-4 py-3 border-t border-surface">
      <Button
        :label="$t(`${S}.add`)"
        icon="pi pi-plus"
        severity="secondary"
        text
        size="small"
        data-test-id="desk-channel-add"
        @click="add"
      />
    </div>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { intakeChannels } from '../../config/sla'

// Desk settings › Intake: the channels New request offers for how a request
// came in, as a draft the Save bar writes. A live-contact channel is one
// where the agent spoke to the requester. One stays enabled, and one a
// request came in by can be switched off but not removed.
const { CPanel } = components

const props = defineProps({
  // The draft: { channels: [{ id, name, enabled, liveContact }] }.
  intake: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})
const emit = defineEmits(['update'])

const S = 'project.console.desk.settings.channels'
const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI', null)

const channels = computed(() => intakeChannels(props.intake))
const enabledCount = computed(() => channels.value.filter(c => c.enabled).length)

const emitChannels = cc => emit('update', { ...props.intake, channels: cc })
const set = (i, patch) =>
  emitChannels(channels.value.map((c, j) => (j === i ? { ...c, ...patch } : c)))
const add = () =>
  emitChannels([...channels.value, { id: '', name: '', enabled: true, liveContact: false }])
const remove = i => emitChannels(channels.value.filter((_, j) => j !== i))

// How many requests each saved channel has received, across every project
// the caller may read; null until counted or when it cannot be.
const used = ref({})
const count = id =>
  $SystemAPI
    ?.projectRequestDeskList({ channel: id, limit: 1, incTotal: true })
    .then(({ filter = {} } = {}) => Number(filter.total) || 0)
    .catch(() => null)
watch(
  () =>
    channels.value
      .map(c => c.id)
      .filter(Boolean)
      .join(' '),
  async ids => {
    const fresh = ids.split(' ').filter(id => id && !(id in used.value))
    if (!fresh.length) return
    const counts = await Promise.all(fresh.map(id => count(id)))
    used.value = { ...used.value, ...Object.fromEntries(fresh.map((id, k) => [id, counts[k]])) }
  },
  { immediate: true },
)

const usedText = c => {
  if (!c.id) return t(`${S}.unsaved`)
  const n = used.value[c.id]
  return n == null ? '—' : t(`${S}.requests`, { count: n }, n)
}
// Only a channel no request came in by goes, and never the last enabled one.
const removable = c => (!c.id || used.value[c.id] === 0) && !(c.enabled && enabledCount.value === 1)
const removeTip = c => (removable(c) ? '' : t(`${S}.keep`))
</script>
