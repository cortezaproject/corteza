<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="ip-register">
    <SectionLead :text="$t(`${BASE}.blurb`)">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="ip-count"
      >
        {{ $t(`${BASE}.count`, { count: production }, production) }}
      </span>
    </SectionLead>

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
      <section :class="PANEL" data-test-id="ip-entries">
        <p
          v-if="!infra.entries.length"
          class="px-4 py-6 text-sm text-center text-muted-color whitespace-normal break-words"
          data-test-id="ip-none"
        >
          {{ $t(`${BASE}.none`) }}
        </p>
        <ul v-else class="divide-y divide-surface">
          <li
            v-for="e in infra.entries"
            :key="e.id"
            class="flex items-start gap-3 px-4 py-3"
            :data-test-id="`ip-row-${e.id}`"
          >
            <Checkbox
              :model-value="e.production"
              binary
              :input-id="`ip-check-${e.id}`"
              :disabled="!canEdit || saving"
              class="mt-0.5 shrink-0"
              :data-test-id="`ip-check-${e.id}`"
              @update:model-value="save(setProduction(infra, e.id, $event))"
            />
            <label
              :for="`ip-check-${e.id}`"
              class="flex-1 min-w-0 flex flex-col gap-0.5"
              :class="canEdit ? 'cursor-pointer' : ''"
            >
              <span
                class="text-sm font-semibold text-color whitespace-normal break-words"
                data-test-id="ip-name"
              >
                {{ e.name }}
              </span>
              <span class="text-xs text-muted-color whitespace-normal break-words">
                {{ $t(`${BASE}.${e.production ? 'runsProduction' : 'notProduction'}`) }}
              </span>
            </label>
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
          </li>
        </ul>

        <form
          v-if="canEdit"
          class="flex items-center gap-2 flex-wrap px-4 py-3 border-t border-surface"
          data-test-id="ip-add"
          @submit.prevent="add"
        >
          <AutoComplete
            v-model="draft"
            :suggestions="suggestions"
            :placeholder="$t(`${BASE}.addPlaceholder`)"
            class="flex-1 min-w-[14rem]"
            input-class="w-full"
            :disabled="saving"
            data-test-id="ip-add-input"
            @complete="suggest($event.query)"
          />
          <Button
            type="submit"
            icon="pi pi-plus"
            :label="$t(`${BASE}.add`)"
            :disabled="saving || !canAddEntry(infra, draft)"
            data-test-id="ip-add-button"
          />
        </form>
      </section>

      <section :class="PANEL" class="flex flex-col gap-3 p-4" data-test-id="ip-backup">
        <div class="flex items-start gap-3">
          <label for="ip-backup-toggle" class="flex-1 min-w-0 flex flex-col gap-1">
            <span class="text-sm font-semibold text-color">{{ $t(`${BASE}.backupTitle`) }}</span>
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
        </div>

        <template v-if="infra.backup">
          <div class="flex flex-col gap-1 pt-3 border-t border-surface">
            <span class="text-sm font-semibold text-color">{{ $t(`${BASE}.backupAtTitle`) }}</span>
            <span class="text-xs text-muted-color whitespace-normal break-words">
              {{ $t(`${BASE}.backupAtLead`) }}
            </span>
          </div>

          <p
            v-if="!infra.entries.length"
            class="text-sm text-muted-color whitespace-normal break-words"
          >
            {{ $t(`${BASE}.backupAtNone`) }}
          </p>

          <div v-else class="flex flex-col gap-2">
            <label
              v-for="e in infra.entries"
              :key="e.id"
              class="flex items-center gap-2 text-sm text-color"
              :class="canEdit ? 'cursor-pointer' : ''"
              :data-test-id="`ip-backup-at-${e.id}`"
            >
              <Checkbox
                :model-value="infra.backupAt.includes(e.id)"
                binary
                :disabled="!canEdit || saving"
                @update:model-value="save(toggleBackupAt(infra, e.id, $event))"
              />
              <span class="flex-1 min-w-0 whitespace-normal break-words">{{ e.name }}</span>
              <CPill v-if="e.production" tone="neutral" variant="outline" class="shrink-0">
                {{ $t(`${BASE}.runsProductionTag`) }}
              </CPill>
            </label>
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
        </template>
      </section>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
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
  suggestionsFor,
  toggleBackupAt,
} from '../../config/infrastructure'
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

const PANEL = 'bg-surface border border-surface rounded-xl overflow-hidden shadow-sm'

const { CEmptyState, CPill } = components

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const infra = ref(emptyInfrastructure())
const loading = ref(true)
const failed = ref(false)
const saving = ref(false)
const draft = ref('')
const suggestions = ref([])

const projectID = computed(() => String(props.project.projectID))
const mayEdit = useAreaCapability(() => props.project, 'setup.infraProviders', 'edit')
const canEdit = computed(() => props.editable && mayEdit.value)

const production = computed(() => productionCount(infra.value))
const standing = computed(() => backupStanding(infra.value))

const suggest = query => {
  suggestions.value = suggestionsFor(infra.value, query)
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

const add = async () => {
  if (!canAddEntry(infra.value, draft.value)) return
  if (await save(addEntry(infra.value, draft.value))) draft.value = ''
}
</script>
