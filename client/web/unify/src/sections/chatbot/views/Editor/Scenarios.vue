<template>
  <CEditorSection
    id="scenarios"
    icon="pi pi-sitemap"
    :title="$t('chatbot.editor.panels.scenarios')"
    :description="$t('chatbot.editor.panels.scenariosDescription')"
  >
    <div class="flex flex-col gap-4">
      <CFormSection>
        <CFormGroup
          :label="$t('chatbot.editor.scenarios.list')"
          :description="$t('chatbot.editor.scenarios.description')"
        >
          <template #actions>
            <Button
              :label="$t('general.label.add')"
              icon="pi pi-plus"
              severity="secondary"
              size="small"
              :disabled="disabled"
              @click="addScenario"
            />
          </template>

          <CListDetail
            :model-value="scenarios"
            v-model:selected="selectedIdx"
            :empty-message="$t('chatbot.editor.scenarios.empty')"
            draggable
            :disabled="disabled"
            class="min-h-80"
            data-test-id="scenario-steps"
            @update:model-value="next => scenarios.splice(0, scenarios.length, ...next)"
          >
            <template #item="{ item, selected }">
              <span
                class="block w-full text-sm whitespace-normal break-words"
                :class="selected ? 'text-primary font-medium' : ''"
              >
                {{ item.name || item.id || $t('chatbot.editor.scenarios.unnamed') }}
              </span>
            </template>

            <template #detail>
              <CFormSection>
                <div class="grid grid-cols-1 lg:grid-cols-2 gap-3">
                  <CFormGroup :label="$t('chatbot.editor.scenarios.name')">
                    <InputText v-model="current.name" :disabled="disabled" />
                  </CFormGroup>
                  <CFormGroup :label="$t('chatbot.editor.scenarios.handle')">
                    <InputText
                      v-model="current.id"
                      :invalid="handleIsDuplicate"
                      :disabled="disabled"
                    />
                    <small v-if="handleIsDuplicate" class="text-red-500">
                      {{ $t('chatbot.editor.scenarios.handleDuplicate') }}
                    </small>
                  </CFormGroup>
                </div>

                <div class="grid grid-cols-1 xl:grid-cols-2 gap-3">
                  <CFormGroup :label="$t('chatbot.editor.scenarios.type')">
                    <CInputSelect
                      v-model="current.type"
                      :options="scenarioTypes"
                      optionLabel="label"
                      optionValue="value"
                      @change="ensureScenarioConfig"
                      :disabled="disabled"
                    />
                  </CFormGroup>
                </div>
              </CFormSection>

              <CFormSection v-if="hasTypeSettings" inset>
                <div class="grid grid-cols-1 xl:grid-cols-2 gap-3">
                  <template v-if="current.type === 'static_message'">
                    <CFormGroup
                      :label="$t('chatbot.editor.scenarios.static.message')"
                      class="xl:col-span-2"
                      required
                    >
                      <CRichTextInput
                        v-model="current.config.message"
                        min-body-height="6rem"
                        max-body-height="14rem"
                      />
                    </CFormGroup>
                    <CFormGroup :label="$t('chatbot.editor.scenarios.static.autoAdvance')">
                      <InputNumber
                        v-model="current.config.autoAdvanceMs"
                        :min="0"
                        :disabled="disabled"
                      />
                    </CFormGroup>
                  </template>

                  <template v-else-if="current.type === 'conversation'">
                    <CFormGroup
                      :label="$t('chatbot.editor.scenarios.agent.label')"
                      :description="$t('chatbot.editor.scenarios.agent.help')"
                      required
                    >
                      <div class="flex gap-2 items-start">
                        <CInputSelect
                          v-model="current.agentID"
                          :options="agentOptions"
                          optionLabel="label"
                          optionValue="value"
                          :placeholder="$t('chatbot.editor.scenarios.agent.placeholder')"
                          :hide-search="false"
                          class="flex-1"
                          :disabled="disabled"
                        />
                        <Button
                          v-if="current.agentID"
                          v-tooltip.bottom="$t('chatbot.editor.scenarios.agent.open')"
                          icon="pi pi-external-link"
                          severity="secondary"
                          @click="openAgent(current.agentID)"
                        />
                        <Button
                          v-else
                          v-tooltip.bottom="$t('chatbot.editor.scenarios.agent.create')"
                          icon="pi pi-plus"
                          severity="secondary"
                          @click="createAgent"
                        />
                      </div>
                    </CFormGroup>
                    <CFormGroup
                      :label="$t('chatbot.editor.scenarios.runAs.label')"
                      :description="$t('chatbot.editor.scenarios.runAs.help')"
                      required
                    >
                      <CInputUser
                        v-model="current.runAs"
                        :placeholder="$t('chatbot.editor.scenarios.runAs.placeholder')"
                        :disabled="disabled"
                      />
                    </CFormGroup>
                    <CFormGroup
                      :label="$t('chatbot.editor.scenarios.conversation.placeholder')"
                      :description="$t('chatbot.editor.scenarios.conversation.placeholderHelp')"
                      class="xl:col-span-2"
                    >
                      <InputText v-model="current.config.placeholder" :disabled="disabled" />
                    </CFormGroup>
                    <CFormGroup
                      :label="$t('chatbot.editor.scenarios.conversation.initialPrompt')"
                      class="xl:col-span-2"
                    >
                      <Textarea
                        v-model="current.config.initialPrompt"
                        :rows="2"
                        :disabled="disabled"
                      />
                    </CFormGroup>
                    <CInputToggleCard
                      v-model="current.config.typingIndicator"
                      :label="$t('chatbot.editor.scenarios.conversation.typingIndicator')"
                      :description="
                        $t('chatbot.editor.scenarios.conversation.typingIndicatorDescription')
                      "
                      class="col-span-2"
                      :disabled="disabled"
                    />
                  </template>

                  <template v-else-if="current.type === 'form'">
                    <CFormGroup
                      :label="$t('chatbot.editor.scenarios.form.fields')"
                      class="xl:col-span-2"
                    >
                      <template #actions>
                        <Button
                          :label="$t('general.label.add')"
                          icon="pi pi-plus"
                          severity="secondary"
                          size="small"
                          :disabled="disabled"
                          @click="
                            current.config.fields.push({
                              name: '',
                              label: '',
                              type: 'text',
                              required: false,
                            })
                          "
                        />
                      </template>
                      <CFormList
                        v-model="current.config.fields"
                        :columns="[
                          { label: $t('chatbot.editor.scenarios.form.fieldName'), width: '3fr' },
                          { label: $t('chatbot.editor.scenarios.form.fieldLabel'), width: '3fr' },
                          { label: $t('chatbot.editor.scenarios.form.fieldType'), width: '3fr' },
                          {
                            label: $t('chatbot.editor.scenarios.form.fieldRequired'),
                            width: '6rem',
                            headerClass: 'text-center',
                          },
                        ]"
                        :empty-message="$t('chatbot.editor.scenarios.form.empty')"
                        :disabled="disabled"
                      >
                        <template #row="{ item }">
                          <InputText
                            v-model="item.name"
                            size="small"
                            class="w-full"
                            :disabled="disabled"
                          />
                          <InputText
                            v-model="item.label"
                            size="small"
                            class="w-full"
                            :disabled="disabled"
                          />
                          <CInputSelect
                            v-model="item.type"
                            :options="fieldTypeOptions"
                            optionLabel="label"
                            optionValue="value"
                            size="small"
                            class="w-full"
                            :disabled="disabled"
                          />
                          <div class="flex items-center justify-center">
                            <CCheckbox
                              v-model="item.required"
                              :disabled="disabled"
                              :aria-label="$t('general.label.required')"
                            />
                          </div>
                        </template>
                      </CFormList>
                    </CFormGroup>
                    <CFormGroup :label="$t('chatbot.editor.scenarios.form.submitLabel')">
                      <InputText v-model="current.config.submitLabel" :disabled="disabled" />
                    </CFormGroup>
                  </template>

                  <template v-else-if="current.type === 'consent'">
                    <CFormGroup
                      :label="$t('chatbot.editor.scenarios.consent.body.label')"
                      :description="$t('chatbot.editor.scenarios.consent.body.help')"
                      class="xl:col-span-2"
                      required
                    >
                      <CRichTextInput
                        v-model="current.config.body"
                        :placeholder="$t('chatbot.editor.scenarios.consent.body.placeholder')"
                        min-body-height="6rem"
                        max-body-height="14rem"
                      />
                    </CFormGroup>
                    <CFormGroup
                      :label="$t('chatbot.editor.scenarios.consent.acceptLabel.label')"
                      :description="$t('chatbot.editor.scenarios.consent.acceptLabel.help')"
                    >
                      <InputText
                        v-model="current.config.acceptLabel"
                        :placeholder="
                          $t('chatbot.editor.scenarios.consent.acceptLabel.placeholder')
                        "
                        :disabled="disabled"
                      />
                    </CFormGroup>
                    <CFormGroup
                      :label="$t('chatbot.editor.scenarios.consent.rejectLabel.label')"
                      :description="$t('chatbot.editor.scenarios.consent.rejectLabel.help')"
                    >
                      <InputText
                        v-model="current.config.rejectLabel"
                        :placeholder="
                          $t('chatbot.editor.scenarios.consent.rejectLabel.placeholder')
                        "
                        :disabled="disabled"
                      />
                    </CFormGroup>
                  </template>
                </div>
              </CFormSection>

              <CFormSection
                :title="$t('chatbot.editor.scenarios.automation.title')"
                :description="$t('chatbot.editor.scenarios.automation.description')"
              >
                <div class="grid grid-cols-1 lg:grid-cols-2 gap-3">
                  <CFormGroup
                    :label="$t('chatbot.editor.scenarios.automation.before')"
                    :description="$t('chatbot.editor.scenarios.automation.beforeHelp')"
                  >
                    <CInputTAQ
                      :model-value="automationID(current.automation?.before?.automation)"
                      :placeholder="$t('chatbot.editor.scenarios.automation.placeholder')"
                      @update:model-value="setAutomation('before', $event)"
                      :disabled="disabled"
                    />
                  </CFormGroup>
                  <CFormGroup
                    :label="$t('chatbot.editor.scenarios.automation.after')"
                    :description="$t('chatbot.editor.scenarios.automation.afterHelp')"
                  >
                    <CInputTAQ
                      :model-value="automationID(current.automation?.after?.automation)"
                      :placeholder="$t('chatbot.editor.scenarios.automation.placeholder')"
                      @update:model-value="setAutomation('after', $event)"
                      :disabled="disabled"
                    />
                  </CFormGroup>
                </div>
              </CFormSection>
            </template>

            <template #empty>
              {{ $t('chatbot.editor.scenarios.selectHint') }}
            </template>
          </CListDetail>
        </CFormGroup>
      </CFormSection>

      <CFormSection :title="$t('chatbot.editor.handoff.sectionTitle')">
        <div class="flex flex-col gap-4">
          <CInputToggleCard
            v-model="handoff.enabled"
            :label="$t('chatbot.editor.handoff.enabled.label')"
            :description="$t('chatbot.editor.handoff.enabled.help')"
            :disabled="disabled"
          />

          <template v-if="handoff.enabled">
            <div class="grid grid-cols-1 lg:grid-cols-2 gap-3">
              <CFormGroup
                :label="$t('chatbot.editor.handoff.automation.onRequested.label')"
                :description="$t('chatbot.editor.handoff.automation.onRequested.help')"
              >
                <CInputTAQ
                  :model-value="automationID(handoff.automation?.onRequested?.automation)"
                  :placeholder="$t('chatbot.editor.handoff.automation.placeholder')"
                  @update:model-value="setHandoffAutomation('onRequested', $event)"
                  :disabled="disabled"
                />
              </CFormGroup>
              <CFormGroup
                :label="$t('chatbot.editor.handoff.automation.onAccepted.label')"
                :description="$t('chatbot.editor.handoff.automation.onAccepted.help')"
              >
                <CInputTAQ
                  :model-value="automationID(handoff.automation?.onAccepted?.automation)"
                  :placeholder="$t('chatbot.editor.handoff.automation.placeholder')"
                  @update:model-value="setHandoffAutomation('onAccepted', $event)"
                  :disabled="disabled"
                />
              </CFormGroup>
            </div>
          </template>
        </div>
      </CFormSection>
    </div>
  </CEditorSection>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const { CEditorSection, CInputSelect, CInputTAQ, CInputToggleCard, CInputUser, CRichTextInput } =
  components
