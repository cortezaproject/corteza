<template>
  <div class="flex flex-col gap-4" data-test-id="script-run-panel">
    <CNotice v-if="!modes.length" tone="neutral">
      {{ noModeText }}
    </CNotice>

    <template v-else>
      <CFormSection :columns="2">
        <CFormGroup :label="$t('automation.scripts.panel.mode.label')" input-id="script-run-mode">
          <SelectButton
            v-model="mode"
            :options="modeOptions"
            option-label="label"
            option-value="value"
            :allow-empty="false"
            aria-labelledby="script-run-mode-label"
            data-test-id="script-run-mode"
          />
          <template #description>{{ modeDescription }}</template>
        </CFormGroup>

        <CFormGroup
          :label="$t('automation.scripts.panel.target.label')"
          input-id="script-run-target"
        >
          <SelectButton
            v-model="target"
            :options="targetOptions"
            option-label="label"
            option-value="value"
            :allow-empty="false"
            aria-labelledby="script-run-target-label"
            data-test-id="script-run-target"
          />
        </CFormGroup>

        <CFormGroup
          :label="$t('automation.scripts.panel.eventType.label')"
          input-id="script-run-event"
        >
          <Select
            v-model="eventType"
            :options="events"
            input-id="script-run-event"
            aria-labelledby="script-run-event-label"
            :disabled="events.length < 2"
            class="w-full"
            :pt="{ overlay: { class: 'max-w-lg' } }"
          />
        </CFormGroup>
      </CFormSection>

      <CFormSection v-if="target === 'record'" :columns="2">
        <CFormGroup :label="$t('automation.scripts.panel.record.namespace')">
          <div data-test-id="script-run-namespace">
            <CInputNamespace
              :model-value="namespaceID"
              :placeholder="$t('automation.scripts.panel.record.namespacePlaceholder')"
              @update:model-value="pickNamespace"
            />
          </div>
        </CFormGroup>

        <CFormGroup :label="$t('automation.scripts.panel.record.module')">
          <div data-test-id="script-run-module">
            <CInputModule
              :model-value="moduleID"
              :namespaceID="namespaceID || undefined"
              :disabled="!namespaceID"
              :placeholder="
                namespaceID
                  ? $t('automation.scripts.panel.record.modulePlaceholder')
                  : $t('automation.scripts.panel.record.namespaceFirst')
              "
              @update:model-value="pickModule"
            />
          </div>
        </CFormGroup>

        <CFormGroup :label="$t('automation.scripts.panel.record.record')">
          <div data-test-id="script-run-record">
            <CInputRecord
              v-model="recordID"
              :namespaceID="namespaceID || undefined"
              :moduleID="moduleID || undefined"
              :placeholder="$t('automation.scripts.panel.record.recordPlaceholder')"
            />
          </div>
        </CFormGroup>
      </CFormSection>

      <CFormGroup
        v-else
        :label="$t('automation.scripts.panel.args.label')"
        :description="$t('automation.scripts.panel.args.description')"
      >
        <div data-test-id="script-run-args">
          <CCodeEditor v-model="argsText" language="json" min-height="6rem" />
        </div>
        <CFieldMessage v-if="argsError">{{ argsError }}</CFieldMessage>
      </CFormGroup>

      <div class="flex items-center gap-2 flex-wrap">
        <Button
          :label="submitLabel"
          :icon="mode === 'test' ? 'pi pi-play-circle' : 'pi pi-play'"
          :loading="busy"
          :disabled="!ready"
          data-test-id="script-run-submit"
          @click="submit"
        />
        <span v-if="target === 'record' && !recordID" class="text-sm text-muted-color">
          {{ $t('automation.scripts.panel.record.pickFirst') }}
        </span>
      </div>

      <CNotice v-if="failure" tone="negative" data-test-id="script-run-failure">
        {{ failure }}
      </CNotice>

      <div v-if="returned" class="flex flex-col gap-2" data-test-id="script-run-returned">
        <CNotice tone="info">
          {{
            returned.mode === 'test'
              ? $t('automation.scripts.panel.returned.testNotSaved')
              : $t('automation.scripts.panel.returned.runNotSaved')
          }}
        </CNotice>
        <dl class="flex flex-col gap-1 text-sm">
          <div
            v-for="row in returned.rows"
            :key="row.name"
            class="flex gap-3"
            :data-test-id="`script-run-value-${row.name}`"
          >
            <dt class="w-40 shrink-0 font-mono text-muted-color [overflow-wrap:anywhere]">
              {{ row.name }}
            </dt>
            <dd class="whitespace-normal [overflow-wrap:anywhere]">
              <template v-if="row.value">{{ row.value }}</template>
              <CValueUnset v-else>{{ $t('automation.scripts.panel.returned.empty') }}</CValueUnset>
            </dd>
          </div>
        </dl>
      </div>
    </template>
  </div>
</template>

<script setup>
// Runs a script through its manual trigger, or tests it once with any event,
// at system level or on a record
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import {
  consoleRun,
  isServerScript,
  modeEvents,
  modeTargets,
  parseArgs,
  recordConstraints,
  recordValueRows,
  scriptModes,
} from './script-runs'

const {
  CCodeEditor,
  CFieldMessage,
  CInputModule,
  CInputNamespace,
  CInputRecord,
  CNotice,
  CValueUnset,
} = components

const props = defineProps({
  script: { type: Object, required: true },
  canTest: { type: Boolean, default: false },
})

// `run` is the console's shape of what ran, `runID` the stored run when the
// response named one, `started` when the request went out
const emit = defineEmits(['ran'])

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $ComposeAPI = inject('$ComposeAPI')

const modes = computed(() => scriptModes(props.script, { canTest: props.canTest }))

