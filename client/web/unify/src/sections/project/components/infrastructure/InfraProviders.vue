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
        <Button
          v-if="!loading && !failed && canEdit"
          :label="$t(`${BASE}.add`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="ip-new"
          @click="adding = true"
        />
        <CompanionLauncher
          v-if="!loading && !failed"
          :flow="FLOW"
          :project="project"
          :editable="canEdit"
        />
      </div>
    </Teleport>

    <CDialog
      v-model:visible="adding"
      :title="$t(`${BASE}.add`)"
      size="md"
      data-test-id="ip-new-dialog"
    >
      <AddRow
        :placeholder="$t(`${BASE}.addPlaceholder`)"
        :label="$t(`${BASE}.addSubmit`)"
        :suggestions="suggestions"
        :valid="name => canAddEntry(infra, name)"
        :disabled="saving"
        test-id="ip-add"
        @add="add"
      />
    </CDialog>

    <CompanionBanner :flow="FLOW" :project="project" />

    <p
      v-if="!loading && !failed && !canEdit"
      class="flex items-start gap-2 text-description"
      data-test-id="ip-read-only"
    >
      <i class="pi pi-lock mt-0.5" />
      <span>
        {{ $t(`${BASE}.${project.status === 'draft' ? 'readOnly' : 'readOnlyPublished'}`) }}
      </span>
    </p>

    <CCardGrid v-if="loading" :max-columns="1" loading :skeletons="2" data-test-id="ip-loading" />

    <CEmptyState v-else-if="failed" data-test-id="ip-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <PanelBody v-else class="flex flex-col gap-3 lg:gap-4">
      <CCard :title="$t(`${BASE}.title`)" :subtitle="$t(`${BASE}.lead`)" data-test-id="ip-entries">
        <div class="flex flex-col gap-3">
          <p
            v-if="!infra.entries.length"
            class="px-4 py-6 text-center whitespace-normal break-words rounded-lg border border-dashed border-surface"
            data-test-id="ip-none"
          >
            {{ $t(`${BASE}.none`) }}
          </p>
          <div v-else class="flex flex-col gap-3">
            <div
              v-for="e in infra.entries"
              :key="e.id"
              class="flex flex-col gap-2"
              :data-test-id="`ip-entry-${e.id}`"
            >
              <CChoiceCard
                :model-value="e.production"
                :disabled="!canEdit || saving"
                :input-id="`ip-check-${e.id}`"
                :hint="$t(`${BASE}.${e.production ? 'runsProduction' : 'notProduction'}`)"
                :data-test-id="`ip-row-${e.id}`"
                @update:model-value="save(setProduction(infra, e.id, $event))"
              >
                <span data-test-id="ip-name">{{ e.name }}</span>
                <template v-if="canEdit" #end>
                  <Button
                    icon="pi pi-trash"
                    size="small"
                    severity="danger"
                    variant="outlined"
                    :aria-label="$t(`${BASE}.remove`, { name: e.name })"
                    v-tooltip.top="$t(`${BASE}.remove`, { name: e.name })"
                    :disabled="saving"
                    class="shrink-0 whitespace-nowrap"
                    :data-test-id="`ip-remove-${e.id}`"
                    @click="save(removeEntry(infra, e.id))"
                  />
                </template>
              </CChoiceCard>

              <div
                v-if="canEdit"
                class="grid gap-2 sm:grid-cols-[auto_minmax(0,1fr)] items-start pl-3.5"
                :data-test-id="`ip-continuity-${e.id}`"
              >
                <CInputChoices
                  :model-value="e.selfHosted"
                  :options="hostingOptions"
                  option-label="label"
                  option-value="value"
                  option-test-id="testId"
                  buttons
                  :label="$t(`${BASE}.hosting`)"
                  :disabled="saving"
                  :data-test-id="`ip-hosting-${e.id}`"
                  @update:model-value="save(setSelfHosted(infra, e.id, $event))"
                />
                <CFormGroup :input-id="`ip-failover-${e.id}`" :label="$t(`${BASE}.failover`)">
                  <InputText
                    :id="`ip-failover-${e.id}`"
                    v-model="failovers[e.id]"
                    :placeholder="$t(`${BASE}.failoverPlaceholder`)"
                    :disabled="saving"
                    :data-test-id="`ip-failover-${e.id}`"
                    @blur="saveFailover(e)"
                    @keydown.enter="saveFailover(e)"
                  />
                </CFormGroup>
              </div>
              <p
                v-else
                class="text-caption whitespace-normal break-words pl-3.5"
                :data-test-id="`ip-continuity-${e.id}`"
              >
                {{ continuityLine(e) }}
              </p>

              <CNotice
                v-if="lacksFailover(e)"
                tone="attention"
                :data-test-id="`ip-no-failover-${e.id}`"
              >
                {{ $t(`${BASE}.noFailover`) }}
              </CNotice>
            </div>
          </div>
        </div>
      </CCard>

      <CInputToggleCard
        :model-value="infra.backup"
        :label="$t(`${BASE}.backupTitle`)"
        :description="$t(`${BASE}.backupLead`)"
        :disabled="!canEdit || saving"
        class="bg-surface shadow-sm"
        data-test-id="ip-backup-toggle"
        @update:model-value="save({ ...infra, backup: $event })"
      />

      <CCard
        v-if="infra.backup"
        :title="$t(`${BASE}.backupAtTitle`)"
        :subtitle="$t(`${BASE}.backupAtLead`)"
        data-test-id="ip-backup-at"
      >
        <div class="flex flex-col gap-3">
          <p v-if="!infra.entries.length" class="whitespace-normal break-words">
            {{ $t(`${BASE}.backupAtNone`) }}
          </p>

          <div v-else class="flex flex-col gap-2">
            <CChoiceCard
              v-for="e in infra.entries"
              :key="e.id"
              :model-value="infra.backupAt.includes(e.id)"
              :disabled="!canEdit || saving"
              :input-id="`ip-backup-at-check-${e.id}`"
              :label="e.name"
              :data-test-id="`ip-backup-at-${e.id}`"
              @update:model-value="save(toggleBackupAt(infra, e.id, $event))"
            >
              <template v-if="e.production" #end>
                <CPill tone="neutral">{{ $t(`${BASE}.runsProductionTag`) }}</CPill>
              </template>
            </CChoiceCard>
          </div>

          <p
            class="text-xs whitespace-normal break-words"
            :class="standing.key === 'offProduction' ? '' : 'text-amber-700 dark:text-amber-400'"
            data-test-id="ip-backup-note"
          >
            {{ $t(`${BASE}.backupNote.${standing.key}`, { names: standing.names }) }}
          </p>
        </div>
      </CCard>
    </PanelBody>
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
  lacksFailover,
  normalizeInfrastructure,
  productionCount,
  removeEntry,
  setFailover,
  setProduction,
  setSelfHosted,
  toggleBackupAt,
  untakenSuggestions,
} from '../../config/infrastructure'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import CompanionLauncher from '../../companion/CompanionLauncher.vue'
import AddRow from '../../companion/kinds/AddRow.vue'
import { useCompanionStore } from '../../stores/companion'
import PanelBody from '../shared/PanelBody.vue'
import SectionLead from '../shared/SectionLead.vue'

