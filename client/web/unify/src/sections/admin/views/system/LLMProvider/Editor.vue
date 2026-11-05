<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <Form
    v-else-if="llmProvider"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer width="sections" class="flex-1 min-h-0">
      <CEditorSections fill>
        <template v-if="isEdit" #toolbar>
          <CEditorToolbar
            :create-to="canCreate ? { name: 'system.llmProviders.create' } : null"
            :create-label="$t('system.llmProviders.list.new')"
          >
            <CPill :tone="statusTag.tone" :icon="statusTag.icon">
              {{ $t(`system.llmProviders.editor.info.statusOptions.${llmProvider.status}`) }}
            </CPill>
            <Button
              v-if="canEdit"
              :label="$t('system.llmProviders.editor.info.checkAgain')"
              icon="pi pi-refresh"
              severity="secondary"
              size="small"
              text
              :loading="checking"
              @click="handleCheck"
            />
            <Divider layout="vertical" />
            <Button
              :label="$t('system.llmProviders.editor.info.updateKey')"
              icon="pi pi-key"
              severity="secondary"
              size="small"
              outlined
              @click="openApiKeyDialog"
            />
          </CEditorToolbar>
        </template>

        <CNotice
          v-if="isEdit && statusReason && llmProvider.status !== 'active'"
          tone="attention"
          class="whitespace-normal break-words"
        >
          {{ $t('system.llmProviders.editor.info.statusReason', { reason: statusReason }) }}
        </CNotice>

        <CEditorSection
          id="basic"
          resource="system:llm-provider"
          :title="$t('system.llmProviders.editor.tabs.basic')"
          :description="$t('system.llmProviders.editor.tabs.basicDescription')"
        >
          <CFormSection :columns="2">
            <CFormGroup name="short" :label="$t('system.llmProviders.editor.info.short')">
              <InputText
                id="short"
                name="short"
                v-model="llmProvider.meta.short"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup name="handle" :label="$t('system.llmProviders.editor.info.handle')">
              <InputText
                id="handle"
                name="handle"
                v-model="llmProvider.handle"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.llmProviders.editor.info.description')"
              input-id="description"
              class="md:col-span-2"
            >
              <MarkdownTextarea
                id="description"
                :html="false"
                v-model="llmProvider.meta.description"
                :rows="3"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <Divider class="md:col-span-2" />

            <CFormGroup
              name="provider"
              :label="$t('system.llmProviders.editor.info.provider')"
              required
            >
              <CInputSelect
                id="provider"
                name="provider"
                v-model="llmProvider.provider"
                :options="providerOptions"
                option-label="label"
                option-value="value"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.llmProviders.editor.config.promptURL')"
              :description="$t('system.llmProviders.editor.config.promptURLHelp')"
              input-id="promptURL"
            >
              <InputText
                id="promptURL"
                v-model="llmProvider.config.promptURL"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.llmProviders.editor.config.timeout')"
              :description="$t('system.llmProviders.editor.config.timeoutHelp')"
              input-id="timeout"
            >
              <CInputDuration
                v-model="llmProvider.config.timeout"
                input-id="timeout"
                :presets="['30s', '1m', '2m', '5m', '15m']"
                :empty-label="$t('system.llmProviders.editor.config.timeoutDefault')"
                :disabled="!canEdit"
                test-id="timeout"
              />
            </CFormGroup>

            <CFormGroup
              v-if="!isEdit"
              name="apiKey"
              :label="$t('system.llmProviders.editor.info.apiKey')"
              :description="keyOptional ? $t('system.llmProviders.editor.info.apiKeyOptional') : ''"
              :required="!keyOptional"
            >
              <InputText id="apiKey" name="apiKey" v-model="apiKey" :disabled="!canEdit" />
            </CFormGroup>

            <CInputToggleCard
              v-model="llmProvider.config.default"
              :label="$t('system.llmProviders.editor.info.default')"
              :description="$t('system.llmProviders.editor.info.defaultHelp')"
              :hint="$t('system.llmProviders.editor.info.defaultHint')"
              :disabled="!canEdit"
              class="md:col-span-2"
            />
          </CFormSection>
        </CEditorSection>

        <CEditorSection
          v-if="isEdit && llmProvider.canUpdateLlmProvider"
          id="usage"
          icon="pi pi-chart-bar"
          :title="$t('agent.tokenUsage.title')"
          :description="$t('agent.tokenUsage.providerDescription')"
        >
          <TokenUsage :load="loadTokenUsage" scope="agent" :agent-route="agentRoute" />
        </CEditorSection>
        <CNotice v-if="!canEdit" tone="attention">
          {{ $t('general.editor.readOnly') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>

    <CEditorActions :back-to="{ name: 'system.llmProviders' }">
      <CInputDelete
        v-if="isEdit && llmProvider.canDeleteLlmProvider"
        :label="$t('system.llmProviders.editor.info.delete')"
        :message="$t('general.confirm.delete')"
        :header="llmProvider.meta?.short || llmProvider.handle"
        :disabled="deleting"
        @confirm="handleDelete"
      />
      <Button
        v-if="canEdit"
        type="submit"
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
      />
    </CEditorActions>
  </Form>

  <CDialog
    v-model:visible="apiKeyDialog"
    :title="$t('system.llmProviders.editor.info.updateKey')"
    size="sm"
  >
    <CFormGroup :label="$t('system.llmProviders.editor.info.apiKey')" input-id="dialogApiKey">
      <InputText id="dialogApiKey" v-model="apiKey" autocomplete="off" :disabled="!canEdit" />
    </CFormGroup>

    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.label.cancel')"
          severity="secondary"
          text
          size="small"
          @click="closeApiKeyDialog"
        />
        <Button
          :label="$t('general.label.save')"
          size="small"
          :loading="savingApiKey"
          :disabled="!apiKey"
          @click="handleUpdateApiKey"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import TokenUsage from '@/components/tokenUsage/TokenUsage.vue'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { system } from '@planetcrust/human-js'
import { components, useDraftGuard, useRBACStore } from '@planetcrust/human-vue'

const {
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputDelete,
  CInputDuration,
  CInputSelect,
  CLoadingState,
  CNotice,
  CPill,
  CViewContainer,
} = components

const route = useRoute()
const rbac = useRBACStore()
const canCreate = computed(() => rbac.can('system/', 'llm-provider.create'))
const router = useRouter()
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const savingApiKey = ref(false)
const apiKeyDialog = ref(false)
const llmProvider = ref(null)
// The provider as the server last returned it; the key dialog saves against
// this, never the form's unsaved edits.
const stored = ref(null)
// Why the last check made here left the provider inactive; it is not stored.
const statusReason = ref('')
const checking = ref(false)
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: llmProvider,
  busy: () => saving.value || deleting.value,
})
const apiKey = ref('')

