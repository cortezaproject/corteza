<template>
  <div class="flex flex-col gap-6">
    <CFormSection>
      <!-- View mode -->
      <CFormGroup :label="$t('field.kind.file.view.modeLabel')">
        <div class="flex flex-col gap-2">
          <div class="flex items-center gap-2">
            <RadioButton inputId="modeList" v-model="field.options.mode" value="list" />
            <label for="modeList" class="cursor-pointer">
              {{ $t('field.kind.file.view.list') }}
            </label>
          </div>
          <div class="flex items-center gap-2">
            <RadioButton inputId="modeGallery" v-model="field.options.mode" value="gallery" />
            <label for="modeGallery" class="cursor-pointer">
              {{ $t('field.kind.file.view.gallery') }}
            </label>
          </div>
        </div>
        <small class="text-muted-color">{{ $t('field.kind.file.view.modeFootnote') }}</small>
      </CFormGroup>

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
      <div class="flex flex-col gap-3">
        <div class="flex items-center gap-2">
          <Checkbox v-model="field.options.clickToView" inputId="clickToView" :binary="true" />
          <label for="clickToView" class="cursor-pointer">
            {{ $t('field.kind.file.view.clickToView') }}
          </label>
        </div>
        <div class="flex items-center gap-2">
          <Checkbox
            v-model="field.options.enableDownload"
            inputId="enableDownload"
            :binary="true"
          />
          <label for="enableDownload" class="cursor-pointer">
            {{ $t('field.kind.file.view.enableDownload') }}
          </label>
        </div>
        <div class="flex items-center gap-2">
          <Checkbox v-model="field.options.enableWebcam" inputId="enableWebcam" :binary="true" />
          <label for="enableWebcam" class="cursor-pointer">
            {{ $t('field.kind.file.view.webcam.enable.label') }}
          </label>
        </div>
        <div v-if="field.options.mode === 'gallery'" class="flex items-center gap-2">
          <Checkbox v-model="field.options.hideFileName" inputId="hideFileName" :binary="true" />
          <label for="hideFileName" class="cursor-pointer">
            {{ $t('field.kind.file.view.showName') }}
          </label>
        </div>
      </div>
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
