<template>
  <CAttachments
    class="mt-1"
    :attachments="attachments"
    :isPicture="(a: any) => !!a.preview"
    :pictureURL="(a: any) => pictureURL(a, pending)"
    :fileURL="(a: any) => chat.fileURL(roomID, a, false)"
    :openable="(a: any) => !pending && !a.removed && (!!a.preview || isPDF(a))"
    :download="(a: any) => chat.downloadFile(roomID, a)"
    :downloadable="(a: any) => !pending && !a.removed"
    :labelAttrs="(a: any) => (a.removed ? { 'data-testid': 'messaging-attachment-removed' } : {})"
    :locale="locale"
    testid="messaging-attachment"
  >
    <template #caption="{ file, text }">
      <!-- A file an administrator deleted keeps its name and nothing else -->
      <span v-if="file.removed" class="inline-flex items-center gap-1">
        <i class="pi pi-trash text-xs" aria-hidden="true" />
        {{ t('messaging.files.removed') }}
      </span>
      <template v-else>{{ text }}</template>
    </template>
  </CAttachments>
</template>

<script setup lang="ts">
import { type PropType } from 'vue'
import { useI18n } from 'vue-i18n'
import { isPDF, useChatStore } from '../../stores/useChatStore'
import CAttachments from '../card/CAttachments.vue'

// The files sent with one message, fetched with the person's sign-in.
// A file an administrator deleted is named, said to be removed, and offered
// to nobody.
defineOptions({ name: 'CMessagingAttachments' })

const props = defineProps({
  roomID: {
    type: String,
    required: true,
  },
  attachments: {
    type: Array as PropType<any[]>,
    default: () => [],
  },
  // Still being sent: pictures show from the device, nothing is fetched.
  pending: {
    type: Boolean,
    default: false,
  },
})

const { t, locale } = useI18n()
const chat = useChatStore()

// A picture sent from this device shows from it; any other once it is sent.
function pictureURL(p: any, pending: boolean): Promise<string> | string {
  if (p.localURL) return p.localURL
  if (pending) return ''
  return chat.fileURL(props.roomID, p, true)
}
</script>
