<template>
  <div class="flex flex-col gap-6">
    <CFormSection>
      <!-- View mode -->
      <CInputChoices
        v-model="field.options.mode"
        :label="$t('field.kind.file.view.modeLabel')"
        :description="$t('field.kind.file.view.modeFootnote')"
        input-id="mode"
        :options="[
          { value: 'list', label: $t('field.kind.file.view.list') },
          { value: 'gallery', label: $t('field.kind.file.view.gallery') },
        ]"
      />

      <!-- Max size -->
      <CFormGroup :label="$t('field.kind.file.view.maxSizeLabel')">
        <InputNumber
          v-model="field.options.maxSize"
          :min="0"
          show-buttons
          class="w-full md:w-1/2"
        />
        <small class="text-muted-color">
          {{
            globalMaxSize
              ? $t('field.kind.file.view.maxSizeFootnote', { size: globalMaxSize })
              : $t('field.kind.file.view.maxSizeFootnoteUnlimited')
          }}
        </small>
      </CFormGroup>

      <!-- MIME types -->
      <CFormGroup :label="$t('field.kind.file.view.mimetypesLabel')">
        <InputText v-model="field.options.mimetypes" class="w-full" />
        <small class="text-muted-color">{{ $t('field.kind.file.view.mimetypesFootnote') }}</small>
        <small v-if="globalMimetypes" class="text-muted-color">
          {{ $t('field.kind.file.view.mimetypesGlobalFootnote', { types: globalMimetypes }) }}
        </small>
      </CFormGroup>

      <!-- General options -->
      <CInputChoices
        :model-value="field.options"
        flags
        :label="$t('field.kind.file.view.optionsLabel')"
        input-id="fileOptions"
        :options="[
          { value: 'clickToView', label: $t('field.kind.file.view.clickToView') },
          { value: 'enableDownload', label: $t('field.kind.file.view.enableDownload') },
          { value: 'enableWebcam', label: $t('field.kind.file.view.webcam.enable.label') },
          ...(field.options.mode === 'gallery'
            ? [{ value: 'hideFileName', label: $t('field.kind.file.view.showName') }]
            : []),
        ]"
      />
    </CFormSection>

    <!-- Gallery preview styling -->
    <CFormSection
      v-if="field.options.mode === 'gallery'"
      :title="$t('field.kind.file.view.previewStyle')"
      :description="$t('field.kind.file.view.description')"
    >
      <div class="grid grid-cols-2 gap-4">
        <CFormGroup :label="$t('field.kind.file.view.height')">
          <InputText v-model="field.options.height" placeholder="200px" class="w-full" />
        </CFormGroup>
        <CFormGroup :label="$t('field.kind.file.view.width')">
          <InputText v-model="field.options.width" placeholder="200px" class="w-full" />
        </CFormGroup>
        <CFormGroup :label="$t('field.kind.file.view.maxHeight')">
          <InputText v-model="field.options.maxHeight" placeholder="300px" class="w-full" />
        </CFormGroup>
        <CFormGroup :label="$t('field.kind.file.view.maxWidth')">
          <InputText v-model="field.options.maxWidth" placeholder="300px" class="w-full" />
        </CFormGroup>
        <CFormGroup :label="$t('field.kind.file.view.borderRadius')">
          <InputText v-model="field.options.borderRadius" placeholder="4px" class="w-full" />
        </CFormGroup>
        <CFormGroup :label="$t('field.kind.file.view.margin')">
          <InputText v-model="field.options.margin" placeholder="auto" class="w-full" />
        </CFormGroup>
      </div>

      <div class="flex items-center gap-3">
        <label class="text-sm text-muted-color">{{ $t('field.kind.file.view.background') }}</label>
        <CInputColorPicker v-model="field.options.backgroundColor" show-text />
      </div>
    </CFormSection>
  </div>
</template>

<script setup>
import { computed, inject } from 'vue'
import { components } from '@planetcrust/human-vue'

const { CInputColorPicker } = components

const field = inject('fieldDraft')

// Both options fall back to the system-wide record-attachment settings when left
// empty, so name the inherited value rather than leaving "0" looking unlimited.
// These read back capital-cased — the current-settings endpoint returns the
// server's struct, not the kv keys the settings editor writes.
const $Settings = inject('$Settings', null)
const globalMaxSize = computed(
  () => Number($Settings?.get('compose.Record.Attachments.MaxSize')) || 0,
)
const globalMimetypes = computed(() =>
  ($Settings?.get('compose.Record.Attachments.Mimetypes') || []).join(', '),
)
</script>
