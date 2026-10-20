<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <Teleport to="#topbar-tools" defer>
    <CPresencePill v-if="isEdit" :people="othersHere" />
    <ButtonGroup v-if="isEdit" class="gap-1">
      <Button
        :label="$t('namespace.visit')"
        icon="pi pi-external-link"
        size="small"
        :disabled="!namespace?.enabled"
        @click="visitNamespace"
      />
      <Button
        icon="pi pi-cog"
        size="small"
        v-tooltip.bottom="$t('namespace.configure')"
        @click="configureNamespace"
      />
      <NamespaceTranslator
        v-if="namespace"
        :namespace="namespace"
        @update:namespace="namespace = $event"
      />
    </ButtonGroup>
  </Teleport>

  <!-- Loading -->
  <div v-if="loading" class="flex items-center justify-center h-full">
    <ProgressSpinner />
  </div>

  <!-- Form -->
  <Form
    v-else-if="namespace"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer scroll>
      <div
        v-if="isEdit && (namespace?.canExportNamespace || namespace?.canGrant)"
        class="flex justify-end gap-2"
      >
        <Button
          v-if="namespace?.canExportNamespace"
          :label="$t('namespace.export')"
          icon="pi pi-download"
          size="small"
          severity="secondary"
          outlined
          @click="exportNamespace"
        />
        <CPermissionsButton
          v-if="namespace?.canGrant"
          :resource="`corteza::compose:namespace/${namespace.namespaceID}`"
          :title="namespace.name || namespace.slug || namespace.namespaceID"
          :target="namespace.name || namespace.slug || namespace.namespaceID"
          v-tooltip.bottom="$t('general.label.permissions')"
          severity="secondary"
          size="small"
        />
      </div>

      <Card :pt="{ body: { class: 'p-0' }, content: { class: 'p-0' } }" class="overflow-hidden">
        <template #content>
          <div class="flex flex-col gap-5 p-5">
            <!-- Name + Slug inline -->
            <div class="flex gap-4">
              <CFormGroup name="name" :label="$t('namespace.name.label')" required class="flex-1">
                <InputText
                  id="name"
                  name="name"
                  v-model="namespace.name"
                  :placeholder="$t('namespace.name.placeholder')"
                />
              </CFormGroup>

              <CFormGroup
                name="slug"
                :label="$t('namespace.slug.label')"
                :description="$t('namespace.slug.description')"
                class="flex-1"
              >
                <InputText
                  id="slug"
                  name="slug"
                  v-model="namespace.slug"
                  :placeholder="$t('namespace.slug.placeholder')"
                />
              </CFormGroup>
            </div>

            <!-- Labels -->
            <div class="flex gap-4">
              <CFormGroup :label="$t('namespace.labels.label')" class="flex-1">
                <CInputLabel
                  v-model="namespace.labels"
                  :placeholder="$t('namespace.labels.placeholder')"
                  :create-label="$t('namespace.labels.createNew')"
                  :create-dialog-label="$t('namespace.labels.dialogCreate')"
                  :name-label="$t('namespace.labels.name')"
                  :save-btn-label="$t('general.label.save')"
                  :cancel-btn-label="$t('general.label.cancel')"
                />
              </CFormGroup>
              <div class="flex-1" />
            </div>

            <!-- Enabled -->
            <div class="flex items-center gap-2">
              <Checkbox id="enabled" v-model="namespace.enabled" binary />
              <label for="enabled">{{ $t('namespace.enabled.label') }}</label>
            </div>

            <Divider />

            <!-- Logo -->
            <div class="flex flex-col gap-2">
              <div class="flex items-center gap-2">
                <Checkbox id="logoEnabled" v-model="namespace.meta.logoEnabled" binary />
                <label for="logoEnabled">{{ $t('namespace.logo.show') }}</label>
              </div>
              <CFileDropZone
                v-if="namespace.meta.logoEnabled"
                accept="image/*"
                :uploading="logoUploading"
                :error="logoError"
                :preview-url="logoPreviewUrl"
                :clearable="!!namespace.meta.logo"
                :drop-label="$t('namespace.logo.upload')"
                compact
                preview-max-width="100%"
                preview-max-height="200px"
                :label="$t('namespace.logo.show')"
                @select="onLogoSelect"
                @clear="onLogoClear"
              />
            </div>

            <!-- Subtitle -->
            <CFormGroup :label="$t('namespace.subtitle.label')" input-id="subtitle">
              <InputText
                id="subtitle"
                v-model="namespace.meta.subtitle"
                :placeholder="$t('namespace.subtitle.placeholder')"
              />
            </CFormGroup>

            <!-- Description -->
            <CFormGroup :label="$t('namespace.description.label')" input-id="description">
              <Textarea
                id="description"
                v-model="namespace.meta.description"
                :placeholder="$t('namespace.description.placeholder')"
                rows="3"
                auto-resize
              />
            </CFormGroup>

            <Divider />

            <!-- Sidebar -->
            <div class="flex items-center gap-2">
              <Checkbox id="hideSidebar" v-model="namespace.meta.hideSidebar" binary />
              <label for="hideSidebar">{{ $t('namespace.sidebar.hide') }}</label>
            </div>
          </div>
        </template>
      </Card>
    </CViewContainer>

    <CSaveConflictDialog
      :visible="conflict.open.value"
      :subject="$t('general.editor.conflict.subject.namespace')"
      :conflict="conflict.conflict.value"
      :busy="conflict.busy.value"
      @keep="conflict.keepEditing()"
      @overwrite="handleOverwrite"
      @reload="conflict.reload()"
    />

    <CEditorActions :back-to="true" @back="goBack({ name: 'namespace.list' })">
      <CInputDelete
        v-if="isEdit && namespace.canDeleteNamespace"
        :label="$t('general.label.delete')"
        :message="$t('namespace.deleteConfirm')"
        :header="namespace.name"
        :disabled="deleting"
        @confirm="handleDelete"
      />
      <Button
        v-if="isEdit && !governedOnly"
        :label="$t('namespace.clone')"
        icon="pi pi-copy"
        severity="secondary"
        :loading="cloning"
        @click="handleClone"
      />
      <Button
        type="submit"
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        :disabled="!canSave"
      />
    </CEditorActions>
  </Form>
