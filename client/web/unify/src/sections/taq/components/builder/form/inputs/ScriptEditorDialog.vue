<template>
  <CDialog
    :visible="visible"
    :title="$t('builder.script.dialog.header')"
    size="xl"
    :close-on-escape="!dirty"
    data-test-id="taq-script-dialog"
    @update:visible="emit('update:visible', $event)"
  >
    <div class="flex flex-col lg:flex-row gap-4 min-w-0">
      <div class="flex-1 min-w-0 flex flex-col">
        <Tabs v-model:value="tab">
          <TabList>
            <Tab value="script" data-test-id="taq-script-tab-script">
              {{ $t('builder.script.dialog.tabs.script') }}
            </Tab>
            <Tab value="helpers" data-test-id="taq-script-tab-helpers">
              {{ $t('builder.script.dialog.tabs.helpers') }}
            </Tab>
          </TabList>
          <TabPanels class="!px-0 !pb-0">
            <TabPanel value="script">
              <div
                class="rounded-border border border-surface overflow-hidden"
                data-test-id="taq-script-editor"
              >
                <CCodeEditor
                  v-model="draft"
                  language="javascript"
                  min-height="28rem"
                  :read-only="readOnly"
                />
              </div>
            </TabPanel>

            <TabPanel value="helpers">
              <div class="flex flex-col gap-4 text-sm" data-test-id="taq-script-helpers">
                <p class="m-0 whitespace-normal break-words">
                  {{ $t('builder.script.helpers.intro') }}
                </p>
                <pre
                  class="m-0 p-2 rounded-border border border-surface font-mono text-xs whitespace-pre-wrap break-words"
                  >{{ signature }}</pre
                >

                <dl class="m-0 flex flex-col gap-3">
                  <div v-for="helper in helpers" :key="helper.key" class="flex flex-col gap-1">
                    <dt class="font-mono text-xs text-color-emphasis whitespace-normal break-words">
                      {{ helper.call }}
                    </dt>
                    <dd class="m-0 text-muted-color whitespace-normal break-words">
                      {{ $t(`builder.script.helpers.items.${helper.key}`) }}
                    </dd>
                  </div>
                </dl>

                <div class="flex flex-col gap-2">
                  <span class="font-medium">{{ $t('builder.script.helpers.rules.title') }}</span>
                  <ul class="m-0 pl-5 flex flex-col gap-1 list-disc">
                    <li class="whitespace-normal break-words">
                      {{ $t('builder.script.helpers.rules.modules') }}
                    </li>
                    <li class="whitespace-normal break-words">
                      {{ $t('builder.script.helpers.rules.namespace') }}
                      <code class="font-mono text-xs">{{ namespaceOption }}</code>
                    </li>
                    <li class="whitespace-normal break-words">
                      {{ $t('builder.script.helpers.rules.timeout') }}
                    </li>
                    <li class="whitespace-normal break-words">
                      {{ $t('builder.script.helpers.rules.memory') }}
                    </li>
                  </ul>
                </div>
              </div>
            </TabPanel>
          </TabPanels>
        </Tabs>
      </div>

      <section
        class="lg:w-96 shrink-0 min-w-0 flex flex-col gap-3"
        :aria-label="$t('builder.script.test.title')"
        data-test-id="taq-script-test"
      >
        <span class="font-medium">{{ $t('builder.script.test.title') }}</span>

        <CNotice tone="info">{{ $t('builder.script.test.dryRun') }}</CNotice>

        <CFormGroup
          :label="$t('builder.script.test.args.label')"
          :description="$t('builder.script.test.args.description')"
        >
          <div
            class="rounded-border border border-surface overflow-hidden"
            data-test-id="taq-script-args"
          >
            <CCodeEditor v-model="argsText" language="json" min-height="5rem" />
          </div>
          <CFieldMessage v-if="argsError">{{ argsError }}</CFieldMessage>
        </CFormGroup>

        <CFormGroup
          :label="$t('builder.script.test.record.argument')"
          :description="$t('builder.script.test.record.description')"
          input-id="taq-script-record-argument"
        >
          <InputText
            id="taq-script-record-argument"
            v-model="record.argument"
            size="small"
            class="w-full"
            :placeholder="$t('builder.script.test.record.argumentPlaceholder')"
          />
        </CFormGroup>

        <CFormGroup :label="$t('builder.script.test.record.namespace')">
          <CInputNamespace
            :model-value="record.namespaceID"
            :placeholder="$t('builder.script.test.record.namespacePlaceholder')"
            @update:model-value="pickNamespace"
          />
        </CFormGroup>

        <CFormGroup :label="$t('builder.script.test.record.module')">
          <CInputModule
            :model-value="record.moduleID"
            :namespaceID="record.namespaceID || undefined"
            :disabled="!record.namespaceID"
            :placeholder="
              record.namespaceID
                ? $t('builder.script.test.record.modulePlaceholder')
                : $t('builder.script.test.record.namespaceFirst')
            "
            @update:model-value="pickModule"
          />
        </CFormGroup>

        <CFormGroup :label="$t('builder.script.test.record.record')">
          <CInputRecord
            v-model="record.recordID"
            :namespaceID="record.namespaceID || undefined"
            :moduleID="record.moduleID || undefined"
            :disabled="!record.moduleID"
            :placeholder="$t('builder.script.test.record.recordPlaceholder')"
          />
        </CFormGroup>

        <Button
          :label="$t('builder.script.test.run')"
          icon="pi pi-play-circle"
          class="self-start"
          :loading="busy"
          :disabled="!canTest"
          data-test-id="taq-script-test-run"
          @click="runTest"
        />

        <CNotice v-if="failure" tone="negative" data-test-id="taq-script-test-failure">
          {{ failure }}
        </CNotice>

        <div v-if="outcome" class="flex flex-col gap-3" data-test-id="taq-script-test-outcome">
          <div class="flex items-center gap-2 flex-wrap">
            <CPill
              :tone="outcome.status === 'completed' ? 'positive' : 'negative'"
              variant="outline"
              data-test-id="taq-script-test-status"
            >
              {{ $t(`builder.script.test.status.${outcome.status}`) }}
            </CPill>
            <span v-if="outcome.durationMs !== null" class="text-sm text-muted-color">
              {{ $t('builder.script.test.duration', { ms: outcome.durationMs }) }}
            </span>
          </div>

          <div v-if="outcome.error" class="flex flex-col gap-1">
            <span class="text-xs font-medium text-muted-color">
              {{ $t('builder.script.test.error') }}
            </span>
            <pre
              class="m-0 p-2 rounded-border border border-surface font-mono text-xs whitespace-pre-wrap break-words text-red-500"
              data-test-id="taq-script-test-error"
              >{{ outcome.error }}</pre
            >
          </div>

          <div v-else class="flex flex-col gap-1">
            <span class="text-xs font-medium text-muted-color">
              {{ $t('builder.script.test.result') }}
            </span>
            <pre
              v-if="outcome.result"
              class="m-0 p-2 rounded-border border border-surface font-mono text-xs whitespace-pre-wrap break-words max-h-64 overflow-auto"
              data-test-id="taq-script-test-result"
              >{{ outcome.result }}</pre
            >
            <CValueUnset v-else>{{ $t('builder.script.test.noResult') }}</CValueUnset>
          </div>

          <div class="flex flex-col gap-1">
            <span class="text-xs font-medium text-muted-color">
              {{ $t('builder.script.test.logs') }}
            </span>
            <pre
              v-if="outcome.logs.length"
              class="m-0 p-2 rounded-border border border-surface font-mono text-xs whitespace-pre-wrap break-words max-h-64 overflow-auto"
              data-test-id="taq-script-test-logs"
            ><span v-for="(line, i) in outcome.logs" :key="i" class="block">{{ line }}</span></pre>
            <CValueUnset v-else>{{ $t('builder.script.test.noLogs') }}</CValueUnset>
          </div>
        </div>
      </section>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.label.cancel')"
          severity="secondary"
          text
          size="small"
          data-test-id="taq-script-cancel"
          @click="emit('update:visible', false)"
        />
        <Button
          v-if="!readOnly"
          :label="$t('builder.script.dialog.apply')"
          size="small"
          :disabled="!dirty"
          data-test-id="taq-script-apply"
          @click="apply"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
