<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="desk-settings">
    <CNotice v-if="!canEdit" tone="neutral" data-test-id="desk-settings-read-only">
      {{ $t(`${S}.readOnly`) }}
    </CNotice>
    <SectionLead :text="$t(`${S}.queues.lead`)" />

    <CPanel flush data-test-id="desk-settings-queues">
      <div
        class="hidden md:flex items-center gap-4 px-4 py-2 border-b border-surface text-xs font-bold uppercase tracking-wide text-muted-color"
      >
        <span style="flex: 2 1 14rem">{{ $t(`${S}.queues.queue`) }}</span>
        <span style="flex: 1 1 12rem">{{ $t(`${S}.queues.owner`) }}</span>
        <span style="flex: 1 1 10rem">{{ $t(`${S}.queues.review`) }}</span>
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
            <OwnerSelect
              v-if="canEdit"
              :model-value="q.ownerID"
              :members="people"
              :placeholder="$t(`${S}.queues.noOwner`)"
              :disabled="saving === q.value"
              :test-id="`desk-queue-${q.value}-owner`"
              class="w-full"
              @update:model-value="save(q.value, { ownerID: $event })"
            />
            <CUserAvatar
              v-else-if="q.ownerID"
              :userID="q.ownerID"
              :name="userName(q.ownerID)"
              with-name
            />
            <span v-else class="text-sm text-muted-color">{{ $t(`${S}.queues.noOwner`) }}</span>
          </span>
          <span class="min-w-0" style="flex: 1 1 10rem">
            <Select
              v-if="canEdit"
              :model-value="q.reviewOn || null"
              :options="reviewOptions(q.reviewOn)"
              option-label="label"
              option-value="value"
              :placeholder="$t(`${S}.queues.noReview`)"
              show-clear
              :disabled="saving === q.value"
              :aria-label="$t(`${S}.queues.reviewOf`, { queue: q.name })"
              class="w-full"
              :data-test-id="`desk-queue-${q.value}-review`"
              @update:model-value="save(q.value, { reviewOn: $event || '' })"
            />
            <span v-else class="text-sm" :class="q.reviewOn ? '' : 'text-muted-color'">
              {{ q.reviewOn ? monthLabel(q.reviewOn, locale) : $t(`${S}.queues.noReview`) }}
            </span>
          </span>
        </div>
      </div>
    </CPanel>
  </div>
</template>

<script setup>
import { components, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { monthLabel, monthsFrom } from '../../config/desk'
import { queuesOf, stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import OwnerSelect from '../shared/OwnerSelect.vue'
import SectionLead from '../shared/SectionLead.vue'

// Desk settings › Queues: who owns each queue and when its handling is next
// reviewed. Whoever may manage the organisation's settings changes them; the
// rest of the desk reads them.
const { CEntityLabel, CNotice, CPanel, CUserAvatar } = components
const S = 'project.console.desk.settings'
const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const store = useConsoleStore()
const rbac = useRBACStore()

const canEdit = computed(() => rbac.can('system/', 'settings.manage'))

const categories = stageByKey('manage').sections.filter(s => s.group === 'categories')

const rows = computed(() =>
  categories.flatMap(c =>
    queuesOf(c.key).map(q => ({
      ...q,
      name: t(q.labelKey),
      category: t(c.labelKey),
      icon: c.subs.find(s => s.key === q.key)?.icon || c.icon,
      hue: c.hue,
      ...store.deskQueues[q.value],
    })),
  ),
)

const userName = id => store.userById(id)?.name || id

// The organisation's people, for an owner to be picked from.
const people = ref([])
const loadPeople = async () => {
  const { set = [] } = await $SystemAPI.userList({ limit: 500 })
  people.value = set.map(u => ({
    id: String(u.userID),
    name: u.name || u.handle || u.email,
  }))
}

const MONTHS = monthsFrom(new Date(), 18)
const reviewOptions = current =>
  [...new Set([...(current && !MONTHS.includes(current) ? [current] : []), ...MONTHS])].map(
    value => ({ value, label: monthLabel(value, locale.value) }),
  )

const saving = ref('')
const save = async (queue, patch) => {
  saving.value = queue
  try {
    await store.saveDeskQueue(queue, patch)
  } catch (err) {
    $toast?.toastErrorHandler(t(`${S}.saveFailed`))(err)
  } finally {
    saving.value = ''
  }
}

onMounted(() => {
  store.loadDeskSettings().catch(() => {})
  if (canEdit.value) loadPeople().catch(() => {})
})
</script>
