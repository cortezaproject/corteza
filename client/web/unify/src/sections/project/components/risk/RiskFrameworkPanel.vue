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
      :status="saving.status.value"
      :saved-at="saving.savedAt.value"
      :error="saving.error.value"
      :dirty="dirty"
      @back="$emit('back')"
      @save="submit"
      @delete="$emit('delete', framework)"
    >
      <template v-if="framework?.id && mayGrant" #grant>
        <CPermissionsButton
          v-tooltip.bottom="$t('general.label.permissions')"
          :resource="`corteza::system:project-risk-framework/${framework.id}`"
          :title="framework.name"
          :target="framework.name"
          :aria-label="$t('general.label.permissions')"
          data-test-id="fw-permissions"
        />
      </template>
    </PanelHeader>

    <PanelBody class="flex flex-col gap-4">
      <CPanel>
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
          <ItemTileInput
            v-model:icon="form.icon"
            v-model:color="form.color"
            :disabled="!editable"
            test-id="fw"
          />
        </div>
      </CPanel>

      <CPanel
        v-for="group in GROUPS"
        :key="group.key"
        :title="$t(`project.console.risk.framework.groups.${group.key}`)"
      >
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
      </CPanel>
    </PanelBody>

    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectRiskFramework')"
      :conflict="saving.conflict.value"
      :busy="saving.status.value === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
  </div>
</template>

<script setup>
import { components, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  blankFramework,
  frameworkFromForm,
  frameworkHue,
  frameworkIcon,
  frameworkToForm,
  handleFrom,
  RIGHTS,
} from '../../config/riskFrameworks'
import ItemTileInput from '@/components/ItemTileInput.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import { usePaneForm } from '../../composables/usePaneForm'

const { CPanel, CSaveConflictDialog } = components

// A custom risk framework open in the Risk Scenarios pane, or one being made:
// its identity, the icon and colour its tab carries, and every list its
// scenarios pick from, each written as lines of text. Changes wait for Save;
// going back asks before dropping them.
const props = defineProps({
  framework: { type: Object, default: null },
  editable: { type: Boolean, default: false },
  // Stores the framework, `write(framework, { overwrite })`, resolving to the
  // stored one.
  write: { type: Function, required: true },
  // Reads the stored frameworks again.
  reload: { type: Function, default: null },
})

const emit = defineEmits(['back', 'created', 'delete'])

const rbac = useRBACStore()
const mayGrant = computed(() => rbac.can('system/', 'grant'))

const { t } = useI18n()
const $toast = inject('$toast', null)

const GROUPS = [
  { key: 'commitments', fields: ['chapters', 'values'] },
  { key: 'people', fields: ['parties', 'groups'] },
  { key: 'harm', fields: ['triggersHarm', 'vectorsHarm', 'framingHarm'] },
  { key: 'benefit', fields: ['triggersBenefit', 'vectorsBenefit', 'framingBenefit'] },
]

const { form, saving, save, dirty } = usePaneForm({
  item: () => props.framework,
  toForm: f => frameworkToForm(f || blankFramework()),
  snapshot: f => JSON.stringify(f),
  write: (f, opts) => props.write(frameworkFromForm(f), opts),
  reload: () => props.reload?.(),
  editable: computed(() => props.editable),
  onCreated: stored => emit('created', stored),
  onError: err => $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err),
})

// A saved framework keeps its handle; a new one takes it from its name until
// the handle is typed.
const handleTouched = ref(!!props.framework?.id)
watch(
  () => props.framework?.id,
  id => (handleTouched.value = !!id),
)

watch(
  () => form.name,
  name => {
    if (!handleTouched.value) form.handle = handleFrom(name)
  },
)

const handleValid = computed(() => {
  const h = form.handle || ''
  return /^[a-z][a-z0-9_.-]*[a-z0-9]$/i.test(h) && h.toLowerCase() !== RIGHTS
})

const valid = computed(() => !!form.name.trim() && handleValid.value)

const submit = () => valid.value && save()
</script>
