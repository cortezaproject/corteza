<template>
  <CDialog
    :visible="visible"
    :title="$t('builder.runModal.header', { name: name || $t('builder.runModal.unnamed') })"
    @update:visible="emit('update:visible', $event)"
    size="lg"
  >
    <div class="mb-4 text-muted-color">
      {{ $t('builder.runModal.description') }}
    </div>

    <div class="flex flex-col gap-4">
      <CFormGroup
        v-if="triggers.length > 1"
        :label="$t('builder.runModal.startFrom')"
        :description="$t('builder.runModal.startFromHint')"
        data-test-id="taq-run-start-from"
      >
        <CInputChoices
          :model-value="entryPoint"
          :options="startOptions"
          input-id="taq-run-start"
          @update:model-value="emit('update:entryPoint', $event)"
        />
      </CFormGroup>

      <div
        v-if="runTrigger"
        class="flex items-center gap-3 rounded-lg bg-surface-100 dark:bg-surface-800 px-3 py-2.5"
        data-test-id="taq-run-trigger"
      >
        <TaqTile
          :icon="runTrigger.icon"
          :fallback="DEFAULT_ICONS.TRIGGER"
          :hue="runTrigger.hue"
          :connector="runTrigger.connector"
          size="sm"
        />
        <div class="min-w-0">
          <div class="font-semibold text-sm whitespace-normal break-words">
            {{ triggerTitle }}
          </div>
          <div
            v-if="fixedScope"
            class="text-xs text-muted-color whitespace-normal break-words"
            data-test-id="taq-run-trigger-scope"
          >
            {{ $t('builder.runModal.triggerScope', fixedScopeNames) }}
          </div>
        </div>
      </div>

      <CFormGroup
        v-for="prop in shownProperties"
        :key="prop.name"
        :required="!!prop.required"
        :label="capitalize(prop.meta?.short || prop.name)"
        :description="hint(prop)"
        :data-test-id="`taq-run-input-${prop.name}`"
      >
        <CInputRecord
          v-if="prop.type === 'ComposeRecord'"
          v-model="scope[prop.name]"
          :namespaceID="prop.namespaceID || scope['namespace'] || undefined"
          :moduleID="prop.moduleID || scope['module'] || undefined"
          :disabled="
            !(prop.namespaceID || scope['namespace']) || !(prop.moduleID || scope['module'])
          "
          class="w-full"
        />
        <CInputModule
          v-else-if="prop.type === 'ComposeModule'"
          v-model="scope[prop.name]"
          :namespaceID="scope['namespace'] || undefined"
          :disabled="!scope['namespace']"
          :placeholder="
            !scope['namespace'] ? $t('builder.configSidebar.selectNamespaceFirst') : undefined
          "
          class="w-full"
        />
        <CInputNamespace
          v-else-if="prop.type === 'ComposeNamespace'"
          v-model="scope[prop.name]"
          class="w-full"
        />
        <InputText
          v-else-if="prop.type === 'ComposePage'"
          v-model="scope[prop.name]"
          :disabled="!scope['namespace']"
          :placeholder="
            !scope['namespace']
              ? $t('builder.configSidebar.selectNamespaceFirst')
              : $t('builder.runModal.pageIdPlaceholder')
          "
          class="w-full"
        />
        <CInputUser
          v-else-if="prop.type === 'SystemUser' || prop.type === 'User'"
          v-model="scope[prop.name]"
          class="w-full"
        />
        <CCheckbox
          v-else-if="prop.type === 'Boolean'"
          v-model="scope[prop.name]"
          :aria-label="prop.name"
        />
        <!-- String, Number, and any other types -->
        <InputText v-else v-model="scope[prop.name]" class="w-full" />
      </CFormGroup>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.label.cancel')"
          severity="secondary"
          text
          size="small"
          @click="close"
        />
        <Button
          :label="$t('builder.run')"
          severity="success"
          size="small"
          :loading="isFetchingContext"
          :disabled="isFetchingContext || missingRequired"
          data-test-id="taq-run-confirm"
          @click="run"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import { ref, watch, computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CInputRecord,
  CInputModule,
  CInputNamespace,
  CInputUser,
} from '@planetcrust/human-vue/src/components/input'

import InputText from 'primevue/inputtext'
import TaqTile from '@/sections/taq/components/common/TaqTile.vue'
import { DEFAULT_ICONS } from '@planetcrust/human-js/src/automation/types/icon'

const props = defineProps({
  visible: { type: Boolean, default: false },
  properties: { type: Array, default: () => [] },
  // The triggers a run can start from, as { handle, label }
  triggers: { type: Array, default: () => [] },
  entryPoint: { type: String, default: '' },
  // The trigger the run starts from, from useFlowEditor's getRunTrigger
  runTrigger: { type: Object, default: null },
  // The TAQ's name, for the title
  name: { type: String, default: '' },
})

const emit = defineEmits(['update:visible', 'update:entryPoint', 'run'])

const { t } = useI18n()

const $ComposeAPI = inject('$ComposeAPI')
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast')

const scope = ref({})
const isFetchingContext = ref(false)

// ComposePage has no selector component yet, so it falls through to the plain
// text input below and is entered as a page ID; run() reads the full page.
const supportedTypes = [
  'ComposeRecord',
  'ComposeModule',
  'ComposeNamespace',
  'ComposePage',
  'SystemUser',
  'User',
  'String',
  'Number',
  'Boolean',
]

