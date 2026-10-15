<template>
  <div v-if="form" class="flex flex-col" data-test-id="framework-panel">
    <PanelHeader
      :title="framework?.id ? framework.name : $t('project.console.risk.framework.newTitle')"
      :subtitle="framework?.subtitle || ''"
      :icon="frameworkIcon(framework)"
      :tint="frameworkHue(framework) || 'gray'"
      :back-label="$t('project.console.risk.framework.back')"
      back-test-id="fw-back"
      :delete-label="$t('project.console.risk.framework.delete')"
      :editable="editable"
      :deletable="!!framework?.id"
      savable
      :save-label="framework?.id ? '' : $t('project.console.panel.create')"
      save-test-id="fw-save"
      :can-save="valid"
      :status="saving ? 'saving' : savedAt && !dirty ? 'saved' : 'idle'"
      :saved-at="savedAt"
      :dirty="editable && dirty"
      @back="$emit('back')"
      @save="$emit('save', frameworkFromForm(form))"
      @delete="$emit('delete', framework)"
    />

    <PanelBody class="flex flex-col gap-5">
      <p class="text-sm text-muted-color">{{ $t('project.console.risk.framework.lead') }}</p>

      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
      >
        <div class="grid gap-4 md:grid-cols-2">
          <CFormGroup input-id="fw-name" :label="$t('project.console.risk.framework.fields.name')">
            <InputText
              id="fw-name"
              v-model="form.name"
              :disabled="!editable"
              :placeholder="$t('project.console.risk.framework.placeholders.name')"
              data-test-id="fw-name"
            />
          </CFormGroup>
          <CFormGroup
            input-id="fw-handle"
            :label="$t('project.console.risk.framework.fields.handle')"
            :description="$t('project.console.risk.framework.handleHint')"
          >
            <InputText
              id="fw-handle"
              v-model="form.handle"
              :disabled="!editable || !!framework?.id"
              :invalid="!!form.handle && !handleValid"
              data-test-id="fw-handle"
              @input="handleTouched = true"
            />
          </CFormGroup>
          <CFormGroup
            input-id="fw-short"
            :label="$t('project.console.risk.framework.fields.short')"
          >
            <InputText
              id="fw-short"
              v-model="form.short"
              :disabled="!editable"
              :placeholder="$t('project.console.risk.framework.placeholders.short')"
              data-test-id="fw-short"
            />
          </CFormGroup>
          <CFormGroup
            input-id="fw-subtitle"
            :label="$t('project.console.risk.framework.fields.subtitle')"
          >
            <InputText
              id="fw-subtitle"
              v-model="form.subtitle"
              :disabled="!editable"
              data-test-id="fw-subtitle"
            />
          </CFormGroup>
          <CFormGroup :label="$t('project.console.risk.framework.fields.icon')">
            <IconPicker
              :model-value="chosenIcon"
              :icons="FRAMEWORK_ICONS"
              :color="form.color"
              :disabled="!editable"
              test-id="fw-icon"
              @update:model-value="form.icon = $event"
            />
          </CFormGroup>
          <CFormGroup :label="$t('project.console.risk.framework.fields.color')">
            <ColorPicker
              v-model="form.color"
              :none-label="$t('project.console.risk.framework.noColor')"
              :disabled="!editable"
              test-id="fw-color"
            />
          </CFormGroup>
        </div>
      </section>

      <div
        v-for="group in GROUPS"
        :key="group.key"
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm"
      >
        <div class="text-sm font-semibold text-color border-b border-surface pb-1">
          {{ $t(`project.console.risk.framework.groups.${group.key}`) }}
        </div>
        <div class="grid gap-4 md:grid-cols-2">
          <CFormGroup
            v-for="field in group.fields"
            :input-id="`fw-${field}`"
            :key="field"
            :label="$t(`project.console.risk.framework.fields.${field}`)"
            :description="$t(`project.console.risk.framework.hints.${field}`)"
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
          </CFormGroup>
        </div>
      </div>
    </PanelBody>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import {
  blankFramework,
  FRAMEWORK_ICONS,
  frameworkFromForm,
  frameworkHue,
  frameworkIcon,
  frameworkToForm,
  handleFrom,
  RIGHTS,
} from '../../config/riskFrameworks'
import ColorPicker from '../shared/ColorPicker.vue'
import IconPicker from '../shared/IconPicker.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import { useUnsavedGuard } from '../../composables/useUnsavedGuard'

// A custom risk framework open in the Risk Scenarios pane, or one being made:
// its identity, the icon and colour its tab carries, and every list its
// scenarios pick from, each written as lines of text. Changes wait for Save;
// going back asks before dropping them.
const props = defineProps({
  framework: { type: Object, default: null },
  editable: { type: Boolean, default: false },
  saving: { type: Boolean, default: false },
  // When the shown framework was last saved; none since opening.
  savedAt: { type: Date, default: null },
})

defineEmits(['back', 'save', 'delete'])

const GROUPS = [
  { key: 'commitments', fields: ['chapters', 'values'] },
  { key: 'people', fields: ['parties', 'groups'] },
  { key: 'harm', fields: ['triggersHarm', 'vectorsHarm', 'framingHarm'] },
  { key: 'benefit', fields: ['triggersBenefit', 'vectorsBenefit', 'framingBenefit'] },
]

const form = ref(null)

const chosenIcon = computed(() => frameworkIcon(form.value))
const handleTouched = ref(false)

// The form as last loaded or saved, to tell an edit from what is stored.
const loaded = ref('')

watch(
  () => [props.framework?.id, props.savedAt],
  () => {
    form.value = frameworkToForm(props.framework || blankFramework())
    loaded.value = JSON.stringify(form.value)
    handleTouched.value = !!props.framework?.id
  },
  { immediate: true },
)

const dirty = computed(() => !!form.value && JSON.stringify(form.value) !== loaded.value)

useUnsavedGuard(computed(() => props.editable && dirty.value))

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
