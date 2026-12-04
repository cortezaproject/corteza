<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <Form
    v-else-if="template"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer class="flex-1 min-h-0" width="sections">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? template.meta?.short || template.handle : pageTitle"
            :description="
              isEdit
                ? template.meta?.description || (template.meta?.short ? template.handle : '')
                : ''
            "
            resource="system:template"
          >
            <template v-if="isEdit">
              <Button
                v-if="mayExport"
                :label="$t('general.export')"
                icon="pi pi-download"
                severity="secondary"
                size="small"
                outlined
                data-test-id="template-export"
                @click="
                  openExport(
                    'template',
                    template,
                    template.meta?.short || template.handle || template.templateID,
                  )
                "
              />
              <!-- Corredor scripts bound to the template editor's toolbar -->
              <CManualScriptButtons
                resource-type="system:template"
                ui-page="template/editor"
                ui-slot="toolbar"
                @click="handleScriptButton"
              />
            </template>
            <template v-if="isEdit" #end>
              <CPermissionsButton
                v-if="template.canGrant"
                v-tooltip.bottom="$t('general.label.permissions')"
                :resource="`corteza::system:template/${template.templateID}`"
                :title="template.meta?.short || template.handle || template.templateID"
                :target="template.meta?.short || template.handle || template.templateID"
              />
            </template>
          </CEditorToolbar>
        </template>

        <CEditorSection
          id="basic"
          icon="pi pi-info-circle"
          :title="$t('system.templates.editor.tabs.basic')"
          :description="$t('system.templates.editor.tabs.basicDescription')"
        >
          <CFormSection :columns="2">
            <CFormGroup name="name" :label="$t('system.templates.editor.info.meta.short')" required>
              <InputText id="name" name="name" v-model="template.meta.short" :disabled="!canEdit" />
            </CFormGroup>

            <CFormGroup name="handle" :label="$t('system.templates.editor.info.handle')">
              <InputText id="handle" name="handle" v-model="template.handle" :disabled="!canEdit" />
            </CFormGroup>

            <CFormGroup :label="$t('system.templates.editor.info.type')" input-id="type">
              <CInputSelect
                id="type"
                v-model="template.type"
                :options="typeOptions"
                option-label="label"
                option-value="value"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.templates.editor.info.meta.description')"
              input-id="description"
              class="md:col-span-2"
            >
              <MarkdownTextarea
                id="description"
                :html="false"
                v-model="template.meta.description"
                :rows="2"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('general.resourceLabels.field.label')"
              :description="$t('general.resourceLabels.field.help')"
              class="md:col-span-2"
            >
              <CInputLabel v-model="template.labels" :disabled="!canEdit" />
            </CFormGroup>

            <CInputToggleCard
              v-model="template.partial"
              :label="$t('system.templates.editor.info.partial')"
              :description="$t('system.templates.editor.info.partialDescription')"
              class="self-start"
              :disabled="!canEdit"
            />
          </CFormSection>
        </CEditorSection>

        <CEditorSection
          id="content"
          icon="pi pi-file-edit"
          :title="$t('system.templates.editor.tabs.content')"
          :description="$t('system.templates.editor.tabs.contentDescription')"
        >
          <CFormSection v-if="!template.partial" :columns="2" class="mb-4">
            <CFormGroup
              :label="$t('system.templates.editor.info.headerTemplate')"
              :description="$t('system.templates.editor.info.headerTemplateDescription')"
              input-id="headerTemplateID"
            >
              <CInputSelect
                id="headerTemplateID"
                v-model="headerTemplateID"
                :options="partialOptions"
                option-label="label"
                option-value="value"
                :hide-search="false"
                show-clear
                :placeholder="$t('system.templates.editor.info.headerTemplatePlaceholder')"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.templates.editor.info.footerTemplate')"
              :description="$t('system.templates.editor.info.footerTemplateDescription')"
              input-id="footerTemplateID"
            >
              <CInputSelect
                id="footerTemplateID"
                v-model="footerTemplateID"
                :options="partialOptions"
                option-label="label"
                option-value="value"
                :hide-search="false"
                show-clear
                :placeholder="$t('system.templates.editor.info.footerTemplatePlaceholder')"
                :disabled="!canEdit"
              />
            </CFormGroup>
          </CFormSection>

          <div class="flex flex-col lg:flex-row gap-3">
            <section
              class="w-full lg:w-72 shrink-0 rounded-lg border border-surface overflow-hidden"
              data-test-id="template-toolbox"
            >
              <header class="flex items-center gap-2 px-3 py-2 border-b border-surface bg-emphasis">
                <h3 class="m-0 text-sm font-semibold">
                  {{ $t('system.templates.editor.content.toolbox.title') }}
                </h3>
              </header>
              <div class="p-2">
                <CTemplateToolbox :partials="partials" />
              </div>
            </section>

            <section
              class="flex-1 min-w-0 rounded-lg border border-surface overflow-hidden"
              data-test-id="template-source"
            >
              <header class="flex items-center gap-2 px-3 py-2 border-b border-surface bg-emphasis">
                <h3 class="m-0 text-sm font-semibold">
                  {{ $t('system.templates.editor.content.source') }}
                </h3>
              </header>
              <CCodeEditor
                v-model="template.template"
                :language="editorLanguage"
                min-height="500px"
                class="!border-0 !rounded-none"
              />
            </section>
          </div>
        </CEditorSection>

        <CEditorSection
          v-if="isEdit"
          id="preview"
          icon="pi pi-eye"
          :title="$t('system.templates.editor.tabs.preview')"
          :description="$t('system.templates.editor.tabs.previewDescription')"
        >
          <CTemplatePreview :template="template" />
        </CEditorSection>
        <CNotice v-if="!canEdit" tone="attention">
          {{ $t('general.editor.readOnly') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>

    <CEditorActions :back-to="{ name: 'system.templates' }">
      <CInputDelete
        v-if="isEdit && template.canDeleteTemplate && !template.deletedAt"
        :label="$t('system.templates.editor.info.delete')"
        :message="$t('general.confirm.delete')"
        :header="template.meta?.short || template.handle"
        :disabled="deleting"
        @confirm="handleDelete"
      />
      <Button
        v-if="isEdit && template.canDeleteTemplate && template.deletedAt"
        :label="$t('general.label.restore')"
        icon="pi pi-replay"
        severity="warn"
        :loading="restoring"
        :disabled="saving"
        @click="handleRestore"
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

  <ExportDialog
    v-if="isEdit"
    v-model:visible="exportOpen"
    kind="template"
    :select="exportSelect"
    :name="exportName"
  />
</template>

<script setup>
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import { mayExportTemplate } from '@/components/transfer/transferKinds'
import { useTransfer } from '@/components/transfer/useTransfer'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { NoID, system } from '@planetcrust/human-js'
import { components, useDraftGuard } from '@planetcrust/human-vue'
import CTemplateToolbox from '@/sections/admin/components/Template/CTemplateToolbox.vue'
import CTemplatePreview from '@/sections/admin/components/Template/CTemplatePreview.vue'
import { TEMPLATE_TYPES } from '@/sections/admin/components/Template/templateTypes'
import { useScriptButton } from '@/sections/admin/components/Automation/useScriptButton'

const {
  CCodeEditor,
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CManualScriptButtons,
  CInputDelete,
  CInputLabel,
  CInputSelect,
  CInputToggleCard,
  CLoadingState,
  CNotice,
  CViewContainer,
} = components

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const template = ref(null)
const handleScriptButton = useScriptButton(() => ({ template: template.value }))
const { capture, markSaved } = useDraftGuard({
  draft: template,
  busy: () => saving.value || deleting.value,
})
const partials = ref([])

const typeOptions = computed(() =>
  TEMPLATE_TYPES.map(({ value, labelKey }) => ({ value, label: t(labelKey) })),
)

const isEdit = computed(() => !!route.params.templateID)

// The export of the template as stored; one of a project travels only in its
// project package, which the stored projectID tells, as the model drops it
const ownerProject = ref('')
const { exportOpen, exportSelect, exportName, openExport } = useTransfer()
const mayExport = computed(
  () => isEdit.value && mayExportTemplate({ ...template.value, projectID: ownerProject.value }),
)

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || !!template.value?.canUpdateTemplate)

const pageTitle = computed(() =>
  isEdit.value
    ? t('system.templates.editor.title.edit')
    : t('system.templates.editor.title.create'),
)

const editorLanguage = computed(() => {
  if (['text/html', 'text/pdf'].includes(template.value?.type)) return 'html'
  return 'text'
})

const partialOptions = computed(() =>
  partials.value
    .filter(({ templateID }) => templateID !== template.value?.templateID)
    .map(({ templateID, meta = {}, handle: h }) => ({
      value: templateID,
      label: meta.short || h || templateID,
    })),
)

function useTemplateMetaRef(key) {
  return computed({
    get: () => {
      const value = template.value?.meta?.[key]
      return value && value !== NoID ? value : null
    },
    set: value => {
      if (!template.value.meta) template.value.meta = {}

      if (value && value !== NoID) {
        template.value.meta[key] = value
      } else {
        delete template.value.meta[key]
      }
    },
  })
}

const headerTemplateID = useTemplateMetaRef('headerTemplateID')
const footerTemplateID = useTemplateMetaRef('footerTemplateID')

const initialValues = computed(() => ({
  name: template.value?.meta?.short || '',
  handle: template.value?.handle || '',
}))

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [{ message: t('system.templates.editor.info.invalid-handle-characters') }]
  }

  return { errors }
})

