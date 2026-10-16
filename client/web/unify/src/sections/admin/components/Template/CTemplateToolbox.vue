<template>
  <div class="flex flex-col gap-4">
    <section
      v-for="section in sections"
      v-show="section.items.length"
      :key="section.key"
      class="flex flex-col gap-1"
    >
      <h3 class="m-0 px-2 text-xs font-semibold uppercase tracking-wide text-muted-color">
        {{ section.legend }}
      </h3>
      <p v-if="section.description" class="m-0 px-2 text-xs text-muted-color">
        {{ section.description }}
      </p>
      <div class="flex flex-col gap-1">
        <div
          v-for="item in section.items"
          :key="item.key"
          class="flex items-center justify-between p-2 rounded-lg hover:bg-emphasis transition-colors cursor-pointer group"
          @click="copyToClipboard(item.value)"
        >
          <span class="flex flex-col gap-0.5 min-w-0">
            <span class="text-sm whitespace-normal break-words">{{ item.label }}</span>
            <code
              v-if="item.showValue"
              class="text-xs text-muted-color whitespace-normal break-words"
            >
              {{ item.value }}
            </code>
          </span>
          <i
            class="pi pi-copy text-xs text-muted-color opacity-0 group-hover:opacity-100 transition-opacity"
          />
        </div>
      </div>
    </section>
  </div>
</template>

<script setup>
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { SYSTEM_VARIABLES, partialSnippet } from './previewVariables'

const { t } = useI18n()
const $toast = inject('$toast')

const props = defineProps({
  partials: {
    type: Array,
    default: () => [],
  },
})

const defaultHTMLSample = `<!DOCTYPE html>
<html>
<head>
  <meta charset='utf-8'>
  <meta http-equiv='X-UA-Compatible' content='IE=edge'>
  <title>Title</title>
  <meta name='viewport' content='width=device-width, initial-scale=1'>
</head>
<body>
  <h1>Hello, world!</h1>
</body>
</html>`

const sections = computed(() => [
  {
    key: 'partials',
    legend: t('system.templates.editor.content.toolbox.partials'),
    items: props.partials.map(p => ({
      key: p.templateID,
      label: p.meta?.short || p.handle,
      value: partialSnippet(p.handle),
    })),
  },
  {
    key: 'system',
    legend: t('system.templates.editor.content.toolbox.system.label'),
    description: t('system.templates.editor.content.toolbox.system.description'),
    items: SYSTEM_VARIABLES.map(name => ({
      key: name,
      label: t(`system.templates.editor.content.toolbox.system.variables.${name}`),
      value: `{{ .System.${name} }}`,
      showValue: true,
    })),
  },
  {
    key: 'snippets',
    legend: t('system.templates.editor.content.toolbox.snippets.label'),
    items: [
      {
        key: 'interpolate',
        label: t('system.templates.editor.content.toolbox.snippets.interpolate'),
        value: '{{.parameter}}',
      },
      {
        key: 'iterator',
        label: t('system.templates.editor.content.toolbox.snippets.iterator'),
        value: '{{range $index, $element := .ListOfItems}}\n\n{{end}}',
      },
      {
        key: 'funcCall',
        label: t('system.templates.editor.content.toolbox.snippets.funcCall'),
        value: '{{funcName param1 param2 paramN}}',
      },
    ],
  },
  {
    key: 'samples',
    legend: t('system.templates.editor.content.toolbox.samples.label'),
    items: [
      {
        key: 'defaultHTML',
        label: t('system.templates.editor.content.toolbox.samples.defaultHTML'),
        value: defaultHTMLSample,
      },
    ],
  },
])

function copyToClipboard(text) {
  navigator.clipboard
    .writeText(text)
    .then(() => {
      $toast.toastSuccess(t('system.templates.editor.content.toolbox.copied'))
    })
    .catch(() => {})
}
</script>
