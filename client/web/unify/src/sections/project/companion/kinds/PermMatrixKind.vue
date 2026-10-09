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
        <span
          v-for="cap in caps"
          :key="cap"
          class="w-20 flex flex-col items-center gap-1 text-center leading-tight"
        >
          <i :class="CAP_ICON[cap]" class="text-xs" aria-hidden="true" />
          {{ capName(cap) }}
        </span>
      </div>

      <template v-for="row in rows" :key="row.area">
        <div class="flex items-center gap-2 px-3 py-2 border-b border-surface">
          <Button
            :aria-label="expandLabel(row)"
            :aria-expanded="row.open"
            :icon="row.open ? 'pi pi-chevron-down' : 'pi pi-chevron-right'"
            size="small"
            severity="secondary"
            variant="outlined"
            :data-test-id="`companion-expand-${row.area}`"
            @click="$emit('expand', row.area)"
          />
          <div class="flex-1 min-w-0">
            <div class="text-sm font-semibold text-color">{{ row.label }}</div>
            <div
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
            :disabled="readonly"
            :test-id="`companion-cell-${row.area}-${cap}`"
            @toggle="$emit('toggle', row.area, cap)"
          />
        </div>

        <template v-if="row.open">
          <div
            v-for="section in row.sections"
            :key="section.area"
            class="flex items-center gap-2 py-1.5 pl-12 pr-3 border-b border-surface bg-emphasis"
            :data-test-id="`companion-section-${section.area}`"
          >
            <div class="flex-1 min-w-0 flex items-center gap-2 flex-wrap">
              <span class="text-sm text-color">{{ section.label }}</span>
              <StatusPill :tone="section.own ? 'draft' : 'neutral'">
                {{
                  section.own
                    ? $t('project.console.roles.matrix.ownRule')
                    : $t('project.console.roles.matrix.inherits')
                }}
              </StatusPill>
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
              :disabled="readonly"
              :test-id="`companion-cell-${section.area}-${cap}`"
              @toggle="$emit('toggle', section.area, cap)"
            />
          </div>
        </template>
      </template>
    </div>

    <p class="text-xs text-muted-color" data-test-id="companion-perm-note">{{ note }}</p>
  </div>
</template>

<script setup>
import { useI18n } from 'vue-i18n'
import { hue } from '@planetcrust/human-vue'
import { useRoleText } from '../../composables/useRoleText'
import CapCell from '../../components/roles/CapCell.vue'
import { CAP_ICON } from '../../config/projectRoles'
import StatusPill from '../../components/StatusPill.vue'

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
})

defineEmits(['select', 'expand', 'toggle', 'reset'])

const ON = hue('slate').solid + ' border-transparent'

const { t } = useI18n()
const { capName } = useRoleText()

const expandLabel = row =>
  t(`project.console.roles.matrix.${row.open ? 'collapse' : 'expand'}`, { stage: row.label })

const toggleLabel = (cap, area) =>
  t('project.console.roles.matrix.toggle', { cap: capName(cap), area })
</script>