async function loadPartials() {
  try {
    const result = await $SystemAPI.templateList({ partial: true, limit: 0 })
    partials.value = (result?.set || []).filter(tpl => tpl.partial)
  } catch (e) {
    console.error('Failed to load partials:', e)
  }
}

async function loadTemplate() {
  const templateID = route.params.templateID
  if (!templateID) {
    template.value = new system.Template({ type: 'text/html' })
    capture()
    return
  }

  loading.value = true
  try {
    const raw = await $SystemAPI.templateRead({ templateID })
    template.value = new system.Template(raw)
    ownerProject.value = raw?.projectID || ''
    capture()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.template.fetch.error'))(e)
    router.push({ name: 'system.templates' })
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
      handle: template.value.handle,
      meta: template.value.meta,
      type: template.value.type,
      language: template.value.language,
      partial: template.value.partial,
      template: template.value.template,
      labels: template.value.labels,
    }

    if (isEdit.value) {
      payload.templateID = template.value.templateID
      const raw = await $SystemAPI.templateUpdate(payload)
      template.value = new system.Template(raw)
      capture()
      $toast.toastSuccess(t('notification.template.update.success'))
    } else {
      const created = await $SystemAPI.templateCreate(payload)
      $toast.toastSuccess(t('notification.template.create.success'))
      markSaved()
      router.push({ name: 'system.templates.edit', params: { templateID: created.templateID } })
    }
  } catch (e) {
    $toast.toastErrorHandler(
      t(
        `notification.template.${isEdit.value ? 'update' : 'create'}.error`,
        'Failed to save template',
      ),
    )(e)
  } finally {
    saving.value = false
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await $SystemAPI.templateDelete({ templateID: template.value.templateID })
    $toast.toastSuccess(t('notification.template.delete.success'))
    router.push({ name: 'system.templates' })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.template.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  restoring.value = true
  try {
    await $SystemAPI.templateUndelete({ templateID: template.value.templateID })
    await loadTemplate()
    $toast.toastSuccess(t('notification.template.restore.success'))
  } catch (e) {
    console.error('Failed to restore template:', e)
    $toast.toastErrorHandler(t('notification.template.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

onMounted(() => {
  loadTemplate()
  loadPartials()
})
watch(
  () => route.params.templateID,
  () => loadTemplate(),
)
</script>