const isEdit = computed(() => !!route.params.llmProviderID)

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || !!llmProvider.value?.canUpdateLlmProvider)

function loadTokenUsage(params) {
  return $SystemAPI.llmProviderTokenUsage({ llmProviderID: route.params.llmProviderID, ...params })
}

function agentRoute(a) {
  return { name: 'agentic.edit', params: { agentID: a.agentID } }
}

const pageTitle = computed(() =>
  isEdit.value
    ? t('system.llmProviders.editor.title.edit')
    : t('system.llmProviders.editor.title.create'),
)

const providerDefaultURLs = {
  mistral: 'https://api.mistral.ai/v1',
  anthropic: 'https://api.anthropic.com',
  openai: 'https://api.openai.com/v1',
}

const providerOptions = computed(() => [
  { label: 'Mistral', value: 'mistral' },
  { label: 'Anthropic', value: 'anthropic' },
  { label: 'OpenAI', value: 'openai' },
  { label: t('system.llmProviders.editor.info.providerOther'), value: 'other' },
])

// Only an OpenAI-compatible server of your own may need no key.
const keyOptional = computed(() => llmProvider.value?.provider === 'other')

const statusTags = {
  active: { tone: 'positive', icon: 'pi pi-check-circle' },
  unauthorized: { tone: 'negative', icon: 'pi pi-times-circle' },
  unreachable: { tone: 'attention', icon: 'pi pi-exclamation-triangle' },
}
const statusTag = computed(
  () => statusTags[llmProvider.value?.status] || { tone: 'attention', icon: 'pi pi-pause-circle' },
)

const initialValues = computed(() => ({
  short: llmProvider.value?.meta?.short || '',
  handle: llmProvider.value?.handle || '',
  provider: llmProvider.value?.provider || '',
  ...(!isEdit.value ? { apiKey: apiKey.value || '' } : {}),
}))

// The kind is read from the record, not the form's values: the URL watcher
// changes it without the form hearing of it.
const resolver = ref(({ values }) => {
  const errors = {}
  const kind = llmProvider.value?.provider || ''

  if (kind.trim().length === 0) {
    errors.provider = [{ message: t('general.label.required') }]
  }

  if (!isEdit.value && kind !== 'other' && (!values.apiKey || values.apiKey.trim().length === 0)) {
    errors.apiKey = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [{ message: t('system.llmProviders.editor.info.invalid-handle-characters') }]
  }

  return { errors }
})

async function loadLlmProvider() {
  const llmProviderID = route.params.llmProviderID
  if (!llmProviderID) {
    const defaultProvider = providerOptions.value[0]?.value || ''
    llmProvider.value = new system.LlmProvider({
      status: 'active',
      provider: defaultProvider,
      config: { promptURL: providerDefaultURLs[defaultProvider] || '' },
    })
    capture()
    return
  }

  loading.value = true
  try {
    const raw = await $SystemAPI.llmProviderRead({ llmProviderID })
    stored.value = new system.LlmProvider(raw)
    llmProvider.value = new system.LlmProvider(raw)
    capture()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.llmProvider.fetch.error'))(e)
    router.push({ name: 'system.llmProviders' })
  } finally {
    loading.value = false
  }
}

