<template>
  <Teleport to="#topbar-title" defer>
    <span>
      {{
        isEdit
          ? $t('federation.nodes.editor.title.edit')
          : $t('federation.nodes.editor.title.create')
      }}
    </span>
  </Teleport>

  <div v-if="loading" class="flex items-center justify-center h-full">
    <ProgressSpinner />
  </div>

  <Form
    v-else-if="node"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer class="flex-1 min-h-0" width="sections">
      <CEditorSections fill>
        <template v-if="isEdit && (canCreate || canGrantNode)" #toolbar>
          <CEditorToolbar
            :create-to="canCreate ? { name: 'federation.nodes.create' } : null"
            :create-label="$t('federation.nodes.list.new')"
          >
            <CPermissionsButton
              v-if="canGrantNode"
              v-tooltip.bottom="$t('general.label.permissions')"
              :resource="`corteza::federation:node/${node.nodeID}`"
              :title="node.name || node.nodeID"
              :target="node.name || node.nodeID"
            />
          </CEditorToolbar>
        </template>

        <CEditorSection
          id="info"
          icon="pi pi-id-card"
          :title="$t('federation.nodes.editor.info.title')"
          :description="$t('federation.nodes.editor.info.description')"
        >
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <CFormGroup name="name" :label="$t('federation.nodes.editor.info.name')" required>
              <InputText
                id="name"
                name="name"
                v-model="node.name"
                :placeholder="$t('federation.nodes.editor.info.name')"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup :label="$t('federation.nodes.editor.info.contact')" input-id="contact">
              <InputText
                id="contact"
                v-model="node.contact"
                type="email"
                placeholder="contact@example.com"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              name="baseURL"
              :label="$t('federation.nodes.editor.info.baseURL')"
              required
              class="md:col-span-2"
            >
              <InputText
                id="baseURL"
                name="baseURL"
                v-model="node.baseURL"
                placeholder="https://..."
                :disabled="!canEdit"
              />
            </CFormGroup>
          </div>
        </CEditorSection>

        <CEditorSection
          v-if="isEdit"
          id="pairing"
          icon="pi pi-link"
          :title="$t('federation.nodes.editor.pairing.title')"
          :description="$t('federation.nodes.editor.pairing.description')"
        >
          <div class="flex flex-col items-start gap-3" data-test-id="node-pairing">
            <CPill
              v-if="statusLook[node.status]"
              :tone="statusLook[node.status].tone"
              variant="outline"
              :icon="statusLook[node.status].icon"
            >
              {{ $t(`federation.nodes.list.status.${node.status}`) }}
            </CPill>
            <p
              v-if="statusLook[node.status]"
              class="text-sm text-muted-color m-0 whitespace-normal break-words"
            >
              {{ $t(`federation.nodes.editor.pairing.next.${node.status}`) }}
            </p>
            <Button
              v-if="node.canManageNode && pairingDue === 'generate'"
              :label="$t('federation.nodes.editor.pairing.generate')"
              icon="pi pi-qrcode"
              size="small"
              data-test-id="node-pairing-generate"
              @click="handleGenerateURI"
            />
            <Button
              v-if="node.canManageNode && pairingDue === 'confirm'"
              :label="$t('federation.nodes.editor.pairing.confirm')"
              icon="pi pi-check"
              size="small"
              :loading="confirming"
              data-test-id="node-pairing-confirm"
              @click="handleConfirmPair"
            />
          </div>
        </CEditorSection>

        <Message v-if="!canEdit" severity="warn" :closable="false">
          {{ $t('general.editor.readOnly') }}
        </Message>
      </CEditorSections>
    </CViewContainer>

    <CEditorActions :back-to="{ name: 'federation.nodes' }">
      <CInputDelete
        v-if="isEdit && node.canManageNode && !node.deletedAt"
        :label="$t('federation.nodes.editor.delete.label')"
        :message="$t('general.confirm.delete')"
        :header="node.name || node.nodeID"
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

  <!-- Generate URI Dialog -->
  <Dialog
    v-model:visible="uriDialogVisible"
    modal
    :header="$t('federation.nodes.editor.generatedURI.title')"
    :style="{ width: '600px' }"
  >
    <div class="flex flex-col gap-4 p-2">
      <div v-if="generatingURI" class="flex items-center justify-center p-4">
        <ProgressSpinner />
      </div>
      <template v-else>
        <p class="text-sm text-muted-color">
          {{ $t('federation.nodes.editor.generatedURI.description') }}
        </p>
        <div class="flex flex-col gap-2">
          <Textarea
            :value="generatedURI"
            readonly
            rows="4"
            class="font-mono text-sm w-full"
            :disabled="!canEdit"
          />
        </div>
      </template>
    </div>

    <template v-if="!generatingURI" #footer>
      <Button
        :label="$t('general.label.cancel')"
        severity="secondary"
        text
        size="small"
        @click="uriDialogVisible = false"
      />
      <Button :label="$t('general.label.copy')" icon="pi pi-copy" size="small" @click="copyURI" />
    </template>
  </Dialog>
</template>