const { t } = useI18n()

const AUTOMATION_PREFIX = 'corteza::automation:ng-automation/'

function automationID(resourceStr) {
  if (!resourceStr) return null
  return resourceStr.startsWith(AUTOMATION_PREFIX)
    ? resourceStr.slice(AUTOMATION_PREFIX.length)
    : resourceStr
}

function setAutomation(field, id) {
  if (!current.value) return
  if (!current.value.automation) current.value.automation = emptyAutomation()
  const hook = current.value.automation[field] || { automation: '', async: false }
  current.value.automation[field] = {
    automation: id ? `${AUTOMATION_PREFIX}${id}` : '',
    async: !!hook.async,
  }
}

function emptyAutomation() {
  return {
    before: { automation: '', async: false },
    after: { automation: '', async: false },
  }
}

const props = defineProps({
  agents: { type: Array, default: () => [] },
  disabled: { type: Boolean, default: false },
})

const scenarios = defineModel('scenarios', { type: Array, required: true })
const handoff = defineModel('handoff', { type: Object, required: true })

function setHandoffAutomation(phase, id) {
  if (!handoff.value.automation) {
    handoff.value.automation = {
      onRequested: { automation: '', async: false },
      onAccepted: { automation: '', async: false },
    }
  }
  const prev = handoff.value.automation[phase] || { automation: '', async: false }
  handoff.value.automation[phase] = {
    automation: id ? `${AUTOMATION_PREFIX}${id}` : '',
    async: !!prev.async,
  }
}

