<template>
  <div>
    <Button
      :label="$t('general.label.import')"
      icon="pi pi-upload"
      size="small"
      severity="secondary"
      data-test-id="user-import"
      @click="visible = true"
    />
    <CDialog
      v-model:visible="visible"
      :title="$t('system.users.import.title')"
      size="sm"
      :closable="!uploading"
      @hide="reset"
    >
      <div class="flex flex-col gap-3">
        <CFileDropZone
          accept=".zip"
          :uploading="uploading"
          :error="uploadError"
          :drop-label="$t('system.users.import.drop')"
          @select="onSelect"
        />
        <p class="text-sm text-muted-color">{{ $t('system.users.import.hint') }}</p>
      </div>
    </CDialog>
  </div>
</template>

<script setup>
import { inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useFileUpload } from '@planetcrust/human-vue'

const { CFileDropZone } = components

const emit = defineEmits(['imported'])

const { t } = useI18n()
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const visible = ref(false)
const { uploading, uploadError, uploadFileRaw, reset } = useFileUpload()

async function onSelect(files) {
  const file = files?.[0]
  if (!file) return

  try {
    await uploadFileRaw(file, {
      url: $SystemAPI.baseURL + $SystemAPI.userImportEndpoint(),
      token: $SystemAPI.accessTokenFn ? $SystemAPI.accessTokenFn() : '',
    })
    $toast.toastSuccess(t('notification.user.import.success'))
    visible.value = false
    emit('imported')
  } catch {
    // The drop zone shows the error useFileUpload keeps.
  }
}
</script>
