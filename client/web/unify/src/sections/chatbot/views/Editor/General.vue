<template>
  <CEditorSection
    id="general"
    icon="pi pi-info-circle"
    :title="$t('chatbot.editor.panels.general')"
    :description="$t('chatbot.editor.panels.generalDescription')"
  >
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <CFormGroup
        :label="$t('chatbot.editor.name.label')"
        :description="$t('chatbot.editor.name.help')"
        input-id="name"
      >
        <InputText id="name" v-model="chatbot.name" :disabled="disabled" />
      </CFormGroup>

      <CFormGroup
        :label="$t('chatbot.editor.handle.label')"
        :description="$t('chatbot.editor.handle.help')"
        input-id="handle"
      >
        <InputText id="handle" v-model="chatbot.handle" :disabled="disabled" />
      </CFormGroup>

      <ItemTileInput
        :icon="chatbot.icon"
        :color="chatbot.color"
        :disabled="disabled"
        @update:icon="chatbot.icon = $event"
        @update:color="chatbot.color = $event"
      />

      <CFormGroup
        :label="$t('chatbot.editor.description.label')"
        :description="$t('chatbot.editor.description.help')"
        input-id="description"
        class="lg:col-span-2"
      >
        <MarkdownTextarea
          id="description"
          :html="false"
          v-model="chatbot.description"
          :rows="2"
          :disabled="disabled"
        />
      </CFormGroup>

      <CFormGroup
        :label="$t('general.resourceLabels.field.label')"
        :description="$t('general.resourceLabels.field.help')"
        class="lg:col-span-2"
      >
        <CInputLabel v-model="chatbot.labels" :projectID="projectID" :disabled="disabled" />
      </CFormGroup>

      <CInputToggleCard
        v-model="chatbot.enabled"
        :label="$t('chatbot.editor.enabled.label')"
        :description="$t('chatbot.editor.enabled.help')"
        class="self-start"
        :disabled="disabled"
      />

      <div class="hidden lg:block" />

      <Divider class="lg:col-span-2 !my-0" />

      <CFormGroup :label="$t('chatbot.editor.embed.label')">
        <div class="flex gap-2 items-start">
          <Textarea
            :model-value="embedSnippet"
            readonly
            rows="2"
            class="flex-1 font-mono text-xs"
            :disabled="disabled"
          />
          <Button
            v-tooltip.bottom="$t('chatbot.editor.embed.copy')"
            icon="pi pi-copy"
            severity="secondary"
            :disabled="!chatbot.widgetKey"
            @click="copySnippet"
          />
        </div>
      </CFormGroup>

      <CFormGroup :label="$t('chatbot.editor.widgetKey.label')">
        <div class="flex gap-2 items-start">
          <InputGroup class="flex-1">
            <InputText
              :model-value="chatbot.widgetKey || $t('chatbot.editor.widgetKey.notGenerated')"
              readonly
              class="font-mono"
              :disabled="disabled"
            />
            <Button
              v-tooltip.bottom="$t('chatbot.editor.widgetKey.regenerate')"
              icon="pi pi-refresh"
              severity="warn"
              :disabled="!canRegenerate"
              @click="confirmRegenerate"
            />
          </InputGroup>
          <Button
            v-tooltip.bottom="$t('chatbot.editor.widgetKey.copy')"
            icon="pi pi-copy"
            severity="secondary"
            :disabled="!chatbot.widgetKey"
            @click="copyKey"
          />
        </div>
      </CFormGroup>

      <CFormGroup
        :label="$t('chatbot.editor.panels.origins')"
        :description="$t('chatbot.editor.origins.help')"
      >
        <template #actions>
          <Button
            :label="$t('general.label.add')"
            icon="pi pi-plus"
            severity="secondary"
            size="small"
            :disabled="disabled"
            @click="addOrigin"
          />
        </template>
        <CFormList
          v-model="chatbot.allowedOrigins"
          :columns="[{ label: '', width: '1fr' }]"
          :empty-message="$t('chatbot.editor.origins.empty')"
          :disabled="disabled"
        >
          <template #row="{ index }">
            <InputText
              v-model="chatbot.allowedOrigins[index]"
              placeholder="https://example.com"
              size="small"
              class="w-full"
              :disabled="disabled"
            />
          </template>
        </CFormList>
      </CFormGroup>

      <CFormGroup
        :label="$t('chatbot.editor.sessionTTL.label')"
        :description="$t('chatbot.editor.sessionTTL.help')"
        input-id="sessionTTL"
        class="self-start"
      >
        <CInputDuration
          v-model="chatbot.sessionTTL"
          input-id="sessionTTL"
          :presets="['1h', '2h', '8h', '24h', '168h']"
          :empty-label="$t('chatbot.editor.sessionTTL.default')"
          :disabled="disabled"
          test-id="session-ttl"
        />
      </CFormGroup>
    </div>
  </CEditorSection>
</template>

<script setup>
import { useHandleFromName } from '@/utils/useHandleFromName'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import ItemTileInput from '@/components/ItemTileInput.vue'
import { components } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import { useConfirm } from 'primevue/useconfirm'
import { useI18n } from 'vue-i18n'

const { CEditorSection, CInputDuration, CInputLabel, CInputToggleCard } = components

const props = defineProps({
  isCreate: { type: Boolean, default: false },
  disabled: { type: Boolean, default: false },
  projectID: { type: String, default: null },
})

const chatbot = defineModel('chatbot', { type: Object, required: true })

const emit = defineEmits(['regenerate-key'])

const { t } = useI18n()
const $toast = inject('$toast')
const confirm = useConfirm()

const canRegenerate = computed(() => !props.isCreate && !!chatbot.value.widgetKey)

const embedSnippet = computed(() => {
  if (!chatbot.value.widgetKey) return ''
  const origin = typeof window !== 'undefined' ? window.location.origin : ''
  // eslint-disable-next-line no-useless-escape -- an unescaped closing tag ends the SFC script block
  return `<script src="${origin}/chatbot/widget.js" data-widget-key="${chatbot.value.widgetKey}" async><\/script>`
})

function addOrigin() {
  chatbot.value.allowedOrigins.push('')
}

async function copyKey() {
  await navigator.clipboard.writeText(chatbot.value.widgetKey)
  $toast?.toastSuccess(t('chatbot.editor.widgetKey.copied'))
}

async function copySnippet() {
  await navigator.clipboard.writeText(embedSnippet.value)
  $toast?.toastSuccess(t('chatbot.editor.embed.copied'))
}

function confirmRegenerate() {
  confirm.require({
    message: t('chatbot.editor.widgetKey.regenerateConfirm'),
    header: t('chatbot.editor.widgetKey.regenerate'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: {
      label: t('chatbot.editor.widgetKey.regenerate'),
      severity: 'warn',
      size: 'small',
    },
    accept: () => emit('regenerate-key'),
  })
}

// A new one's handle follows its name until the handle is typed by hand.
useHandleFromName(() => chatbot.value, { creating: () => props.isCreate })
</script>
