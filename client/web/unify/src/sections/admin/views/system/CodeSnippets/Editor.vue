<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <Form
    v-else-if="snippet"
    :resolver="resolver"
    :initialValues="initialValues"
    class="flex flex-col h-full"
    @submit="handleSubmit"
  >
    <CViewContainer width="sections" class="flex-1 min-h-0">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? snippet.name : pageTitle"
            :description="isEdit ? snippet.description : ''"
            resource="console:code-snippets"
            :back-to="{ name: 'system.codeSnippets' }"
            :saved-at="savedAt"
            :dirty="isDirty()"
            :remove="
              isEdit && canManage
                ? {
                    label: $t('general.label.delete'),
                    message: $t('general.confirm.delete'),
                    header: snippet.name,
                  }
                : null
            "
            @remove="handleDelete"
          >
            <template v-if="isEdit" #status>
              <CPill :tone="snippet.enabled ? 'green' : 'neutral'">
                {{ snippet.enabled ? $t('general.enabled') : $t('general.disabled') }}
              </CPill>
            </template>
            <template #save>
              <Button
                v-if="canManage"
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
          icon="pi pi-code"
          :title="$t('system.code-snippets.editor.info.title')"
          :description="$t('system.code-snippets.editor.info.description')"
        >
          <div class="flex flex-col gap-4">
            <CFormGroup name="name" :label="$t('system.code-snippets.editor.info.name')" required>
              <InputText
                id="name"
                name="name"
                v-model="snippet.name"
                :disabled="!canManage"
                :placeholder="$t('system.code-snippets.editor.info.namePlaceholder')"
                fluid
              />
            </CFormGroup>

            <CFormGroup :label="$t('general.description')">
              <MarkdownTextarea
                id="description"
                :html="false"
                v-model="snippet.description"
                :disabled="!canManage"
                :placeholder="$t('system.code-snippets.editor.info.descriptionPlaceholder')"
                :rows="2"
              />
            </CFormGroup>

            <CInputToggleCard
              v-model="snippet.enabled"
              :disabled="!canManage"
              :label="$t('system.code-snippets.editor.info.enabled')"
              :description="$t('system.code-snippets.editor.info.enabledDescription')"
            />
          </div>
        </CEditorSection>

        <CEditorSection
          id="code"
          icon="pi pi-file-edit"
          :title="$t('system.code-snippets.editor.code.title')"
          :description="$t('system.code-snippets.editor.code.description')"
        >
          <CFormGroup name="script">
            <div
              class="rounded-lg border border-surface overflow-hidden"
              data-test-id="code-snippet-source"
            >
              <CCodeEditor
                v-model="snippet.script"
                language="html"
                :read-only="!canManage"
                min-height="320px"
                class="!border-0 !rounded-none"
              />
            </div>
          </CFormGroup>
        </CEditorSection>

        <CEditorSection
          id="preview"
          icon="pi pi-eye"
          :title="$t('system.code-snippets.editor.preview.title')"
          :description="$t('system.code-snippets.editor.preview.description')"
        >
          <div class="flex flex-col gap-3" data-test-id="code-snippet-preview">
            <CNotice v-if="!preview.scripts.length" tone="attention">
              {{ $t('system.code-snippets.editor.preview.none') }}
            </CNotice>

            <ul v-else class="flex flex-col gap-2 m-0 p-0 list-none">
              <li
                v-for="(script, i) in preview.scripts"
                :key="i"
                class="flex flex-col gap-1 rounded-lg border border-surface px-3 py-2"
              >
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm text-muted-color tabular-nums">{{ i + 1 }}.</span>
                  <CTypeChip
                    :icon="script.inline ? 'pi pi-code' : 'pi pi-globe'"
                    :label="
                      script.inline
                        ? $t('system.code-snippets.editor.preview.inline')
                        : $t('system.code-snippets.editor.preview.external')
                    "
                  />
                  <span class="text-sm font-medium break-all">
                    {{
                      script.inline
                        ? $t(
                            'system.code-snippets.editor.preview.lines',
                            { count: script.lines },
                            script.lines,
                          )
                        : script.host || script.src
                    }}
                  </span>
                  <span v-if="loadingMode(script)" class="text-sm text-muted-color">
                    {{ loadingMode(script) }}
                  </span>
                </div>
                <span v-if="!script.inline" class="text-xs text-muted-color break-all">
                  {{ script.src }}
                </span>
                <span v-if="script.dropped.length" class="text-xs text-orange-600">
                  {{
                    $t('system.code-snippets.editor.preview.dropped', {
                      attributes: script.dropped.join(', '),
                    })
                  }}
                </span>
              </li>
            </ul>

            <CNotice v-if="preview.ignored.length" tone="attention">
              {{
                $t('system.code-snippets.editor.preview.ignored', {
                  elements: preview.ignored.map(ignoredLabel).join(', '),
                })
              }}
            </CNotice>
          </div>
        </CEditorSection>
        <CNotice v-if="!canManage" tone="attention">
          {{ $t('general.editor.readOnly') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>
  </Form>
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { components, useDraftGuard, useRBACStore } from '@planetcrust/human-vue'
import { injectionPreview } from './injection'
import { deleteSnippet, loadSnippets, newSnippet, saveSnippet } from './snippets'

const {
  CCodeEditor,
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputToggleCard,
  CLoadingState,
  CNotice,
  CPill,
  CTypeChip,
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
const snippet = ref(null)
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: snippet,
  busy: () => saving.value || deleting.value,
})
// When this screen last saved, for the header.
const savedAt = ref(null)

const isEdit = computed(() => !!route.params.snippetID)

// Snippets are one system setting; changing one takes the right to manage settings.
const rbac = useRBACStore()
const canManage = computed(() => rbac.can('system/', 'settings.manage'))

const pageTitle = computed(() =>
  isEdit.value
    ? t('system.code-snippets.editor.title.edit')
    : t('system.code-snippets.editor.title.create'),
)

const initialValues = computed(() => ({
  name: snippet.value?.name || '',
  script: snippet.value?.script || '',
}))

const resolver = ref(({ values }) => {
  const errors = {}
  if (!values.name?.trim()) {
    errors.name = [{ message: t('general.label.required') }]
  }
  if (!snippet.value?.script?.trim()) {
    errors.script = [{ message: t('system.code-snippets.editor.code.required') }]
  }
  return { errors }
})

const preview = computed(() => injectionPreview(snippet.value?.script))

function loadingMode(s) {
  return [s.type === 'module' && 'module', s.async && 'async'].filter(Boolean).join(' · ')
}

function ignoredLabel({ tag, count }) {
  const name = tag === '#text' ? t('system.code-snippets.editor.preview.looseText') : `<${tag}>`
  return count > 1 ? `${name} ×${count}` : name
}

async function load() {
  const { snippetID } = route.params
  if (!snippetID) {
    snippet.value = newSnippet()
    capture()
    return
  }

  loading.value = true
  try {
    const found = (await loadSnippets($SystemAPI)).find(s => s.id === snippetID)
    if (!found) {
      $toast.toastWarning(t('system.code-snippets.editor.notFound'))
      router.replace({ name: 'system.codeSnippets' })
      return
    }
    snippet.value = { ...found }
    capture()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.code-snippet.fetch.error'))(e)
    router.push({ name: 'system.codeSnippets' })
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
    const saved = { ...snippet.value, name: snippet.value.name.trim() }
    await saveSnippet($SystemAPI, saved)
    $toast.toastSuccess(t('notification.settings.code-snippet.update.success'))
    savedAt.value = new Date()
    if (isEdit.value) {
      snippet.value = saved
      capture()
    } else {
      markSaved()
      router.push({ name: 'system.codeSnippets.edit', params: { snippetID: saved.id } })
    }
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.code-snippet.update.error'))(e)
  } finally {
    saving.value = false
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await deleteSnippet($SystemAPI, snippet.value.id)
    $toast.toastSuccess(t('notification.settings.code-snippet.delete.success'))
    router.push({ name: 'system.codeSnippets' })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.code-snippet.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

onMounted(load)
watch(
  () => route.params.snippetID,
  () => load(),
)
</script>