const mode = ref('')
const target = ref('')
const eventType = ref('')
const argsText = ref('')
const namespaceID = ref('')
const moduleID = ref('')
const recordID = ref('')

const busy = ref(false)
const failure = ref('')
const returned = ref(null)

const modeOptions = computed(() =>
  modes.value.map(value => ({ value, label: t(`automation.scripts.panel.mode.${value}`) })),
)

const targets = computed(() => (mode.value ? modeTargets(props.script, mode.value) : []))

const targetOptions = computed(() =>
  targets.value.map(value => ({ value, label: t(`automation.scripts.panel.target.${value}`) })),
)

const events = computed(() => modeEvents(mode.value, target.value))

const modeDescription = computed(() =>
  mode.value === 'test'
    ? t('automation.scripts.panel.mode.testDescription')
    : t('automation.scripts.panel.mode.runDescription'),
)

const noModeText = computed(() => {
  if (!isServerScript(props.script)) return t('automation.scripts.panel.none.client')
  return t('automation.scripts.panel.none.server')
})

const submitLabel = computed(() =>
  mode.value === 'test'
    ? t('automation.scripts.panel.submit.test')
    : t('automation.scripts.panel.submit.run'),
)

const parsed = computed(() => parseArgs(argsText.value))

const argsError = computed(() => {
  const error = parsed.value.error
  if (!error) return ''
  return error === 'not-an-object'
    ? t('automation.scripts.panel.args.notAnObject')
    : t('automation.scripts.panel.args.invalid', { error })
})

const ready = computed(() => {
  if (!mode.value || !target.value || !eventType.value) return false
  if (target.value === 'record') return !!(namespaceID.value && moduleID.value && recordID.value)
  return !argsError.value
})

// The permission to test arrives after the page does
watch(
  modes,
  mm => {
    if (!mm.includes(mode.value)) mode.value = mm[0] || ''
  },
  { immediate: true },
)

// A mode keeps its target while it still can, and a target its event
watch(
  targets,
  tt => {
    if (!tt.includes(target.value)) target.value = tt[0] || ''
  },
  { immediate: true },
)

watch(
  events,
  ee => {
    if (!ee.includes(eventType.value)) eventType.value = ee[0] || ''
  },
  { immediate: true },
)

watch([mode, target], () => {
  failure.value = ''
  returned.value = null
})

function pickNamespace(id) {
  if ((id || '') === namespaceID.value) return
  namespaceID.value = id || ''
  moduleID.value = ''
  recordID.value = ''
}

function pickModule(id) {
  if ((id || '') === moduleID.value) return
  moduleID.value = id || ''
  recordID.value = ''
}

// A record trigger narrowed to one namespace and module starts the pickers
// there
let prefilled = false

async function prefillRecordTarget() {
  if (prefilled || namespaceID.value) return
  prefilled = true

  const { namespace, module } = recordConstraints(props.script)
  if (!namespace) return

  try {
    const { set: namespaces = [] } = await $ComposeAPI.namespaceList({ slug: namespace })
    const ns = namespaces.find(n => n.slug === namespace)
    if (!ns || namespaceID.value) return

    let mod
    if (module) {
      const { set: modules = [] } = await $ComposeAPI.moduleList({
        namespaceID: ns.namespaceID,
        handle: module,
      })
      mod = modules.find(m => m.handle === module)
    }

    if (namespaceID.value) return
    namespaceID.value = ns.namespaceID
    moduleID.value = mod?.moduleID || ''
  } catch {
    // the pickers start empty
  }
}

watch(
  target,
  tt => {
    if (tt === 'record') prefillRecordTarget()
  },
  { immediate: true },
)

async function runSystem() {
  const args = parsed.value.args
  const request = { script: props.script.name, eventType: eventType.value, args }

  if (mode.value === 'test') {
    const { result, run } = await $SystemAPI.automationTestScript(request)
    return { run, result }
  }

  const response = await $SystemAPI.automationTriggerScript({ script: props.script.name, args })
  return { run: response?.run, result: response?.run ? response.result : response }
}

async function runRecord() {
  const ids = {
    namespaceID: namespaceID.value,
    moduleID: moduleID.value,
    recordID: recordID.value,
  }

  if (mode.value === 'test') {
    const { record, run } = await $ComposeAPI.recordTestScript({
      ...ids,
      script: props.script.name,
      eventType: eventType.value,
    })
    return { run, record }
  }

  // A manual run takes the values the script starts from; they are the
  // record's own
  const current = await $ComposeAPI.recordRead(ids)
  const response = await $ComposeAPI.recordTriggerScript({
    ...ids,
    script: props.script.name,
    values: current?.values || [],
  })
  return { run: response?.run, record: response?.record || response }
}

async function submit() {
  if (!ready.value || busy.value) return

  busy.value = true
  failure.value = ''
  returned.value = null

  const started = new Date()
  const ranMode = mode.value
  const ranTarget = target.value

  try {
    const { run, result, record } = ranTarget === 'record' ? await runRecord() : await runSystem()

    if (record?.values) {
      returned.value = { mode: ranMode, rows: recordValueRows(record) }
    }

    emit('ran', {
      run: run
        ? consoleRun(run, {
            script: props.script.name,
            kind: ranMode === 'test' ? 'test' : 'manual',
            eventType: eventType.value,
            resourceType: ranTarget === 'record' ? 'compose:record' : 'system',
            result: ranTarget === 'record' ? undefined : result,
          })
        : null,
      runID: run?.runID || '',
      started,
    })
  } catch (e) {
    failure.value = e?.message || t('automation.scripts.panel.failed')
    emit('ran', { run: null, runID: '', started })
  } finally {
    busy.value = false
  }
}
</script>
