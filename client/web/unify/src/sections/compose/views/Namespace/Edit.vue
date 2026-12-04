<template>
  <Teleport to="#topbar-title" defer>
    <NamespaceTile
      v-if="isEdit && namespace"
      :namespace="namespace"
      data-topbar-part="tile"
      data-title-exclude
    />
    <span>{{ pageTitle }}</span>
  </Teleport>

  <Teleport to="#topbar-tools" defer>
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
  <CLoadingState v-if="loading" fill />

  <!-- Form -->
  <Form
    v-else-if="namespace"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer class="flex-1 min-h-0" width="sections">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? namespace.name || namespace.slug : pageTitle"
            :description="
              isEdit
                ? namespace.meta?.subtitle ||
                  namespace.meta?.description ||
                  (namespace.name ? namespace.slug : '')
                : ''
            "
            resource="compose:namespace"
          >
            <template v-if="isEdit && namespace" #tile>
              <NamespaceTile :namespace="namespace" data-page-part="icon" />
            </template>
            <template v-if="isEdit">
              <Button
                v-if="mayExportNamespace(namespace)"
                :label="$t('namespace.export')"
                icon="pi pi-download"
                size="small"
                severity="secondary"
                outlined
                data-test-id="namespace-export"
                @click="exportOpen = true"
              />
            </template>
            <template v-if="isEdit" #end>
              <CPermissionsButton
                v-if="namespace.canGrant"
                :resource="`corteza::compose:namespace/${namespace.namespaceID}`"
                :title="namespace.name || namespace.slug || namespace.namespaceID"
                :target="namespace.name || namespace.slug || namespace.namespaceID"
                v-tooltip.bottom="$t('general.label.permissions')"
                outlined
              />
            </template>
          </CEditorToolbar>
        </template>

        <CEditorSection
          id="general"
          icon="pi pi-id-card"
          :title="$t('namespace.section.general.title')"
          :description="$t('namespace.section.general.description')"
        >
          <div class="flex flex-col gap-5">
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
                <CInputLabel v-model="namespace.labels" :projectID="namespace.projectID" />
              </CFormGroup>
              <div class="flex-1" />
            </div>

            <!-- Enabled -->
            <CInputToggleCard v-model="namespace.enabled" :label="$t('namespace.enabled.label')" />
          </div>
        </CEditorSection>

        <CEditorSection
          id="presentation"
          icon="pi pi-palette"
          :title="$t('namespace.section.presentation.title')"
          :description="$t('namespace.section.presentation.description')"
        >
          <div class="flex flex-col gap-5">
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
              <MarkdownTextarea
                id="description"
                :html="false"
                v-model="namespace.meta.description"
                :placeholder="$t('namespace.description.placeholder')"
                :rows="3"
              />
            </CFormGroup>
            <TileInput
              :mode="namespace.meta.logoEnabled ? 'logo' : 'icon'"
              :icon="namespace.meta.icon"
              :color="namespace.meta.color"
              :logo-url="logoPreviewUrl"
              :logo-clearable="!!namespace.meta.logo"
              :logo-uploading="logoUploading"
              :logo-error="logoError"
              test-id="namespace"
              @update:mode="namespace.meta.logoEnabled = $event === 'logo'"
              @update:icon="namespace.meta.icon = $event || undefined"
              @update:color="namespace.meta.color = $event || undefined"
              @logo-select="onLogoSelect"
              @logo-clear="onLogoClear"
            />

            <!-- Sidebar -->
            <CInputToggleCard
              v-model="namespace.meta.hideSidebar"
              :label="$t('namespace.sidebar.hide')"
            />
          </div>
        </CEditorSection>
      </CEditorSections>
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

    <ExportDialog
      v-if="isEdit"
      v-model:visible="exportOpen"
      kind="namespace"
      :select="[exportSelector('namespace', namespace.slug || namespace.namespaceID)]"
      :name="namespace.name || namespace.slug || namespace.namespaceID"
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
import { useHandleFromName } from '@/utils/useHandleFromName'
import TileInput from '@/components/TileInput.vue'
import NamespaceTile from '@/sections/compose/components/NamespaceTile.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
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
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputDelete,
  CInputLabel,
  CLoadingState,
  CViewContainer,
  CSaveConflictDialog,
} = components
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import NamespaceTranslator from '@/sections/compose/components/Namespaces/NamespaceTranslator.vue'
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import { exportSelector, mayExportNamespace } from '@/components/transfer/transferKinds'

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
const exportOpen = ref(false)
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

// New namespace, offered as the namespace list offers it.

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
usePresence(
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

async function onLogoSelect(files) {
  const file = files[0]
  if (!file) return

  try {
    const endpoint = $ComposeAPI.baseURL + $ComposeAPI.namespaceUploadEndpoint()
    const token = $ComposeAPI.accessTokenFn ? $ComposeAPI.accessTokenFn() : ''
    const att = await uploadLogoRaw(file, { url: endpoint, token })

    if (att?.attachmentID && att.url) {
      // The signed URL the upload answers with, absolute, as Corteza stored
      // it: a logo belongs to no namespace, so it is served only there.
      namespace.value.meta.logo = $ComposeAPI.baseURL + att.url
      namespace.value.meta.logoID = att.attachmentID
    }
  } catch {
    // logoError is set by composable
  }
}

function onLogoClear() {
  namespace.value.meta.logo = ''
  namespace.value.meta.logoID = '0'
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

// A new one's handle follows its name until the handle is typed by hand.
useHandleFromName(() => namespace.value, { handle: 'slug', creating: () => !isEdit.value })
</script>
