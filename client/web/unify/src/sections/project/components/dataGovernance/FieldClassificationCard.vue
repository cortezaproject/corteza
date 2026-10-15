<template>
  <section
    class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
    data-test-id="fc-card"
  >
    <div class="flex flex-wrap items-start gap-x-4 gap-y-2">
      <div class="flex items-center gap-2.5 flex-1 min-w-[16rem]">
        <span
          class="w-7 h-7 shrink-0 grid place-items-center rounded-md ring-1"
          :class="[tile.bg, tile.text, tile.ring]"
        >
          <i class="pi pi-tags text-sm" />
        </span>
        <div class="min-w-0">
          <div class="text-base font-semibold text-color">{{ $t(`${T}.title`) }}</div>
          <p class="text-sm text-muted-color">{{ $t(`${T}.text`) }}</p>
        </div>
      </div>
      <CFormGroup :label="$t(`${T}.groupBy`)">
        <ScopeSegment
          v-model="groupBy"
          class="self-start"
          :options="groupOptions"
          test-id="fc-group"
        />
      </CFormGroup>
    </div>

    <p v-if="!rows.length" class="text-sm text-muted-color" data-test-id="fc-empty">
      {{ $t(`${T}.empty`) }}
    </p>

    <div
      v-for="g in groups"
      :key="g.key"
      class="flex flex-col gap-2"
      :data-test-id="`fc-group-${g.key}`"
    >
      <div class="flex items-center gap-2">
        <template v-if="g.module">
          <i
            :class="[identityOf(g.module).icon, hueOf(identityOf(g.module).hue).text]"
            class="text-xs"
          />
          <span class="text-sm font-semibold text-color whitespace-normal break-words">
            {{ g.module.name }}
          </span>
          <ResourceChip
            v-if="kbModules.has(g.module.id)"
            icon="pi pi-book"
            hue="violet"
            :label="$t(`${T}.knowledgeBase`)"
          />
        </template>
        <template v-else>
          <span class="w-2 h-2 rounded-full" :class="hueOf(LEVEL_HUE[g.level]).solid" />
          <span class="text-sm font-semibold text-color">{{ levelLabel(g.level) }}</span>
        </template>
        <span class="text-xs text-muted-color">
          {{ $t(`${T}.fieldCount`, { count: g.rows.length }, g.rows.length) }}
        </span>
      </div>

      <ul class="flex flex-col gap-1.5">
        <li
          v-for="r in g.rows"
          :key="`${r.module.id}-${r.field.name}`"
          class="flex flex-wrap items-center gap-x-3 gap-y-2 rounded-lg border border-surface px-3 py-2 transition-colors hover:bg-emphasis"
          :data-test-id="`fc-row-${r.module.id}-${r.field.name}`"
        >
          <div class="flex flex-wrap items-center gap-1.5 flex-1 min-w-[12rem]">
            <template v-if="!g.module">
              <ModuleChip :module="r.module" />
              <ResourceChip
                v-if="kbModules.has(r.module.id)"
                icon="pi pi-book"
                hue="violet"
                :label="$t(`${T}.knowledgeBase`)"
              />
            </template>
            <FieldChips :fields="[r.field]" :test-id="`fc-field-${r.module.id}-${r.field.name}`" />
          </div>
          <button
            v-if="personalCollected"
            type="button"
            :disabled="!editable || busy.has(rowKey(r))"
            :aria-pressed="isPersonal(r)"
            class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold transition-colors disabled:cursor-default"
            :class="
              isPersonal(r)
                ? hueOf('teal').pill
                : 'bg-emphasis text-muted-color enabled:hover:text-color'
            "
            :data-test-id="`fc-personal-${r.module.id}-${r.field.name}`"
            @click="togglePersonal(r)"
          >
            <i class="pi pi-shield text-[0.7rem]" />
            {{ $t(`${T}.personal.${isPersonal(r) ? 'yes' : 'no'}`) }}
          </button>
          <Select
            :model-value="r.level"
            :options="levelOptions"
            option-label="label"
            option-value="value"
            size="small"
            class="w-48"
            :disabled="!editable || busy.has(rowKey(r))"
            :aria-label="$t(`${T}.levelOf`, { field: r.field.label || r.field.name })"
            :data-test-id="`fc-level-${r.module.id}-${r.field.name}`"
            @update:model-value="setLevel(r, $event)"
          >
            <template #value="{ value }">
              <span class="inline-flex items-center gap-2">
                <span class="w-2 h-2 rounded-full" :class="hueOf(LEVEL_HUE[value]).solid" />
                {{ levelLabel(value) }}
              </span>
            </template>
            <template #option="{ option }">
              <span class="inline-flex items-center gap-2">
                <span class="w-2 h-2 rounded-full" :class="hueOf(LEVEL_HUE[option.value]).solid" />
                {{ option.label }}
              </span>
            </template>
          </Select>
        </li>
      </ul>
    </div>
  </section>
