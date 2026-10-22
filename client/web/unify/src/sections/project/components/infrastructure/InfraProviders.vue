<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="ip-register">
    <SectionLead :text="$t(`${BASE}.blurb`)">
      <CPill
        v-if="!loading && !failed"
        :tone="production ? 'purple' : 'red'"
        class="whitespace-nowrap"
        data-test-id="ip-count"
      >
        {{ $t(`${BASE}.count`, { count: production }, production) }}
      </CPill>
    </SectionLead>

    <Teleport :to="paneToolbar" :disabled="!paneToolbar" defer>
      <div
        class="flex items-center gap-2 empty:hidden"
        :class="{ 'border-t border-surface px-3 py-3 lg:px-5': paneToolbar }"
        data-test-id="ip-toolbar"
      >
        <CompanionLauncher
          v-if="!loading && !failed"
          :flow="FLOW"
          :project="project"
          :editable="canEdit"
        />
      </div>
    </Teleport>

    <CompanionBanner :flow="FLOW" :project="project" />

    <p
      v-if="!loading && !failed && !canEdit"
      class="flex items-start gap-2 text-sm text-muted-color whitespace-normal break-words"
      data-test-id="ip-read-only"
    >
      <i class="pi pi-lock mt-0.5" />
      <span>
        {{ $t(`${BASE}.${project.status === 'draft' ? 'readOnly' : 'readOnlyPublished'}`) }}
      </span>
    </p>

    <div v-if="loading" class="flex justify-center py-10" data-test-id="ip-loading">
      <ProgressSpinner />
    </div>

    <CEmptyState v-else-if="failed" data-test-id="ip-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <template v-else>
      <section class="flex flex-col gap-3" data-test-id="ip-entries">
        <PartHeading :title="$t(`${BASE}.title`)" :text="$t(`${BASE}.lead`)" />

        <p
          v-if="!infra.entries.length"
          class="px-4 py-6 text-sm text-center text-muted-color whitespace-normal break-words rounded-lg border border-dashed border-surface"
          data-test-id="ip-none"
        >
          {{ $t(`${BASE}.none`) }}
        </p>
        <div v-else class="flex flex-col gap-2">
          <OptionCard
            v-for="e in infra.entries"
            :key="e.id"
            :on="e.production"
            :disabled="!canEdit || saving"
            :input-id="`ip-check-${e.id}`"
            :label="e.name"
            :meta="$t(`${BASE}.${e.production ? 'runsProduction' : 'notProduction'}`)"
            label-test-id="ip-name"
            :data-test-id="`ip-row-${e.id}`"
            @change="save(setProduction(infra, e.id, $event))"
          >
            <Button
              v-if="canEdit"
              icon="pi pi-trash"
              size="small"
              severity="danger"
              variant="outlined"
              :aria-label="$t(`${BASE}.remove`, { name: e.name })"
              v-tooltip.top="$t(`${BASE}.remove`, { name: e.name })"
              :disabled="saving"
              :data-test-id="`ip-remove-${e.id}`"
              @click="save(removeEntry(infra, e.id))"
            />
          </OptionCard>
        </div>

        <AddRow
          v-if="canEdit"
          :placeholder="$t(`${BASE}.addPlaceholder`)"
          :label="$t(`${BASE}.add`)"
          :suggestions="suggestions"
          :valid="name => canAddEntry(infra, name)"
          :disabled="saving"
          test-id="ip-add"
          @add="add"
        />
      </section>

      <section
        class="flex items-center gap-3 max-w-md p-3.5 rounded-xl border border-surface bg-emphasis"
        data-test-id="ip-backup"
      >
        <label for="ip-backup-toggle" class="flex-1 min-w-0 flex flex-col gap-1">
          <span class="text-xs font-bold uppercase tracking-wider text-muted-color">
            {{ $t(`${BASE}.backupTitle`) }}
          </span>
          <span class="text-xs text-muted-color whitespace-normal break-words">
            {{ $t(`${BASE}.backupLead`) }}
          </span>
        </label>
        <ToggleSwitch
          :model-value="infra.backup"
          input-id="ip-backup-toggle"
          :disabled="!canEdit || saving"
          data-test-id="ip-backup-toggle"
          @update:model-value="save({ ...infra, backup: $event })"
        />
      </section>

      <section
        v-if="infra.backup"
        class="flex flex-col gap-3 p-4 rounded-xl border border-surface bg-emphasis"
        data-test-id="ip-backup-at"
      >
        <div class="flex flex-col gap-1">
          <h3 class="text-sm font-semibold text-color">{{ $t(`${BASE}.backupAtTitle`) }}</h3>
          <p class="text-xs text-muted-color whitespace-normal break-words">
            {{ $t(`${BASE}.backupAtLead`) }}
          </p>
        </div>

        <p
          v-if="!infra.entries.length"
          class="text-sm text-muted-color whitespace-normal break-words"
        >
          {{ $t(`${BASE}.backupAtNone`) }}
        </p>

        <div v-else class="flex flex-col gap-1.5">
          <OptionCard
            v-for="e in infra.entries"
            :key="e.id"
            :on="infra.backupAt.includes(e.id)"
            :disabled="!canEdit || saving"
            :input-id="`ip-backup-at-check-${e.id}`"
            :label="e.name"
            :data-test-id="`ip-backup-at-${e.id}`"
            @change="save(toggleBackupAt(infra, e.id, $event))"
          >
            <CPill v-if="e.production" tone="neutral" class="shrink-0">
              {{ $t(`${BASE}.runsProductionTag`) }}
            </CPill>
          </OptionCard>
        </div>

        <p
          class="text-xs whitespace-normal break-words"
          :class="
            standing.key === 'offProduction'
              ? 'text-muted-color'
              : 'text-amber-700 dark:text-amber-400'
          "
          data-test-id="ip-backup-note"
        >
          {{ $t(`${BASE}.backupNote.${standing.key}`, { names: standing.names }) }}
        </p>
      </section>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAreaCapability } from '../../composables/useAreaCapability'
