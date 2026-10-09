<template>
  <div class="p-5 flex flex-col gap-4" data-test-id="cp-register">
    <div class="flex items-start gap-4 flex-wrap">
      <div class="flex-1 min-w-64 flex flex-col gap-1">
        <h3 class="text-base font-semibold text-color">{{ $t(`${BASE}.title`) }}</h3>
        <p class="text-sm text-muted-color whitespace-normal break-words">
          {{ $t(`${BASE}.blurb`) }}
        </p>
      </div>
      <CPill v-if="!loading && !failed" tone="plain" variant="outline" data-test-id="cp-count">
        {{ $t(`${BASE}.count`, counts) }}
      </CPill>
    </div>

    <p
      v-if="!loading && !failed && entries.length && !canEdit"
      class="flex items-start gap-2 text-sm text-muted-color whitespace-normal break-words"
      data-test-id="cp-read-only"
    >
      <i class="pi pi-lock mt-0.5" />
      <span>{{ $t(`${BASE}.readOnly`) }}</span>
    </p>

    <div v-if="loading" class="flex justify-center py-10" data-test-id="cp-loading">
      <ProgressSpinner />
    </div>

    <CEmptyState v-else-if="failed" data-test-id="cp-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!entries.length" data-test-id="cp-empty">
      <span class="whitespace-normal break-words">{{ $t(`${BASE}.none`) }}</span>
    </CEmptyState>

    <template v-else>
      <section
        v-for="group in groups"
        :key="group.key"
        class="flex flex-col gap-2"
        :data-test-id="`cp-group-${group.key}`"
      >
        <div class="flex flex-col gap-0.5">
          <h4 class="text-sm font-semibold text-color">
            {{ $t(`${BASE}.groups.${group.key}.title`) }}
          </h4>
          <p class="text-xs text-muted-color whitespace-normal break-words">
            {{ $t(`${BASE}.groups.${group.key}.blurb`) }}
          </p>
        </div>
        <ul
          class="bg-surface border border-surface rounded-xl divide-y divide-surface overflow-hidden"
          :data-test-id="group.key === 'installed' ? 'cp-list' : 'cp-app-store'"
        >
          <li
            v-for="e in group.entries"
            :key="connectorID(e)"
            class="flex items-start gap-3 px-4 py-3"
            :data-test-id="`cp-row-${connectorID(e)}`"
          >
            <Checkbox
              :model-value="e.permitted"
              binary
              :input-id="`cp-check-${connectorID(e)}`"
              :disabled="!canEdit || saving || (e.missing && !e.permitted) || lockedOn(e)"
              class="mt-1"
              :data-test-id="`cp-check-${connectorID(e)}`"
              @update:model-value="toggle(e, $event)"
            />
            <ConnectorLogo :icon="e.connection?.meta?.icon" :name="connectorName(e)" />
            <label
              :for="`cp-check-${connectorID(e)}`"
              class="flex-1 min-w-0 flex flex-col gap-0.5"
              :class="canEdit ? 'cursor-pointer' : ''"
            >
              <span
                class="text-sm font-semibold text-color whitespace-normal break-words"
                data-test-id="cp-name"
              >
                {{ connectorName(e) }}
              </span>
              <span class="text-xs text-muted-color whitespace-normal break-words">
                {{ connectorMetaLine(e, tagLabel) || $t(`${BASE}.noDescription`) }}
              </span>
              <span
                v-if="e.missing"
                class="text-xs text-amber-700 dark:text-amber-400 whitespace-normal break-words"
                :data-test-id="`cp-missing-${connectorID(e)}`"
              >
                {{ $t(e.installID ? `${BASE}.missingInstallable` : `${BASE}.missing`) }}
              </span>
              <span
                v-else-if="lockedOn(e)"
                class="text-xs text-muted-color whitespace-normal break-words"
                :data-test-id="`cp-in-use-${connectorID(e)}`"
              >
                {{ $t(`${BASE}.inUse`, { count: e.configured }, e.configured) }}
              </span>
              <span
                v-else-if="isDraft(e)"
                class="text-xs text-muted-color whitespace-normal break-words"
                :data-test-id="`cp-draft-${connectorID(e)}`"
              >
                {{ $t(`${BASE}.draft`) }}
              </span>
            </label>
            <div class="shrink-0 flex flex-col items-end gap-2">
              <CPill
                :tone="e.missing ? 'amber' : e.permitted ? 'green' : 'neutral'"
                class="uppercase"
                :data-test-id="`cp-tag-${connectorID(e)}`"
              >
                {{ e.permitted ? $t(`${BASE}.permitted`) : $t(`${BASE}.notPermitted`) }}
              </CPill>
              <CPill
                v-if="isDraft(e)"
                tone="neutral"
                variant="outline"
                class="uppercase"
                :data-test-id="`cp-draft-tag-${connectorID(e)}`"
              >
                {{ $t(`${BASE}.draftTag`) }}
              </CPill>
              <Button
                v-if="e.missing && e.installID && canEdit"
                :label="$t(`${BASE}.installAgain`)"
                icon="pi pi-download"
                size="small"
                outlined
                :loading="saving"
                :disabled="saving"
                :data-test-id="`cp-install-again-${connectorID(e)}`"
                @click="installAgain(e)"
              />
            </div>
          </li>
        </ul>
      </section>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ConnectorLogo from '../../../admin/views/system/Connection/ConnectorLogo.vue'
import { connectorTagLabel } from '../../../admin/views/system/Connection/tags'
import { useAreaCapability } from '../../composables/useAreaCapability'
import {
  connectorID,
  connectorMetaLine,
  connectorName,
  permitCounts,
  reinstallPermit,
  splitConnectors,
  togglePermit,
} from '../../config/connections'

// Setup › Connections: every installed connector, then every app-store one
// not installed yet, each ticked when this project may use it. A tick or
// untick saves the whole list at once, and ticking an app-store connector
// installs it. Changing it takes a draft and Edit on Setup › Connections; a
// connector the project still has configured connections of stays ticked.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.connections.permits'

const { CEmptyState, CPill } = components
const { t, te } = useI18n()
const tagLabel = tag => connectorTagLabel(t, te, tag)
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const list = ref([])
const loading = ref(true)
const failed = ref(false)
const saving = ref(false)

const projectID = computed(() => String(props.project.projectID))
const mayEdit = useAreaCapability(() => props.project, 'setup.connections', 'edit')
const canEdit = computed(() => props.editable && mayEdit.value)

const entries = computed(() => list.value)
const groups = computed(() => {
  const { installed, appStore } = splitConnectors(list.value)
  return [
    { key: 'installed', entries: installed },
    { key: 'appStore', entries: appStore },
  ].filter(g => g.entries.length)
})
const counts = computed(() => permitCounts(list.value))

// A permitted connector with configured connections cannot be unticked here.
const lockedOn = e => e.permitted && e.configured > 0

// An administrator's own connector they have not enabled yet.
const isDraft = e => !e.installable && !e.missing && e.connection?.status === 'draft'

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const { set = [] } = await $SystemAPI.projectListConnections({ projectID: projectID.value })
    list.value = set || []
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

const save = async connectionIDs => {
  if (!canEdit.value || saving.value) return
  saving.value = true
  try {
    const { set = [] } = await $SystemAPI.projectSetConnections({
      projectID: projectID.value,
      connectionIDs,
    })
    list.value = set || []
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.saveFailed`))(err)
  } finally {
    saving.value = false
  }
}

const toggle = (entry, on) => save(togglePermit(list.value, connectorID(entry), on))

const installAgain = entry => save(reinstallPermit(list.value, connectorID(entry), entry.installID))
</script>
