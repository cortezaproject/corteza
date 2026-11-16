<template>
  <div class="flex flex-col gap-3">
    <div v-if="tabs.length" class="flex flex-wrap gap-1.5" role="tablist">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        type="button"
        role="tab"
        :aria-selected="tab.key === current"
        class="inline-flex items-center gap-2 h-8 px-3 rounded-lg text-sm border transition-colors"
        :class="tab.key === current ? ON : 'bg-surface border-surface text-color hover:bg-emphasis'"
        :data-test-id="`companion-perm-tab-${tab.key}`"
        @click="$emit('select', tab.key)"
      >
        <i v-if="tab.icon" :class="tab.icon" class="text-xs" />
        <span class="font-semibold">{{ tab.label }}</span>
        <span
          class="rounded px-1.5 text-xs font-bold"
          :class="tab.key === current ? 'bg-white/20' : 'bg-emphasis text-muted-color'"
          :data-test-id="`companion-perm-badge-${tab.key}`"
        >
          {{
            tab.areas
              ? $t('project.console.companion.roles.perms.areas', { count: tab.areas }, tab.areas)
              : $t('project.console.companion.roles.perms.none')
          }}
        </span>
      </button>
    </div>

    <div
      v-if="rows.length"
      class="border border-surface rounded-lg overflow-hidden"
      data-test-id="companion-matrix"
    >
      <div
        class="flex items-center gap-2 px-3 py-2 bg-emphasis border-b border-surface text-xs font-semibold text-muted-color"
      >
        <span class="flex-1 uppercase tracking-wide">
          {{ $t('project.console.roles.matrix.area') }}
        </span>
        <template v-for="cap in caps" :key="cap">
          <button
            v-if="bulk && !readonly"
            v-tooltip.top="bulkLabel(cap)"
            type="button"
            class="w-32 shrink-0 inline-flex items-center justify-center gap-1.5 whitespace-normal break-words text-start leading-tight rounded-md py-1 hover:bg-[var(--p-content-background)] hover:text-color"
            :aria-label="bulkLabel(cap)"
            :data-test-id="`companion-cap-head-${cap}`"
            @click="$emit('bulk', cap)"
          >
            <span :class="ABBR" class="shrink-0" aria-hidden="true">{{ CAP_ABBR[cap] }}</span>
            {{ capName(cap) }}
          </button>
          <span
            v-else
            class="w-32 shrink-0 inline-flex items-center justify-center gap-1.5 whitespace-normal break-words text-start leading-tight py-1"
            :data-test-id="`companion-cap-head-${cap}`"
          >
            <span :class="ABBR" class="shrink-0" aria-hidden="true">{{ CAP_ABBR[cap] }}</span>
            {{ capName(cap) }}
          </span>
        </template>
      </div>

      <template v-for="row in rows" :key="row.area">
        <div
          class="flex items-center gap-2 px-3 py-2 border-b border-surface hover:bg-emphasis transition-colors"
        >
          <Button
            :aria-label="expandLabel(row)"
            :aria-expanded="row.open"
            :icon="row.open ? 'pi pi-chevron-down' : 'pi pi-chevron-right'"
            size="small"
            severity="secondary"
            variant="text"
            rounded
            :data-test-id="`companion-expand-${row.area}`"
            @click="$emit('expand', row.area)"
          />
          <div
            class="flex-1 min-w-0 self-stretch flex flex-col justify-center cursor-pointer"
            :data-test-id="`companion-row-toggle-${row.area}`"
            @click="$emit('expand', row.area)"
          >
            <div class="text-sm font-semibold text-color">{{ row.label }}</div>
            <div
              v-if="row.note"
              class="text-xs text-muted-color"
              :data-test-id="`companion-stage-note-${row.area}`"
            >
              {{ row.note }}
            </div>
          </div>
          <CapCell
            v-for="cap in caps"
            :key="cap"
            :cap="cap"
            :on="row.caps.includes(cap)"
            own
            :label="toggleLabel(cap, row.label)"
            :tooltip="stageTip(cap, row, row.caps.includes(cap))"
            :disabled="readonly"
            :test-id="`companion-cell-${row.area}-${cap}`"
            @toggle="$emit('toggle', row.area, cap)"
          />
        </div>

        <template v-if="row.open">
          <div
            v-for="section in row.sections"
            :key="section.area"
            class="flex items-center gap-2 py-1.5 ps-12 pe-3 border-b border-surface bg-emphasis"
            :data-test-id="`companion-section-${section.area}`"
          >
            <div class="flex-1 min-w-0 flex items-center gap-2 flex-wrap">
              <span class="text-sm text-color">{{ section.label }}</span>
              <Button
                v-if="section.own && !readonly"
                v-tooltip.bottom="
                  $t('project.console.roles.matrix.resetHint', { stage: row.label })
                "
                :label="$t('project.console.roles.matrix.reset')"
                icon="pi pi-undo"
                size="small"
                severity="secondary"
                variant="text"
                :data-test-id="`companion-section-reset-${section.area}`"
                @click="$emit('reset', section.area)"
              />
            </div>
            <CapCell
              v-for="cap in caps"
              :key="cap"
              :cap="cap"
              :on="section.caps.includes(cap)"
              :own="section.own"
              :label="toggleLabel(cap, section.label)"
              :tooltip="sectionTip(cap, section, row)"
              :disabled="readonly"
              :test-id="`companion-cell-${section.area}-${cap}`"
              @toggle="$emit('toggle', section.area, cap)"
            />
          </div>
        </template>
      </template>
    </div>

    <p v-if="note" class="text-xs text-muted-color" data-test-id="companion-perm-note">
      {{ note }}
    </p>
  </div>
