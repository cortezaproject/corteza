<template>
  <div>
    <Button
      :label="$t('namespace.import.buttonLabel')"
      icon="pi pi-upload"
      size="small"
      severity="secondary"
      @click="showDialog = true"
    />

    <CDialog
      v-model:visible="showDialog"
      :title="$t('namespace.import.title')"
      size="sm"
      :closable="!importing"
      @hide="onDialogHide"
    >
      <!-- Importing spinner -->
      <CLoadingState v-if="importing" />

      <!-- Step 0: File Upload -->
      <div v-else-if="step === 0" class="flex flex-col gap-4">
        <CFileDropZone
          accept=".zip"
          :uploading="uploading"
          :error="uploadError"
          :drop-label="$t('namespace.import.uploadFilePlaceholder')"
          @select="onFilesSelected"
        />
      </div>

      <!-- Step 1: Configure name & slug -->
      <div v-else-if="step === 1" class="flex flex-col gap-5">
        <CFormGroup :label="$t('namespace.name.label')" input-id="import-name">
          <InputText
            id="import-name"
            v-model="name"
            :placeholder="$t('namespace.name.placeholder')"
          />
        </CFormGroup>

        <CFormGroup
          :label="$t('namespace.import.slug.label')"
          :description="$t('namespace.slug.description')"
          input-id="import-slug"
        >
          <InputText
            id="import-slug"
            v-model="slug"
            :placeholder="$t('namespace.slug.placeholder')"
            :invalid="slug.length > 0 && !slugValid"
          />
          <CFieldMessage v-if="slug.length > 0 && !slugValid">
            {{ $t('namespace.slug.invalid-handle-characters') }}
          </CFieldMessage>
        </CFormGroup>

        <CNotice v-if="reviewError" tone="negative" data-test-id="namespace-import-review-error">
          {{ reviewError }}
        </CNotice>
      </div>

      <!-- Step 2: What the import does here -->
      <div
        v-else-if="step === 2"
        class="flex flex-col gap-5"
        data-test-id="namespace-import-review"
      >
        <CNotice
          :tone="review.exists ? 'attention' : 'info'"
          data-test-id="namespace-import-target"
        >
          {{
            review.exists
              ? $t('namespace.import.updatesNamespace', { slug })
              : $t('namespace.import.createsNamespace', { slug })
          }}
        </CNotice>

        <div
          v-for="list in reviewLists"
          :key="list.key"
          class="flex flex-col gap-2"
          :data-test-id="`namespace-import-${list.key}`"
        >
          <span class="text-caption">{{ list.title }}</span>
          <ul class="flex flex-col max-h-40 overflow-y-auto border-t border-surface">
            <li
              v-for="item in list.items"
              :key="item"
              class="text-body whitespace-normal break-words border-b border-surface py-1"
            >
              {{ item }}
            </li>
          </ul>

          <template v-if="list.key === 'leftovers'">
            <CCheckbox
              v-model="prune"
              input-id="namespace-import-prune"
              :label="$t('namespace.import.prune')"
              :hint="prune ? undefined : $t('namespace.import.leftoversKept')"
              data-test-id="namespace-import-prune"
            />
            <CFieldMessage v-if="prune" tone="attention">
              {{ $t('namespace.import.pruneHint') }}
            </CFieldMessage>
          </template>

          <template v-if="list.key === 'unresolved'">
            <CFieldMessage tone="attention">
              {{ $t('namespace.import.unresolvedHint') }}
            </CFieldMessage>
            <CCheckbox
              v-model="allowUnresolved"
              input-id="namespace-import-allow-unresolved"
              :label="$t('namespace.import.allowUnresolved')"
              data-test-id="namespace-import-allow-unresolved"
            />
          </template>
        </div>
      </div>

      <template v-if="!importing && step === 1" #footer>
        <div class="flex items-center justify-between w-full">
          <Button
            :label="$t('namespace.import.back')"
            icon="pi pi-arrow-left"
            severity="secondary"
            text
            size="small"
            @click="onBack"
          />
          <Button
            :label="$t('namespace.import.reviewButton')"
            icon="pi pi-arrow-right"
            icon-pos="right"
            size="small"
            :disabled="!canImport"
            :loading="reviewing"
            data-test-id="namespace-import-review-button"
            @click="onReview"
          />
        </div>
      </template>

      <template v-if="!importing && step === 2" #footer>
        <div class="flex items-center justify-between w-full">
          <Button
            :label="$t('namespace.import.back')"
            icon="pi pi-arrow-left"
            severity="secondary"
            text
            size="small"
            @click="step = 1"
          />
          <Button
            :label="review.exists ? $t('namespace.import.update') : $t('namespace.import.import')"
            icon="pi pi-download"
            size="small"
            :disabled="!canRun"
            data-test-id="namespace-import-run"
            @click="onImport"
          />
        </div>
      </template>
    </CDialog>
  </div>
