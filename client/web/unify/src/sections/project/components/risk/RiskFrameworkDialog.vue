<template>
  <Dialog
    :visible="visible"
    modal
    :header="
      framework?.id
        ? $t('project.console.risk.framework.editTitle')
        : $t('project.console.risk.framework.newTitle')
    "
    class="w-full max-w-4xl"
    data-test-id="framework-dialog"
    @update:visible="$emit('update:visible', $event)"
  >
    <div v-if="form" class="flex flex-col gap-5">
      <p class="text-sm text-muted-color">{{ $t('project.console.risk.framework.lead') }}</p>

      <div class="grid gap-4 md:grid-cols-2">
        <FormField id="fw-name" :label="$t('project.console.risk.framework.fields.name')">
          <InputText
            id="fw-name"
            v-model="form.name"
            :disabled="!editable"
            :placeholder="$t('project.console.risk.framework.placeholders.name')"
            data-test-id="fw-name"
          />
        </FormField>
        <FormField
          id="fw-handle"
          :label="$t('project.console.risk.framework.fields.handle')"
          :hint="$t('project.console.risk.framework.handleHint')"
        >
          <InputText
            id="fw-handle"
            v-model="form.handle"
            :disabled="!editable || !!framework?.id"
            :invalid="!!form.handle && !handleValid"
            data-test-id="fw-handle"
            @input="handleTouched = true"
          />
        </FormField>
        <FormField id="fw-short" :label="$t('project.console.risk.framework.fields.short')">
          <InputText
            id="fw-short"
            v-model="form.short"
            :disabled="!editable"
            :placeholder="$t('project.console.risk.framework.placeholders.short')"
            data-test-id="fw-short"
          />
        </FormField>
        <FormField id="fw-subtitle" :label="$t('project.console.risk.framework.fields.subtitle')">
          <InputText
            id="fw-subtitle"
            v-model="form.subtitle"
            :disabled="!editable"
            data-test-id="fw-subtitle"
          />
        </FormField>
        <FormField :label="$t('project.console.risk.framework.fields.icon')">
          <IconPicker
            :model-value="chosenIcon"
            :icons="FRAMEWORK_ICONS"
            :color="form.color"
            :disabled="!editable"
            test-id="fw-icon"
            @update:model-value="form.icon = $event"
          />
        </FormField>
        <FormField :label="$t('project.console.risk.framework.fields.color')">
          <ColorPicker
            v-model="form.color"
            :none-label="$t('project.console.risk.framework.noColor')"
            :disabled="!editable"
            test-id="fw-color"
          />
        </FormField>
      </div>

      <div v-for="group in GROUPS" :key="group.key" class="flex flex-col gap-3">
        <div class="text-sm font-semibold text-color border-b border-surface pb-1">
          {{ $t(`project.console.risk.framework.groups.${group.key}`) }}
        </div>
        <div class="grid gap-4 md:grid-cols-2">
          <FormField
            v-for="field in group.fields"
            :id="`fw-${field}`"
            :key="field"
            :label="$t(`project.console.risk.framework.fields.${field}`)"
            :hint="$t(`project.console.risk.framework.hints.${field}`)"
          >
            <Textarea
              :id="`fw-${field}`"
              v-model="form[field]"
              rows="3"
              auto-resize
              class="text-sm"
              :disabled="!editable"
              :data-test-id="`fw-${field}`"
            />
          </FormField>
        </div>
      </div>
    </div>

    <template #footer>
      <Button
        v-if="editable && framework?.id"
        :label="$t('project.console.risk.framework.delete')"
        icon="pi pi-trash"
        severity="danger"
        variant="text"
        class="mr-auto"
        data-test-id="fw-delete"
        @click="$emit('delete', framework)"
      />
      <Button
        :label="$t('project.console.newProject.cancel')"
        severity="secondary"
        variant="text"
        @click="$emit('update:visible', false)"
      />
      <Button
        v-if="editable"
        :label="$t('project.console.record.save')"
        :disabled="!valid"
        :loading="saving"
        data-test-id="fw-save"
        @click="$emit('save', frameworkFromForm(form))"
      />
    </template>
  </Dialog>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import {
  blankFramework,
  FRAMEWORK_ICONS,
  frameworkFromForm,
  frameworkIcon,
  frameworkToForm,
  handleFrom,
  RIGHTS,
} from '../../config/riskFrameworks'
import ColorPicker from '../shared/ColorPicker.vue'
import FormField from '../shared/FormField.vue'
import IconPicker from '../shared/IconPicker.vue'

// Editor for a custom risk framework: its identity, the icon and colour its
// tab carries, and every list its scenarios pick from, each written as lines
// of text.
const props = defineProps({
  visible: { type: Boolean, default: false },
  framework: { type: Object, default: null },
  editable: { type: Boolean, default: false },
  saving: { type: Boolean, default: false },
})

defineEmits(['update:visible', 'save', 'delete'])

const GROUPS = [
  { key: 'commitments', fields: ['chapters', 'values'] },
  { key: 'people', fields: ['parties', 'groups'] },
  { key: 'harm', fields: ['triggersHarm', 'vectorsHarm', 'framingHarm'] },
  { key: 'benefit', fields: ['triggersBenefit', 'vectorsBenefit', 'framingBenefit'] },
]

const form = ref(null)

const chosenIcon = computed(() => frameworkIcon(form.value))
const handleTouched = ref(false)

watch(
  () => [props.visible, props.framework],
  () => {
    if (!props.visible) return
    form.value = frameworkToForm(props.framework || blankFramework())
    handleTouched.value = !!props.framework?.id
  },
  { immediate: true },
)

watch(
  () => form.value?.name,
  name => {
    if (form.value && !handleTouched.value) form.value.handle = handleFrom(name)
  },
)

const handleValid = computed(() => {
  const h = form.value?.handle || ''
  return /^[a-z][a-z0-9_.-]*[a-z0-9]$/i.test(h) && h.toLowerCase() !== RIGHTS
})

const valid = computed(() => !!form.value?.name.trim() && handleValid.value)
</script>