</template>

<script setup>
import { useNamespaceStore } from '@planetcrust/human-vue'
import { compose } from '@planetcrust/human-js'
import {
  components,
  useBrandLogo,
  useFileUpload,
  useHistoryBack,
  useDraftGuard,
  useSaveConflict,
  usePresence,
} from '@planetcrust/human-vue'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'

const {
  CInputDelete,
  CFileDropZone,
  CInputLabel,
  CViewContainer,
  CSaveConflictDialog,
  CPresencePill,
} = components
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import NamespaceTranslator from '@/sections/compose/components/Namespaces/NamespaceTranslator.vue'

const route = useRoute()
const router = useRouter()
const goBack = useHistoryBack()
const { t } = useI18n()
const $toast = inject('$toast')
const $ComposeAPI = inject('$ComposeAPI')
const namespaceStore = useNamespaceStore()

// State
const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const cloning = ref(false)
const namespace = ref(null)
const { capture, markSaved } = useDraftGuard({
  draft: namespace,
  busy: () => saving.value || deleting.value,
})

// Logo upload
const {
  uploading: logoUploading,
  uploadError: logoError,
  uploadFileRaw: uploadLogoRaw,
  reset: resetLogoUpload,
} = useFileUpload()

const mainLogo = useBrandLogo('main')

const logoPreviewUrl = computed(() => {
  const logo = namespace.value?.meta?.logo
  if (logo) {
    if (logo.startsWith('http')) return logo
    return $ComposeAPI.baseURL + logo
  }
  // Fall back to the instance logo (same as namespace list view)
  return mainLogo.value || ''
})

// Computed
const isEdit = computed(() => !!route.params.slug)

// An instance that only allows governed projects refuses a clone.
const $Settings = inject('$Settings')
const governedOnly = computed(() => !!$Settings?.get('compose.namespace.governedOnly', false))

const pageTitle = computed(() => {
  return isEdit.value ? t('namespace.edit') : t('namespace.create')
})

const initialValues = computed(() => {
  return {
    name: namespace.value?.name || '',
    slug: namespace.value?.slug || '',
  }
})

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  if (values.slug && !/^[a-zA-Z][a-zA-Z0-9_]*$/.test(values.slug)) {
    errors.slug = [{ message: t('namespace.slug.invalid-handle-characters') }]
  }

  return { errors }
})

const canSave = computed(() => {
  if (isEdit.value && !namespace.value?.canUpdateNamespace) return false
  return true
})