import {
  addEntry,
  backupStanding,
  canAddEntry,
  emptyInfrastructure,
  normalizeInfrastructure,
  productionCount,
  removeEntry,
  setProduction,
  toggleBackupAt,
  untakenSuggestions,
} from '../../config/infrastructure'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import CompanionLauncher from '../../companion/CompanionLauncher.vue'
import AddRow from '../../companion/kinds/AddRow.vue'
import { useCompanionStore } from '../../stores/companion'
import OptionCard from '../shared/OptionCard.vue'
import PartHeading from '../shared/PartHeading.vue'
import SectionLead from '../shared/SectionLead.vue'

// Setup › Infrastructure Providers: what the project declares it runs on,
// whether each entry runs production, and where its backups are held. Every
// change saves the whole declaration at once; changing it takes a draft and
// Edit on Setup › Infrastructure Providers.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.infraProviders'
const FLOW = '1.6'

const { CEmptyState, CPill } = components

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const paneToolbar = inject('projectPaneToolbar', null)
const companion = useCompanionStore()

const infra = ref(emptyInfrastructure())
const loading = ref(true)
const failed = ref(false)
const saving = ref(false)

const projectID = computed(() => String(props.project.projectID))
const mayEdit = useAreaCapability(() => props.project, 'setup.infraProviders', 'edit')
const canEdit = computed(() => props.editable && mayEdit.value)

const production = computed(() => productionCount(infra.value))
const standing = computed(() => backupStanding(infra.value))

const suggestions = computed(() => untakenSuggestions(infra.value))

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    infra.value = normalizeInfrastructure(
      await $SystemAPI.projectGetInfrastructure({ projectID: projectID.value }),
    )
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

watch(
  () => companion.applying,
  (now, was) => {
    if (was && !now) load()
  },
)

const save = async next => {
  if (!canEdit.value || saving.value) return false
  saving.value = true
  try {
    infra.value = normalizeInfrastructure(
      await $SystemAPI.projectSetInfrastructure({
        projectID: projectID.value,
        entries: next.entries,
        backup: next.backup,
        backupAt: next.backupAt,
      }),
    )
    return true
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.saveFailed`))(err)
    return false
  } finally {
    saving.value = false
  }
}

const add = name => {
  if (canAddEntry(infra.value, name)) save(addEntry(infra.value, name))
}
</script>
