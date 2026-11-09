<template>
  <CPanel data-test-id="desk-advisor">
    <div class="flex flex-col gap-4">
      <div class="flex flex-col gap-0.5">
        <span class="text-item-title">{{ $t(`${S}.title`) }}</span>
        <span class="text-caption whitespace-normal break-words">{{ $t(`${S}.hint`) }}</span>
      </div>
      <CInputToggleCard
        :model-value="advisor.on"
        :label="$t(`${S}.on`)"
        :description="$t(`${S}.onHint`)"
        :disabled="!editable"
        data-test-id="desk-advisor-on"
        @update:model-value="set({ on: $event })"
      />
      <CNotice v-if="!advisor.on" tone="neutral" data-test-id="desk-advisor-off">
        {{ waiting == null ? $t(`${S}.offPlain`) : $t(`${S}.off`, { count: waiting }, waiting) }}
      </CNotice>
      <CInputToggleCard
        :model-value="advisor.privacy"
        :label="$t(`${S}.privacy`)"
        :description="$t(`${S}.privacyHint`)"
        :disabled="!editable"
        data-test-id="desk-advisor-privacy"
        @update:model-value="set({ privacy: $event })"
      />
      <div class="flex flex-wrap gap-4">
        <CFormGroup
          input-id="desk-advisor-provider"
          :label="$t(`${S}.provider`)"
          :description="$t(`${S}.providerHint`)"
          class="min-w-0"
          style="flex: 1 1 16rem"
        >
          <CInputSelect
            v-if="editable"
            input-id="desk-advisor-provider"
            :model-value="advisor.providerID || DEFAULT"
            :options="providerOptions"
            option-label="label"
            option-value="value"
            fluid
            data-test-id="desk-advisor-provider"
            @update:model-value="
              set({ providerID: !$event || $event === DEFAULT ? '' : $event, model: '' })
            "
          />
          <span v-else class="text-sm whitespace-normal break-words">{{ providerText }}</span>
        </CFormGroup>
        <CFormGroup
          input-id="desk-advisor-model"
          :label="$t(`${S}.model`)"
          :description="$t(advisor.providerID ? `${S}.modelHint` : `${S}.modelOfDefault`)"
          class="min-w-0"
          style="flex: 1 1 16rem"
        >
          <ModelField
            v-if="editable"
            input-id="desk-advisor-model"
            :model-value="advisor.model"
            :provider-id="advisor.providerID"
            :placeholder="$t(`${S}.ownModel`)"
            :fallback="$t('project.console.companion.fields.modelFallback')"
            data-test-id="desk-advisor-model"
            @update:model-value="set({ model: $event })"
          />
          <span v-else class="text-sm whitespace-normal break-words">
            {{ advisor.model || $t(`${S}.ownModel`) }}
          </span>
        </CFormGroup>
      </div>
      <ul class="m-0 pl-5 flex flex-col gap-1 text-caption">
        <li v-for="k in NOTES" :key="k" class="whitespace-normal break-words">
          {{ $t(`${S}.notes.${k}`) }}
        </li>
      </ul>
    </div>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ModelField from '../../companion/kinds/ModelField.vue'
import { OPEN_STATUSES } from '../../config/requests'
import { providerName } from '../../config/sla'
import { useConsoleStore } from '../../stores/console'

// Desk settings › Intake: the triage advisor, which recommends a queue,
// impact, urgency and owner for each request filed outside the desk, and the
// LLM provider and model it runs on. None picked is the default provider and
// its own model.
const { CInputSelect, CInputToggleCard, CNotice, CPanel } = components

const props = defineProps({
  // The draft: { on, providerID, model }.
  advisor: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})
const emit = defineEmits(['update'])

const S = 'project.console.desk.settings.intake'
const DEFAULT = 'default'
const NOTES = ['sent', 'permits', 'usage']
const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI', null)

const set = patch => emit('update', { ...props.advisor, ...patch })

const store = useConsoleStore()
const waiting = ref(null)

const providers = computed(() =>
  store.deskProviders.filter(p => !p.deletedAt && p.status === 'active'),
)

const defaultProvider = computed(() => providers.value.find(p => p.config?.default))

const providerOptions = computed(() => {
  const named = providers.value
    .map(p => ({ value: String(p.llmProviderID), label: providerName(p) }))
    .sort((a, b) => a.label.localeCompare(b.label))
  const id = props.advisor.providerID
  if (id && !named.some(o => o.value === id)) named.unshift({ value: id, label: t(`${S}.gone`) })
  const dflt = defaultProvider.value
  return [
    {
      value: DEFAULT,
      label: dflt ? t(`${S}.defaultOf`, { name: providerName(dflt) }) : t(`${S}.default`),
    },
    ...named,
  ]
})

const providerText = computed(
  () => providerOptions.value.find(o => o.value === (props.advisor.providerID || DEFAULT))?.label,
)

onMounted(async () => {
  if (!$SystemAPI) return
  const triage = await $SystemAPI
    .projectRequestDeskList({ untriaged: true, status: OPEN_STATUSES, limit: 1, incTotal: true })
    .catch(() => null)
  waiting.value = triage ? Number(triage.filter?.total) || 0 : null
})
</script>