// Methods
async function loadNamespace() {
  const slug = route.params.slug
  if (!slug) {
    // Create new
    namespace.value = new compose.Namespace({
      enabled: true,
      meta: {
        subtitle: '',
        description: '',
        hideSidebar: false,
        logoEnabled: false,
      },
    })
    capture()
    return
  }

  loading.value = true
  try {
    // Fetched, never taken from the cached set: the editor is where the
    // namespace is authored, and the slug is resolved against the list rather
    // than an ID, so the list is what has to be current.
    await namespaceStore.load()
    const ns = namespaceStore.getByUrlPart(slug)
    if (ns) {
      namespace.value = new compose.Namespace(ns)
    } else {
      $toast.toastDanger(t('notification.namespace.loadFailed'))
      router.push({ name: 'namespace.list' })
    }
    capture()
  } catch (e) {
    console.error('Failed to load namespace:', e)
    $toast.toastDanger(t('notification.namespace.loadFailed'))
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
  if (!canSave.value) return

  saving.value = true
  try {
    const payload = {
      name: namespace.value.name,
      slug: namespace.value.slug,
      enabled: namespace.value.enabled,
      meta: namespace.value.meta,
      labels: namespace.value.labels || {},
    }

    if (isEdit.value) {
      payload.namespaceID = namespace.value.namespaceID
      pendingPayload = payload
      const updated = await conflict.run()
      if (!updated) return
      namespace.value = updated
      capture()
      $toast.toastSuccess(t('notification.namespace.saved'))
    } else {
      const created = await namespaceStore.create(payload)
      $toast.toastSuccess(t('notification.namespace.saved'))
      markSaved()
      // Land on the namespace's default 'pages' route: with no pages yet it
      // renders the onboarding screen that guides the user to build their
      // first module. Target the leaf route (not the named parent
      // 'namespace.view') so Vue Router renders the empty-path child.
      router.push({
        name: 'pages',
        params: { slug: created.slug || created.namespaceID },
      })
    }
  } catch (e) {
    console.error('Failed to save namespace:', e)
    $toast.toastErrorHandler(t('notification.namespace.saveFailed'))(e)
  } finally {
    saving.value = false
  }
}

// Who else has this namespace open, for the topbar pill.
const { others: othersHere } = usePresence(
  () =>
    isEdit.value && namespace.value?.namespaceID
      ? [`corteza::compose:namespace/${namespace.value.namespaceID}`]
      : [],
  { reload: loadNamespace },
)

// The payload handleSubmit built, kept for the conflict's overwrite.
let pendingPayload = null

// A save carries the stamp the namespace was loaded with; another person's
// save in between opens the conflict dialog instead of failing.
const conflict = useSaveConflict({
  stamp: () => namespace.value?.updatedAt ?? namespace.value?.createdAt,
  save: updatedAt => namespaceStore.update({ ...pendingPayload, updatedAt }),
  reload: loadNamespace,
  inspect: async () => {
    const ns = await namespaceStore.findByID({
      namespaceID: namespace.value.namespaceID,
      force: true,
    })
    return { updatedAt: ns?.updatedAt }
  },
})

async function handleOverwrite() {
  saving.value = true
  try {
    namespace.value = await conflict.overwrite()
    capture()
    $toast.toastSuccess(t('notification.namespace.saved'))
  } catch (e) {
    console.error('Failed to save namespace:', e)
    $toast.toastErrorHandler(t('notification.namespace.saveFailed'))(e)
  } finally {
    saving.value = false
  }
}

async function handleClone() {
  cloning.value = true
  try {
    const cloned = await namespaceStore.clone({
      ...namespace.value,
      name: `${namespace.value.name} (${t('namespace.cloneSuffix')})`,
      slug: '',
    })
    $toast.toastSuccess(t('notification.namespace.cloned'))
    markSaved()
    router.push({
      name: 'namespace.edit',
      params: { slug: cloned.slug || cloned.namespaceID },
    })
  } catch (e) {
    console.error('Failed to clone namespace:', e)
    $toast.toastErrorHandler(t('notification.namespace.cloneFailed'))(e)
  } finally {
    cloning.value = false
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await namespaceStore.delete({ namespaceID: namespace.value.namespaceID })
    $toast.toastSuccess(t('notification.namespace.deleted'))
    router.push({ name: 'namespace.list' })
  } catch (e) {
    console.error('Failed to delete namespace:', e)
    $toast.toastErrorHandler(t('notification.namespace.deleteFailed'))(e)
  } finally {
    deleting.value = false
  }
}

function visitNamespace() {
  router.push({
    name: 'pages',
    params: { slug: namespace.value.slug || namespace.value.namespaceID },
  })
}

function configureNamespace() {
  router.push({
    name: 'admin.modules',
    params: { slug: namespace.value.slug || namespace.value.namespaceID },
  })
}

function exportNamespace() {
  const params = {
    namespaceID: namespace.value.namespaceID,
    filename: encodeURIComponent((namespace.value.name || 'namespace').replace(/\./g, '-')),
  }

  const token = $ComposeAPI.accessTokenFn ? $ComposeAPI.accessTokenFn() : ''
  const exportUrl = `${$ComposeAPI.baseURL}${$ComposeAPI.namespaceExportEndpoint(params)}?jwt=${encodeURIComponent(token)}`
  window.open(exportUrl)
}

async function onLogoSelect(files) {
  const file = files[0]
  if (!file) return

  try {
    const endpoint = $ComposeAPI.baseURL + $ComposeAPI.namespaceUploadEndpoint()
    const token = $ComposeAPI.accessTokenFn ? $ComposeAPI.accessTokenFn() : ''
    const att = await uploadLogoRaw(file, { url: endpoint, token })

    if (att?.attachmentID) {
      // Build the relative URL to store in meta.logo
      const url = $ComposeAPI.attachmentOriginalEndpoint({
        kind: 'namespace',
        namespaceID: namespace.value.namespaceID || '0',
        attachmentID: att.attachmentID,
        name: att.name || file.name,
      })
      namespace.value.meta.logo = url
    }
  } catch {
    // logoError is set by composable
  }
}

function onLogoClear() {
  namespace.value.meta.logo = ''
  resetLogoUpload()
}

// Lifecycle
onMounted(() => {
  loadNamespace()
})

watch(
  () => route.params.slug,
  () => {
    loadNamespace()
  },
)
</script>
