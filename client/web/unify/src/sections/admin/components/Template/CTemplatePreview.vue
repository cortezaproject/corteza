<template>
  <div class="flex flex-col gap-3 h-full">
    <Message v-if="template.partial" severity="info" :closable="false">
      {{ $t('system.templates.editor.content.preview.partialNotice') }}
    </Message>

    <template v-else>
      <div class="flex items-center justify-between gap-2 flex-wrap">
        <SelectButton
          v-if="modeOptions.length"
          v-model="mode"
          :options="modeOptions"
          option-label="label"
          option-value="value"
          :allow-empty="false"
          size="small"
          data-test-id="template-preview-mode"
        />
        <span v-else class="text-muted-color text-sm">
          {{ $t('system.templates.editor.content.preview.noDrivers') }}
        </span>

        <span v-if="rendering" class="text-muted-color text-sm flex items-center gap-2">
          <i class="pi pi-spin pi-spinner" />
          {{ $t('system.templates.editor.content.preview.rendering') }}
        </span>
      </div>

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
        v-if="mode"
        class="rounded-lg border border-surface overflow-hidden bg-white"
        :class="{ 'opacity-60': rendering || error }"
      >
        <iframe
          v-if="mode === 'text/html'"
          :srcdoc="output"
          sandbox=""
          class="w-full h-[452px] block"
          :title="$t('system.templates.editor.content.preview.title')"
          data-test-id="template-preview-html"
        />
        <iframe
          v-else-if="mode === 'application/pdf' && output"
          :src="output"
          class="w-full h-[452px] block"
          :title="$t('system.templates.editor.content.preview.title')"
          data-test-id="template-preview-pdf"
        />
        <pre
          v-else-if="mode === 'text/plain'"
          class="h-[452px] overflow-auto p-3 m-0 text-sm text-black whitespace-pre-wrap break-words"
          data-test-id="template-preview-text"
          >{{ output }}</pre
        >
        <div v-else class="h-[452px]" />
      </div>

      <Panel
        :header="$t('system.templates.editor.content.preview.data.title')"
        toggleable
        collapsed
      >
        <p class="text-muted-color text-sm mt-0 mb-2">
          {{ $t('system.templates.editor.content.preview.data.description') }}
        </p>
        <CCodeEditor v-model="previewData" language="json" min-height="200px" />
      </Panel>
    </template>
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
const mode = ref(null)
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

// Output types some driver can produce from the template's content type
const modeOptions = computed(() => {
  const outputs = new Set(
    drivers.value
      .filter(d => (d.inputTypes || []).includes(props.template.type))
      .flatMap(d => d.outputTypes || []),
  )

  return [
    { value: 'text/html', label: t('system.templates.editor.content.preview.modes.html') },
    { value: 'application/pdf', label: t('system.templates.editor.content.preview.modes.pdf') },
    { value: 'text/plain', label: t('system.templates.editor.content.preview.modes.text') },
  ].filter(({ value }) => outputs.has(value))
})

watch(
  modeOptions,
  options => {
    if (!options.some(({ value }) => value === mode.value)) {
      mode.value = options[0]?.value || null
    }
  },
  { immediate: true },
)

const renderInput = computed(() => ({
  templateID: props.template.templateID,
  partial: props.template.partial,
  template: props.template.template,
  type: props.template.type,
  headerTemplateID: props.template.meta?.headerTemplateID,
  footerTemplateID: props.template.meta?.footerTemplateID,
  canUpdate: !!props.template.canUpdateTemplate,
  data: previewData.value,
  mode: mode.value,
}))

watch(renderInput, (next, prev) => {
  const delay = next.mode !== prev?.mode ? 0 : DELAY[next.mode] || DEFAULT_DELAY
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
  const { templateID, partial, canUpdate, mode: target } = renderInput.value
  if (!templateID || partial || !target) return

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