const filteredProperties = computed(() => {
  return props.properties.filter(p => supportedTypes.includes(p.type))
})

// A namespace and module the trigger fixes are shown on its line, not as
// inputs; their values still go to the run
const fixedScope = computed(() => !!(props.runTrigger?.namespaceID && props.runTrigger?.moduleID))

const shownProperties = computed(() =>
  fixedScope.value
    ? filteredProperties.value.filter(p => !['namespace', 'module'].includes(p.name))
    : filteredProperties.value,
)

const triggerTitle = computed(() => {
  const { label, event } = props.runTrigger || {}
  return label && event && label !== event ? `${label} · ${event}` : label || event || ''
})

const fixedScopeNames = ref({ module: '', namespace: '' })

async function loadScopeNames() {
  if (!fixedScope.value) return
  const { namespaceID, moduleID } = props.runTrigger
  fixedScopeNames.value = { module: moduleID, namespace: namespaceID }
  try {
    const [ns, mod] = await Promise.all([
      $ComposeAPI.namespaceRead({ namespaceID }),
      $ComposeAPI.moduleRead({ namespaceID, moduleID }),
    ])
    fixedScopeNames.value = {
      module: mod?.name || mod?.handle || moduleID,
      namespace: ns?.name || ns?.slug || namespaceID,
    }
  } catch {
    // the IDs stay on the line
  }
}

// What the input is, and for a trigger's own value whether a step reads it
function hint(prop) {
  const desc = prop.meta?.description || ''
  if (!Array.isArray(prop.readBy)) return desc
  const read = prop.readBy.length
    ? t('builder.runModal.readBy', { steps: prop.readBy.join(', ') })
    : t('builder.runModal.notRead')
  return desc ? `${desc}. ${read}` : read
}

// Run waits until every required input has a value; a switch left off counts.
const missingRequired = computed(() =>
  filteredProperties.value.some(p => {
    if (!p.required) return false
    const v = scope.value[p.name]
    return v === undefined || v === null || v === ''
  }),
)

function capitalize(str) {
  if (!str) return ''
  return str.charAt(0).toUpperCase() + str.slice(1)
}

function resetScope() {
  scope.value = {}
  props.properties.forEach(p => {
    if (p.defaultValue !== undefined) {
      scope.value[p.name] = p.defaultValue
    } else if (p.type === 'Boolean') {
      scope.value[p.name] = false
    }
  })
}

// The scope starts over when the modal opens and when the run's trigger, and
// with it the inputs, changes
watch(
  () => props.visible,
  isVisible => {
    if (isVisible) resetScope()
  },
)
watch(
  () => [props.visible, props.runTrigger?.namespaceID, props.runTrigger?.moduleID],
  () => {
    if (props.visible) loadScopeNames()
  },
  { immediate: true },
)
watch(
  () => props.properties,
  () => {
    if (props.visible) resetScope()
  },
)

function close() {
  emit('update:visible', false)
}

async function run() {
  const formattedScope = {}
  isFetchingContext.value = true

  try {
    for (const [key, val] of Object.entries(scope.value)) {
      const propDef = props.properties.find(p => p.name === key)
      if (val !== undefined && val !== null && (val !== '' || propDef?.type === 'Boolean')) {
        if (propDef?.type === 'Number') {
          const num = val === '' ? undefined : Number(val)
          if (num !== undefined) formattedScope[key] = { '@type': 'Float', '@value': num }
        } else if (propDef?.type === 'Boolean') {
          formattedScope[key] = { '@type': 'Boolean', '@value': val }
        } else if (!propDef || propDef.type === 'String' || propDef.type === 'Any') {
          formattedScope[key] = { '@type': 'String', '@value': String(val) }
        } else {
          // Fetch full object so the expr engine receives the rich datatype as it expects
          let typedVal = val
          switch (propDef.type) {
            case 'ComposeNamespace':
              typedVal = await $ComposeAPI.namespaceRead({ namespaceID: String(val) })
              break
            case 'ComposeModule':
              typedVal = await $ComposeAPI.moduleRead({
                namespaceID: propDef.namespaceID || scope.value['namespace'] || undefined,
                moduleID: String(val),
              })
              break
            case 'ComposePage':
              typedVal = await $ComposeAPI.pageRead({
                namespaceID: propDef.namespaceID || scope.value['namespace'] || undefined,
                pageID: String(val),
              })
              break
            case 'ComposeRecord':
              typedVal = await $ComposeAPI.recordRead({
                namespaceID: propDef.namespaceID || scope.value['namespace'] || undefined,
                moduleID: propDef.moduleID || scope.value['module'] || undefined,
                recordID: String(val),
              })
              break
            case 'User':
            case 'SystemUser':
              typedVal = await $SystemAPI.userRead({ userID: String(val) })
              break
          }

          formattedScope[key] = { '@type': propDef.type, '@value': typedVal }
        }
      }
    }
  } catch (err) {
    console.error('[RunModal] Error fetching context references:', err)
    $toast?.toastErrorHandler(
      t('builder.toast.scopeError.detail'),
      t('builder.toast.scopeError.summary'),
    )(err)
    return
  } finally {
    isFetchingContext.value = false
  }

  emit('run', formattedScope)
  close()
}

// The triggers a run can start from, each row tagged for tests by its handle.
const startOptions = computed(() =>
  props.triggers.map(t => ({
    label: t.label || t.handle,
    value: t.handle,
    testId: `taq-run-start-${t.handle}`,
  })),
)
</script>