</template>

<script setup>
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useFileUpload } from '@planetcrust/human-vue'

const { CCheckbox, CFieldMessage, CFileDropZone, CLoadingState, CNotice } = components

const $ComposeAPI = inject('$ComposeAPI')
const { t } = useI18n()

const emit = defineEmits(['imported', 'failed'])

// State
const showDialog = ref(false)
const step = ref(0)
const importing = ref(false)
const session = ref({})
const name = ref('')
const slug = ref('')

// What the server says the import would do under the chosen short name
const review = ref({})
const reviewing = ref(false)
const reviewError = ref('')
const prune = ref(false)
const allowUnresolved = ref(false)

// Upload state (from composable)
const { uploading, uploadError, uploadFileRaw, reset: resetUpload } = useFileUpload()

// Validation
const slugRegex = /^[a-zA-Z][a-zA-Z0-9_]*$/
const slugValid = computed(() => slug.value.length === 0 || slugRegex.test(slug.value))

const canImport = computed(() => {
  return name.value.trim().length > 0 && slug.value.trim().length > 0 && slugValid.value
})

const reviewLists = computed(() =>
  ['creates', 'updates', 'leftovers', 'unresolved']
    .map(key => ({
      key,
      items: review.value[key] || [],
      title: t(`namespace.import.${key}`, { count: (review.value[key] || []).length }),
    }))
    .filter(list => list.items.length > 0),
)

// References nothing here holds stop the import until they are let through
const canRun = computed(() => !(review.value.unresolved || []).length || allowUnresolved.value)

// Methods
function onDialogHide() {
  if (!importing.value) {
    reset()
  }
}

function reset() {
  step.value = 0
  session.value = {}
  name.value = ''
  slug.value = ''
  importing.value = false
  resetReview()
  resetUpload()
}

function resetReview() {
  review.value = {}
  reviewError.value = ''
  prune.value = false
  allowUnresolved.value = false
}

function onBack() {
  step.value = 0
  uploadError.value = ''
}

// Server-side accepts only zipped Envoy YAML bundles (mimetype application/zip);
// the dropzone's `accept=".zip"` is just a hint that drag-drop bypasses, so
// re-check here so the user gets a clear message instead of a generic 400 →
// "field sessionID is empty" downstream.
const ZIP_MIME_TYPES = ['application/zip', 'application/x-zip-compressed', 'application/x-zip']

function isZipFile(file) {
  if (file.name?.toLowerCase().endsWith('.zip')) return true
  return ZIP_MIME_TYPES.includes(file.type)
}

async function onFilesSelected(files) {
  const file = files[0]
  if (!file) return

  if (!isZipFile(file)) {
    uploadError.value = t('namespace.import.invalidFileFormat')
    return
  }

  try {
    const endpoint = $ComposeAPI.baseURL + $ComposeAPI.namespaceImportInitEndpoint()
    const token = $ComposeAPI.accessTokenFn ? $ComposeAPI.accessTokenFn() : ''

    const data = await uploadFileRaw(file, { url: endpoint, token })
    if (!data?.sessionID) {
      uploadError.value = t('namespace.import.invalidResponse')
      return
    }
    session.value = data
    step.value = 1
  } catch {
    // uploadError is already set by the composable
  }
}

async function onReview() {
  resetReview()
  reviewing.value = true

  try {
    review.value = await $ComposeAPI.namespaceImportCheck({
      sessionID: session.value.sessionID,
      name: name.value,
      slug: slug.value,
    })
    step.value = 2
  } catch (err) {
    reviewError.value = err?.message || t('namespace.import.reviewFailed')
  } finally {
    reviewing.value = false
  }
}

async function onImport() {
  importing.value = true

  try {
    const out = await $ComposeAPI.namespaceImportRun({
      sessionID: session.value.sessionID,
      name: name.value,
      slug: slug.value,
      update: !!review.value.exists,
      prune: !!review.value.exists && prune.value,
      allowUnresolved: allowUnresolved.value,
    })

    emit('imported', out)
    showDialog.value = false
    reset()
  } catch (err) {
    emit('failed', err)
    showDialog.value = false
    reset()
  }
}
</script>