// The script editor of a Script step: the source with a reference of what a
// script can call, and a dry run of the source as it stands
import { computed, inject, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { SCRIPT_TEMPLATE, buildTestRequest, parseTestArgs, testOutcome } from './script-source'

const {
  CCodeEditor,
  CDialog,
  CFieldMessage,
  CInputModule,
  CInputNamespace,
  CInputRecord,
  CNotice,
  CPill,
  CValueUnset,
} = components

const props = defineProps({
  visible: { type: Boolean, default: false },
  source: { type: String, default: '' },
  timeout: { type: [String, Number], default: null },
  projectID: { type: String, default: '' },
  namespaceID: { type: String, default: '' },
  readOnly: { type: Boolean, default: false },
})

const emit = defineEmits(['update:visible', 'apply'])

const { t } = useI18n()
const $AutomationAPI = inject('$AutomationAPI', null)

const signature = 'async function exec (args, ctx) {\n  …\n  return {}\n}'
const namespaceOption = "{ namespace: '<handle>' }"

const helpers = [
  { key: 'findRecords', call: 'ctx.Compose.findRecords(module, query?, { limit, sort })' },
  { key: 'findRecordByID', call: 'ctx.Compose.findRecordByID(module, id)' },
  { key: 'saveRecord', call: 'ctx.Compose.saveRecord(record | { module, values })' },
  { key: 'deleteRecord', call: 'ctx.Compose.deleteRecord(record)' },
  { key: 'notify', call: 'ctx.System.notify(user, { title, description?, link? })' },
  { key: 'randomToken', call: 'ctx.randomToken(bytes?)' },
  { key: 'log', call: 'ctx.log.info(…), ctx.log.warn(…), ctx.log.error(…)' },
  { key: 'namespace', call: 'ctx.namespace' },
  { key: 'project', call: 'ctx.project' },
]

const tab = ref('script')
// The source the dialog opened with; the dialog is dirty once the draft differs
const initial = ref('')
const draft = ref('')
const argsText = ref('{}')
const record = reactive({ argument: 'record', namespaceID: '', moduleID: '', recordID: '' })

const busy = ref(false)
const failure = ref('')
const outcome = ref(null)

const dirty = computed(() => draft.value !== initial.value)

const parsedArgs = computed(() => parseTestArgs(argsText.value))
const argsError = computed(() => {
  const { error } = parsedArgs.value
  if (!error) return ''
  return error === 'not-an-object'
    ? t('builder.script.test.args.notAnObject')
    : t('builder.script.test.args.invalid', { error })
})

const canTest = computed(() => !busy.value && !argsError.value && !!draft.value.trim())

// Every opening starts from the step's source, or the template when it has none
function start() {
  const source = props.source && props.source.trim() ? props.source : SCRIPT_TEMPLATE
  initial.value = source
  draft.value = source
  tab.value = 'script'
  failure.value = ''
  outcome.value = null
  if (!record.namespaceID && props.namespaceID) record.namespaceID = props.namespaceID
}

function pickNamespace(id) {
  if ((id || '') === record.namespaceID) return
  record.namespaceID = id || ''
  record.moduleID = ''
  record.recordID = ''
}

function pickModule(id) {
  if ((id || '') === record.moduleID) return
  record.moduleID = id || ''
  record.recordID = ''
}

async function runTest() {
  if (!canTest.value) return

  busy.value = true
  failure.value = ''
  outcome.value = null

  const request = buildTestRequest({
    source: draft.value,
    args: parsedArgs.value.args,
    record,
    timeout: props.timeout,
    projectID: props.projectID,
  })

  try {
    if (typeof $AutomationAPI?.ngAutomationScriptTest !== 'function') {
      throw new Error(t('builder.script.test.unavailable'))
    }
    outcome.value = testOutcome(await $AutomationAPI.ngAutomationScriptTest(request))
  } catch (e) {
    failure.value = t('builder.script.test.failedRequest', {
      error: e?.message || t('builder.script.test.unknownError'),
    })
  } finally {
    busy.value = false
  }
}

function apply() {
  emit('apply', draft.value)
  emit('update:visible', false)
}

// Set before the dialog renders, so the editors start from the step's source
watch(
  () => props.visible,
  open => {
    if (open) start()
  },
  { immediate: true },
)
</script>
