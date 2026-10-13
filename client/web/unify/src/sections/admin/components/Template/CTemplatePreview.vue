<template>
  <div class="flex flex-col gap-3 h-full">
    <CFormGroup :label="$t('system.templates.editor.content.preview.title')">
      <template #actions>
        <span
          v-if="rendering"
          class="text-muted-color text-sm flex items-center gap-2"
          data-test-id="template-preview-rendering"
        >
          <i class="pi pi-spin pi-spinner" />
          {{ $t('system.templates.editor.content.preview.rendering') }}
        </span>
      </template>

      <Message v-if="!canPreview" severity="info" :closable="false">
        {{ $t('system.templates.editor.content.preview.noDrivers') }}
      </Message>

      <template v-else>
        <Message
          v-if="error"
          severity="error"
          :closable="false"
          class="whitespace-normal break-words"
          data-test-id="template-preview-error"
        >
          {{ error }}
        </Message>

        <div
          class="rounded-lg border border-surface overflow-hidden bg-white"
          :class="{ 'opacity-60': rendering || error }"
        >
          <iframe
            v-if="target === 'text/html'"
            :srcdoc="output"
            sandbox=""
            class="w-full h-[500px] block"
            :title="$t('system.templates.editor.content.preview.title')"
            data-test-id="template-preview-html"
          />
          <iframe
            v-else-if="target === 'application/pdf' && output"
            :src="output"
            class="w-full h-[500px] block"
            :title="$t('system.templates.editor.content.preview.title')"
            data-test-id="template-preview-pdf"
          />
          <pre
            v-else-if="target === 'text/plain'"
            class="h-[500px] overflow-auto p-3 m-0 text-sm text-black whitespace-pre-wrap break-words"
            data-test-id="template-preview-text"
            >{{ output }}</pre
          >
          <div v-else class="h-[500px]" />
        </div>
      </template>
    </CFormGroup>

    <Panel
      v-if="canPreview"
      :header="$t('system.templates.editor.content.preview.data.title')"
      toggleable
      collapsed
    >
      <p class="text-muted-color text-sm mt-0 mb-2">
        {{ $t('system.templates.editor.content.preview.data.description') }}
      </p>
      <CCodeEditor v-model="previewData" language="json" min-height="200px" />
    </Panel>
  </div>
</template>

<script setup>
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CCodeEditor } = components

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')

const props = defineProps({
  template: {
    type: Object,
    required: true,
  },
})

// Milliseconds of editing quiet before a re-render, per output type
const DELAY = { 'application/pdf': 1500 }
const DEFAULT_DELAY = 500

const EXT = { 'text/html': 'html', 'application/pdf': 'pdf', 'text/plain': 'txt' }

const drivers = ref([])
const output = ref('')
const error = ref('')
const rendering = ref(false)

let timer = null
let inflight = null

const previewData = ref(
  JSON.stringify(
    {
      variables: {
        param1: 'value1',
        param2: {
          nestedParam1: 'value2',
        },
      },
      options: {
        documentSize: 'A4',
        contentScale: '1',
        orientation: 'portrait',
        margin: '0.3',
      },
    },
    null,
    2,
  ),
)

// What a template of each type is written in and what it renders to
const RENDERS = {
  'text/html': { source: 'text/html', target: 'text/html' },
  'text/plain': { source: 'text/plain', target: 'text/plain' },
  'text/pdf': { source: 'text/html', target: 'application/pdf' },
}

const target = computed(() => RENDERS[props.template.type]?.target || null)

const canPreview = computed(() => {
  const { source, target: out } = RENDERS[props.template.type] || {}
  return drivers.value.some(
    d => (d.inputTypes || []).includes(source) && (d.outputTypes || []).includes(out),
  )
})

watch(target, () => {
  error.value = ''
  setOutput('')
})

const renderInput = computed(() => ({
  templateID: props.template.templateID,
  partial: props.template.partial,
  template: props.template.template,
  type: props.template.type,
  headerTemplateID: props.template.meta?.headerTemplateID,
  footerTemplateID: props.template.meta?.footerTemplateID,
  canUpdate: !!props.template.canUpdateTemplate,
  data: previewData.value,
  target: target.value,
  canPreview: canPreview.value,
}))

watch(renderInput, (next, prev) => {
  const delay = next.target !== prev?.target ? 0 : DELAY[next.target] || DEFAULT_DELAY
  schedule(delay)
})

function schedule(delay) {
  clearTimeout(timer)
  timer = setTimeout(render, delay)
}

function setOutput(value) {
  if (output.value.startsWith('blob:')) {
    window.URL.revokeObjectURL(output.value)
  }
  output.value = value
}

// The server answers a failed render with a JSON error body
async function errorFrom(blob) {
  try {
    const body = JSON.parse(await blob.text())
    return body?.error?.message || t('system.templates.editor.content.preview.error')
  } catch {
    return t('system.templates.editor.content.preview.error')
  }
}

async function render() {
  const { templateID, partial, canUpdate, canPreview, target } = renderInput.value
  if (!templateID || partial || !canPreview) return

  let data
  try {
    data = JSON.parse(previewData.value)
  } catch {
    error.value = t('system.templates.editor.content.preview.invalidJSON')
    return
  }

  inflight?.abort()
  const controller = new AbortController()
  inflight = controller

  // Only an editor may render content that is not saved
  if (canUpdate) {
    data.draft = {
      template: props.template.template,
      type: props.template.type,
      meta: {
        headerTemplateID: props.template.meta?.headerTemplateID,
        footerTemplateID: props.template.meta?.footerTemplateID,
      },
    }
  }

  rendering.value = true
  try {
    const response = await $SystemAPI.api().request({
      method: 'post',
      responseType: 'blob',
      url: $SystemAPI.templateRenderEndpoint({
        templateID,
        filename: 'preview',
        ext: EXT[target],
      }),
      data,
      signal: controller.signal,
    })

    const blob = response.data
    if ((blob.type || '').includes('application/json')) {
      error.value = await errorFrom(blob)
      return
    }

    if (target === 'application/pdf') {
      setOutput(window.URL.createObjectURL(blob))
    } else {
      setOutput(await blob.text())
    }
    error.value = ''
  } catch (e) {
    if (controller.signal.aborted) return
    const blob = e?.response?.data
    error.value =
      blob instanceof Blob
        ? await errorFrom(blob)
        : e?.message || t('system.templates.editor.content.preview.error')
  } finally {
    if (inflight === controller) {
      inflight = null
      rendering.value = false
    }
  }
}

async function loadDrivers() {
  try {
    const result = await $SystemAPI.templateRenderDrivers()
    drivers.value = result?.set || []
  } catch (e) {
    console.error('Failed to load render drivers:', e)
  }
}

onMounted(async () => {
  await loadDrivers()
  schedule(0)
})

onBeforeUnmount(() => {
  clearTimeout(timer)
  inflight?.abort()
  setOutput('')
})
</script>
