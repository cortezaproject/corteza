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

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else-if="view === 'cards'"
      data-test-id="cp-grid"
    >
      <CCard
        v-for="e in entries"
        :key="connectorID(e)"
        :hue="e.missing ? 'amber' : 'teal'"
        :icon="e.missing ? 'pi pi-exclamation-triangle' : ''"
        :data-test-id="`cp-row-${connectorID(e)}`"
      >
        <template v-if="!e.missing" #icon>
          <ConnectorLogo :icon="e.connection?.meta?.icon" :name="connectorName(e)" />
        </template>
        <template #title>
          <span data-test-id="cp-name">{{ connectorName(e) }}</span>
        </template>
        <template #subtitle>
          <span :data-test-id="`cp-provider-${connectorID(e)}`">{{ providerOf(e) }}</span>
        </template>
        <template #aside>
          <CPill
            :tone="e.missing ? 'amber' : e.permitted ? 'green' : 'neutral'"
            class="uppercase shrink-0"
            :data-test-id="`cp-tag-${connectorID(e)}`"
          >
            {{ e.permitted ? $t(`${BASE}.permitted`) : $t(`${BASE}.notPermitted`) }}
          </CPill>
        </template>
        <span class="flex flex-col gap-1">
          <span>{{ e.connection?.meta?.description || $t(`${BASE}.noDescription`) }}</span>
          <span
            v-if="noteOf(e)"
            :class="e.missing ? 'text-amber-700 dark:text-amber-400' : ''"
            :data-test-id="`cp-${noteOf(e).id}-${connectorID(e)}`"
          >
            {{ noteOf(e).text }}
          </span>
        </span>
        <template #chips>
          <CPill
            v-if="isDraft(e)"
            tone="neutral"
            variant="outline"
            class="uppercase"
            :data-test-id="`cp-draft-tag-${connectorID(e)}`"
          >
            {{ $t(`${BASE}.draftTag`) }}
          </CPill>
          <CPill
            v-for="tag in e.missing ? [] : connectorTags(e)"
            :key="tag"
            variant="outline"
            tone="plain"
          >
            {{ tagLabel(tag) }}
          </CPill>
        </template>
        <template v-if="canEdit" #buttons>
          <Button
            v-if="showRestore(e)"
            :label="$t(`${BASE}.restore`)"
            icon="pi pi-replay"
            size="small"
            :loading="saving"
            :disabled="saving"
            :data-test-id="`cp-restore-${connectorID(e)}`"
            @click="restore(e)"
          />
          <Button
            v-if="e.permitted"
            :label="$t(`${BASE}.remove`)"
            icon="pi pi-minus"
            size="small"
            severity="secondary"
            variant="outlined"
            :disabled="saving || lockedOn(e)"
            :data-test-id="`cp-remove-${connectorID(e)}`"
            @click="toggle(e, false)"
          />
          <Button
            v-else
            :label="$t(`${BASE}.add`)"
            icon="pi pi-plus"
            size="small"
            :loading="saving && pending === connectorID(e)"
            :disabled="saving || e.missing"
            :data-test-id="`cp-add-${connectorID(e)}`"
            @click="toggle(e, true)"
          />
        </template>
      </CCard>
    </CCardGrid>

    <ul
      v-else
      class="bg-surface border border-surface rounded-xl divide-y divide-surface overflow-hidden"
      data-test-id="cp-list"
    >
      <li
        v-for="e in entries"
        :key="connectorID(e)"
        class="flex items-start gap-3 px-4 py-3"
        :data-test-id="`cp-row-${connectorID(e)}`"
      >
        <Checkbox
          :model-value="e.permitted"
          binary
          :input-id="`cp-check-${connectorID(e)}`"
          :disabled="checkDisabled(e)"
          :class="CHECK_OFFSET"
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
          <span
            class="text-xs text-muted-color whitespace-normal break-words"
            :data-test-id="`cp-provider-${connectorID(e)}`"
          >
            {{ providerOf(e) }}
          </span>
          <span class="text-xs text-muted-color whitespace-normal break-words">
            {{ connectorMetaLine(e, tagLabel) || $t(`${BASE}.noDescription`) }}
          </span>
          <span
            v-if="noteOf(e)"
            class="text-xs whitespace-normal break-words"
            :class="e.missing ? 'text-amber-700 dark:text-amber-400' : 'text-muted-color'"
            :data-test-id="`cp-${noteOf(e).id}-${connectorID(e)}`"
          >
            {{ noteOf(e).text }}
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
            v-if="showRestore(e)"
            :label="$t(`${BASE}.restore`)"
            icon="pi pi-replay"
            size="small"
            outlined
            :loading="saving"
            :disabled="saving"
            :data-test-id="`cp-restore-${connectorID(e)}`"
            @click="restore(e)"
          />
        </div>
      </li>
    </ul>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ConnectorLogo from '../../../admin/views/system/Connection/ConnectorLogo.vue'
import { connectorTagLabel } from '../../../admin/views/system/Connection/tags'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { CARD_COLUMNS, CARD_MIN_WIDTH } from '../../config/projects'
import {
  connectorID,
  connectorMetaLine,
  connectorName,
  connectorTags,
  connectorProvider,
  permitCounts,
  reinstallPermit,
  sortConnectors,
  togglePermit,
} from '../../config/connections'

// Setup › Connections: every connector this project could use, by name, as
// cards or a list, with whether it may. Adding or removing one saves the whole
// list at once; adding one not installed on the instance yet installs it. Changing it takes a draft and Edit on Setup › Connections; a
// connector the project still has configured connections of stays ticked.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.connections.permits'

const { CCard, CCardGrid, CEmptyState, CPill } = components

// Puts the list's checkbox level with the middle of the 40px connector logo,
// and keeps it there, at the top, when the text beside it runs longer.
const CHECK_OFFSET = 'mt-2.5 shrink-0'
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

const entries = computed(() => sortConnectors(list.value))
const counts = computed(() => permitCounts(list.value))

// A permitted connector with configured connections cannot be unticked here.
const lockedOn = e => e.permitted && e.configured > 0

// An administrator's own connector they have not enabled yet.
const isDraft = e => !e.installable && !e.missing && e.connection?.status === 'draft'

const checkDisabled = e =>
  !canEdit.value || saving.value || (e.missing && !e.permitted) || lockedOn(e)

const showRestore = e => e.missing && e.installID && canEdit.value

const providerOf = e => connectorProvider(e, tagLabel)

// The one line under a connector's description that says what holds it back.
const noteOf = e => {
  if (e.missing) {
    return {
      id: 'missing',
      text: t(e.installID ? `${BASE}.missingInstallable` : `${BASE}.missing`),
    }
  }
  if (lockedOn(e)) {
    return { id: 'in-use', text: t(`${BASE}.inUse`, { count: e.configured }, e.configured) }
  }
  if (isDraft(e)) return { id: 'draft', text: t(`${BASE}.draft`) }
  return null
}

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

// The connector a save was started for, so only its button spins.
const pending = ref('')

const toggle = async (entry, on) => {
  pending.value = connectorID(entry)
  await save(togglePermit(list.value, connectorID(entry), on))
  pending.value = ''
}

const restore = entry => save(reinstallPermit(list.value, connectorID(entry), entry.installID))
</script>
