<template>
  <div class="flex flex-col gap-3">
    <CFormSection>
      <CFormGroup
        :label="$t('block.chatbotInbox.config.chatbots')"
        :description="$t('block.chatbotInbox.config.chatbotsHint')"
        required
      >
        <CInputSelect
          multiple
          v-model="chatbotIDs"
          :options="chatbots"
          option-label="name"
          option-value="chatbotID"
          :placeholder="$t('block.chatbotInbox.config.chatbotsPlaceholder')"
          :loading="loading"
          :hide-search="false"
          class="w-full"
        />
      </CFormGroup>
    </CFormSection>

    <CFormSection :title="$t('block.chatbotInbox.config.display')">
      <div class="flex flex-col gap-3">
        <CInputChoices
          v-model="statusFilter"
          multiple
          layout="row"
          :label="$t('block.chatbotInbox.config.status')"
          :options="statusChoices"
          input-id="cb-inbox-st"
        />

        <CInputToggleCard
          v-model="autoOpenFirst"
          :label="$t('block.chatbotInbox.config.autoOpen')"
          :description="$t('block.chatbotInbox.config.autoOpenDescription')"
        />

        <CInputToggleCard
          v-model="showFilter"
          :label="$t('block.chatbotInbox.config.showFilter')"
          :description="$t('block.chatbotInbox.config.showFilterDescription')"
        />
      </div>
    </CFormSection>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { CInputSelect } = components

const block = inject('blockDraft')
const $SystemAPI = inject('$SystemAPI', null)
const { t } = useI18n()

const loading = ref(false)
const chatbots = ref([])

const statusChoices = computed(() => [
  { value: 'handoff_requested', label: t('block.chatbotInbox.statusHandoffRequested') },
  { value: 'handoff_active', label: t('block.chatbotInbox.statusHandoffActive') },
  { value: 'active', label: t('block.chatbotInbox.statusActive') },
  { value: 'closed', label: t('block.chatbotInbox.statusClosed') },
])

// PageBlockChatbotInbox in lib/js guarantees options is shaped on construction,
// so configurator can write straight through.
const opts = computed(() => block.value.options)

const chatbotIDs = computed({
  get: () => opts.value.chatbotIDs,
  set: v => {
    opts.value.chatbotIDs = v
  },
})

const statusFilter = computed({
  get: () => opts.value.statusFilter,
  set: v => {
    opts.value.statusFilter = v
  },
})

const autoOpenFirst = computed({
  get: () => opts.value.autoOpenFirst,
  set: v => {
    opts.value.autoOpenFirst = !!v
  },
})

const showFilter = computed({
  get: () => opts.value.showFilter,
  set: v => {
    opts.value.showFilter = !!v
  },
})

onMounted(async () => {
  if (!$SystemAPI) return
  loading.value = true
  try {
    const res = await $SystemAPI.chatbotList({ limit: 0, sort: 'name ASC' })
    chatbots.value = (res?.set || []).map(cb => ({
      ...cb,
      name: cb.name || cb.handle || cb.chatbotID,
    }))
  } catch (err) {
    console.warn('[chatbot-inbox] chatbotList failed', err)
  } finally {
    loading.value = false
  }
})
</script>