<script setup>
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { components, useDraftGuard, usePresence, useRBACStore } from '@planetcrust/human-vue'
import { pairingAction, statusLook } from './status'

const { CEditorSection, CEditorSections, CEditorToolbar, CInputDelete, CPill, CViewContainer } =
  components

const vueRoute = useRoute()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('federation/', 'grant'))
const canCreate = computed(() => rbac.can('federation/', 'node.create'))
const router = useRouter()
const { t } = useI18n()
const $toast = inject('$toast')
const $FederationAPI = inject('$FederationAPI')

const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const confirming = ref(false)
const node = ref(null)
const { capture, isDirty, markSaved } = useDraftGuard({
  draft: node,
  busy: () => saving.value || deleting.value,
})

const uriDialogVisible = ref(false)
const generatingURI = ref(false)
const generatedURI = ref('')

const isEdit = computed(() => !!vueRoute.params.nodeID)

const canGrantNode = computed(() => !!node.value?.canGrant || canGrant.value)

// The pairing action due now for this node's status.
const pairingDue = computed(() => pairingAction(node.value?.status))

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || !!node.value?.canManageNode)

const initialValues = computed(() => ({
  name: node.value?.name || '',
  baseURL: node.value?.baseURL || '',
}))

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  if (!values.baseURL || values.baseURL.trim().length === 0) {
    errors.baseURL = [{ message: t('general.label.required') }]
  } else {
    try {
      new URL(values.baseURL)
    } catch {
      errors.baseURL = [{ message: t('federation.nodes.editor.info.baseURLInvalid') }]
    }
  }

  return { errors }
})

async function loadNode() {
  if (!vueRoute.params.nodeID) {
    node.value = { name: '', baseURL: '', contact: '' }
    capture()
    return
  }

  loading.value = true
  try {
    const raw = await $FederationAPI.nodeRead({ nodeID: vueRoute.params.nodeID })
    node.value = raw
    capture()
  } catch (e) {
    $toast.toastErrorHandler(t('federation.nodes.editor.fetch.error'))(e)
    router.push({ name: 'federation.nodes' })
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
      name: node.value.name,
      baseURL: node.value.baseURL,
      contact: node.value.contact,
    }

    if (isEdit.value) {
      payload.nodeID = node.value.nodeID
      await $FederationAPI.nodeUpdate(payload)
      node.value = { ...node.value, ...payload }
      capture()
      $toast.toastSuccess(t('federation.nodes.editor.update.success'))
    } else {
      const created = await $FederationAPI.nodeCreate(payload)
      $toast.toastSuccess(t('federation.nodes.editor.create.success'))
      markSaved()
      router.push({ name: 'federation.nodes.edit', params: { nodeID: created.nodeID } })
    }
  } catch (e) {
    $toast.toastErrorHandler(
      t(`federation.nodes.editor.${isEdit.value ? 'update' : 'create'}.error`),
    )(e)
  } finally {
    saving.value = false
  }
}

async function handleGenerateURI() {
  uriDialogVisible.value = true
  generatingURI.value = true
  generatedURI.value = ''

  try {
    const result = await $FederationAPI.nodeGenerateUri({ nodeID: node.value.nodeID })
    generatedURI.value = typeof result === 'string' ? result : result?.uri || JSON.stringify(result)
  } catch (e) {
    $toast.toastErrorHandler(t('federation.nodes.editor.generateURI.error'))(e)
    uriDialogVisible.value = false
  } finally {
    generatingURI.value = false
  }
}

async function handleConfirmPair() {
  confirming.value = true
  try {
    await $FederationAPI.nodeHandshakeConfirm({ nodeID: node.value.nodeID })
    $toast.toastSuccess(t('federation.nodes.pair.confirmSuccess'))
    await refreshNode()
  } catch (e) {
    $toast.toastErrorHandler(t('federation.nodes.pair.confirmError'))(e)
  } finally {
    confirming.value = false
  }
}

// Re-reads the node in place, keeping unsaved edits to its fields.
async function refreshNode() {
  const edits = isDirty()
    ? { name: node.value.name, baseURL: node.value.baseURL, contact: node.value.contact }
    : {}
  node.value = await $FederationAPI.nodeRead({ nodeID: node.value.nodeID })
  capture()
  Object.assign(node.value, edits)
}

async function handleDelete() {
  deleting.value = true
  try {
    await $FederationAPI.nodeDelete({ nodeID: node.value.nodeID })
    $toast.toastSuccess(t('federation.nodes.editor.delete.success'))
    router.push({ name: 'federation.nodes' })
  } catch (e) {
    $toast.toastErrorHandler(t('federation.nodes.editor.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

function copyURI() {
  navigator.clipboard.writeText(generatedURI.value).catch(() => {})
  $toast.toastSuccess(t('general.label.copied'))
}

// Who else has this node open, for the topbar pill.
usePresence(
  () =>
    isEdit.value && node.value?.nodeID ? [`corteza::federation:node/${node.value.nodeID}`] : [],
  { reload: loadNode },
)

onMounted(() => loadNode())
watch(
  () => vueRoute.params.nodeID,
  () => loadNode(),
)
</script>