// Setup › Infrastructure Providers: what the project declares it runs on,
// whether each entry runs production, is self-hosted or managed and where it
// fails over to, and where its backups are held. Every change saves the whole
// declaration at once, a failover target when its field is left; changing it
// takes a draft and Edit on Setup › Infrastructure Providers.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.infraProviders'
const FLOW = '1.6'

const { CCard, CCardGrid, CDialog, CEmptyState, CInputChoices, CInputToggleCard, CNotice, CPill } =
  components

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

const hostingOptions = computed(() =>
  [false, true].map(value => ({
    value,
    label: t(`${BASE}.${value ? 'selfHosted' : 'managed'}`),
    testId: `ip-hosting-${value ? 'self' : 'managed'}`,
  })),
)

// What a reader sees of an entry's hosting and failover.
const continuityLine = e =>
  t(`${BASE}.continuity`, {
    hosting: t(`${BASE}.${e.selfHosted ? 'selfHosted' : 'managed'}`),
    failover: e.failover || t(`${BASE}.noFailoverDeclared`),
  })

// The failover fields as typed, by entry; each follows the saved declaration.
const failovers = ref({})

watch(
  infra,
  now => {
    failovers.value = Object.fromEntries(now.entries.map(e => [e.id, e.failover]))
  },
  { immediate: true },
)

// Saves entry e's typed failover when it differs; a refused save puts the
// saved one back in the field.
const saveFailover = async e => {
  const typed = String(failovers.value[e.id] ?? '').trim()
  if (saving.value || typed === e.failover) return
  if (!(await save(setFailover(infra.value, e.id, typed)))) failovers.value[e.id] = e.failover
}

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

// Whether the New infrastructure provider dialog is open.
const adding = ref(false)

const add = name => {
  if (!canAddEntry(infra.value, name)) return
  adding.value = false
  save(addEntry(infra.value, name))
}
</script>
