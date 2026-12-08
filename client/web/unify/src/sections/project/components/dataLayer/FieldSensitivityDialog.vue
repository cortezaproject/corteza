<template>
  <CDialog
    :visible="!!field"
    data-test-id="dl-sensitivity-dialog"
    @update:visible="$event || $emit('close')"
  >
    <template #header>
      <div class="flex items-start gap-3 min-w-0">
        <span
          class="w-9 h-9 rounded-lg grid place-items-center shrink-0"
          :class="tile(resourceKind('system:project-sensitive-data').hue)"
        >
          <i class="pi pi-eye-slash" />
        </span>
        <div class="min-w-0 flex flex-col gap-1">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-lg font-semibold text-color whitespace-normal break-words">
              {{ entry ? entry.name || t('project.console.sensitiveData.untitled') : missTitle }}
            </span>
            <StatusPill v-if="entry" :tone="LEVEL_TONE[entry.level]">
              {{ label('levels', entry.level) }}
            </StatusPill>
            <CPill v-else tone="blue" variant="outline">
              {{ t('project.console.dataLayer.sensitivity.byDefault', { level: internal }) }}
            </CPill>
          </div>
          <span class="text-description">
            {{
              entry
                ? [label('categories', entry.category), label('statuses', entry.status)].join(' · ')
                : t('project.console.dataLayer.sensitivity.missSub')
            }}
          </span>
        </div>
      </div>
    </template>

    <div v-if="field" class="flex flex-col gap-5">
      <div class="flex flex-wrap items-center gap-2">
        <span class="text-xs font-bold tracking-widest uppercase text-muted-color">
          {{ t('project.console.dataLayer.sensitivity.field') }}
        </span>
        <span class="text-item-title">{{ moduleName }} › {{ field.label || field.name }}</span>
        <span class="flex-1" />
        <span class="inline-flex items-center gap-1.5 text-xs font-semibold text-muted-color">
          <i class="pi pi-lock text-xs" />
          {{ t('project.console.dataLayer.sensitivity.readOnly') }}
        </span>
      </div>

      <p
        v-if="!entry"
        class="m-0 p-4 rounded-lg border border-dashed border-blue-300 dark:border-blue-800 bg-blue-50 dark:bg-blue-950/30 text-sm text-color"
        data-test-id="dl-sensitivity-miss"
      >
        {{ t('project.console.dataLayer.sensitivity.missText', { level: internal }) }}
      </p>

      <template v-else>
        <dl
          class="m-0 grid grid-cols-[minmax(7rem,max-content)_minmax(0,1fr)] gap-x-4 gap-y-2.5"
          data-test-id="dl-sensitivity-facts"
        >
          <template v-for="f in facts" :key="f.key">
            <dt class="text-sm font-semibold uppercase tracking-wide text-muted-color pt-0.5">
              {{ t(`project.console.sensitiveData.fields.${f.key}`) }}
            </dt>
            <dd class="m-0 text-base text-color whitespace-normal break-words">
              {{ f.value || t('project.console.dataLayer.sensitivity.none') }}
            </dd>
          </template>
        </dl>

        <div class="flex flex-col gap-2">
          <span class="text-xs font-bold tracking-widest uppercase text-muted-color">
            {{ t('project.console.sensitiveData.columns.locations') }}
          </span>
          <div
            v-for="l in entry.locations"
            :key="l.id"
            class="flex items-center gap-2 px-3 py-2 rounded-md border text-sm"
            :class="
              isFieldLocation(l, module, field)
                ? 'border-teal-300 dark:border-teal-700 bg-teal-50 dark:bg-teal-950/30 font-semibold text-color'
                : 'border-surface bg-emphasis/40 text-color'
            "
            data-test-id="dl-sensitivity-location"
          >
            <span class="flex-1 min-w-0 whitespace-normal break-words">
              {{ [l.place, l.field].filter(Boolean).join(' · ') }}
            </span>
            <span class="shrink-0 text-xs font-medium text-muted-color">
              {{ label('locationKinds', l.kind) }}
            </span>
          </div>
        </div>
      </template>
    </div>

    <template #footer>
      <Button
        size="small"
        :label="t('general.label.close')"
        severity="secondary"
        outlined
        @click="$emit('close')"
      />
      <Button
        size="small"
        :label="
          entry
            ? t('project.console.dataLayer.sensitivity.openEntry')
            : t('project.console.dataLayer.sensitivity.openRegister')
        "
        icon="pi pi-arrow-right"
        icon-pos="right"
        data-test-id="dl-sensitivity-open"
        as="router-link"
        :to="registerRoute"
        @click="closeOnPlainClick"
      />
    </template>
  </CDialog>
</template>

<script setup>
import { components, resourceKind, tile } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { formatDay } from '../../utils/time'
import { listedName } from '../../config/people'
import { isFieldLocation, LEVEL_TONE } from '../../config/sensitiveData'
import StatusPill from '../StatusPill.vue'

// Read-only summary of the Sensitive Data Registry entry that classifies a
// Data Layer field: its facts and every place it appears, this field
// marked, with a way through to the entry. A field no entry lists says it
// is Internal by default and leads to the register.
const props = defineProps({
  // The field shown; the dialog is open while it is set.
  field: { type: Object, default: null },
  module: { type: Object, required: true },
  entry: { type: Object, default: null },
  members: { type: Array, default: () => [] },
})

const emit = defineEmits(['close'])

const { CPill } = components
const { t, te, locale } = useI18n()
const route = useRoute()

const moduleName = computed(() => props.module.name || props.module.handle)
const internal = computed(() => t('project.console.sensitiveData.levels.internal'))
const missTitle = computed(() => t('project.console.dataLayer.sensitivity.missTitle'))

// A key's label, or the stored value itself when it is not one of ours.
const label = (group, key) => {
  const path = `project.console.sensitiveData.${group}.${key}`
  return key && te(path) ? t(path) : key || '—'
}

const list = a => (a || []).join(', ')

const facts = computed(() => {
  const e = props.entry
  const ownerOf = id => props.members.find(m => m.id === id)
  const owner = ownerOf(e.ownerID)
    ? listedName(e.ownerID, ownerOf, t('project.console.people.hidden'))
    : ''
  const reviewed = e.reviewedAt
    ? t('project.console.sensitiveData.reviewedOn', { when: formatDay(e.reviewedAt, locale.value) })
    : ''
  return [
    { key: 'description', value: e.description },
    { key: 'subject', value: e.subject },
    { key: 'purpose', value: e.purpose },
    { key: 'source', value: e.source },
    { key: 'owner', value: [owner, reviewed].filter(Boolean).join(' · ') },
    { key: 'roles', value: list(e.roles) },
    { key: 'retention', value: e.retention },
    { key: 'deletion', value: e.deletion },
    { key: 'controls', value: list(e.controls) },
    { key: 'recipients', value: list(e.recipients) },
  ]
})

const registerRoute = computed(() => {
  const panel = props.entry?.id
  return {
    name: 'project.stage',
    params: { ...route.params, stage: 'context', section: 'sensitiveData' },
    query: panel ? { panel } : {},
  }
})

// A plain click goes there in this tab; a modified one opens a tab and
// leaves the dialog open.
const closeOnPlainClick = e => {
  if (!(e.ctrlKey || e.metaKey || e.shiftKey)) emit('close')
}
</script>