const agentOptions = computed(() =>
  props.agents.map(a => ({
    value: a.agentID,
    label: a.meta?.short || a.handle || a.agentID,
  })),
)

const selectedIdx = ref(scenarios.value.length ? 0 : -1)

const current = computed(() => (selectedIdx.value >= 0 ? scenarios.value[selectedIdx.value] : null))

const scenarioTypes = computed(() => [
  { label: t('chatbot.editor.scenarios.types.static_message'), value: 'static_message' },
  { label: t('chatbot.editor.scenarios.types.conversation'), value: 'conversation' },
  { label: t('chatbot.editor.scenarios.types.form'), value: 'form' },
  { label: t('chatbot.editor.scenarios.types.consent'), value: 'consent' },
])

const hasTypeSettings = computed(() =>
  scenarioTypes.value.some(({ value }) => value === current.value?.type),
)

const fieldTypeOptions = computed(() => [
  { label: t('chatbot.editor.scenarios.form.fieldTypes.text'), value: 'text' },
  { label: t('chatbot.editor.scenarios.form.fieldTypes.email'), value: 'email' },
  { label: t('chatbot.editor.scenarios.form.fieldTypes.number'), value: 'number' },
  { label: t('chatbot.editor.scenarios.form.fieldTypes.textarea'), value: 'textarea' },
])

