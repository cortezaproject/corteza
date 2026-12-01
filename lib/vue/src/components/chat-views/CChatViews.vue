<template>
  <div v-if="views.length" class="flex flex-col gap-2 my-2 min-w-0" data-test-id="chat-views">
    <button
      v-if="hidden"
      type="button"
      class="self-start text-xs font-medium text-primary cursor-pointer"
      data-test-id="chat-views-more"
      @click="all = true"
    >
      {{ t('mcpApp.view.moreViews', hidden) }}
    </button>
    <CChatView v-for="(view, i) in shown" :key="i" :view="view" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import CChatView from './CChatView.vue'
import { VIEWS_SHOWN } from './chatViews'
import type { ChatToolView } from './toolResult'

// A reply's views, in the order they were called: the last few, and the rest
// behind a button above them.
defineOptions({ name: 'CChatViews' })

const props = defineProps<{ views: ChatToolView[] }>()

const { t } = useI18n()
const all = ref(false)

const shown = computed(() => (all.value ? props.views : props.views.slice(-VIEWS_SHOWN)))
const hidden = computed(() => props.views.length - shown.value.length)
</script>
