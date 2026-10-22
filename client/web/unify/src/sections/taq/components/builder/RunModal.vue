<template>
  <Dialog
    :visible="visible"
    modal
    :header="$t('builder.runModal.header')"
    :style="{ width: '50rem' }"
    @update:visible="emit('update:visible', $event)"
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
        <div class="flex flex-col gap-2">
          <div v-for="trigger in triggers" :key="trigger.handle" class="flex items-start gap-2">
            <RadioButton
              :modelValue="entryPoint"
              :inputId="`taq-run-start-${trigger.handle}`"
              :value="trigger.handle"
              :data-test-id="`taq-run-start-${trigger.handle}`"
              @update:modelValue="emit('update:entryPoint', $event)"
            />
            <label
              :for="`taq-run-start-${trigger.handle}`"
              class="text-sm cursor-pointer whitespace-normal break-words"
            >
              {{ trigger.label || trigger.handle }}
            </label>
          </div>
        </div>
      </CFormGroup>

      <CFormGroup
        v-for="prop in filteredProperties"
        :key="prop.name"
        :required="!!prop.required"
        :label="capitalize(prop.meta?.short || prop.name)"
        :description="prop.meta?.description"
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
        <ToggleSwitch v-else-if="prop.type === 'Boolean'" v-model="scope[prop.name]" />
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
  </Dialog>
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

const props = defineProps({
  visible: { type: Boolean, default: false },
  properties: { type: Array, default: () => [] },
  // The triggers a run can start from, as { handle, label }
  triggers: { type: Array, default: () => [] },
  entryPoint: { type: String, default: '' },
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
</script>
