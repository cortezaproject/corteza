<template>
  <div v-if="sources.length" class="flex flex-col gap-1 mt-2" data-test-id="chat-sources">
    <span v-if="!cited.length" class="text-caption">{{ t('agent.sources.searched') }}</span>
    <div class="flex flex-wrap gap-1.5">
      <button
        v-for="s in shown"
        :key="s.n"
        type="button"
        class="inline-flex items-center gap-1.5 max-w-full rounded-xl border border-surface px-2 py-0.5 text-xs text-start hover:bg-emphasis"
        data-test-id="chat-source"
        @click="open($event, s.n)"
      >
        <b v-if="cited.length" class="text-primary">{{ s.n }}</b>
        <i :class="iconOf(s)" class="text-xs text-muted-color" aria-hidden="true" />
        <span class="min-w-0 whitespace-normal break-words">{{ labelOf(s) }}</span>
      </button>
    </div>

    <Popover ref="popover">
      <div v-if="current" class="flex flex-col gap-2 max-w-md" data-test-id="chat-source-passage">
        <span class="text-item-title whitespace-normal break-words">
          {{ cited.length ? `${current.n} · ` : '' }}{{ labelOf(current) }}
        </span>
        <p class="text-body whitespace-pre-wrap break-words m-0">{{ current.text }}</p>
        <a
          v-if="current.kind === 'url' && current.url"
          :href="current.url"
          target="_blank"
          rel="noopener noreferrer"
          class="text-sm text-primary"
        >
          {{ t('agent.sources.openPage') }}
        </a>
        <a
          v-else-if="current.kind === 'file' && current.attachmentID"
          href="#"
          class="text-sm text-primary"
          @click.prevent="openFile(current)"
        >
          {{ t('agent.sources.openFile') }}
        </a>
        <a
          v-else-if="current.kind === 'record' && current.recordID"
          href="#"
          class="text-sm text-primary"
          @click.prevent="openRecord(current)"
        >
          {{ t('agent.sources.openRecord') }}
        </a>
        <CFieldMessage v-if="openError">{{ openError }}</CFieldMessage>
      </div>
    </Popover>
  </div>
</template>

<script setup lang="ts">
import { computed, inject, ref } from 'vue'
import { routerKey } from 'vue-router'
import { useI18n } from 'vue-i18n'
import CFieldMessage from '../input/CFieldMessage.vue'
import { sourcePlace, type ChatSource } from './chatSources'

// The sources under a reply: what it cites, numbered as its markers, or, when
// it cites nothing, what it was given. A source opens its passage, and from
// there the file, page or record it came from.
defineOptions({ name: 'CChatSources' })

const props = withDefaults(defineProps<{ sources?: ChatSource[] }>(), { sources: () => [] })

const { t } = useI18n()
const $SystemAPI = inject<any>('$SystemAPI', null)
const $ComposeAPI = inject<any>('$ComposeAPI', null)
const router = inject<any>(routerKey, null)

const popover = ref<any>(null)
const currentN = ref<number | null>(null)
const openError = ref('')

const cited = computed(() => props.sources.filter(s => s.cited))
const shown = computed(() => (cited.value.length ? cited.value : props.sources))
const current = computed(() => props.sources.find(s => s.n === currentN.value) || null)

function iconOf(s: ChatSource) {
  return { url: 'pi pi-globe', record: 'pi pi-table' }[s.kind] || 'pi pi-file'
}

function labelOf(s: ChatSource) {
  return [s.title, sourcePlace(s)].filter(Boolean).join(' · ')
}

// open shows source n's passage beside what was clicked.
function open(event: Event, n: number) {
  openError.value = ''
  const same = currentN.value === n
  currentN.value = n
  if (same) popover.value?.toggle(event)
  else {
    popover.value?.hide()
    popover.value?.show(event)
  }
}

async function openFile(s: ChatSource) {
  openError.value = ''
  try {
    const att = await $SystemAPI.attachmentRead({ kind: 'knowledge', attachmentID: s.attachmentID })
    window.open($SystemAPI.baseURL + att.url, '_blank', 'noopener')
  } catch (e: any) {
    openError.value = e?.message || String(e)
  }
}

async function openRecord(s: ChatSource) {
  openError.value = ''
  try {
    const ns = await $ComposeAPI.namespaceRead({ namespaceID: s.namespaceID })
    const { set: pages = [] } = await $ComposeAPI.pageList({
      namespaceID: s.namespaceID,
      moduleID: s.moduleID,
    })
    if (!pages.length) throw new Error(t('agent.sources.noRecordPage'))
    router?.push(
      `/compose/namespace/${ns.slug || ns.namespaceID}/pages/${pages[0].pageID}/records/${s.recordID}`,
    )
    popover.value?.hide()
  } catch (e: any) {
    openError.value = e?.message || String(e)
  }
}

defineExpose({ open })
</script>