</template>

<script setup>
import { hue as hueOf, isHue } from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRecords } from '../../composables/useRecords'
import { moduleIdentity } from '../../config/dataLayer'
import {
  classificationRows,
  FC_LEVELS,
  fieldClassificationFromApi,
  fieldClassificationPayload,
  groupRows,
  knowledgeBaseModules,
  LEVEL_HUE,
} from '../../config/fieldClassification'
import { pickKeys, togglePick } from '../../config/personalData'
import FieldChips from '../shared/FieldChips.vue'
import ModuleChip from '../shared/ModuleChip.vue'
import ResourceChip from '../shared/ResourceChip.vue'
import ScopeSegment from '../ScopeSegment.vue'

// Govern › Data Governance › Classification: every field of every module of
// the version with its sensitivity level, grouped by level or by module, the
// modules a knowledge base is built on tagged; while the version collects
// personal data, each field also says whether a field group declares it
// personal data, and switching that adds it to or removes it from the groups.
// A level is saved the moment it is picked.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  modules: { type: Array, required: true },
  personalCollected: { type: Boolean, default: false },
  // The Personal data field groups, as the section holds them.
  fieldGroups: { type: Object, required: true },
  // The knowledge register entries counted as declared.
  knowledgeEntries: { type: Array, default: () => [] },
})

const { t, te } = useI18n()
const $toast = inject('$toast', null)

const T = 'project.console.fieldClassification'
const tile = hueOf('indigo')

const records = useRecords(toRef(props, 'project'), {
  list: 'projectFieldClassificationList',
  create: 'projectFieldClassificationCreate',
  update: 'projectFieldClassificationUpdate',
  remove: 'projectFieldClassificationDelete',
  idKey: 'projectFieldClassificationID',
  fromApi: fieldClassificationFromApi,
  toPayload: fieldClassificationPayload,
})

onMounted(() =>
  records
    .load()
    .catch(err => $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err)),
)

const groupBy = ref('sensitivity')
const groupOptions = computed(() =>
  ['sensitivity', 'module'].map(key => ({ key, label: t(`${T}.groupOptions.${key}`) })),
)

const rows = computed(() => classificationRows(props.modules, records.items.value))
const groups = computed(() => groupRows(rows.value, groupBy.value))
const kbModules = computed(() => knowledgeBaseModules(props.knowledgeEntries))

const identityOf = m => moduleIdentity(m, isHue)
const levelLabel = level => {
  const path = `${T}.levels.${level}`
  return te(path) ? t(path) : level
}
const levelOptions = computed(() => FC_LEVELS.map(value => ({ value, label: levelLabel(value) })))

// Rows being written, so one write at a time per field.
const busy = reactive(new Set())
const rowKey = r => `${r.module.id}\u001f${r.field.name}`

const run = async (r, write) => {
  if (!props.editable || busy.has(rowKey(r))) return
  busy.add(rowKey(r))
  try {
    await write()
  } catch (err) {
    $toast?.toastErrorHandler(t(`${T}.saveFailed`))(err)
  } finally {
    busy.delete(rowKey(r))
  }
}

const setLevel = (r, level) =>
  run(r, async () => {
    const c = r.classification
    if (level === 'unclassified') {
      if (c) await records.destroy(c.id)
    } else if (c) {
      if (c.level !== level) await records.save({ ...c, level })
    } else {
      await records.save({ id: null, moduleID: r.module.id, fieldName: r.field.name, level })
    }
  })

// Personal data is read off the field groups: a field any group picks.
const personalKeys = computed(
  () => new Set(props.fieldGroups.items.value.flatMap(g => [...pickKeys(g)])),
)
const isPersonal = r => personalKeys.value.has(rowKey(r))

// Switching it on adds the field to the first group, or a new one when there
// is none; switching it off removes it from every group that picks it.
const togglePersonal = r =>
  run(r, async () => {
    const groups = props.fieldGroups.items.value
    if (!isPersonal(r)) {
      const first = groups[0]
      const base = first || { id: null, name: '', picks: [], purposes: [], updatedAt: null }
      await props.fieldGroups.save(togglePick(base, r.module.id, r.field.name, true))
      return
    }
    for (const g of groups.filter(g => pickKeys(g).has(rowKey(r))))
      await props.fieldGroups.save(togglePick(g, r.module.id, r.field.name, false))
  })
</script>
