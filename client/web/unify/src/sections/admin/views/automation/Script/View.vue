<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ script?.label || $t('automation.scripts.view.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <CViewContainer v-else-if="!canSearch">
    <CNotice tone="attention">{{ $t('automation.scripts.view.notAllowed') }}</CNotice>
  </CViewContainer>

  <CViewContainer v-else-if="loadFailed">
    <CErrorState :detail="loadFailed" retry @retry="loadScript" />
  </CViewContainer>

  <CViewContainer v-else-if="!script">
    <CEmptyState>
      {{ $t('automation.scripts.view.notFound', { name: scriptName }) }}
      <template #detail>
        <router-link :to="{ name: 'automation.scripts' }" class="text-primary hover:underline">
          {{ $t('automation.scripts.view.backToList') }}
        </router-link>
      </template>
    </CEmptyState>
  </CViewContainer>

  <div v-else class="flex flex-col h-full">
    <CViewContainer scroll width="sections">
      <CEditorSections>
        <template #toolbar>
          <CEditorToolbar
            :title="script.label || $t('automation.scripts.list.labelMissing')"
            :description="script.description"
            resource="corredor:script"
            :back-to="{ name: 'automation.scripts' }"
            data-test-id="script-header"
          />
        </template>
        <CEditorSection
          id="script"
          icon="pi pi-info-circle"
          :title="$t('general.label.details')"
          data-test-id="script-details"
        >
          <div class="flex flex-col gap-4">
            <div class="flex items-center gap-2 flex-wrap">
              <CTypeChip :label="kindLabel" />
              <span v-if="extension" class="flex items-center gap-1 text-sm">
                <i class="pi pi-folder text-muted-color" />
                {{ extension }}
              </span>
              <code class="text-sm text-muted-color whitespace-normal break-all">
                {{ script.name }}
              </code>
            </div>

            <div class="flex flex-col gap-1">
              <span class="text-xs font-medium text-muted-color">
                {{ $t('automation.scripts.list.columns.triggers') }}
              </span>
              <ScriptTriggers
                v-if="script.triggers?.length || script.iterator || script.security"
                :script="script"
              />
              <CValueUnset v-else>{{ $t('automation.scripts.view.noTriggers') }}</CValueUnset>
            </div>

            <div v-if="script.errors?.length" class="flex flex-col gap-1">
              <CNotice v-for="(error, i) in script.errors" :key="i" tone="attention">
                {{ error }}
              </CNotice>
            </div>
          </div>
        </CEditorSection>

        <CEditorSection
          id="run"
          icon="pi pi-caret-right"
          :title="$t('automation.scripts.view.panel.title')"
          :description="$t('automation.scripts.view.panel.description')"
        >
          <ScriptRunPanel :script="script" :can-test="canTest" @ran="onRan" />
        </CEditorSection>

        <CEditorSection
          id="runs"
          resource="automation:session"
          :title="$t('automation.scripts.view.runs.title')"
          :description="$t('automation.scripts.view.runs.description')"
        >
          <template #actions>
            <CInputSelect
              v-model="runFilter.kind"
              multiple
              display="comma"
              :options="kindOptions"
              option-label="label"
              option-value="value"
              :placeholder="$t('automation.scripts.view.runs.anyKind')"
              :max-selected-labels="2"
              size="small"
              class="w-48"
              data-test-id="script-runs-kind"
              :pt="{ overlay: { class: 'max-w-lg' } }"
            />
            <CInputSelect
              v-model="runFilter.status"
              multiple
              display="comma"
              :options="statusOptions"
              option-label="label"
              option-value="value"
              :placeholder="$t('automation.scripts.view.runs.anyStatus')"
              :max-selected-labels="2"
              size="small"
              class="w-48"
              data-test-id="script-runs-status"
              :pt="{ overlay: { class: 'max-w-lg' } }"
            />
            <Button
              :title="$t('automation.scripts.view.runs.refresh')"
              :aria-label="$t('automation.scripts.view.runs.refresh')"
              icon="pi pi-refresh"
              severity="secondary"
              size="small"
              outlined
              :loading="runsLoading"
              @click="loadRuns()"
            />
          </template>

          <div class="flex flex-col gap-2" data-test-id="script-runs">
            <CNotice v-if="runsError" tone="negative">{{ runsError }}</CNotice>
            <CResourceTable
              primary-key="runID"
              :items="runs"
              :fields="runFields"
              :loading="runsLoading"
              :empty-message="$t('automation.scripts.view.runs.empty')"
              :row-class="runRowClass"
              @row-click="({ data }) => selectRun(data)"
            >
              <template #body-status="{ data }">
                <ScriptRunStatusPill :status="data.status" />
              </template>

              <template #body-kind="{ data }">
                <CTypeChip :label="$t(`automation.scripts.runs.kind.${data.kind}`)" />
              </template>

              <template #body-eventType="{ data }">
                <div class="flex flex-col">
                  <span class="font-mono text-sm whitespace-normal break-words">
                    {{ data.eventType || '—' }}
                  </span>
                  <span v-if="data.resourceType" class="font-mono text-caption">
                    {{ plainKeys(data.resourceType) }}
                  </span>
                </div>
              </template>

              <template #body-createdAt="{ data }">
                <span class="whitespace-nowrap">{{ locDateTime(data.createdAt) }}</span>
              </template>

              <template #body-duration="{ data }">
                {{ scriptRunDuration(data) || '—' }}
              </template>

              <template #body-createdBy="{ data }">
                <CUserAvatar
                  :userID="data.createdBy"
                  :name="actors.label(data.createdBy)"
                  fallback="—"
                  with-name
                />
              </template>

              <template #body-traceID="{ data }">
                <span class="font-mono text-xs whitespace-nowrap">
                  {{ data.traceID || '—' }}
                </span>
              </template>
            </CResourceTable>

            <CPager
              v-if="cursors.prev || cursors.next"
              :has-prev="!!cursors.prev"
              :has-next="!!cursors.next"
              @first="loadRuns()"
              @prev="loadRuns(cursors.prev)"
              @next="loadRuns(cursors.next)"
            />
          </div>
        </CEditorSection>

        <CEditorSection
          v-if="selected"
          id="log"
          ref="logSection"
          icon="pi pi-align-left"
          :title="$t('automation.scripts.view.log.title')"
          :description="$t('automation.scripts.view.log.description')"
        >
          <template #actions>
            <Button
              :label="$t('automation.scripts.view.log.close')"
              icon="pi pi-times"
              severity="secondary"
              size="small"
              text
              @click="closeRun"
            />
          </template>
          <ScriptRunConsole :run="selected" />
        </CEditorSection>
      </CEditorSections>
    </CViewContainer>
  </div>
</template>

<script setup>
import { useActors } from '@/sections/admin/components/Dashboard/useActors'
import { computed, inject, nextTick, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { components, filters, plainKeys, useRBACStore } from '@planetcrust/human-vue'
import { scriptBundle, scriptExtension, scriptKind } from './script-inventory'
import { SCRIPT_RUN_KINDS, SCRIPT_RUN_STATUSES, consoleRun, scriptRunDuration } from './script-runs'
import ScriptRunConsole from './ScriptRunConsole.vue'
import ScriptRunPanel from './ScriptRunPanel.vue'
import ScriptRunStatusPill from './ScriptRunStatusPill.vue'
import ScriptTriggers from './ScriptTriggers.vue'

const {
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CEmptyState,
  CErrorState,
  CInputSelect,
  CLoadingState,
  CNotice,
  CPager,
  CResourceTable,
  CTypeChip,
  CUserAvatar,
  CValueUnset,
  CViewContainer,
} = components
const { locDateTime } = filters

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const rbac = useRBACStore()

const $SystemAPI = inject('$SystemAPI')
const actors = useActors($SystemAPI)

const RUNS_PER_PAGE = 20

const scriptName = computed(() => String(route.params.script || ''))

const loading = ref(false)
const loadFailed = ref('')
const script = ref(null)

const runs = ref([])
const runsLoading = ref(false)
const runsError = ref('')
const cursors = reactive({ prev: '', next: '' })
const runFilter = reactive({ kind: [], status: [] })

const selected = ref(null)
const logSection = ref()

// Before the permissions load, the server is the one to refuse
const canSearch = computed(() => !rbac.loaded || rbac.can('system/', 'corredor-scripts.search'))
const canTest = computed(() => rbac.can('system/', 'corredor-scripts.test'))

const extension = computed(() => (script.value ? scriptExtension(script.value) : ''))

const kindLabel = computed(() => {
  if (!script.value) return ''
  if (scriptKind(script.value) === 'server') return t('automation.scripts.list.kind.server')

  const bundle = scriptBundle(script.value)
  return bundle
    ? t('automation.scripts.list.kind.client', { bundle })
    : t('automation.scripts.list.kind.clientWithoutBundle')
})

const runFields = [
  { key: 'status', header: t('automation.scripts.view.runs.columns.status') },
  { key: 'kind', header: t('automation.scripts.view.runs.columns.kind') },
  { key: 'eventType', header: t('automation.scripts.view.runs.columns.eventType') },
  { key: 'createdAt', header: t('automation.scripts.view.runs.columns.startedAt') },
  { key: 'duration', header: t('automation.scripts.view.runs.columns.duration') },
  { key: 'createdBy', header: t('automation.scripts.view.runs.columns.invokedBy') },
  { key: 'traceID', header: t('automation.scripts.view.runs.columns.traceID') },
]

const kindOptions = SCRIPT_RUN_KINDS.map(value => ({
  value,
  label: t(`automation.scripts.runs.kind.${value}`),
}))

const statusOptions = SCRIPT_RUN_STATUSES.map(value => ({
  value,
  label: t(`automation.scripts.runs.status.${value}`),
}))

function runRowClass(run) {
  return run.runID === selected.value?.runID ? 'bg-highlight cursor-pointer' : 'cursor-pointer'
}

async function loadScript() {
  loading.value = true
  loadFailed.value = ''
  try {
    const result = await $SystemAPI.automationList({})
    const set = Array.isArray(result) ? result : result?.set || []
    script.value = set.find(s => s.name === scriptName.value) || null
  } catch (e) {
    loadFailed.value = e?.message || ''
  } finally {
    loading.value = false
  }

  if (script.value) await loadRuns()
}

async function loadRuns(pageCursor) {
  runsLoading.value = true
  runsError.value = ''
  try {
    const { set = [], filter = {} } = await $SystemAPI.automationRuns({
      script: scriptName.value,
      kind: runFilter.kind,
      status: runFilter.status,
      limit: RUNS_PER_PAGE,
      pageCursor: pageCursor || undefined,
    })
    runs.value = set
    cursors.prev = filter.prevPage || ''
    cursors.next = filter.nextPage || ''
    actors.resolve(set.map(r => r.createdBy))
  } catch (e) {
    runs.value = []
    cursors.prev = cursors.next = ''
    runsError.value = e?.message || t('automation.scripts.view.runs.loadFailed')
  } finally {
    runsLoading.value = false
  }
  return runs.value
}

async function showRun(run) {
  selected.value = run
  await nextTick()
  logSection.value?.$el?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
}

// The run in the address bar, so a run can be linked to and the back button
// closes it
function selectRun(run) {
  showRun(consoleRun(run))
  if (route.query.run !== run.runID) {
    router.replace({ query: { ...route.query, run: run.runID } })
  }
}

function closeRun() {
  selected.value = null
  const { run, ...query } = route.query
  if (run) router.replace({ query })
}

// What a run or test answered goes to the console at once; the stored run
// replaces it once the refreshed table holds it
async function onRan({ run, runID, started }) {
  if (run) showRun(run)

  const fresh = await loadRuns()

  const stored = runID
    ? fresh.find(r => r.runID === runID)
    : fresh.find(r => new Date(r.createdAt) >= new Date(started.getTime() - 2000))

  if (stored) selectRun(stored)
}

async function openLinkedRun() {
  const runID = route.query.run
  if (!runID || selected.value?.runID === runID) return

  const listed = runs.value.find(r => r.runID === runID)
  if (listed) return showRun(consoleRun(listed))

  try {
    showRun(consoleRun(await $SystemAPI.automationRun({ runID })))
  } catch {
    // a purged run leaves the console closed
  }
}

let filterTimer
watch(
  () => [runFilter.kind, runFilter.status],
  () => {
    clearTimeout(filterTimer)
    filterTimer = setTimeout(() => loadRuns(), 0)
  },
  { deep: true },
)

watch(
  scriptName,
  async () => {
    selected.value = null
    await loadScript()
    await openLinkedRun()
  },
  { immediate: true },
)
</script>
