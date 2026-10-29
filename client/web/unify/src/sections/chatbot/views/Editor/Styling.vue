<template>
  <CEditorSection
    id="styling"
    icon="pi pi-palette"
    :title="$t('chatbot.editor.panels.styling')"
    :description="$t('chatbot.editor.panels.stylingDescription')"
  >
    <div class="flex flex-col gap-4">
      <CFormSection>
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
          <CFormGroup
            :label="$t('chatbot.editor.styling.title.label')"
            :description="$t('chatbot.editor.styling.title.help')"
          >
            <InputText v-model="styling.launcher.label" :disabled="disabled" />
          </CFormGroup>

          <div class="flex flex-col gap-2">
            <CInputToggleCard
              v-model="logoVisible"
              :label="$t('chatbot.editor.styling.logo.label')"
              :description="$t('chatbot.editor.styling.logo.help')"
              :disabled="disabled"
            />
            <CFileDropZone
              v-if="logoVisible"
              accept="image/*"
              :uploading="logoUploading"
              :error="logoError || uploadDisabledLabel"
              :preview-url="logoPreviewUrl || themeLogo"
              :clearable="!!styling.logoURL"
              :disabled="!canUpload"
              :drop-label="
                canUpload ? $t('chatbot.editor.styling.logo.placeholder') : uploadDisabledLabel
              "
              :label="$t('chatbot.editor.styling.logo.label')"
              compact
              preview-max-width="100%"
              preview-max-height="140px"
              @select="onLogoSelect"
              @clear="onLogoClear"
            />
          </div>
        </div>
      </CFormSection>

      <CFormSection :title="$t('chatbot.editor.styling.colors')">
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
          <CFormGroup
            v-for="slot in contentColorSlots"
            :key="slot"
            :label="$t(`chatbot.editor.styling.color.${slot}`)"
          >
            <CInputColorPicker v-model="styling.colors[slot]" />
          </CFormGroup>
        </div>
      </CFormSection>

      <CFormSection :title="$t('chatbot.editor.styling.typography')">
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
          <CFormGroup
            :label="$t('chatbot.editor.styling.fontSize.heading')"
            :description="$t('chatbot.editor.styling.fontSizeHelp.heading')"
          >
            <InputNumber
              v-model="fontHeadingPx"
              :min="8"
              :max="48"
              suffix=" px"
              fluid
              :disabled="disabled"
            />
          </CFormGroup>
          <CFormGroup
            :label="$t('chatbot.editor.styling.fontSize.base')"
            :description="$t('chatbot.editor.styling.fontSizeHelp.base')"
          >
            <InputNumber
              v-model="fontBasePx"
              :min="8"
              :max="48"
              suffix=" px"
              fluid
              :disabled="disabled"
            />
          </CFormGroup>
        </div>
      </CFormSection>

      <CFormSection :title="$t('chatbot.editor.styling.buttonTitle')">
        <div class="flex flex-col gap-4">
          <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <CFormGroup
              :label="$t('chatbot.editor.styling.button.label.label')"
              :description="$t('chatbot.editor.styling.button.label.help')"
            >
              <InputText v-model="styling.launcher.buttonLabel" :disabled="disabled" />
            </CFormGroup>

            <CFormGroup
              :label="$t('chatbot.editor.styling.button.position.label')"
              :description="$t('chatbot.editor.styling.button.position.help')"
            >
              <CInputSelect
                v-model="styling.launcher.position"
                :options="[
                  {
                    label: $t('chatbot.editor.styling.button.position.bottomRight'),
                    value: 'bottom-right',
                  },
                  {
                    label: $t('chatbot.editor.styling.button.position.bottomCenter'),
                    value: 'bottom-center',
                  },
                  {
                    label: $t('chatbot.editor.styling.button.position.bottomLeft'),
                    value: 'bottom-left',
                  },
                  {
                    label: $t('chatbot.editor.styling.button.position.leftMiddle'),
                    value: 'left-middle',
                  },
                  {
                    label: $t('chatbot.editor.styling.button.position.rightMiddle'),
                    value: 'right-middle',
                  },
                  {
                    label: $t('chatbot.editor.styling.button.position.topRight'),
                    value: 'top-right',
                  },
                  {
                    label: $t('chatbot.editor.styling.button.position.topCenter'),
                    value: 'top-center',
                  },
                  {
                    label: $t('chatbot.editor.styling.button.position.topLeft'),
                    value: 'top-left',
                  },
                ]"
                optionLabel="label"
                optionValue="value"
                :disabled="disabled"
              />
            </CFormGroup>
          </div>

          <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <CFormGroup
              :label="$t('chatbot.editor.styling.button.shape.label')"
              :description="$t('chatbot.editor.styling.button.shape.help')"
            >
              <CInputSelect
                v-model="styling.launcher.shape"
                :options="[
                  { label: $t('chatbot.editor.styling.button.shape.circle'), value: 'circle' },
                  { label: $t('chatbot.editor.styling.button.shape.square'), value: 'square' },
                ]"
                optionLabel="label"
                optionValue="value"
                :disabled="disabled"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('chatbot.editor.styling.button.size.label')"
              :description="$t('chatbot.editor.styling.button.size.help')"
            >
              <InputNumber
                v-model="launcherSizePx"
                :min="32"
                :max="96"
                suffix=" px"
                fluid
                :disabled="disabled"
              />
            </CFormGroup>
          </div>

          <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <CFormGroup :label="$t('chatbot.editor.styling.button.color.label')">
              <CInputColorPicker v-model="styling.colors.primary" />
            </CFormGroup>

            <CFormGroup :label="$t('chatbot.editor.styling.button.colorText.label')">
              <CInputColorPicker v-model="styling.colors.primaryText" />
            </CFormGroup>

            <div class="flex flex-col gap-2">
              <CInputToggleCard
                v-model="styling.launcher.iconVisible"
                :label="$t('chatbot.editor.styling.button.icon.label')"
                :description="$t('chatbot.editor.styling.button.icon.help')"
                :disabled="disabled"
              />
              <CFileDropZone
                v-if="styling.launcher.iconVisible"
                accept="image/*"
                :uploading="iconUploading"
                :error="iconError || uploadDisabledLabel"
                :preview-url="iconPreviewUrl"
                :clearable="!!styling.launcher.iconURL"
                :disabled="!canUpload"
                :drop-label="
                  canUpload
                    ? $t('chatbot.editor.styling.button.icon.placeholder')
                    : uploadDisabledLabel
                "
                :label="$t('chatbot.editor.styling.button.icon.label')"
                compact
                preview-max-width="100%"
                preview-max-height="140px"
                @select="onIconSelect"
                @clear="onIconClear"
              />
            </div>

            <div class="flex flex-col gap-2">
              <CInputToggleCard
                v-model="styling.launcher.startOpen"
                :label="$t('chatbot.editor.styling.button.startOpen.label')"
                :description="$t('chatbot.editor.styling.button.startOpen.help')"
                :disabled="disabled"
              />
            </div>
          </div>
        </div>
      </CFormSection>
    </div>
  </CEditorSection>