function defaultScenarioConfig(type) {
  switch (type) {
    case 'static_message':
      return { message: '', autoAdvanceMs: 500 }
    case 'conversation':
      return { placeholder: '', initialPrompt: '', typingIndicator: true }
    case 'form':
      return { fields: [], submitLabel: '' }
    case 'consent':
      return { body: '', acceptLabel: '', rejectLabel: '' }
    default:
      return {}
  }
}

function ensureScenarioConfig() {
  if (!current.value) return
  current.value.config = {
    ...defaultScenarioConfig(current.value.type),
    ...(current.value.config || {}),
  }
}

function normalizeCurrent() {
  if (!current.value) return
  if (!current.value.type) current.value.type = 'static_message'
  ensureScenarioConfig()
}

const AUTO_NAME_PATTERN = /^(step|scenario)[_ ]\d+$/i
const typeLabelMap = computed(() =>
  Object.fromEntries(scenarioTypes.value.map(st => [st.value, st.label])),
)
const typeLabelSet = computed(() => new Set(Object.values(typeLabelMap.value)))

function isAutoName(name) {
  return !name || AUTO_NAME_PATTERN.test(name) || typeLabelSet.value.has(name)
}

watch(() => selectedIdx.value, normalizeCurrent, { immediate: true })
watch(
  () => current.value?.type,
  (newType, oldType) => {
    if (!current.value) return
    ensureScenarioConfig()
    if (newType && newType !== oldType && isAutoName(current.value.name)) {
      current.value.name = typeLabelMap.value[newType] || current.value.name
    }
  },
)

function nextStepNumber() {
  const taken = new Set(scenarios.value.map(s => s.id))
  let n = scenarios.value.length + 1
  while (taken.has(`step_${n}`)) n++
  return n
}

function addScenario() {
  const n = nextStepNumber()
  scenarios.value.push({
    id: `step_${n}`,
    name: t('chatbot.editor.scenarios.stepName', { n }),
    type: 'static_message',
    config: defaultScenarioConfig('static_message'),
    automation: emptyAutomation(),
  })
  selectedIdx.value = scenarios.value.length - 1
}

const handleIsDuplicate = computed(() => {
  if (!current.value?.id) return false
  return scenarios.value.some((s, i) => i !== selectedIdx.value && s.id === current.value.id)
})

function openAgent(agentID) {
  window.open(`/agentic/${agentID}/edit`, '_blank', 'noopener')
}

function createAgent() {
  window.open('/agentic/create', '_blank', 'noopener')
}
</script>
