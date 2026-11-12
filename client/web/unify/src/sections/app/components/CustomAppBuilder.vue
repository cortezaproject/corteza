<template>
  <div class="flex flex-col gap-4">
    <div class="flex flex-wrap items-center gap-2">
      <Button
        :label="$t('system.applications.editor.custom.open')"
        icon="pi pi-external-link"
        severity="secondary"
        size="small"
        data-test-id="button-open-custom-app"
        @click="openApp"
      />
      <span v-if="!application.enabled" class="text-sm text-muted-color">
        {{ $t('system.applications.editor.custom.previewNote') }}
      </span>
    </div>

    <CFormSection :columns="2">
      <CustomAppDeclaration
        v-model="declaration"
        :namespace="namespace"
        :disabled="!editable"
        application
      />

      <CFormGroup :label="$t('system.applications.editor.custom.size')">
        <span class="text-sm">{{ sizeLabel }} · {{ updatedLabel }}</span>
      </CFormGroup>
    </CFormSection>

    <section
      v-if="application.canManagePublicOnApplication && application.applicationID"
      class="flex flex-col gap-3 border-t border-surface pt-4"
      data-test-id="custom-app-public-section"
    >
      <h3 class="m-0 text-base font-semibold">{{ $t('app.publicAccess.title') }}</h3>
      <CustomAppPublicAccess :application="application" />
    </section>

    <CNotice v-if="problem" tone="attention">
      {{ problem }}
    </CNotice>
    <CNotice v-else-if="!source && !editable" tone="info">
      {{ $t('system.applications.editor.custom.empty') }}
    </CNotice>
    <CFormGroup v-else :label="$t('app.source.label')" :description="$t('app.source.description')">
      <template #actions>
        <div class="ml-auto flex flex-wrap items-center justify-end gap-1">
          <CustomAppSnippets
            v-if="editable"
            :modules="declaration.modules"
            @insert="editor?.insert($event)"
          />
          <CustomAppPreview
            :source="draft"
            :source-meta="previewMeta"
            :name="application.unify?.name || application.name || ''"
          />
          <Button
            :label="$t('system.applications.editor.custom.copy')"
            icon="pi pi-copy"
            severity="secondary"
            variant="text"
            size="small"
            @click="copySource"
          />
        </div>
      </template>
      <CCodeEditor
        id="customSource"
        ref="editor"
        v-model="draft"
        language="html"
        min-height="360px"
        :read-only="!editable"
        :assist="assist"
      />
    </CFormGroup>
  </div>
</template>

<script setup>
// A custom application's page as its editors build it: open the stored app,
// what the page declares, its size and when it was last replaced, and the page
// itself with the bridge's suggestions, Insert example and a Preview of the
// unsaved page. The page and the declaration are the parent's, which loads and
// saves them (`sections/app/customAppSource.js`). With `namespace` the page is
// bound to that namespace and no picker is shown.
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { fmt } from '@planetcrust/human-js'
import { components } from '@planetcrust/human-vue'
import CustomAppDeclaration from './CustomAppDeclaration.vue'
import CustomAppSnippets from './CustomAppSnippets.vue'
import CustomAppPreview from './CustomAppPreview.vue'
import CustomAppPublicAccess from './CustomAppPublicAccess.vue'
import { bridgeAssist } from '../hints'

const { CCodeEditor, CNotice } = components

const props = defineProps({
  application: { type: Object, required: true },
  // The page as the server last stored it.
  source: { type: String, default: '' },
  problem: { type: String, default: '' },
  editable: { type: Boolean, default: false },
  namespace: { type: Object, default: null },
})

const draft = defineModel('draft', { type: String, default: '' })
const declaration = defineModel('declaration', { type: Object, default: () => ({}) })

const { t } = useI18n()
const router = useRouter()
const $toast = inject('$toast', null)

const editor = ref(null)

// What the editor suggests: what the app declared. An app has no parameters.
const assist = bridgeAssist(t, () => declaration.value)

// A bound page declares no namespace of its own; the preview reads the bound one.
const previewMeta = computed(() =>
  props.namespace
    ? {
        ...declaration.value,
        namespace: props.namespace.slug,
        namespaceID: props.namespace.namespaceID,
      }
    : declaration.value,
)

const stored = computed(() => props.application.sourceMeta || { size: 0 })

const sizeLabel = computed(() => {
  const size = stored.value.size || 0
  return size ? `${(size / 1024).toFixed(1)} KB` : t('system.applications.editor.custom.none')
})

const updatedLabel = computed(() => {
  const at = stored.value.updatedAt
  return at
    ? fmt.fullDateTime(at, { dateStyle: 'medium', timeStyle: 'short' })
    : t('system.applications.editor.custom.none')
})

// The stored app, in a tab of its own, so the editor stays as it is.
function openApp() {
  const { href } = router.resolve({
    name: 'app',
    params: { applicationID: String(props.application.applicationID) },
  })
  window.open(href, '_blank', 'noopener')
}

function copySource() {
  navigator.clipboard
    ?.writeText(props.source)
    .then(() => $toast?.toastSuccess(t('system.applications.editor.custom.copied')))
    .catch(() => {})
}
</script>