</template>

<script setup>
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useBrandLogo, useFileUpload } from '@planetcrust/human-vue'

const { CEditorSection, CFileDropZone, CInputColorPicker, CInputSelect, CInputToggleCard } =
  components

const props = defineProps({
  chatbotId: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
})

const styling = defineModel('styling', { type: Object, required: true })

const $SystemAPI = inject('$SystemAPI')
const { t } = useI18n()

const canUpload = computed(() => !!props.chatbotId)

function apiOrigin() {
  try {
    return new URL($SystemAPI.baseURL).origin
  } catch {
    return window.location.origin
  }
}
const uploadDisabledLabel = computed(() =>
  !canUpload.value ? t('chatbot.editor.styling.uploadNeedsSave') : '',
)

function pxModel(target, key) {
  return computed({
    get: () => {
      const v = target[key]
      if (typeof v === 'number') return v
      const n = parseFloat(v)
      return Number.isFinite(n) ? n : null
    },
    set: v => {
      target[key] = v == null ? '' : `${v}px`
    },
  })
}

const fontHeadingPx = pxModel(styling.value.fontSizes, 'heading')
const fontBasePx = pxModel(styling.value.fontSizes, 'base')
const launcherSizePx = pxModel(styling.value.launcher, 'size')

const contentColorSlots = [
  'header',
  'headerText',
  'background',
  'text',
  'userBubble',
  'agentBubble',
]

