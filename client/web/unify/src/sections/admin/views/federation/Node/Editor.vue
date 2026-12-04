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

  <CLoadingState v-if="loading" fill />

  <Form
    v-else-if="node"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer class="flex-1 min-h-0" width="sections">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? node.name : $t('federation.nodes.editor.title.create')"
            resource="federation:node"
            :back-to="{ name: 'federation.nodes' }"
            :saved-at="savedAt"
            :dirty="isDirty()"
            :permissions="
              isEdit && canGrantNode
                ? {
                    resource: `corteza::federation:node/${node.nodeID}`,
                    title: node.name || node.nodeID,
                    target: node.name || node.nodeID,
                  }
                : null
            "
            :remove="
              isEdit && node.canManageNode && !node.deletedAt
                ? {
                    label: $t('federation.nodes.editor.delete.label'),
                    message: $t('general.confirm.delete'),
                    header: node.name || node.nodeID,
                  }
                : null
            "
            @remove="handleDelete"
          >
            <template #save>
              <Button
                v-if="isEdit && node.canManageNode && node.deletedAt"
                outlined
                size="small"
                :label="$t('general.label.restore')"
                icon="pi pi-replay"
                severity="warn"
                :loading="restoring"
                :disabled="saving"
                data-test-id="node-restore"
                @click="handleRestore"
              />
              <Button
                v-else-if="canEdit"
                data-test-id="editor-save"
                :disabled="!isDirty()"
                size="small"
                type="submit"
                :label="$t('general.label.save')"
                icon="pi pi-check"
                :loading="saving"
              />
            </template>
          </CEditorToolbar>
        </template>

        <CEditorSection
          id="info"
          icon="pi pi-info-circle"
          :title="$t('federation.nodes.editor.info.title')"
          :description="$t('federation.nodes.editor.info.description')"
        >
          <CFormSection :columns="2">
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
          </CFormSection>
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
            <p v-if="statusLook[node.status]" class="text-description m-0">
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

        <CNotice v-if="!canEdit" tone="attention">
          {{ $t('general.editor.readOnly') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>
  </Form>

  <!-- Pairing link dialog -->
  <CDialog
    v-model:visible="uriDialogVisible"
    :title="$t('federation.nodes.editor.generatedURI.title')"
  >
    <div class="flex flex-col gap-4 p-2" data-test-id="node-pairing-dialog">
      <CLoadingState v-if="generatingURI" />
      <template v-else>
        <p class="text-sm text-muted-color">
          {{ $t('federation.nodes.editor.generatedURI.description') }}
        </p>
        <Textarea
          :value="generatedURI"
          readonly
          rows="3"
          class="font-mono text-sm w-full"
          data-test-id="node-pairing-link"
        />
        <template v-if="node?.canManageNode">
          <CFormGroup :label="$t('federation.nodes.editor.invite.to')" input-id="invite-to">
            <InputText
              id="invite-to"
              v-model="inviteTo"
              type="email"
              placeholder="admin@example.com"
              class="w-full"
              data-test-id="node-invite-to"
            />
          </CFormGroup>
          <div class="flex flex-col gap-2" data-test-id="node-invite-preview">
            <CLoadingState v-if="previewLoading" />
            <template v-else-if="preview">
              <p class="m-0 text-sm whitespace-normal break-words">
                <span class="text-muted-color">
                  {{ $t('federation.nodes.editor.invite.subject') }}
                </span>
                {{ preview.subject }}
              </p>
              <iframe
                :srcdoc="preview.html"
                sandbox=""
                :title="$t('federation.nodes.editor.invite.preview')"
                class="w-full h-80 rounded-md border border-surface bg-white"
                data-test-id="node-invite-frame"
              />
            </template>
            <p v-else class="m-0 text-sm text-muted-color">
              {{ $t('federation.nodes.editor.invite.previewError') }}
            </p>
          </div>
        </template>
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
      <Button
        :label="$t('general.label.copy')"
        icon="pi pi-copy"
        size="small"
        :severity="node?.canManageNode ? 'secondary' : undefined"
        :outlined="!!node?.canManageNode"
        @click="copyURI"
      />
      <Button
        v-if="node?.canManageNode"
        :label="$t('federation.nodes.editor.invite.send')"
        icon="pi pi-envelope"
        size="small"
        :disabled="!isEmail(inviteTo)"
        :loading="sendingInvite"
        data-test-id="node-invite-send"
        @click="handleSendInvite"
      />
    </template>
  </CDialog>
</template>

<script setup>
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { components, useDraftGuard, usePresence, useRBACStore } from '@planetcrust/human-vue'
import { pairingAction, statusLook } from './status'

const {
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CLoadingState,
  CNotice,
  CPill,
  CViewContainer,
} = components

const vueRoute = useRoute()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('federation/', 'grant'))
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
// When this screen last saved, for the header.
const savedAt = ref(null)

const restoring = ref(false)
const uriDialogVisible = ref(false)
const generatingURI = ref(false)
const generatedURI = ref('')

const inviteTo = ref('')
const sendingInvite = ref(false)
// The invitation email as the server would send it now: { subject, html }.
const preview = ref(null)
const previewLoading = ref(false)

const isEmail = s => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test((s || '').trim())

const isEdit = computed(() => !!vueRoute.params.nodeID)

const canGrantNode = computed(() => !!node.value?.canGrant || canGrant.value)

// The pairing action due now for this node's status; none while it is deleted.
const pairingDue = computed(() =>
  node.value?.deletedAt ? null : pairingAction(node.value?.status),
)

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
      savedAt.value = new Date()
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
  preview.value = null
  inviteTo.value = node.value.contact || ''

  try {
    const result = await $FederationAPI.nodeGenerateUri({ nodeID: node.value.nodeID })
    generatedURI.value = typeof result === 'string' ? result : result?.uri || JSON.stringify(result)
  } catch (e) {
    $toast.toastErrorHandler(t('federation.nodes.editor.generateURI.error'))(e)
    uriDialogVisible.value = false
    return
  } finally {
    generatingURI.value = false
  }

  if (node.value.canManageNode) await loadPreview()
}

async function loadPreview() {
  previewLoading.value = true
  try {
    preview.value = await $FederationAPI.nodeInvitation({ nodeID: node.value.nodeID })
  } catch {
    preview.value = null
  } finally {
    previewLoading.value = false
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

async function handleRestore() {
  restoring.value = true
  try {
    await $FederationAPI.nodeUndelete({ nodeID: node.value.nodeID })
    await loadNode()
    $toast.toastSuccess(t('federation.nodes.editor.restore.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('federation.nodes.editor.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

async function handleSendInvite() {
  const to = inviteTo.value.trim()
  sendingInvite.value = true
  try {
    await $FederationAPI.nodeInvite({ nodeID: node.value.nodeID, email: to })
    $toast.toastSuccess(t('federation.nodes.editor.invite.success', { to }))
    uriDialogVisible.value = false
  } catch (e) {
    $toast.toastErrorHandler(t('federation.nodes.editor.invite.error'))(e)
  } finally {
    sendingInvite.value = false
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
