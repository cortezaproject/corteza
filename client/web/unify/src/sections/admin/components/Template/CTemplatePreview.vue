<template>
  <div class="flex flex-col lg:flex-row gap-3 items-start">
    <!-- Sample data sidebar -->
    <div v-if="canPreview" class="w-full lg:w-72 shrink-0 flex flex-col gap-2">
      <section
        class="rounded-lg border border-surface overflow-hidden"
        data-test-id="template-preview-data"
      >
        <header class="flex items-center gap-2 px-3 py-2 border-b border-surface bg-emphasis">
          <h3 class="m-0 text-sm font-semibold">
            {{ $t('system.templates.editor.content.preview.data.title') }}
          </h3>
          <Button
            v-if="hasVariables || dataMode === 'json'"
            :label="
              dataMode === 'json'
                ? $t('system.templates.editor.content.preview.data.modes.fields')
                : $t('system.templates.editor.content.preview.data.modes.json')
            "
            severity="secondary"
            outlined
            size="small"
            class="ms-auto !py-0.5 !px-2 !text-xs"
            data-test-id="template-preview-data-mode"
            @click="dataMode = dataMode === 'json' ? 'fields' : 'json'"
          />
        </header>

        <div v-if="dataMode === 'fields'" class="flex flex-col gap-3 p-3">
          <p
            v-if="!hasVariables"
            class="text-description m-0"
            data-test-id="template-preview-no-variables"
          >
            {{ $t('system.templates.editor.content.preview.data.noVariables') }}
            <code class="font-mono text-color bg-emphasis rounded px-1">
              {{ VARIABLE_EXAMPLE }}
            </code>
          </p>

          <CFormGroup
            v-for="path in detected.fields"
            :key="path"
            :input-id="`preview-var-${path}`"
            class="min-w-0"
          >
            <template #label>
              <span class="font-mono normal-case tracking-normal whitespace-normal break-words">
                {{ path }}
              </span>
            </template>
            <InputText
              :id="`preview-var-${path}`"
              :model-value="valueOf(path)"
              :placeholder="path.split('.').pop()"
              :data-test-id="`template-preview-var-${path}`"
              @update:model-value="setValue(path, $event)"
            />
          </CFormGroup>

          <CFormGroup
            v-for="name in listNames"
            :key="name"
            :description="
              $t('system.templates.editor.content.preview.data.listNote', {
                fields: detected.lists[name].join(', ') || '—',
              })
            "
            data-test-id="template-preview-list"
          >
            <template #label>
              <span class="font-mono normal-case tracking-normal whitespace-normal break-words">
                {{ name }}
              </span>
            </template>
            <Button
              :label="$t('system.templates.editor.content.preview.data.editInJSON')"
              severity="secondary"
              outlined
              size="small"
              class="self-start"
              @click="dataMode = 'json'"
            />
          </CFormGroup>
        </div>

        <div v-else class="flex flex-col gap-2 p-3">
          <CCodeEditor v-model="jsonText" language="json" min-height="200px" />
          <CFieldMessage v-if="jsonError" data-test-id="template-preview-json-error">
            {{ $t('system.templates.editor.content.preview.invalidJSON') }}
          </CFieldMessage>
        </div>
      </section>

      <p class="m-0 px-1 text-caption">
        {{ $t('system.templates.editor.content.preview.data.hint') }}
      </p>
    </div>

    <div class="w-full flex-1 min-w-0">
      <section
        class="rounded-lg border border-surface overflow-hidden"
        data-test-id="template-preview-frame"
      >
        <header
          class="flex items-center gap-2 flex-wrap px-3 py-2 border-b border-surface bg-emphasis"
          data-test-id="template-preview-toolbar"
        >
          <template v-if="canPreview">
            <CTypeChip :icon="TYPE_ICON[target]" :label="typeLabel" />

            <div
              v-if="target === 'application/pdf'"
              class="flex items-center gap-2 flex-wrap"
              data-test-id="template-preview-page-controls"
            >
              <span class="h-5 border-s border-surface" aria-hidden="true" />
              <CInputSelect
                v-model="options.documentSize"
                v-tooltip.bottom="$t('system.templates.editor.content.preview.pdf.documentSize')"
                :aria-label="$t('system.templates.editor.content.preview.pdf.documentSize')"
                :options="PAGE_SIZES"
                size="small"
                class="!w-auto"
                data-test-id="template-preview-page-size"
              />
              <CSegmented
                v-model="options.orientation"
                :options="orientations"
                :aria-label="$t('system.templates.editor.content.preview.pdf.orientation')"
                test-id="template-preview-orientation"
              />
              <CInputSelect
                v-model="marginChoice"
                v-tooltip.bottom="$t('system.templates.editor.content.preview.pdf.margin')"
                :aria-label="$t('system.templates.editor.content.preview.pdf.margin')"
                :options="marginOptions"
                option-label="label"
                option-value="value"
                size="small"
                class="!w-auto"
                data-test-id="template-preview-margin"
              >
                <template #value="{ value }">
                  {{
                    $t('system.templates.editor.content.preview.pdf.marginValue', {
                      name: marginOptions.find(o => o.value === value)?.name,
                    })
                  }}
                </template>
              </CInputSelect>
              <InputNumber
                v-if="marginChoice === CUSTOM"
                v-model="options.margin"
                :aria-label="$t('system.templates.editor.content.preview.pdf.customMargin')"
                :suffix="$t('system.templates.editor.content.preview.pdf.marginSuffix')"
                :min="0"
                :max="3"
                :step="0.1"
                :min-fraction-digits="1"
                :max-fraction-digits="2"
                show-buttons
                size="small"
                input-class="!w-24"
                data-test-id="template-preview-margin-custom"
              />
              <CInputSelect
                v-model="scaleChoice"
                v-tooltip.bottom="$t('system.templates.editor.content.preview.pdf.contentScale')"
                :aria-label="$t('system.templates.editor.content.preview.pdf.contentScale')"
                :options="scaleOptions"
                option-label="label"
                option-value="value"
                scroll-height="24rem"
                size="small"
                class="!w-auto"
                data-test-id="template-preview-scale"
              >
                <template #value="{ value }">
                  {{
                    value === CUSTOM
                      ? $t('system.templates.editor.content.preview.pdf.scaleCustomValue')
                      : $t('system.templates.editor.content.preview.pdf.scaleValue', { value })
                  }}
                </template>
              </CInputSelect>
              <InputNumber
                v-if="scaleChoice === CUSTOM"
                v-model="scalePercent"
                :aria-label="$t('system.templates.editor.content.preview.pdf.customScale')"
                suffix="%"
                :min="10"
                :max="200"
                :step="10"
                show-buttons
                size="small"
                input-class="!w-24"
                data-test-id="template-preview-scale-custom"
              />
            </div>

            <span
              class="text-sm flex items-center gap-1.5 min-w-0 whitespace-normal break-words ms-auto"
              :class="error ? 'text-red-500' : rendering ? 'text-muted-color' : 'text-green-600'"
              :title="durationTitle"
              data-test-id="template-preview-status"
            >
              <i v-if="rendering" class="pi pi-spin pi-spinner" />
              <i v-else-if="error" class="pi pi-exclamation-circle" />
              <i v-else-if="status" class="pi pi-circle-fill text-[0.5rem]" />
              {{ status }}
            </span>

            <div class="flex items-center gap-1">
              <Button
                v-tooltip.bottom="$t('system.templates.editor.content.preview.toolbar.refresh')"
                :aria-label="$t('system.templates.editor.content.preview.toolbar.refresh')"
                icon="pi pi-refresh"
                severity="secondary"
                text
                size="small"
                :disabled="rendering"
                data-test-id="template-preview-refresh"
                @click="schedule(0)"
              />
              <Button
                v-tooltip.bottom="
                  $t('system.templates.editor.content.preview.toolbar.openInNewTab')
                "
                :aria-label="$t('system.templates.editor.content.preview.toolbar.openInNewTab')"
                icon="pi pi-external-link"
                severity="secondary"
                text
                size="small"
                :disabled="!output"
                data-test-id="template-preview-open"
                @click="openInNewTab"
              />
            </div>
          </template>
        </header>

        <CNotice v-if="!canPreview" tone="info" class="m-3">
          {{ $t('system.templates.editor.content.preview.noDrivers') }}
        </CNotice>

        <template v-else>
          <CNotice
            v-if="error"
            tone="negative"
            class="m-3 whitespace-normal break-words"
            data-test-id="template-preview-error"
          >
            {{ error }}
          </CNotice>

          <div class="bg-white" :class="{ 'opacity-60': rendering || error }">
            <iframe
              v-if="target === 'text/html'"
              :srcdoc="output"
              sandbox=""
              class="w-full h-[640px] block"
              :title="$t('system.templates.editor.content.preview.title')"
              data-test-id="template-preview-html"
            />
            <iframe
              v-else-if="target === 'application/pdf' && output"
              :src="`${output}#toolbar=0&navpanes=0&view=Fit`"
              class="w-full h-[640px] block"
              :title="$t('system.templates.editor.content.preview.title')"
              data-test-id="template-preview-pdf"
            />
            <pre
              v-else-if="target === 'text/plain'"
              class="h-[640px] overflow-auto p-3 m-0 text-sm text-black whitespace-pre-wrap break-words"
              data-test-id="template-preview-text"
              >{{ output }}</pre
            >
            <div v-else class="h-[640px]" />
          </div>
        </template>
      </section>
    </div>
  </div>