async function handleSubmit({ valid }) {
  if (!valid) {
    $toast.toastWarning(t('general.notification.formErrors'))
    nextTick(() => {
      document
        .querySelector('.p-message-error')
        ?.scrollIntoView({ behavior: 'smooth', block: 'center' })
    })
    return
  }

  saving.value = true
  try {
    const payload = {
      handle: llmProvider.value.handle,
      provider: llmProvider.value.provider,
      status: llmProvider.value.status,
      meta: llmProvider.value.meta,
      config: llmProvider.value.config,
    }

    if (isEdit.value) {
      payload.llmProviderID = llmProvider.value.llmProviderID
      const raw = await $SystemAPI.llmProviderUpdate(payload)
      stored.value = new system.LlmProvider(raw)
      llmProvider.value = new system.LlmProvider(raw)
      capture()
      statusReason.value = raw.statusReason || ''
      $toast.toastSuccess(t('notification.llmProvider.update.success'))
    } else {
      payload.apiKey = apiKey.value
      const created = await $SystemAPI.llmProviderCreate(payload)
      $toast.toastSuccess(t('notification.llmProvider.create.success'))
      if (created.statusReason) {
        $toast.toastWarning(
          t('system.llmProviders.editor.info.statusReason', { reason: created.statusReason }),
        )
      }
      markSaved()
      router.push({
        name: 'system.llmProviders.edit',
        params: { llmProviderID: created.llmProviderID },
      })
    }
  } catch (e) {
    $toast.toastErrorHandler(
      t(`notification.llmProvider.${isEdit.value ? 'update' : 'create'}.error`),
    )(e)
  } finally {
    saving.value = false
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await $SystemAPI.llmProviderDelete({ llmProviderID: llmProvider.value.llmProviderID })
    $toast.toastSuccess(t('notification.llmProvider.delete.success'))
    router.push({ name: 'system.llmProviders' })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.llmProvider.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

function openApiKeyDialog() {
  apiKey.value = ''
  apiKeyDialog.value = true
}

function closeApiKeyDialog() {
  apiKey.value = ''
  apiKeyDialog.value = false
}

// takeChecked takes a provider the server has just checked. Unsaved edits
// stay in the form, which then takes only the new status.
function takeChecked(raw) {
  const edited = isDirty()
  stored.value = new system.LlmProvider(raw)
  if (edited) {
    llmProvider.value.status = raw.status
  } else {
    llmProvider.value = new system.LlmProvider(raw)
    capture()
  }
  statusReason.value = raw.statusReason || ''
}

async function handleCheck() {
  checking.value = true
  try {
    const raw = await $SystemAPI.llmProviderValidate({
      llmProviderID: stored.value.llmProviderID,
    })
    takeChecked(raw)
    if (raw.status === 'active') {
      $toast.toastSuccess(t('notification.llmProvider.validate.success'))
    }
  } catch (e) {
    $toast.toastErrorHandler(t('notification.llmProvider.validate.error'))(e)
  } finally {
    checking.value = false
  }
}

async function handleUpdateApiKey() {
  savingApiKey.value = true
  try {
    const payload = {
      llmProviderID: stored.value.llmProviderID,
      handle: stored.value.handle,
      provider: stored.value.provider,
      status: stored.value.status,
      meta: stored.value.meta,
      config: stored.value.config,
      apiKey: apiKey.value,
    }
    const raw = await $SystemAPI.llmProviderUpdate(payload)
    takeChecked(raw)
    apiKey.value = ''
    apiKeyDialog.value = false
    $toast.toastSuccess(t('notification.llmProvider.apiKeyUpdate.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.llmProvider.apiKeyUpdate.error'))(e)
  } finally {
    savingApiKey.value = false
  }
}

// Both watchers answer the person's edits, never a load: a record swapped in
// is taken as stored, so an existing provider opens clean and keeps its kind.

// Prefill prompt URL when provider changes
watch(
  () => [llmProvider.value, llmProvider.value?.provider],
  ([record, newProvider], [prevRecord] = []) => {
    if (!record || record !== prevRecord || !newProvider) return
    const currentURL = llmProvider.value.config?.promptURL || ''
    const defaultURLs = Object.values(providerDefaultURLs)
    // Only prefill if empty or is another provider's default
    if (!currentURL || defaultURLs.includes(currentURL)) {
      if (!llmProvider.value.config) llmProvider.value.config = {}
      llmProvider.value.config.promptURL = providerDefaultURLs[newProvider] || ''
    }
  },
)

// Switch provider when a known provider's default URL is typed; any other URL
// leaves the kind as chosen, since a proxy or regional endpoint speaks its API
watch(
  () => [llmProvider.value, llmProvider.value?.config?.promptURL],
  ([record, newURL], [prevRecord] = []) => {
    if (!record || record !== prevRecord || !newURL) return
    const matchedProvider = Object.entries(providerDefaultURLs).find(([, url]) => url === newURL)
    if (matchedProvider) {
      llmProvider.value.provider = matchedProvider[0]
    }
  },
)

onMounted(() => loadLlmProvider())
watch(
  () => route.params.llmProviderID,
  () => loadLlmProvider(),
)
</script>