const {
  uploading: logoUploading,
  uploadError: logoUploadError,
  uploadFiles: uploadLogoFiles,
  reset: resetLogoUpload,
} = useFileUpload()

const logoError = computed(() => logoUploadError.value)

function absolutize(u) {
  if (!u) return ''
  if (/^(https?:|blob:|data:)/i.test(u)) return u
  if (u.startsWith('/')) return apiOrigin() + u
  return u
}

const logoPreviewUrl = computed(() => absolutize(styling.value.logoURL))

// Without an upload of its own the chat window shows the theme's logo
const themeLogo = useBrandLogo('main', { scheme: 'light' })

const logoVisible = computed({
  get: () => !styling.value.logoHidden,
  set: v => {
    styling.value.logoHidden = !v
  },
})

let logoBlobUrl = ''
async function onLogoSelect(files) {
  const file = files[0]
  if (!file || !canUpload.value) return
  if (logoBlobUrl) URL.revokeObjectURL(logoBlobUrl)
  logoBlobUrl = URL.createObjectURL(file)
  styling.value.logoURL = logoBlobUrl
  try {
    const results = await uploadLogoFiles([file], {
      api: $SystemAPI,
      endpoint: $SystemAPI.chatbotUploadAssetEndpoint({ chatbotID: props.chatbotId }),
    })
    const rsp = results[0]
    if (rsp) {
      styling.value.logoAttachmentID = rsp.attachmentID
      styling.value.logoURL = apiOrigin() + rsp.url
    }
  } catch {
    /* error set by composable */
  }
}

function onLogoClear() {
  if (logoBlobUrl) {
    URL.revokeObjectURL(logoBlobUrl)
    logoBlobUrl = ''
  }
  styling.value.logoAttachmentID = ''
  styling.value.logoURL = ''
  resetLogoUpload()
}

const {
  uploading: iconUploading,
  uploadError: iconUploadError,
  uploadFiles: uploadIconFiles,
  reset: resetIconUpload,
} = useFileUpload()

const iconError = computed(() => iconUploadError.value)
const iconPreviewUrl = computed(() => absolutize(styling.value.launcher.iconURL))

let iconBlobUrl = ''
async function onIconSelect(files) {
  const file = files[0]
  if (!file || !canUpload.value) return
  if (iconBlobUrl) URL.revokeObjectURL(iconBlobUrl)
  iconBlobUrl = URL.createObjectURL(file)
  styling.value.launcher.iconURL = iconBlobUrl
  try {
    const results = await uploadIconFiles([file], {
      api: $SystemAPI,
      endpoint: $SystemAPI.chatbotUploadAssetEndpoint({ chatbotID: props.chatbotId }),
    })
    const rsp = results[0]
    if (rsp) {
      styling.value.launcher.iconAttachmentID = rsp.attachmentID
      styling.value.launcher.iconURL = apiOrigin() + rsp.url
    }
  } catch {
    /* error set by composable */
  }
}

function onIconClear() {
  if (iconBlobUrl) {
    URL.revokeObjectURL(iconBlobUrl)
    iconBlobUrl = ''
  }
  styling.value.launcher.iconAttachmentID = ''
  styling.value.launcher.iconURL = ''
  resetIconUpload()
}
</script>
