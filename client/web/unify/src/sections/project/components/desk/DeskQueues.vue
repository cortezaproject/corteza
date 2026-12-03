<template>
  <CPanel flush data-test-id="desk-settings-queues">
    <div
      class="hidden md:flex items-center gap-4 px-4 py-2 border-b border-surface text-xs font-bold uppercase tracking-wide text-muted-color"
    >
      <span style="flex: 2 1 14rem">{{ $t(`${S}.queue`) }}</span>
      <span style="flex: 1 1 12rem">{{ $t(`${S}.owner`) }}</span>
      <span style="flex: 1 1 10rem">{{ $t(`${S}.review`) }}</span>
    </div>
    <div class="divide-y divide-surface">
      <div
        v-for="q in rows"
        :key="q.value"
        class="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3"
        :data-test-id="`desk-queue-${q.value}`"
      >
        <CEntityLabel
          size="sm"
          :icon="q.icon"
          :hue="q.hue"
          :subtitle="q.category"
          style="flex: 2 1 14rem"
        >
          <template #title>{{ q.name }}</template>
        </CEntityLabel>
        <span class="min-w-0" style="flex: 1 1 12rem">
          <CInputUser
            v-if="editable"
            :model-value="q.ownerID"
            :placeholder="$t(`${S}.noOwner`)"
            :data-test-id="`desk-queue-${q.value}-owner`"
            class="w-full"
            @update:model-value="set(q.value, { ownerID: $event || '' })"
          />
          <CUserAvatar
            v-else-if="q.ownerID"
            :userID="q.ownerID"
            :name="userName(q.ownerID)"
            :hidden="isHidden(q.ownerID, store.userById)"
            with-name
          />
          <span v-else class="text-sm text-muted-color">{{ $t(`${S}.noOwner`) }}</span>
        </span>
        <span class="min-w-0" style="flex: 1 1 10rem">
          <CInputSelect
            v-if="editable"
            :model-value="q.reviewOn || null"
            :options="reviewOptions(q.reviewOn)"
            option-label="label"
            option-value="value"
            :placeholder="$t(`${S}.noReview`)"
            show-clear
            :aria-label="$t(`${S}.reviewOf`, { queue: q.name })"
            class="w-full"
            :data-test-id="`desk-queue-${q.value}-review`"
            @update:model-value="set(q.value, { reviewOn: $event || '' })"
          />
          <span v-else class="text-sm" :class="q.reviewOn ? '' : 'text-muted-color'">
            {{ q.reviewOn ? monthLabel(q.reviewOn, locale) : $t(`${S}.noReview`) }}
          </span>
        </span>
      </div>
    </div>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { monthLabel, monthsFrom } from '../../config/desk'
import { isHidden, listedName } from '../../config/people'
import { queuesOf, stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'

// Desk settings › Queues: who owns each queue and when its handling is next
// reviewed, as a draft the Save bar writes.
const { CEntityLabel, CInputSelect, CInputUser, CPanel, CUserAvatar } = components

const props = defineProps({
  // The draft: each queue's settings by the queue as a request stores it.
  queues: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})
const emit = defineEmits(['update'])

const S = 'project.console.desk.settings.queues'
const { t, locale } = useI18n()
const store = useConsoleStore()

const categories = stageByKey('manage').sections.filter(s => s.group === 'categories')
const rows = computed(() =>
  categories.flatMap(c =>
    queuesOf(c.key).map(q => ({
      ...q,
      name: t(q.labelKey),
      category: t(c.labelKey),
      icon: c.subs.find(s => s.key === q.key)?.icon || c.icon,
      hue: c.hue,
      ...props.queues[q.value],
    })),
  ),
)

const userName = id => listedName(id, store.userById, t('project.console.people.hidden'))

const MONTHS = monthsFrom(new Date(), 18)
const reviewOptions = current =>
  [...new Set([...(current && !MONTHS.includes(current) ? [current] : []), ...MONTHS])].map(
    value => ({ value, label: monthLabel(value, locale.value) }),
  )

const set = (queue, patch) =>
  emit('update', {
    ...props.queues,
    [queue]: { ownerID: '', reviewOn: '', ...props.queues[queue], ...patch },
  })
</script>