</template>

<script setup>
import { computed, inject, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { fillMissing, getPath, loadIncludes, setPath, templateVariables } from './previewVariables'

const { CCodeEditor, CFieldMessage, CInputSelect, CNotice, CSegmented, CTypeChip } = components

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
const TYPE_ICON = {
  'text/html': 'pi pi-code',
  'application/pdf': 'pi pi-file-pdf',
  'text/plain': 'pi pi-align-left',
}
const PAGE_SIZES = ['A3', 'A4', 'A5', 'B5', 'Letter', 'Legal']
// Margins in inches and scales in percent offered without typing; any other
// value is shown as Custom with a number field beside it
const MARGIN_PRESETS = [
  { key: 'none', value: 0 },
  { key: 'narrow', value: 0.3 },
  { key: 'normal', value: 0.5 },
  { key: 'wide', value: 1 },
]
const SCALE_PRESETS = [50, 75, 90, 100, 110, 125, 150, 200]
const CUSTOM = 'custom'
const VARIABLE_EXAMPLE = '{{.name}}'

// What a template of each type is written in and what it renders to
const RENDERS = {
  'text/html': { source: 'text/html', target: 'text/html' },
  'text/plain': { source: 'text/plain', target: 'text/plain' },
  'text/pdf': { source: 'text/html', target: 'application/pdf' },
}

const drivers = ref([])
const output = ref('')
const error = ref('')
const rendering = ref(false)
const lastDuration = ref(null)

// Sample data: what the viewer typed; a detected variable without a value
// renders as its own name
const variables = ref({})
const options = reactive({
  documentSize: 'A4',
  orientation: 'portrait',
  margin: 0.3,
  contentScale: 1,
})
const dataMode = ref('fields')
const jsonText = ref('')
const jsonError = ref(false)

let timer = null
let inflight = null

const target = computed(() => RENDERS[props.template.type]?.target || null)

const canPreview = computed(() => {
  const { source, target: out } = RENDERS[props.template.type] || {}
  return drivers.value.some(
    d => (d.inputTypes || []).includes(source) && (d.outputTypes || []).includes(out),
  )
})

const typeLabel = computed(
  () =>
    ({
      'text/html': t('system.templates.editor.content.preview.types.html'),
      'application/pdf': t('system.templates.editor.content.preview.types.pdf'),
      'text/plain': t('system.templates.editor.content.preview.types.text'),
    })[target.value] || '',
)

const status = computed(() => {
  if (rendering.value) return t('system.templates.editor.content.preview.rendering')
  if (error.value) return t('system.templates.editor.content.preview.toolbar.failed')
  if (lastDuration.value === null) return ''
  return t('system.templates.editor.content.preview.toolbar.upToDate')
})

const durationTitle = computed(() =>
  lastDuration.value === null
    ? undefined
    : t('system.templates.editor.content.preview.toolbar.renderedIn', {
        seconds: (lastDuration.value / 1000).toFixed(1),
      }),
)

// The renderer takes a factor; the toolbar shows a percentage
const scalePercent = computed({
  get: () => Math.round(Number(options.contentScale || 1) * 100),
  set: v => {
    options.contentScale = (v ?? 100) / 100
  },
})

// Custom stays picked while its number field is in use, even on a preset value
const marginCustom = ref(false)
const scaleCustom = ref(false)

const marginOptions = computed(() => [
  ...MARGIN_PRESETS.map(({ key, value }) => {
    const name = t(`system.templates.editor.content.preview.pdf.marginPresets.${key}`)
    return {
      value,
      name,
      label: t('system.templates.editor.content.preview.pdf.marginOption', { name, value }),
    }
  }),
  {
    value: CUSTOM,
    name: t('system.templates.editor.content.preview.pdf.custom'),
    label: t('system.templates.editor.content.preview.pdf.customOption'),
  },
])

const scaleOptions = computed(() => [
  ...SCALE_PRESETS.map(value => ({ value, label: `${value}%` })),
  { value: CUSTOM, label: t('system.templates.editor.content.preview.pdf.customOption') },
])

const marginChoice = computed({
  get: () => {
    const margin = Number(options.margin)
    if (marginCustom.value || !MARGIN_PRESETS.some(p => p.value === margin)) return CUSTOM
    return margin
  },
  set: v => {
    marginCustom.value = v === CUSTOM
    if (v !== CUSTOM) options.margin = v
  },
})

const scaleChoice = computed({
  get: () =>
    scaleCustom.value || !SCALE_PRESETS.includes(scalePercent.value) ? CUSTOM : scalePercent.value,
  set: v => {
    scaleCustom.value = v === CUSTOM
    if (v !== CUSTOM) scalePercent.value = v
  },
})

const orientations = computed(() => [
  { value: 'portrait', label: t('system.templates.editor.content.preview.pdf.portrait') },
  { value: 'landscape', label: t('system.templates.editor.content.preview.pdf.landscape') },
])

// The partials and the Header and Footer sources the draft renders with
const includes = ref({ partials: {}, header: '', footer: '' })

watch(
  () => [
    props.template.templateID,
    props.template.meta?.headerTemplateID,
    props.template.meta?.footerTemplateID,
  ],
  async ([templateID, headerTemplateID, footerTemplateID]) => {
    const next = await loadIncludes($SystemAPI, { templateID, headerTemplateID, footerTemplateID })
    const now = props.template
    if (
      now.templateID === templateID &&
      now.meta?.headerTemplateID === headerTemplateID &&
      now.meta?.footerTemplateID === footerTemplateID
    ) {
      includes.value = next
    }
  },
  { immediate: true },
)

const detected = computed(() => templateVariables(props.template.template || '', includes.value))
const listNames = computed(() => Object.keys(detected.value.lists))
const hasVariables = computed(() => detected.value.fields.length > 0 || listNames.value.length > 0)

const effectiveVariables = computed(() => {
  const vars = JSON.parse(JSON.stringify(variables.value))
  fillMissing(vars, detected.value)
  return vars
})

function valueOf(path) {
  const v = getPath(variables.value, path)
  return v === undefined || typeof v === 'object' ? '' : String(v)
}

function setValue(path, value) {
  const next = JSON.parse(JSON.stringify(variables.value))
  setPath(next, path, value ?? '')
  variables.value = next
}

watch(dataMode, mode => {
  if (mode === 'json') {
    jsonText.value = JSON.stringify(effectiveVariables.value, null, 2)
    jsonError.value = false
  }
})

watch(jsonText, text => {
  if (dataMode.value !== 'json') return
  try {
    const parsed = JSON.parse(text)
    jsonError.value = !parsed || typeof parsed !== 'object' || Array.isArray(parsed)
    if (!jsonError.value) variables.value = parsed
  } catch {
    jsonError.value = true
  }
})

// Sample data is remembered per template in this browser
const storageKey = computed(() => `human.templatePreview.${props.template.templateID}`)

function loadSample() {
  try {
    const saved = JSON.parse(window.localStorage.getItem(storageKey.value) || 'null')
    if (saved?.variables && typeof saved.variables === 'object') variables.value = saved.variables
    if (saved?.options) Object.assign(options, saved.options)
  } catch {
    // Storage unavailable or unreadable: start from the defaults
  }
}

function saveSample() {
  try {
    window.localStorage.setItem(
      storageKey.value,
      JSON.stringify({ variables: variables.value, options }),
    )
  } catch {
    // Storage unavailable: the sample data lasts for this page only
  }
}

watch([variables, () => ({ ...options })], saveSample, { deep: true })

watch(target, () => {
  error.value = ''
  lastDuration.value = null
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
  variables: JSON.stringify(effectiveVariables.value),
  options: JSON.stringify(options),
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

// The server reads options as strings
function optionsPayload() {
  return Object.fromEntries(Object.entries(options).map(([k, v]) => [k, String(v ?? '')]))
}

async function render() {
  const { templateID, canUpdate, canPreview, target } = renderInput.value
  if (!templateID || !canPreview) return

  inflight?.abort()
  const controller = new AbortController()
  inflight = controller

  const data = { variables: effectiveVariables.value, options: optionsPayload() }

  // Only an editor may render content that is not saved
  if (canUpdate) {
    data.draft = {
      template: props.template.template,
      type: props.template.type,
      partial: !!props.template.partial,
      meta: {
        headerTemplateID: props.template.meta?.headerTemplateID,
        footerTemplateID: props.template.meta?.footerTemplateID,
      },
    }
  }

  const started = performance.now()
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
    lastDuration.value = performance.now() - started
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

// A rendered HTML document opens with scripts blocked, as it is in the frame
function openInNewTab() {
  let url = output.value
  if (target.value !== 'application/pdf') {
    const html = target.value === 'text/html'
    const body = html
      ? `<meta http-equiv="Content-Security-Policy" content="script-src 'none'">${output.value}`
      : output.value
    url = window.URL.createObjectURL(
      new Blob([body], { type: html ? 'text/html' : 'text/plain;charset=utf-8' }),
    )
    setTimeout(() => window.URL.revokeObjectURL(url), 60_000)
  }
  window.open(url, '_blank', 'noopener')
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
  loadSample()
  await loadDrivers()
  schedule(0)
})

onBeforeUnmount(() => {
  clearTimeout(timer)
  inflight?.abort()
  setOutput('')
})
</script>
