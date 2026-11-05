<template>
  <CDialog
    :visible="visible"
    @update:visible="emit('update:visible', $event)"
    :title="
      mode === 'create' ? $t('list.dialog.create.header') : $t('builder.generalConfig.header')
    "
    @hide="resetForm"
  >
    <div class="flex flex-col gap-6" :inert="readOnly || undefined">
      <CFormGroup
        :label="
          mode === 'create' ? $t('list.dialog.create.name') : $t('builder.configSidebar.node')
        "
        required
        input-id="automation-name"
      >
        <InputText
          id="automation-name"
          v-model="form.name"
          :placeholder="mode === 'create' ? $t('list.dialog.create.namePlaceholder') : ''"
          class="w-full"
          :invalid="!!nameError"
          autofocus
          @keyup.enter="handleSubmit"
        />
        <small v-if="nameError" class="text-red-500">{{ nameError }}</small>
      </CFormGroup>

      <CFormGroup :label="$t('list.dialog.create.description')" input-id="automation-description">
        <MarkdownTextarea
          id="automation-description"
          :html="false"
          v-model="form.description"
          :placeholder="$t('list.dialog.create.descriptionPlaceholder')"
          class="w-full"
          :rows="3"
        />
      </CFormGroup>

      <div class="grid grid-cols-1 gap-6" data-test-id="automation-tile">
        <ItemTileInput
          :icon="form.icon"
          :color="form.color"
          @update:icon="pickIcon"
          @update:color="form.color = $event"
        />
      </div>

      <CFormGroup
        :label="$t('builder.generalConfig.runAs')"
        :description="$t('builder.generalConfig.runAsHint')"
        input-id="automation-run-as"
      >
        <CInputUser
          input-id="automation-run-as"
          aria-labelledby="automation-run-as-label"
          v-model="form.runAs"
          :placeholder="$t('builder.generalConfig.runAsPlaceholder')"
          class="w-full"
        />
      </CFormGroup>

      <CFormGroup :label="$t('list.dialog.create.labels')">
        <CInputLabel v-model="form.labels" :projectID="projectID" />
      </CFormGroup>
    </div>
    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('list.button.cancel')"
          severity="secondary"
          text
          size="small"
          @click="emit('update:visible', false)"
        />
        <Button
          v-if="!readOnly"
          :label="mode === 'create' ? $t('list.button.create') : $t('builder.generalConfig.apply')"
          size="small"
          :disabled="!form.name.trim() || processing"
          :loading="processing"
          @click="handleSubmit"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import ItemTileInput from '@/components/ItemTileInput.vue'
import { inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { components } from '@planetcrust/human-vue'
import { useAutomationStore } from '@planetcrust/human-vue'

const { CInputLabel, CInputUser } = components

const props = defineProps({
  visible: { type: Boolean, default: false },
  mode: { type: String, default: 'create' }, // 'create' or 'edit'
  initialName: { type: String, default: '' },
  initialDescription: { type: String, default: '' },
  initialLabels: { type: Object, default: () => ({}) },
  initialRunAs: { type: [String, Number], default: null },
  // The TAQ's tile in the navigation: its icon (a preset class or an icon
  // definition) and its palette hue.
  initialIcon: { type: [Object, String], default: undefined },
  initialColor: { type: String, default: '' },
  // The TAQ's project, whose labels are offered next to the global ones.
  projectID: { type: [String, Number], default: null },
  // Shows the settings without taking any input or offering Apply.
  readOnly: { type: Boolean, default: false },
})

const emit = defineEmits(['update:visible', 'saved'])

const { t } = useI18n()
const router = useRouter()
const $AutomationAPI = inject('$AutomationAPI')
const $Auth = inject('$Auth')
const automationStore = useAutomationStore()

function normalizeRunAs(v) {
  return !v || v === '0' || v === 0 ? null : v
}

const form = ref({
  name: props.initialName,
  description: props.initialDescription,
  labels: {},
  runAs: normalizeRunAs(props.initialRunAs),
  icon: '',
  color: '',
})

// The preset an icon is, by its class; a logo or an image is no preset.
function presetOf(icon) {
  if (typeof icon === 'string') return icon
  return icon?.type === 'name' ? icon.value || '' : ''
}

// An icon left alone keeps whatever the TAQ had, a logo included.
const iconPicked = ref(false)
function pickIcon(icon) {
  form.value.icon = icon
  iconPicked.value = true
}

function loadTile() {
  form.value.icon = presetOf(props.initialIcon)
  form.value.color = props.initialColor || ''
  iconPicked.value = false
}

const nameError = ref('')
const processing = ref(false)

watch(
  () => props.visible,
  val => {
    if (val) {
      form.value.name = props.initialName
      form.value.description = props.initialDescription || ''
      form.value.labels = props.initialLabels ? { ...props.initialLabels } : {}
      form.value.runAs = normalizeRunAs(props.initialRunAs)
      loadTile()
    }
  },
)

function resetForm() {
  if (props.mode === 'create') {
    form.value.name = ''
    form.value.description = ''
    form.value.runAs = null
    loadTile()
  } else {
    form.value.name = props.initialName
    form.value.description = props.initialDescription || ''
    form.value.labels = props.initialLabels ? { ...props.initialLabels } : {}
    form.value.runAs = normalizeRunAs(props.initialRunAs)
    loadTile()
  }
  nameError.value = ''
}

function validateForm() {
  nameError.value = ''
  if (!form.value.name.trim()) {
    nameError.value = t('list.dialog.create.nameRequired')
    return false
  }
  return true
}

async function handleSubmit() {
  if (!validateForm()) return

  processing.value = true

  try {
    if (props.mode === 'create') {
      const created = await automationStore.create({
        meta: {
          short: form.value.name.trim(),
          description: form.value.description.trim() || undefined,
          icon: form.value.icon ? { type: 'name', value: form.value.icon } : undefined,
          color: form.value.color || undefined,
        },
        labels: form.value.labels || {},
        enabled: false,
        triggers: [],
        steps: [],
        paths: [],
        ownedBy: $Auth?.user?.userID,
        runAs: form.value.runAs || undefined,
      })
      emit('update:visible', false)
      router.push(`/taq/builder/${created.automationID}`)
    } else {
      // For editing we emit the saved event and expect parent to handle the actual workflow update,
      // because we need to include all current canvas nodes/edges in the API request, which Builder.vue holds.
      emit('saved', {
        name: form.value.name.trim(),
        description: form.value.description.trim() || undefined,
        labels: form.value.labels || {},
        runAs: form.value.runAs || undefined,
        icon: iconPicked.value ? form.value.icon : undefined,
        color: form.value.color,
      })
      emit('update:visible', false)
    }
  } catch (e) {
    console.error('Failed to create automation:', e)
  } finally {
    processing.value = false
  }
}
</script>