</template>

<script setup>
import { useI18n } from 'vue-i18n'
import { hue } from '@planetcrust/human-vue'
import { useRoleText } from '../../composables/useRoleText'
import CapCell from '../../components/roles/CapCell.vue'
import { CAP_ABBR } from '../../config/projectRoles'

// Step kind `permMatrix`: a tab per role, then that role's capabilities per
// stage; a stage opens to its sections, each inheriting the stage until it
// is given a rule of its own. With no tabs it is one role's matrix, and
// `readonly` only shows it.
defineProps({
  tabs: { type: Array, required: true },
  current: { type: String, default: '' },
  caps: { type: Array, required: true },
  rows: { type: Array, required: true },
  note: { type: String, default: '' },
  readonly: { type: Boolean, default: false },
  // A capability's column header sets it across the matrix.
  bulk: { type: Boolean, default: false },
})

defineEmits(['select', 'expand', 'toggle', 'reset', 'bulk'])

const ON = hue('slate').solid + ' border-transparent'
// A column's capability as the short form its cells and the role chips show.
const ABBR =
  'rounded bg-[var(--p-button-success-background)] px-1 py-0.5 text-[0.625rem] font-bold leading-tight text-[var(--p-button-success-color)]'

const { t } = useI18n()
const { capName } = useRoleText()

const expandLabel = row =>
  t(`project.console.roles.matrix.${row.open ? 'collapse' : 'expand'}`, { stage: row.label })

const bulkLabel = cap => t('project.console.roles.matrix.bulk', { cap: capName(cap) })

const M = 'project.console.roles.matrix.state'

// What a cell means now: allowed or not, and for a section whether that
// is its own rule or inherited from the stage.
const stageTip = (cap, row, on) =>
  t(`${M}.stage.${on ? 'on' : 'off'}`, { cap: capName(cap), area: row.label })

const sectionTip = (cap, section, row) =>
  t(`${M}.${section.own ? 'own' : 'inherited'}.${section.caps.includes(cap) ? 'on' : 'off'}`, {
    cap: capName(cap),
    area: section.label,
    stage: row.label,
  })

const toggleLabel = (cap, area) =>
  t('project.console.roles.matrix.toggle', { cap: capName(cap), area })
</script>
